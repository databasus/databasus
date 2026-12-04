package physicalrestore

import (
	"context"
	"fmt"
	"strings"
	"time"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/engines/postgresql/physical/recoveryscript"
)

// targetTimeLayout keeps microseconds: the moment of a WAL range is one microsecond before the
// first later transaction, so a coarser target would replay that transaction.
const targetTimeLayout = "2006-01-02 15:04:05.000000+00"

type ScriptSpec struct {
	BundlePath string
	TargetTime *time.Time
}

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

func StageScript(ctx context.Context, exec containerexec.Runner) error {
	result, err := exec.Exec(
		ctx,
		[]string{"dd", "of=" + scriptPath, "status=none"},
		strings.NewReader(recoveryscript.GetRecoveryScript()),
		nil,
	)
	if err != nil {
		return fmt.Errorf("stage the recovery script: %w", err)
	}

	if result.ExitCode != 0 {
		return fmt.Errorf(
			"stage the recovery script: dd exited %d: %s",
			result.ExitCode,
			strings.TrimSpace(result.Stderr),
		)
	}

	return nil
}

// RunScript returns an error only when the script could not run; its own failure is the result's
// exit code.
func RunScript(ctx context.Context, exec containerexec.Runner, spec ScriptSpec) (ScriptResult, error) {
	cmd := []string{"sh", scriptPath, "--verify-backups"}
	if spec.TargetTime != nil {
		cmd = append(cmd, "--target-time", spec.TargetTime.UTC().Format(targetTimeLayout))
	}

	cmd = append(cmd, spec.BundlePath, outputDir)

	result, err := exec.Exec(ctx, cmd, nil, nil)
	if err != nil {
		return ScriptResult{}, fmt.Errorf("run the recovery script: %w", err)
	}

	return ScriptResult{ExitCode: result.ExitCode, Stdout: result.Stdout, Stderr: result.Stderr}, nil
}
