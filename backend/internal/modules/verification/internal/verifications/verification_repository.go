package verifications

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"databasus-backend/internal/lib/database"
)

type Repositories struct{ verifications *verificationRepository }

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{verifications: &verificationRepository{db: db}}
}

type verificationRepository struct{ db *gorm.DB }

func (r *verificationRepository) Create(ctx context.Context, verification *Verification) error {
	if verification.ID == uuid.Nil {
		verification.ID = uuid.New()
	}

	if err := database.Conn(ctx, r.db).Create(verification).Error; err != nil {
		return err
	}

	if verification.Physical == nil {
		return nil
	}

	verification.Physical.VerificationID = verification.ID
	verification.Physical.Method = VerificationMethodPhysical

	return database.Conn(ctx, r.db).Create(verification.Physical).Error
}

// PhysicalSummary is what the server learns about a physical verification's set when its agent
// opens it.
type PhysicalSummary struct {
	VerificationID uuid.UUID
	ExpectedEndLSN string
	RestoredToAt   *time.Time
}

func (r *verificationRepository) WritePhysicalSummary(ctx context.Context, summary PhysicalSummary) error {
	return database.Conn(ctx, r.db).Model(&PhysicalDetails{}).
		Where("run_id = ?", summary.VerificationID).
		Updates(map[string]any{
			"expected_end_lsn": summary.ExpectedEndLSN,
			"restored_to_at":   summary.RestoredToAt,
		}).Error
}

func (r *verificationRepository) WritePhysicalSourceCluster(
	ctx context.Context,
	verificationID uuid.UUID,
	sourceClusterID uuid.UUID,
) error {
	return database.Conn(ctx, r.db).Model(&PhysicalDetails{}).
		Where("run_id = ?", verificationID).
		Update("source_cluster_id", sourceClusterID).Error
}

// PhysicalOutcome is what the agent saw in the restored cluster.
type PhysicalOutcome struct {
	VerificationID  uuid.UUID
	ReachedLSN      string
	DatabaseCount   *int
	ChecksumsStatus *ChecksumsStatus
}

func (r *verificationRepository) WritePhysicalOutcome(ctx context.Context, outcome PhysicalOutcome) error {
	return database.Conn(ctx, r.db).Model(&PhysicalDetails{}).
		Where("run_id = ?", outcome.VerificationID).
		Updates(map[string]any{
			"reached_lsn":      outcome.ReachedLSN,
			"database_count":   outcome.DatabaseCount,
			"checksums_status": outcome.ChecksumsStatus,
		}).Error
}

func (r *verificationRepository) GetVerification(ctx context.Context, id uuid.UUID) (*Verification, bool, error) {
	var verification Verification

	err := database.Conn(ctx, r.db).
		Where("id = ?", id).
		First(&verification).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}

		return nil, false, err
	}

	if err := database.Conn(ctx, r.db).
		Where("run_id = ?", id).
		Order("schema_name, name, id").
		Find(&verification.TableStats).
		Error; err != nil {
		return nil, false, fmt.Errorf("get verification table stats: %w", err)
	}

	if err := r.attachPhysicalDetails(ctx, []*Verification{&verification}); err != nil {
		return nil, false, err
	}

	return &verification, true, nil
}

// GetRunningReservedDiskMb sums the disk budgets of the verifications the agent runs, which its
// next assignment must leave alone.
func (r *verificationRepository) GetRunningReservedDiskMb(ctx context.Context, agentID uuid.UUID) (int64, error) {
	var reservedDiskMb int64

	err := database.Conn(ctx, r.db).
		Model(&Verification{}).
		Select("COALESCE(SUM(reserved_disk_mb), 0)").
		Where("agent_id = ? AND status = ?", agentID, VerificationStatusRunning).
		Scan(&reservedDiskMb).Error

	return reservedDiskMb, wrapQueryError(err)
}

func (r *verificationRepository) LockOldestPendingTop100(ctx context.Context) ([]*Verification, error) {
	verifications := make([]*Verification, 0)

	err := database.Conn(ctx, r.db).
		Where("status = ?", VerificationStatusPending).
		Order("created_at").
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Limit(100).
		Find(&verifications).Error
	if err != nil {
		return nil, wrapQueryError(err)
	}

	return verifications, r.attachPhysicalDetails(ctx, verifications)
}

type ClaimUpdate struct {
	VerificationID uuid.UUID
	AgentID        uuid.UUID
	StartedAt      time.Time
	ReservedDiskMb int64
}

func (r *verificationRepository) UpdateClaim(ctx context.Context, claim ClaimUpdate) error {
	result := database.Conn(ctx, r.db).Model(&Verification{}).
		Where("id = ? AND status = ? AND agent_id IS NULL", claim.VerificationID, VerificationStatusPending).
		Updates(map[string]any{
			"status":           VerificationStatusRunning,
			"agent_id":         claim.AgentID,
			"started_at":       claim.StartedAt,
			"reserved_disk_mb": claim.ReservedDiskMb,
		})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errClaimConflict
	}

	return nil
}

type SuccessReport struct {
	VerificationID uuid.UUID
	AgentID        uuid.UUID
	Report         *ReportRequest
	FinishedAt     time.Time
}

func (r *verificationRepository) WriteSuccessReport(ctx context.Context, success SuccessReport) error {
	fields := map[string]any{
		"status":                          VerificationStatusCompleted,
		"finished_at":                     success.FinishedAt,
		"pg_restore_exit_code":            success.Report.PgRestoreExitCode,
		"restore_duration_ms":             success.Report.RestoreDurationMs,
		"verify_duration_ms":              success.Report.VerifyDurationMs,
		"db_size_bytes_after_restore":     success.Report.RestoredDatabaseSizeBytes,
		"table_count":                     success.Report.TableCount,
		"schema_count":                    success.Report.SchemaCount,
		"fail_message":                    nil,
		"failure_diagnostic_output":       nil,
		"is_failure_diagnostic_truncated": false,
	}

	result := database.Conn(ctx, r.db).Model(&Verification{}).
		Where(
			"id = ? AND agent_id = ? AND status = ?",
			success.VerificationID, success.AgentID, VerificationStatusRunning,
		).
		Updates(fields)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrVerificationGone
	}

	return r.insertTableStats(ctx, success.VerificationID, success.Report.TableStats)
}

func (r *verificationRepository) GetActiveForDatabase(
	ctx context.Context, databaseID uuid.UUID,
) ([]*Verification, error) {
	// Row locks cannot serialize creation when the database has no verification yet.
	if err := database.Conn(ctx, r.db).Exec(
		"SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", "verification_runs:"+databaseID.String(),
	).Error; err != nil {
		return nil, fmt.Errorf("lock database verifications: %w", err)
	}
	verifications := make([]*Verification, 0)

	err := database.Conn(ctx, r.db).
		Where(
			"database_id = ? AND status IN ?",
			databaseID,
			[]VerificationStatus{VerificationStatusPending, VerificationStatusRunning},
		).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Find(&verifications).Error

	return verifications, wrapQueryError(err)
}

func (r *verificationRepository) GetStalePending(
	ctx context.Context, threshold time.Time,
) ([]*Verification, error) {
	verifications := make([]*Verification, 0)

	err := database.Conn(ctx, r.db).
		Where("status = ? AND created_at < ?", VerificationStatusPending, threshold).
		Find(&verifications).Error

	return verifications, wrapQueryError(err)
}

func (r *verificationRepository) GetRunning(ctx context.Context) ([]*Verification, error) {
	verifications := make([]*Verification, 0)

	err := database.Conn(ctx, r.db).
		Where("status = ?", VerificationStatusRunning).
		Find(&verifications).Error

	return verifications, wrapQueryError(err)
}

func (r *verificationRepository) GetRunningByAgent(
	ctx context.Context, agentID uuid.UUID,
) ([]*Verification, error) {
	verifications := make([]*Verification, 0)

	err := database.Conn(ctx, r.db).
		Where("status = ? AND agent_id = ?", VerificationStatusRunning, agentID).
		Find(&verifications).Error

	return verifications, wrapQueryError(err)
}

func (r *verificationRepository) GetNonTerminalAutomaticVerificationsForDisabledSchedules(ctx context.Context) (
	[]*Verification,
	error,
) {
	verifications := make([]*Verification, 0)

	err := database.Conn(ctx, r.db).
		Table("verification_runs v").
		Select("v.*").
		Joins("LEFT JOIN verification_configs c ON c.database_id = v.database_id").
		Where(
			"COALESCE(c.is_scheduled_verification_enabled, false) = ? AND v.trigger IN ? AND v.status IN ?",
			false,
			[]VerificationTrigger{VerificationTriggerScheduled, VerificationTriggerAfterBackup},
			[]VerificationStatus{VerificationStatusPending, VerificationStatusRunning},
		).
		Scan(&verifications).Error

	return verifications, wrapQueryError(err)
}

func (r *verificationRepository) GetLatestFinishedAt(
	ctx context.Context, databaseID uuid.UUID,
) (*time.Time, error) {
	var verification Verification

	err := database.Conn(ctx, r.db).
		Where(
			"database_id = ? AND status IN ? AND finished_at IS NOT NULL",
			databaseID,
			[]VerificationStatus{
				VerificationStatusCompleted,
				VerificationStatusFailed,
				VerificationStatusCanceled,
			},
		).
		Order("finished_at DESC").
		First(&verification).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return verification.FinishedAt, nil
}

func (r *verificationRepository) Requeue(ctx context.Context, verificationID uuid.UUID, now time.Time) error {
	db := database.Conn(ctx, r.db)

	result := db.Model(&Verification{}).
		Where("id = ?", verificationID).
		Updates(map[string]any{
			"status":                          VerificationStatusPending,
			"agent_id":                        nil,
			"started_at":                      nil,
			"finished_at":                     nil,
			"created_at":                      now,
			"attempt_count":                   gorm.Expr("attempt_count + 1"),
			"fail_message":                    nil,
			"failure_diagnostic_output":       nil,
			"is_failure_diagnostic_truncated": false,
		})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrVerificationGone
	}

	return nil
}

type TerminalUpdate struct {
	VerificationID uuid.UUID
	Status         VerificationStatus
	Fields         map[string]any
	FinishedAt     time.Time
}

func (r *verificationRepository) MarkTerminal(ctx context.Context, terminal TerminalUpdate) error {
	db := database.Conn(ctx, r.db)

	updates := make(map[string]any, len(terminal.Fields)+2)
	updates["failure_diagnostic_output"] = nil
	updates["is_failure_diagnostic_truncated"] = false
	maps.Copy(updates, terminal.Fields)
	updates["status"] = terminal.Status
	updates["finished_at"] = terminal.FinishedAt

	statement := db.Model(&Verification{}).Where("id = ?", terminal.VerificationID)
	if terminal.Status == VerificationStatusCanceled {
		statement = statement.Where(
			"status IN ?",
			[]VerificationStatus{VerificationStatusPending, VerificationStatusRunning},
		)
	}
	result := statement.Updates(updates)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		if terminal.Status == VerificationStatusCanceled {
			return ErrNotRunning
		}
		return ErrVerificationGone
	}
	return nil
}

func (r *verificationRepository) DeleteByBackupIDs(ctx context.Context, backupIDs []uuid.UUID) error {
	return database.Conn(ctx, r.db).Where("backup_id IN ?", backupIDs).Delete(&Verification{}).Error
}

func (r *verificationRepository) DeleteByDatabaseID(ctx context.Context, databaseID uuid.UUID) error {
	return database.Conn(ctx, r.db).Where("database_id = ?", databaseID).Delete(&Verification{}).Error
}

type VerificationPageQuery struct {
	DatabaseID uuid.UUID
	Limit      int
	After      *database.TimeCursor
}

func (r *verificationRepository) ListPage(ctx context.Context, query VerificationPageQuery) ([]*Verification, error) {
	verifications := []*Verification{}
	statement := database.Conn(ctx, r.db).
		Omit("failure_diagnostic_output", "is_failure_diagnostic_truncated").
		Where("database_id = ?", query.DatabaseID)
	if query.After != nil {
		statement = statement.Where("(created_at, id) < (?, ?)", query.After.Time, query.After.ID)
	}
	err := statement.Order("created_at DESC, id DESC").Limit(query.Limit).Find(&verifications).Error
	if err != nil {
		return nil, wrapQueryError(err)
	}

	return verifications, r.attachPhysicalDetails(ctx, verifications)
}

func (r *verificationRepository) LockVerification(ctx context.Context, id uuid.UUID) (*Verification, bool, error) {
	var verification Verification
	err := database.Conn(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&verification).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, err
	}

	if err := r.attachPhysicalDetails(ctx, []*Verification{&verification}); err != nil {
		return nil, false, err
	}

	return &verification, true, nil
}

func (r *verificationRepository) insertTableStats(
	ctx context.Context, verificationID uuid.UUID,
	stats []ReportTableStat,
) error {
	if len(stats) == 0 {
		return nil
	}

	rows := make([]TableStat, len(stats))
	for i, stat := range stats {
		rows[i] = TableStat{
			ID:             uuid.New(),
			VerificationID: verificationID,
			SchemaName:     stat.SchemaName,
			Name:           stat.Name,
			RowCount:       stat.RowCount,
		}
	}

	return database.Conn(ctx, r.db).Create(&rows).Error
}

func wrapQueryError(err error) error {
	if err != nil {
		return fmt.Errorf("query verifications: %w", err)
	}
	return nil
}

// attachPhysicalDetails reads the details of the physical verifications among verifications in one
// query.
func (r *verificationRepository) attachPhysicalDetails(ctx context.Context, verifications []*Verification) error {
	physicalIDs := make([]uuid.UUID, 0, len(verifications))
	for _, verification := range verifications {
		if verification.Method == VerificationMethodPhysical {
			physicalIDs = append(physicalIDs, verification.ID)
		}
	}

	if len(physicalIDs) == 0 {
		return nil
	}

	details := make([]*PhysicalDetails, 0, len(physicalIDs))
	if err := database.Conn(ctx, r.db).Where("run_id IN ?", physicalIDs).Find(&details).Error; err != nil {
		return fmt.Errorf("query physical verification details: %w", err)
	}

	detailsByID := make(map[uuid.UUID]*PhysicalDetails, len(details))
	for _, detail := range details {
		detailsByID[detail.VerificationID] = detail
	}

	for _, verification := range verifications {
		if verification.Method == VerificationMethodPhysical {
			verification.Physical = detailsByID[verification.ID]
		}
	}

	return nil
}
