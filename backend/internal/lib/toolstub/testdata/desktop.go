package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"databasus-backend/internal/lib/privatefiles"
	"databasus-backend/internal/lib/toolstub"
)

func checkDesktopClient(invocation toolstub.Invocation) {
	spec := invocation.Spec
	command := strings.TrimSuffix(filepath.Base(spec.Forward), ".exe")
	marker := filepath.Join(spec.DesktopMarkers, command)
	args := os.Args[1:]
	if _, exists := os.LookupEnv("PROFILE_ONLY"); exists || strings.Contains(strings.Join(args, " "), "desktop-test-secret") {
		os.Exit(90)
	}
	if command == "pg_restore" && slices.Contains(args, "--single-transaction") || command == "pg_dump" && slices.ContainsFunc(args, func(value string) bool { return strings.HasPrefix(value, "--snapshot=") }) {
		marker += ".internal"
		if os.Getenv("PGPASSWORD") != "desktop-test-secret" {
			os.Exit(91)
		}
		for _, key := range []string{"PGHOSTADDR", "PGSERVICE", "PGSERVICEFILE"} {
			if _, exists := os.LookupEnv(key); exists {
				os.Exit(92)
			}
		}
	} else if strings.Contains(strings.Join(os.Environ(), "\n"), "desktop-test-secret") {
		os.Exit(93)
	}
	if len(args) > 0 && args[0] == "--version" {
		_, relative, _ := strings.CutLast(filepath.ToSlash(spec.Forward), "/tools/")
		appendTo(marker+".version", strings.NewReader(relative+"\n"))

		return
	}
	file := os.Getenv("PGPASSFILE")
	if len(args) > 0 && strings.HasPrefix(args[0], "--defaults-file=") {
		file = strings.TrimPrefix(args[0], "--defaults-file=")
	}
	if file != "" {
		file, err := filepath.Abs(file)
		check(err)
		file, err = resolveCredentialPath(file)
		check(err)
		directory := filepath.Dir(file)
		if !strings.EqualFold(filepath.Dir(directory), spec.DesktopTemp) {
			os.Exit(94)
		}
		record := func(path string) {
			path, err := filepath.Abs(path)
			check(err)
			if filepath.Dir(path) != directory {
				os.Exit(95)
			}
			data, err := privatefiles.Read(path)
			check(err)
			if len(data) == 0 {
				os.Exit(96)
			}
			appendTo(marker+".files", strings.NewReader(path+"\n"))
		}
		record(file)
		if os.Getenv("PGSSLCERT") != "" {
			for _, key := range []string{"PGSSLCERT", "PGSSLKEY", "PGSSLROOTCERT"} {
				record(os.Getenv(key))
			}
			appendTo(marker+".tls", strings.NewReader("checked\n"))
		}
	}
	appendTo(marker, strings.NewReader("called\n"))
}
