package physical

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

const unlimitedSlotWalKeepSize = "-1"

const (
	bytesPerMegabyte = int64(1024 * 1024)
	bytesPerGigabyte = 1024 * bytesPerMegabyte

	// minimumProposedSlotWalLimitBytes keeps the proposal useful for a small database, whose full
	// backup still needs the WAL written while it runs.
	minimumProposedSlotWalLimitBytes = 10 * bytesPerGigabyte

	// slotWalLimitReloadTimeout bounds the wait for pg_reload_conf, which only signals the
	// postmaster and returns before the new value is visible.
	slotWalLimitReloadTimeout = 5 * time.Second
	slotWalLimitReloadPoll    = 100 * time.Millisecond
)

type SlotWalLimitSet struct {
	LimitBytes int64
	// IsChanged is false when the source already had a limit, which is then returned unchanged.
	IsChanged bool
}

type SlotWalLimitCheck struct {
	// LimitBytes is nil when the source has no slot WAL limit.
	LimitBytes *int64
	// DatabasesSizeBytes sums the databases the connecting user may connect to.
	DatabasesSizeBytes int64
	CanSetLimit        bool
	HasOtherSlots      bool
	// LargestOtherSlotWalBytes is the WAL the most lagging other slot holds. It is zero on a source
	// in recovery, where pg_current_wal_lsn is unavailable.
	LargestOtherSlotWalBytes int64
	IsManagedService         bool
}

// ProposeSlotWalLimitBytes sizes the limit as a quarter of the databases, at least 10 GB, rounded up
// to whole gigabytes. A full backup needs the WAL written while it runs, and the duration of the
// backup grows with the size of the database.
func ProposeSlotWalLimitBytes(databasesSizeBytes int64) int64 {
	quarterBytes := databasesSizeBytes / 4
	roundedBytes := (quarterBytes + bytesPerGigabyte - 1) / bytesPerGigabyte * bytesPerGigabyte

	return max(roundedBytes, minimumProposedSlotWalLimitBytes)
}

// ownSlotNames are the slots of the database itself, which do not count as other slots.
func (s *Source) CheckSlotWalLimit(
	ctx context.Context,
	logger *slog.Logger,
	ownSlotNames []string,
) (SlotWalLimitCheck, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return SlotWalLimitCheck{}, err
	}
	defer closeConn(ctx, conn, logger)

	return readSlotWalLimitCheck(ctx, conn, ownSlotNames)
}

// SetSlotWalLimit sets max_slot_wal_keep_size to the limit proposeLimitBytes gives for the size of
// the databases, rounded down to whole megabytes. The size, the current limit and the refusal
// conditions are all read on the connection that writes the limit, so a limit set meanwhile by
// someone else is returned unchanged rather than reported as written. Every refusal is
// ErrSlotWalLimitNotSettable, and the source keeps its setting: a value written by ALTER SYSTEM that
// the reload did not apply is reset, so it cannot take effect at a later reload without the audit
// event of a set.
func (s *Source) SetSlotWalLimit(
	ctx context.Context,
	logger *slog.Logger,
	ownSlotNames []string,
	proposeLimitBytes func(databasesSizeBytes int64) int64,
) (SlotWalLimitSet, error) {
	conn, err := s.connect(ctx)
	if err != nil {
		return SlotWalLimitSet{}, err
	}
	defer closeConn(ctx, conn, logger)

	check, err := readSlotWalLimitCheck(ctx, conn, ownSlotNames)
	if err != nil {
		return SlotWalLimitSet{}, err
	}

	if check.LimitBytes != nil {
		return SlotWalLimitSet{LimitBytes: *check.LimitBytes, IsChanged: false}, nil
	}

	limitBytes := proposeLimitBytes(check.DatabasesSizeBytes)

	if !check.CanSetLimit {
		return SlotWalLimitSet{}, fmt.Errorf(
			"%w: the user may not change it on this source",
			ErrSlotWalLimitNotSettable,
		)
	}

	if check.LargestOtherSlotWalBytes > limitBytes {
		return SlotWalLimitSet{}, fmt.Errorf(
			"%w: another slot holds more WAL than the limit",
			ErrSlotWalLimitNotSettable,
		)
	}

	limitMegabytes := limitBytes / bytesPerMegabyte

	if err := ctx.Err(); err != nil {
		return SlotWalLimitSet{}, err
	}

	// Cancelling a query in flight can close the pgx connection needed for ALTER SYSTEM RESET.
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), slotWalLimitReloadTimeout)
	defer cancel()
	if _, err := conn.Exec(
		writeCtx,
		fmt.Sprintf("ALTER SYSTEM SET max_slot_wal_keep_size = '%dMB'", limitMegabytes),
	); err != nil {
		return SlotWalLimitSet{}, fmt.Errorf("%w: %w", ErrSlotWalLimitNotSettable, err)
	}

	appliedLimitBytes, err := reloadAndWaitForSlotWalLimit(ctx, conn, limitMegabytes*bytesPerMegabyte)
	if err != nil {
		return SlotWalLimitSet{}, fmt.Errorf(
			"%w: the configuration did not apply the limit: %w",
			ErrSlotWalLimitNotSettable,
			errors.Join(err, resetSlotWalLimit(ctx, conn)),
		)
	}

	return SlotWalLimitSet{LimitBytes: appliedLimitBytes, IsChanged: true}, nil
}

func reloadAndWaitForSlotWalLimit(ctx context.Context, conn *pgx.Conn, limitBytes int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	reloadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), slotWalLimitReloadTimeout)
	defer cancel()
	if _, err := conn.Exec(reloadCtx, "SELECT pg_reload_conf()"); err != nil {
		return 0, fmt.Errorf("failed to reload the configuration: %w", err)
	}

	return waitForSlotWalLimit(ctx, conn, limitBytes)
}

// resetSlotWalLimit outlives a cancelled request, because a written value left behind would apply at
// the source's next reload.
func resetSlotWalLimit(ctx context.Context, conn *pgx.Conn) error {
	resetCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), slotWalLimitReloadTimeout)
	defer cancel()

	if _, err := conn.Exec(resetCtx, "ALTER SYSTEM RESET max_slot_wal_keep_size"); err != nil {
		return fmt.Errorf("failed to reset the written max_slot_wal_keep_size: %w", err)
	}

	if _, err := conn.Exec(resetCtx, "SELECT pg_reload_conf()"); err != nil {
		return fmt.Errorf("failed to reload the configuration after the reset: %w", err)
	}

	return nil
}

func waitForSlotWalLimit(ctx context.Context, conn *pgx.Conn, limitBytes int64) (int64, error) {
	waitCtx, cancel := context.WithTimeout(ctx, slotWalLimitReloadTimeout)
	defer cancel()

	for {
		queryCtx, cancelQuery := context.WithTimeout(context.WithoutCancel(ctx), slotWalLimitReloadTimeout)
		currentLimitBytes, err := readSlotWalLimitBytes(queryCtx, conn)
		cancelQuery()
		if waitCtx.Err() == nil && err == nil && currentLimitBytes != nil && *currentLimitBytes == limitBytes {
			return limitBytes, nil
		}

		select {
		case <-waitCtx.Done():
			return 0, fmt.Errorf(
				"max_slot_wal_keep_size did not change after the reload: %w",
				errors.Join(err, waitCtx.Err()),
			)
		case <-time.After(slotWalLimitReloadPoll):
		}
	}
}

func readSlotWalLimitCheck(ctx context.Context, conn *pgx.Conn, ownSlotNames []string) (SlotWalLimitCheck, error) {
	limitBytes, err := readSlotWalLimitBytes(ctx, conn)
	if err != nil {
		return SlotWalLimitCheck{}, err
	}

	var (
		databasesSizeBytes int64
		hasPrivilege       bool
		canReload          bool
		isInRecovery       bool
	)

	if err := conn.QueryRow(ctx, `
		SELECT
			COALESCE((
				SELECT sum(pg_database_size(oid))
				FROM pg_database
				WHERE datallowconn AND has_database_privilege(oid, 'CONNECT')
			), 0)::bigint,
			has_parameter_privilege(current_user, 'max_slot_wal_keep_size', 'ALTER SYSTEM'),
			has_function_privilege(current_user, 'pg_reload_conf()', 'EXECUTE'),
			pg_is_in_recovery()
	`).Scan(&databasesSizeBytes, &hasPrivilege, &canReload, &isInRecovery); err != nil {
		return SlotWalLimitCheck{}, fmt.Errorf("failed to read the slot wal limit state: %w", err)
	}

	hasOtherSlots, largestOtherSlotWalBytes, err := readOtherSlots(ctx, conn, ownSlotNames, isInRecovery)
	if err != nil {
		return SlotWalLimitCheck{}, err
	}

	return SlotWalLimitCheck{
		LimitBytes:               limitBytes,
		DatabasesSizeBytes:       databasesSizeBytes,
		CanSetLimit:              hasPrivilege && canReload && !isInRecovery,
		HasOtherSlots:            hasOtherSlots,
		LargestOtherSlotWalBytes: largestOtherSlotWalBytes,
		IsManagedService:         isManagedService(ctx, conn),
	}, nil
}

func readSlotWalLimitBytes(ctx context.Context, conn *pgx.Conn) (*int64, error) {
	var setting string

	if err := conn.QueryRow(ctx, `SELECT setting FROM pg_settings WHERE name = 'max_slot_wal_keep_size'`).
		Scan(&setting); err != nil {
		return nil, fmt.Errorf("failed to read max_slot_wal_keep_size: %w", err)
	}

	if setting == unlimitedSlotWalKeepSize {
		return nil, nil
	}

	megabytes, err := strconv.ParseInt(setting, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse max_slot_wal_keep_size %q: %w", setting, err)
	}

	return new(megabytes * bytesPerMegabyte), nil
}

// readOtherSlots skips the measurement in recovery, where pg_current_wal_lsn raises an error. A lost
// slot holds no WAL, so it never counts as holding more than a limit.
func readOtherSlots(
	ctx context.Context,
	conn *pgx.Conn,
	ownSlotNames []string,
	isInRecovery bool,
) (bool, int64, error) {
	lagExpression := "0"
	if !isInRecovery {
		lagExpression = `COALESCE(max(pg_wal_lsn_diff(pg_current_wal_lsn(), restart_lsn))
			FILTER (WHERE wal_status IS DISTINCT FROM 'lost'), 0)`
	}

	var (
		otherSlotCount           int64
		largestOtherSlotWalBytes int64
	)

	if err := conn.QueryRow(ctx, `
		SELECT count(*), (`+lagExpression+`)::bigint
		FROM pg_replication_slots
		WHERE slot_name <> ALL($1::text[])
	`, append([]string{}, ownSlotNames...)).Scan(&otherSlotCount, &largestOtherSlotWalBytes); err != nil {
		return false, 0, fmt.Errorf("failed to read the other replication slots: %w", err)
	}

	return otherSlotCount > 0, largestOtherSlotWalBytes, nil
}

// isManagedService looks only for the platform roles of Amazon RDS, Azure and Google Cloud SQL. It
// does not reuse the non-superuser fallback of detectPlatform, because a non-superuser granted
// ALTER SYSTEM on the parameter of a self-managed server can still set the limit.
func isManagedService(ctx context.Context, conn *pgx.Conn) bool {
	for _, roleName := range []string{"rds_replication", "azure_pg_admin", "cloudsqlsuperuser"} {
		if isRolePresent(ctx, conn, roleName) {
			return true
		}
	}

	return false
}
