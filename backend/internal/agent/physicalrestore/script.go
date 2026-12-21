package physicalrestore

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/engines/postgresql/physical/recoveryscript"
)

// targetTimeLayout keeps microseconds: the moment of a WAL range is one microsecond before the
// first later transaction, so a coarser target would replay that transaction.
const targetTimeLayout = "2006-01-02 15:04:05.000000+00"

type ScriptResult struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

// GetErrorLine returns the script's first "error:" line, which names what failed.
func (r ScriptResult) GetErrorLine() string {
	for line := range strings.SplitSeq(r.Stderr, "\n") {
		if strings.HasPrefix(line, "error:") {
			return strings.TrimSpace(line)
		}
	}

	return fmt.Sprintf("the recovery script exited with code %d", r.ExitCode)
}

type downloadCommand struct {
	args []string
	body io.Reader
}

func PrepareDownload(ctx context.Context, exec containerexec.Runner) error {
	return runDownloadCommand(ctx, exec, downloadCommand{
		args: []string{"sh", "-ec", `cat >"$1"; exec sh "$1" --agent-prepare`, "sh", scriptPath},
		body: strings.NewReader(recoveryscript.GetRecoveryScript()),
	})
}

func ExtractDownload(ctx context.Context, exec containerexec.Runner, body io.Reader) error {
	return runDownloadCommand(ctx, exec, downloadCommand{
		args: []string{"sh", scriptPath, "--agent-extract"},
		body: body,
	})
}

func runDownloadCommand(ctx context.Context, exec containerexec.Runner, command downloadCommand) error {
	// Docker can leave a command running after its stdin connection times out.
	cmd := append([]string{"flock", "-n", workDir}, command.args...)

	// Exec returns Result by value and preserves stderr even when copying stdin fails.
	// nosemgrep: trailofbits.go.invalid-usage-of-modified-variable.invalid-usage-of-modified-variable
	result, err := exec.Exec(ctx, cmd, command.body, nil)
	if err != nil {
		return fmt.Errorf("stage physical backup: %w: %s", err, result.Stderr)
	}

	if result.ExitCode != 0 {
		return fmt.Errorf("stage physical backup exited %d: %s", result.ExitCode, result.Stderr)
	}

	return nil
}

func RunScript(ctx context.Context, exec containerexec.Runner, targetTime *time.Time) (ScriptResult, error) {
	cmd := []string{"sh", scriptPath, "--agent-restore"}
	if targetTime != nil {
		cmd = append(cmd, "--target-time", targetTime.UTC().Format(targetTimeLayout))
	}

	result, err := exec.Exec(ctx, cmd, nil, nil)
	if err != nil {
		return ScriptResult{}, fmt.Errorf("run the recovery script: %w", err)
	}

	if result.ExitCode == 75 {
		return ScriptResult{}, fmt.Errorf("process staged files: %s", result.Stderr)
	}

	return ScriptResult{ExitCode: result.ExitCode, Stdout: result.Stdout, Stderr: result.Stderr}, nil
}
