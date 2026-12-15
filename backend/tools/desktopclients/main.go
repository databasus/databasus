package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"databasus-backend/internal/engines/bundles"
	"databasus-backend/internal/engines/clienttools"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--check" {
		root, err := clienttools.GetDesktopRoot(os.Args[2])
		if err == nil {
			ctx := context.Background() //nolint:forbidigo // This standalone command owns the root context.
			err = clienttools.NewChecker(bundles.GetRequirements(root, true)).GetHealthError(ctx)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	commands, err := getCommands(os.Args[1:])
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(commands)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func getCommands(args []string) (map[string][]string, error) {
	if len(args) == 0 {
		args = []string{"windows", "amd64"}
	}

	if len(args) != 2 {
		return nil, fmt.Errorf("usage: desktopclients [OS ARCH] or --check DIR")
	}

	root, err := clienttools.GetPlatformDirectory(args[0], args[1])
	if err != nil {
		return nil, err
	}

	commands := make(map[string][]string)
	for _, bundle := range bundles.GetRequirements(root, true) {
		directory, err := filepath.Rel(root, bundle.BinDir)
		if err != nil {
			return nil, err
		}

		key := filepath.ToSlash(directory)
		for _, command := range bundle.RequiredCommands {
			commands[key] = append(commands[key], clienttools.GetFileName(args[0], command))
		}
	}

	return commands, nil
}
