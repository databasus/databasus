package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"databasus-backend/internal/lib/testplatform"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	table := flag.String("table", "", "check or write the platform table in docs/testing.md")
	isInventory := flag.Bool("inventory", false, "list native and excluded Go tests")
	isPlan := flag.Bool("plan", false, "select backend packages and queues")
	isFilters := flag.Bool("filters", false, "validate Go filters and match top-level names")
	flag.Parse()
	if *isFilters {
		return process(testplatform.CheckResults)
	}
	rules, err := testplatform.New()
	if err != nil {
		return err
	}
	if *table != "" {
		return updateTable(*table, rules)
	}
	if *isInventory || *isPlan {
		return writeManifest(rules, *isPlan)
	}
	return fmt.Errorf("select -plan, -inventory, -filters or -table")
}

func process[I, O any](resolve func(I) (O, error)) error {
	var input I
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		return err
	}
	output, err := resolve(input)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(output)
}

func updateTable(mode string, rules *testplatform.Rules) error {
	const file = "../docs/testing.md"
	const start = "<!-- platform groups -->\n"
	const end = "<!-- end platform groups -->"
	document, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read testing guide: %w", err)
	}
	before, body, hasStart := strings.Cut(string(document), start)
	current, after, hasEnd := strings.Cut(body, end)
	if !hasStart || !hasEnd {
		return fmt.Errorf("missing platform table markers in %s", file)
	}
	table := rules.GetTable()
	switch mode {
	case "write":
		if err := os.WriteFile(file, []byte(before+start+table+end+after), 0o600); err != nil {
			return fmt.Errorf("write testing guide: %w", err)
		}
	case "check":
		if current != table {
			return fmt.Errorf("outdated platform table in %s", file)
		}
	default:
		return fmt.Errorf("unknown table mode %q", mode)
	}
	return nil
}
