package toolstub

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"

	"databasus-backend/internal/lib/testwait"
)

func WaitForProcess(t *testing.T, path string) Process {
	t.Helper()
	var pid int
	testwait.Until(t, "tool records process", func(context.Context) error {
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		pid, err = strconv.Atoi(strings.TrimSpace(string(content)))
		return err
	})
	return TrackProcess(t, pid)
}
