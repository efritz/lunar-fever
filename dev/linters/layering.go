package linters

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
)

// The simulation_determinism linter learns which packages are deterministic from
// docs/reference/layering.md when it runs, and not from a list compiled into the binary. Adding a
// package to a layer then changes a document and not the linter, so the stamp of
// ./custom-gcl in scripts/lint.sh does not change and nothing needs rebuilding.
//
// It reads the same two lines of each layer section that dev/harness-lint reads:
//
//	**Packages:** `internal/common/math`, `internal/common/datastructures`.
//	**Deterministic:** yes            (or the packages of the layer that are, in backticks)
//
// harness-lint's layering check holds the document to that form (a deterministic package is
// one of its layer, and the set is not empty); this is a second, smaller parser of it
// because the two are modules of their own. Keep them reading the lines the same way.
//
// golangci-lint caches the findings for a package by its sources, not by this document, so
// scripts/lint.sh keeps a cache for each version of the document's package lines.

const layeringDoc = "docs/reference/layering.md"

var (
	layerHeading      = regexp.MustCompile("(?m)^### ")
	packagesLine      = regexp.MustCompile(`(?m)^\*\*Packages:\*\*(.*)$`)
	deterministicLine = regexp.MustCompile(`(?m)^\*\*Deterministic:\*\*(.*)$`)
	codeSpan          = regexp.MustCompile("`([^`]+)`")
)

// parseDeterministicPackages returns the import paths of the packages the document marks
// deterministic.
func parseDeterministicPackages(doc string) []string {
	var found []string

	headings := layerHeading.FindAllStringIndex(doc, -1)
	for i, heading := range headings {
		end := len(doc)
		if i+1 < len(headings) {
			end = headings[i+1][0]
		}
		if next := strings.Index(doc[heading[1]:end], "\n## "); next >= 0 {
			end = heading[1] + next
		}
		section := doc[heading[1]:end]

		packages := packagesLine.FindStringSubmatch(section)
		line := deterministicLine.FindStringSubmatch(section)
		if packages == nil || line == nil {
			continue
		}

		paths := func(text string) (out []string) {
			for _, span := range codeSpan.FindAllStringSubmatch(text, -1) {
				out = append(out, module+strings.TrimSuffix(span[1], "/"))
			}
			return out
		}

		if strings.HasPrefix(strings.TrimSpace(line[1]), "yes") {
			found = append(found, paths(packages[1])...)
		} else {
			found = append(found, paths(line[1])...)
		}
	}

	return found
}

// layeringDocFrom finds docs/reference/layering.md by walking up from dir to the root of the checkout. It does not use the working
// directory, which golangci-lint leaves wherever it was started, and it finds the document
// of the tree the package is in, so a worktree reads its own and a fixture under testdata
// reads the one beside it.
func layeringDocFrom(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}

	for {
		candidate := filepath.Join(dir, layeringDoc)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}

		// The top of a checkout (a directory or, in a worktree, a file) ends the walk: a
		// worktree under another checkout must not read the document of the one around it.
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return "", fmt.Errorf("no %s in %s or any directory above it up to the root of the checkout", layeringDoc, dir)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no %s in %s or any directory above it", layeringDoc, dir)
		}
		dir = parent
	}
}

type deterministicSet struct {
	packages []string
	err      error
}

var (
	deterministicMu    sync.Mutex
	deterministicCache = map[string]*deterministicSet{} // by the path of the document
)

// loadDeterministicPackages returns the deterministic packages for the tree that holds dir,
// reading each document once in the process. It fails when the document cannot be found or
// read, or names no deterministic package: a linter that covers nothing must not look like a
// linter that found nothing.
func loadDeterministicPackages(dir string) ([]string, error) {
	doc, err := layeringDocFrom(dir)
	if err != nil {
		return nil, fmt.Errorf("simulation_determinism cannot tell which packages are deterministic: %w", err)
	}

	deterministicMu.Lock()
	defer deterministicMu.Unlock()

	if set, ok := deterministicCache[doc]; ok {
		return set.packages, set.err
	}

	set := &deterministicSet{}
	deterministicCache[doc] = set

	text, err := os.ReadFile(doc)
	if err != nil {
		set.err = fmt.Errorf("simulation_determinism cannot read %s: %w", doc, err)
		return nil, set.err
	}

	set.packages = parseDeterministicPackages(string(text))
	if len(set.packages) == 0 {
		set.err = fmt.Errorf("simulation_determinism found no package marked **Deterministic:** in %s, so it would cover nothing; keep a **Deterministic:** line on the layers of the simulation", doc)
		set.packages = nil
	}

	return set.packages, set.err
}

// isDeterministicPackage reports whether the package being analyzed is marked deterministic
// in the layering document of the tree it is in. A package outside the game's module is not,
// and does not need the document.
func isDeterministicPackage(pass *analysis.Pass) (bool, error) {
	// A test variant of a package has the path of the package it tests.
	path := strings.TrimSuffix(pass.Pkg.Path(), "_test")
	if !strings.HasPrefix(path, module) || len(pass.Files) == 0 {
		return false, nil
	}

	// The test main that `go test` generates for a package is named <path>.test. It holds no
	// code of the game and its file is not in the tree.
	if strings.HasSuffix(path, ".test") {
		return false, nil
	}

	file, err := filepath.Abs(pass.Fset.Position(pass.Files[0].Pos()).Filename)
	if err != nil {
		return false, fmt.Errorf("simulation_determinism cannot place %s: %w", path, err)
	}

	packages, err := loadDeterministicPackages(filepath.Dir(file))
	if err != nil {
		return false, err
	}

	return slices.Contains(packages, path), nil
}
