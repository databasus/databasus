package chains

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/engines/postgresql/physical/walmath"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

func TestEmbeddedWalSegmentCounts(t *testing.T) {
	t.Parallel()

	start, stop := new(walmath.LSN(1)), new(walmath.LSN(2))
	for _, scenario := range []struct {
		name        string
		start, stop *walmath.LSN
		size        int64
	}{
		{"returns unknown without a start", nil, stop, 16 << 20},
		{"returns unknown without a stop", start, nil, 16 << 20},
		{"returns unknown with zero segment size", start, stop, 0},
		{"returns unknown with negative segment size", start, stop, -1},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			backup := &catalog.Backup{StartLSN: scenario.start, StopLSN: scenario.stop}

			counts := new(EmbeddedWalSegmentCounts).includeBackup(backup, &scenario.size)

			assert.Nil(t, counts)
		})
	}
}
