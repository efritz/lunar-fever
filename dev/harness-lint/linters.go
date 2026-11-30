package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// The linters check: a custom linter exists in four places, and golangci-lint says nothing
// when one is missing. A linter that registers itself but is not enabled never runs; one
// that is enabled but has no `type: module` setting, or the reverse, is a configuration
// error only on some versions; one with no test or no documentation rots.
const (
	lintersDir    = "dev/linters"
	lintersReadme = "dev/linters/README.md"
	lintersTest   = "dev/linters/linter_test.go"
)

var (
	registerCall  = regexp.MustCompile(`register\.Plugin\("([a-z0-9_]+)"`)
	enabledLinter = regexp.MustCompile(`(?m)^    - ([a-z0-9_]+)\s*$`)
	customSetting = regexp.MustCompile(`(?m)^      ([a-z0-9_]+):\n        type: module`)
	testedLinter  = regexp.MustCompile(`(?m)^\t\{"([a-z0-9_]+)",`)
	readmeLinter  = regexp.MustCompile("(?m)^\\| `([a-z0-9_]+)`")
)

func runLinters(repo *Repo) []Finding {
	registered := map[string]string{}
	for _, file := range repo.Files(lintersDir, ".go") {
		if strings.Contains(file, "/testdata/") || strings.HasSuffix(file, "_test.go") {
			continue
		}
		for _, match := range registerCall.FindAllStringSubmatch(repo.Read(file), -1) {
			registered[match[1]] = file
		}
	}

	config := repo.Read(golangciFile)
	places := []struct {
		code, path, what, fix string
		names                 []string
	}{
		{"linter-not-enabled", golangciFile, "is not enabled, so it never runs", "add it to linters.enable", submatches(enabledLinter, config)},
		{"linter-not-configured", golangciFile, "has no `type: module` entry under linters.settings.custom", "add the entry", submatches(customSetting, config)},
		{"linter-not-tested", lintersTest, "has no entry in analyzerTests", "add an entry and fixtures under dev/linters/testdata/src", submatches(testedLinter, repo.Read(lintersTest))},
		{"linter-not-documented", lintersReadme, "has no row in the table of linters", "add a row saying what it reports and why", submatches(readmeLinter, repo.Read(lintersReadme))},
	}

	var findings []Finding
	for _, name := range sortedKeys(registered) {
		for _, place := range places {
			if !slices.Contains(place.names, name) {
				findings = append(findings, Finding{
					Check:   "linters",
					Code:    place.code,
					Path:    place.path,
					Problem: fmt.Sprintf("the custom linter %s (%s) %s", name, registered[name], place.what),
					Fix:     place.fix,
				})
			}
		}
	}

	// golangci-lint stops at fifty findings of a linter and at three with the same text unless
	// both caps are lifted. The custom linters say the same thing at every site, so with the
	// caps in place a tree with thirteen findings shows three and looks nearly clean.
	for _, setting := range []string{"max-issues-per-linter", "max-same-issues"} {
		if !regexp.MustCompile(`(?m)^  ` + setting + `: 0[ \t]*$`).MatchString(config) {
			findings = append(findings, Finding{
				Check:   "linters",
				Code:    "findings-capped",
				Path:    golangciFile,
				Problem: "issues." + setting + " is not 0, so golangci-lint leaves out findings past its default cap and says nothing",
				Fix:     "set `" + setting + ": 0` under `issues:`",
			})
		}
	}

	// The other direction: a name that is configured, tested, or documented as a custom
	// linter with nothing registering it.
	for _, place := range places[1:] {
		for _, name := range place.names {
			if _, ok := registered[name]; !ok {
				findings = append(findings, Finding{
					Check:   "linters",
					Code:    "linter-not-registered",
					Path:    place.path,
					Problem: fmt.Sprintf("%s is listed as a custom linter but nothing in %s registers it", name, lintersDir),
					Fix:     "remove the entry, or add the linter",
				})
			}
		}
	}

	return findings
}

func submatches(pattern *regexp.Regexp, text string) []string {
	var names []string
	for _, match := range pattern.FindAllStringSubmatch(text, -1) {
		names = append(names, match[1])
	}

	return names
}
