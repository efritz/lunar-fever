package main

import (
	"fmt"
	"io"
	"regexp"
	"slices"
)

// The determinism check keeps the packages the simulation_determinism linter covers in step
// with the packages docs/layering.md marks deterministic. The linter names each package
// exactly, so a package added to the world without being added to the linter may read the
// clock or range over a map, and lint passes.
//
// A layer marks its packages with a **Deterministic:** line: `yes` for all of them, or the
// ones that are, in backticks. A layer without the line has none.
const determinismLinter = "dev/linters/simulation_determinism.go"

var (
	deterministicList  = regexp.MustCompile(`(?s)var deterministicPackages = \[\]string\{(.*?)\n\}`)
	deterministicEntry = regexp.MustCompile(`module \+ "([^"]+)"`)
)

func runDeterminism(repo *Repo) []Finding {
	finding := func(code, path, problem, fix string) Finding {
		return Finding{Check: "determinism", Code: code, Path: path, Problem: problem, Fix: fix}
	}

	list := deterministicList.FindStringSubmatch(repo.Read(determinismLinter))
	if list == nil {
		return []Finding{finding("linter-list-missing", determinismLinter,
			"the file declares no deterministicPackages list, so the packages the linter covers cannot be compared with "+layeringDoc,
			"declare `var deterministicPackages = []string{...}` with one `module + \"path\"` entry per package")}
	}
	covered := submatches(deterministicEntry, list[1])

	layers, _ := parseLayers(repo.Read(layeringDoc))
	layerOf := map[string]string{}
	var marked []string
	for _, l := range layers {
		for _, pkg := range l.deterministic {
			if !slices.Contains(l.packages, pkg) {
				return []Finding{finding("deterministic-package-not-in-layer", layeringDoc,
					fmt.Sprintf("the **Deterministic:** line of layer %q names %s, which is not on its **Packages:** line", l.name, pkg),
					"name only packages of the layer, or write yes for all of them")}
			}

			layerOf[pkg] = l.name
			marked = append(marked, pkg)
		}
	}

	var findings []Finding
	for _, pkg := range marked {
		if !slices.Contains(covered, pkg) {
			findings = append(findings, finding("package-not-covered-by-linter", determinismLinter,
				fmt.Sprintf("%s is marked deterministic in layer %q but is not in deterministicPackages, so nothing reports a clock read or a map range in it", pkg, layerOf[pkg]),
				fmt.Sprintf("add `module + %q` to deterministicPackages", pkg)))
		}
	}
	for _, pkg := range covered {
		if !slices.Contains(marked, pkg) {
			findings = append(findings, finding("package-not-marked-deterministic", layeringDoc,
				fmt.Sprintf("%s is in deterministicPackages but no layer marks it deterministic", pkg),
				"add it to the **Deterministic:** line of its layer, or remove it from deterministicPackages"))
		}
	}

	return findings
}

// printHeadlessPackages writes the packages of the layers marked **Headless:** yes, one
// `./path` per line, for scripts/check.sh to build and vet without cgo.
func printHeadlessPackages(repo *Repo, w io.Writer) error {
	layers, _ := parseLayers(repo.Read(layeringDoc))
	packages := goPackages(repo)

	count := 0
	for _, l := range layers {
		if !l.headless {
			continue
		}

		for _, pkg := range l.packages {
			if slices.Contains(packages, pkg) {
				fmt.Fprintf(w, "./%s\n", pkg)
				count++
			}
		}
	}

	if count == 0 {
		return fmt.Errorf("no layer of %s is marked **Headless:** yes", layeringDoc)
	}

	return nil
}
