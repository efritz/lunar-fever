// Command harness-lint checks the parts of the repository that agents and people read and
// that nothing else compiles: the layering document against the tree and the depguard rules,
// the registration of the custom linters, the
// shell scripts, the struggle log, the size of AGENTS.md, the files that are generated and not committed, the skills, the
// index of docs, the plans, and repository paths quoted in Markdown.
//
// Run it through scripts/harness-lint.sh. It reads the files git tracks plus the untracked
// ones git does not ignore, so a file counts as soon as it is written. The same tree always
// produces the same output: findings are sorted and nothing reads the clock.
//
//	harness-lint [--check name]...   run the checks; exit 1 if any reports a finding
//	harness-lint struggle-log        print the struggle log, newest entry first
//	harness-lint headless-packages   print the packages of the layers that build without cgo
//
// Exit codes: 0 = ran and found nothing, 1 = ran and reported findings, 2 = could not run.
package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
)

// Finding is one thing a check found wrong. A finding says how to fix it, so that it can be
// acted on without opening the check.
type Finding struct {
	Check string
	Code  string
	Path  string
	// Problem says what is wrong and Fix says what to change.
	Problem string
	Fix     string
}

type check struct {
	name string
	doc  string
	run  func(repo *Repo) []Finding
}

// checks are listed with the ones that fail silently first: an unlisted package or an
// unregistered linter is not enforced and nothing else says so.
var checks = []check{
	{"layering", "docs/reference/layering.md, the package tree, and the depguard rules agree", runLayering},
	{"linters", "every custom linter is enabled, configured, tested, and documented", runLinters},
	{"skills", "every skill has a name and a description and is listed in AGENTS.md", runSkills},
	{"budget", "AGENTS.md, which is loaded into every session, stays small", runBudget},
	{"scripts", "a shell script that runs the go command moves the build cache the sandbox cannot write", runScripts},
	{"struggle-log", "struggle log entries are one short line in a file named for the time", runStruggleLog},
	{"generated", "what scripts/generate.sh makes is not committed, and check.sh makes it", runGenerated},
	{"docs-index", "docs/README.md lists every document under docs", runDocsIndex},
	{"plans", "a plan in plans/active has the template's sections, and no plan is kept once it is finished", runPlans},
	{"references", "the reference pages list every script, step of check.sh, flag, and variable, and no document runs go bare", func(repo *Repo) []Finding { return append(runReferences(repo), runBareGo(repo)...) }},
	{"doc-paths", "repository paths quoted in Markdown exist", runDocPaths},
	{"doc-links", "links between Markdown files lead to a file, and to a heading it has", runDocLinks},
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "struggle-log" {
		repo, err := LoadRepo(".")
		if err != nil {
			fail(err)
		}
		if err := dumpStruggleLog(repo, os.Stdout); err != nil {
			fail(err)
		}

		return
	}

	if len(os.Args) > 1 && os.Args[1] == "headless-packages" {
		repo, err := LoadRepo(".")
		if err != nil {
			fail(err)
		}
		if err := printHeadlessPackages(repo, os.Stdout); err != nil {
			fail(err)
		}

		return
	}

	var selected multiFlag
	flag.Var(&selected, "check", "run only the named check (may be repeated)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: harness-lint [--check name]... | harness-lint struggle-log | harness-lint headless-packages")
		fmt.Fprintln(os.Stderr, "checks:")
		for _, c := range checks {
			fmt.Fprintf(os.Stderr, "  %-13s %s\n", c.name, c.doc)
		}
	}
	flag.Parse()

	for _, name := range selected {
		if !slices.ContainsFunc(checks, func(c check) bool { return c.name == name }) {
			fmt.Fprintf(os.Stderr, "harness-lint: no check named %q\n", name)
			flag.Usage()
			os.Exit(2)
		}
	}

	repo, err := LoadRepo(".")
	if err != nil {
		fail(err)
	}

	var findings []Finding
	for _, c := range checks {
		if len(selected) == 0 || slices.Contains(selected, c.name) {
			findings = append(findings, c.run(repo)...)
		}
	}

	sortFindings(findings)
	for _, f := range findings {
		fmt.Printf("%s/%s %s\n  %s\n  fix: %s\n", f.Check, f.Code, f.Path, f.Problem, f.Fix)
	}

	if len(findings) > 0 {
		fmt.Printf("%d findings\n", len(findings))
		os.Exit(1)
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "harness-lint: %v\n", err)
	fmt.Fprintln(os.Stderr, "harness-lint: the checks did not run, so this says nothing about the tree.")
	os.Exit(2)
}

// sortFindings orders findings by the order of their checks, then by path and code.
func sortFindings(findings []Finding) {
	order := map[string]int{}
	for i, c := range checks {
		order[c.name] = i
	}

	sort.SliceStable(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.Check != b.Check {
			return order[a.Check] < order[b.Check]
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}

		return a.Problem < b.Problem
	})
}

type multiFlag []string

func (f *multiFlag) String() string     { return strings.Join(*f, ",") }
func (f *multiFlag) Set(v string) error { *f = append(*f, v); return nil }
