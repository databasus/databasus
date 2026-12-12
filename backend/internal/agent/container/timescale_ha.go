package container

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
)

const timescaleHARepo = "timescale/timescaledb-ha"

//go:embed timescale_ha.json
var timescaleHADocument []byte

type timescalePair struct {
	major   string
	version string
}

type timescaleImages map[timescalePair]string

func parseTimescaleImages(document []byte, versions PinnedPostgresVersions) (timescaleImages, error) {
	var pins []string
	if err := json.Unmarshal(document, &pins); err != nil {
		return nil, fmt.Errorf("decode TimescaleDB HA images: %w", err)
	}
	if len(pins) == 0 {
		return nil, fmt.Errorf("empty TimescaleDB HA inventory")
	}

	const number = `(?:0|[1-9][0-9]*)`
	pattern := regexp.MustCompile(
		`^pg([1-9][0-9]*)\.` + number + `-ts([1-9][0-9]*\.` + number + `\.` + number + `)@(sha256:[a-f0-9]{64})$`,
	)
	images := make(timescaleImages, len(pins))
	for _, pin := range pins {
		match := pattern.FindStringSubmatch(pin)
		if match == nil {
			return nil, fmt.Errorf("invalid TimescaleDB HA pin %q", pin)
		}
		pair := timescalePair{major: match[1], version: match[2]}
		if _, isSupported := versions.GetPinnedPostgresVersion(pair.major); !isSupported {
			return nil, fmt.Errorf("unsupported PostgreSQL major in %q", pin)
		}
		if _, isDuplicate := images[pair]; isDuplicate {
			return nil, fmt.Errorf("duplicate TimescaleDB HA pair in %q", pin)
		}

		images[pair] = timescaleHARepo + "@" + match[3]
	}
	return images, nil
}
