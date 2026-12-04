package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	generateScript = "scripts/generate.sh"
	checkScript    = "scripts/check.sh"
	gitignoreFile  = ".gitignore"
)

// generatesLine is how scripts/generate.sh names what it makes: `# generates: <path>`, a
// directory or a file of the repository.
var generatesLine = regexp.MustCompile(`(?m)^# generates: *(\S+) *$`)

// runGenerated holds that what is built from a generator is built where it is needed and not
// committed: a file made by code costs space in every clone and in every diff, and says
// nothing that the generator does not. It reads the paths scripts/generate.sh declares.
//
// It lists what git would commit, which is the tracked files and the untracked ones that are
// not ignored, so a generated file is found both when it was committed and when it was just
// made and nothing ignores it.
func runGenerated(repo *Repo) []Finding {
	if !repo.Exists(generateScript) {
		return nil
	}

	var findings []Finding
	add := func(code, file, problem, fix string) {
		findings = append(findings, Finding{Check: "generated", Code: code, Path: file, Problem: problem, Fix: fix})
	}

	paths := generatedPaths(repo)
	if len(paths) == 0 {
		add("generates-nothing", generateScript, "the script has no `# generates: <path>` line, so nothing says what it makes and nothing holds that it is not committed", "name each path it writes in a comment line of the form `# generates: assets/sounds`")
	}

	ignored := repo.Read(gitignoreFile)
	for _, generated := range paths {
		if !ignoresPath(ignored, generated) {
			add("generated-not-ignored", gitignoreFile, fmt.Sprintf("%s is made by %s and has no line in .gitignore", generated, generateScript), fmt.Sprintf("add `/%s/` to .gitignore, so that what is generated is not committed", generated))
		}

		for _, file := range repo.Files("", "") {
			if file == generated || strings.HasPrefix(file, generated+"/") {
				add("generated-file-committed", file, fmt.Sprintf("the file is under %s, which %s makes, and git would commit it", generated, generateScript), fmt.Sprintf("ignore %s in .gitignore and `git rm --cached` the file; CI and the scripts make it with %s", generated, generateScript))
			}
		}
	}

	if !strings.Contains(repo.Read(checkScript), "generate.sh") {
		add("generate-not-run-by-check", checkScript, "the script never runs "+generateScript+", so CI, which runs it, builds and tests without what is generated", "add `step generate ./scripts/generate.sh` before the other steps")
	}

	return findings
}

// generatedPaths returns the paths that scripts/generate.sh says it makes. They are not in
// the repository, as git ignores them, so a document may still name one.
func generatedPaths(repo *Repo) []string {
	var paths []string
	for _, match := range generatesLine.FindAllStringSubmatch(repo.Read(generateScript), -1) {
		paths = append(paths, strings.Trim(match[1], "/"))
	}

	return paths
}

// ignoresPath reports whether a .gitignore has a line that ignores a directory or a file by
// its path from the root, with or without the slashes that anchor and end it.
func ignoresPath(gitignore, generated string) bool {
	lines := strings.Split(gitignore, "\n")
	return slices.ContainsFunc(lines, func(line string) bool {
		return strings.Trim(strings.TrimSpace(line), "/") == generated && !strings.HasPrefix(line, "#")
	})
}
