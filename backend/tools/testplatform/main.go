package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"databasus-backend/internal/lib/testplatform"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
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

	if *isInventory || *isPlan {
		return writeManifest(rules, *isPlan)
	}

	return fmt.Errorf("select -plan, -inventory or -filters")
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
