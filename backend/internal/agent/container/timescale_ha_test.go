package container

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTimescaleImages(t *testing.T) {
	t.Parallel()
	t.Run("matches every release pin and restore fixture when loading the agent", func(t *testing.T) {
		t.Parallel()
		manager := newTestManager(t)
		var pins []string
		require.NoError(t, json.Unmarshal(timescaleHADocument, &pins))
		require.Len(t, manager.timescaleImages, len(pins))

		catalog, err := os.ReadFile("../../lib/testimages/images.json")
		require.NoError(t, err)
		var fixtures struct {
			Images map[string]struct{ Reference string }
		}
		require.NoError(t, json.Unmarshal(catalog, &fixtures))
		gps := timescalePair{"16", "2.32.0"}
		ordinary := timescalePair{"17", "2.17.0"}
		require.Contains(t, manager.timescaleImages, gps)

		for _, pin := range pins {
			tag, digest, _ := strings.Cut(pin, "@")
			postgres, version, _ := strings.Cut(tag, "-ts")
			major, _, _ := strings.Cut(postgres, ".")
			pair := timescalePair{strings.TrimPrefix(major, "pg"), version}
			require.Equal(t, "timescale/timescaledb-ha@"+digest, manager.timescaleImages[pair])
			if pair == gps || pair == ordinary {
				name := timescaleHARepo + ":" + tag
				require.Equal(t, "docker.io/"+name+"@"+digest, fixtures.Images[name].Reference)
			}
		}
	})
	t.Run("rejects malformed or duplicate pins when loading the inventory", func(t *testing.T) {
		t.Parallel()
		digest := "@sha256:" + strings.Repeat("a", 64)
		pin := "pg17.1-ts2.17.0" + digest
		for _, pins := range [][]string{
			nil,
			{},
			{"pg16.1-ts2.17.0" + digest},
			{"pg17.01-ts2.17.0" + digest},
			{"pg17.1-ts2.17" + digest},
			{"pg17.1-ts2.17.00" + digest},
			{pin, pin},
			{pin, "pg17.2-ts2.17.0" + digest},
			{pin + "0"},
			{strings.ToUpper(pin)},
			{pin[:len(pin)-1] + "g"},
		} {
			document, err := json.Marshal(pins)
			require.NoError(t, err)
			_, err = parseTimescaleImages(document, newTestPinnedVersions(t))
			require.Error(t, err, "%v", pins)
		}
	})
}
