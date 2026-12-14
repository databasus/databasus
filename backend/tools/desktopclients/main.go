package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"databasus-backend/internal/engines/bundles"
	"databasus-backend/internal/engines/clienttools"
)

func main() {
	commands := make(map[string][]string)
	for _, bundle := range bundles.GetRequirements("windows-x64", true) {
		directory, err := filepath.Rel("windows-x64", bundle.BinDir)
		if err != nil {
			panic(err)
		}
		for _, command := range bundle.RequiredCommands {
			key := filepath.ToSlash(directory)
			commands[key] = append(commands[key], clienttools.GetFileName("windows", command))
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(commands); err != nil {
		panic(err)
	}
}
