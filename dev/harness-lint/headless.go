package main

import (
	"fmt"
	"io"
	"slices"
)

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
