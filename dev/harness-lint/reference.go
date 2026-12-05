package main

import (
	"regexp"
	"slices"
	"strings"
)

// The references check: the reference pages say what exists, and a new script, step of
// check.sh, flag, or environment variable is not in them until someone remembers to write it.
// Nothing fails when it is missing, and the next person is told it is not there by a page that
// has it wrong.
const (
	scriptsReference = "docs/reference/scripts-and-commands.md"
	conventionsPage  = "docs/reference/conventions.md"
	environmentPage  = "docs/reference/environment-variables.md"
)

var (
	checkStep     = regexp.MustCompile(`(?m)^\s*step ([a-z][a-z-]*) `)
	flagDefinion  = regexp.MustCompile(`\bflags\.(?:Bool|Int|Int64|Uint|String|Float64|Duration)\("([a-z][a-z-]*)"`)
	flagCell      = regexp.MustCompile("(?m)^\\| `-([a-z][a-z-]*)`(?:, `-([a-z][a-z-]*)`)?")
	flagCellMore  = regexp.MustCompile("`-([a-z][a-z-]*)`")
	envReadName   = regexp.MustCompile(`(?m)\bEnv\w*\s*=\s*"([A-Z][A-Z0-9_]{3,})"|\b(?:Getenv|LookupEnv)\("([A-Z][A-Z0-9_]{3,})"\)`)
	stepTableCell = regexp.MustCompile("(?m)^\\| `([a-z][a-z-]*)`")

	// bareGo is a go command that builds, tests, or runs, with arguments: a line of a code
	// block that starts with it, or an inline span that is all of it, which is how a document
	// tells an agent to run it. A span that only names the command (a bare `go build`) is
	// prose about it and is not one.
	bareGo = regexp.MustCompile("(?m)^[ \t]*(?:\\$ )?go (?:-C \\S+ )?(?:test|run|build|vet|list)\\b[^\n]*$|`go (?:-C \\S+ )?(?:test|run|build|vet|list) [^`]*(?:\\./|\\s-[a-zA-Z])[^`]*`")
)

// referencedPrograms are the commands whose flags have a table in the scripts reference, by
// the directory of the command and the heading of its table.
var referencedPrograms = []struct{ dir, heading string }{
	{"cmd/simulate", "### The flags of `cmd/simulate`"},
	{"cmd/scale", "### The flags of `cmd/scale`"},
}

func runReferences(repo *Repo) []Finding {
	var findings []Finding
	add := func(code, file, problem, fix string) {
		findings = append(findings, Finding{Check: "references", Code: code, Path: file, Problem: problem, Fix: fix})
	}

	scriptsPage := repo.Read(scriptsReference)
	for _, file := range repo.Files("scripts", ".sh") {
		if strings.Contains(file, "/testdata/") {
			continue
		}
		if !strings.Contains(scriptsPage, "`"+file+"`") {
			add("script-not-in-reference", scriptsReference, file+" has no row in the table of scripts", "add a row for it: what it does, its arguments, and its exit codes")
		}
	}

	conventions := repo.Read(conventionsPage)
	steps := submatches(stepTableCell, sectionOf(conventions, "## What is checked"))
	for _, step := range submatches(checkStep, repo.Read(checkScript)) {
		if !slices.Contains(steps, step) {
			add("step-not-in-conventions", conventionsPage, "the step "+step+" of "+checkScript+" has no row under What is checked", "add a row saying what it holds")
		}
	}

	for _, program := range referencedPrograms {
		defined := map[string]bool{}
		for _, file := range repo.Files(program.dir, ".go") {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			for _, name := range submatches(flagDefinion, repo.Read(file)) {
				defined[name] = true
			}
		}

		documented := map[string]bool{}
		for _, line := range strings.Split(sectionOf(scriptsPage, program.heading), "\n") {
			if flagCell.MatchString(line) {
				cell, _, _ := strings.Cut(strings.TrimPrefix(line, "|"), "|")
				for _, name := range submatches(flagCellMore, cell) {
					documented[name] = true
				}
			}
		}

		for _, name := range sortedKeys(defined) {
			if !documented[name] {
				add("flag-not-in-reference", scriptsReference, program.dir+" has the flag -"+name+", which its table does not list", "add a row for it under "+program.heading)
			}
		}
		for _, name := range sortedKeys(documented) {
			if !defined[name] {
				add("flag-not-in-code", scriptsReference, "the table of "+program.dir+" lists -"+name+", which the command does not define", "remove the row, or correct the name")
			}
		}
	}

	environment := repo.Read(environmentPage)
	read := map[string]string{}
	for _, file := range repo.Files("", ".go") {
		if strings.HasSuffix(file, "_test.go") || strings.Contains(file, "/testdata/") {
			continue
		}
		for _, match := range envReadName.FindAllStringSubmatch(repo.Read(file), -1) {
			read[match[1]+match[2]] = file
		}
	}
	for _, name := range sortedKeys(read) {
		if !strings.Contains(environment, "`"+name+"`") {
			add("variable-not-in-reference", environmentPage, name+" is read by "+read[name]+" and has no row", "add a row: what it holds, what it does, and where it is read")
		}
	}

	return findings
}

// runBareGo reports a document that tells an agent to run the go command bare, where
// ./scripts/go.sh is meant: a worktree refuses the `source` and the `&&` that a bare command
// needs in the sandbox. AGENTS.md is read as the rule it states, and a skill's scripts are
// scripts and not documents.
func runBareGo(repo *Repo) []Finding {
	var findings []Finding
	for _, file := range repo.Files("", ".md") {
		if file == agentsFile || strings.HasPrefix(file, struggleLogDir+"/") || strings.HasPrefix(file, "plans/") {
			continue
		}

		for _, match := range bareGo.FindAllString(repo.Read(file), -1) {
			findings = append(findings, Finding{
				Check:   "references",
				Code:    "bare-go-command",
				Path:    file,
				Problem: "`" + strings.Trim(strings.TrimSpace(match), "`") + "...` runs the go command bare, which the Claude sandbox cannot do: its build cache cannot be written",
				Fix:     "write it as ./scripts/go.sh " + strings.TrimSpace(strings.TrimPrefix(strings.Trim(strings.TrimSpace(match), "`"), "go")),
			})
			break
		}
	}

	return findings
}

// sectionOf returns the text from a heading to the next heading of the same or a higher
// level, or all of it when the heading is not there.
func sectionOf(text, heading string) string {
	text = "\n" + text

	start := strings.Index(text, "\n"+heading+"\n")
	if start < 0 {
		return ""
	}

	rest := text[start+1+len(heading):]
	level := len(heading) - len(strings.TrimLeft(heading, "#"))
	for offset, line := 0, ""; ; {
		next := strings.Index(rest[offset:], "\n")
		if next < 0 {
			return rest
		}
		offset += next + 1
		line = rest[offset:]
		if hashes := len(line) - len(strings.TrimLeft(line, "#")); hashes > 0 && hashes <= level && strings.HasPrefix(line[hashes:], " ") {
			return rest[:offset]
		}
	}
}
