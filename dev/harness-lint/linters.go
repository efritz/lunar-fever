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
	enabledLinter = regexp.MustCompile(`^    - ([a-z0-9_]+)\s*$`)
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
		{"linter-not-enabled", golangciFile, "is not enabled, so it never runs", "add it to linters.enable", enabledLinters(config)},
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

	// golangci-lint reports one finding for each line, whatever linter it is from, unless it
	// is told not to, and a custom linter that reports a second thing on a line is silenced
	// by the first.
	if !regexp.MustCompile(`(?m)^  uniq-by-line: false[ \t]*$`).MatchString(config) {
		findings = append(findings, Finding{
			Check:   "linters",
			Code:    "findings-deduplicated",
			Path:    golangciFile,
			Problem: "issues.uniq-by-line is not false, so golangci-lint reports one finding for a line and leaves out the rest",
			Fix:     "set `uniq-by-line: false` under `issues:`",
		})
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

// enabledLinters returns the names under `enable:` of the `linters:` section, and none from
// the `enable:` of the formatters or from any other list of the file.
func enabledLinters(config string) []string {
	var names []string

	section, enable := "", false
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		switch {
		case !strings.HasPrefix(line, " "):
			section, enable = strings.TrimSuffix(trimmed, ":"), false
		case strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   "):
			enable = trimmed == "enable:"
		case section == "linters" && enable:
			if match := enabledLinter.FindStringSubmatch(line); match != nil {
				names = append(names, match[1])
			}
		}
	}

	return names
}
