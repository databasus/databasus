package testplatform

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Entry struct {
	Test
	Decision
}

// Listing compiled tests with go test -list would start services in TestMain.
func (rules *Rules) GetInventory(root string, target build.Context) ([]Entry, error) {
	inventory, failures := rules.Discover(root, target, func(string) bool { return true })
	return inventory, errors.Join(failures...)
}

func (rules *Rules) Discover(root string, target build.Context, includes func(string) bool) ([]Entry, []error) {
	var failures []error
	platform := target.GOOS + "/" + target.GOARCH
	if !slices.Contains(platforms(), platform) {
		return nil, []error{fmt.Errorf("unsupported test platform %q", platform)}
	}
	inventory := make([]Entry, 0)
	positions := make(map[Test]int)
	err := filepath.WalkDir(root, func(file string, item fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := item.Name()
		if item.IsDir() {
			if file != root &&
				(strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			return nil
		}
		directory := filepath.Dir(file)
		relative, err := filepath.Rel(root, directory)
		if err != nil {
			return err
		}
		pkg := "./" + filepath.ToSlash(relative)
		if !includes(pkg) {
			return nil
		}
		isBuilt, err := target.MatchFile(directory, name)
		if err != nil {
			failures = append(failures, err)
			return nil
		}
		source, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil && isBuilt {
			failures = append(failures, err)
			return nil
		}
		if source == nil {
			return nil
		}
		for _, declaration := range source.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv != nil || !isTestName(function.Name.Name) {
				continue
			}
			test := Test{Package: pkg, Name: function.Name.Name}
			decision, err := rules.GetDecision(platform, test)
			if err != nil {
				return err
			}
			if !isBuilt && decision.Exclusion == "" {
				decision.Exclusion = "Go build constraints exclude " + name + " on " + platform
			}
			entry := Entry{Test: test, Decision: decision}
			if position, found := positions[test]; found {
				if isBuilt {
					inventory[position] = entry
				}
				continue
			}
			positions[test] = len(inventory)
			inventory = append(inventory, entry)
		}
		return nil
	})
	if err != nil {
		failures = append(failures, fmt.Errorf("discover Go tests: %w", err))
	}
	return inventory, failures
}

func isTestName(name string) bool {
	if name == "TestMain" {
		return false
	}
	for _, prefix := range []string{"Test", "Fuzz", "Example"} {
		if suffix, found := strings.CutPrefix(name, prefix); found {
			first, _ := utf8.DecodeRuneInString(suffix)
			return !unicode.IsLower(first)
		}
	}
	return false
}
