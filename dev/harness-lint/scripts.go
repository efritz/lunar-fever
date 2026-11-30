package main

import (
	"path"
	"regexp"
	"strings"
)

// The scripts check: a shell script that runs the go command works on a developer's machine
// and fails inside the Claude sandbox, where the default build cache cannot be written. The
// failure reads "operation not permitted" on a cache file and shows up only once the script
// has to build something that is not cached, so it passes the first time it is tried.
const goEnvScript = "scripts/go-env.sh"

var (
	// runsGo matches a line that is not a comment and runs a go command that builds.
	runsGo = regexp.MustCompile(`(?m)^[^#\n]*(?:^|[\s;|&(])go\s+(?:-C\s+\S+\s+)?(?:build|test|run|vet|install|generate|list)\b`)

	sourcesGoEnv = regexp.MustCompile(`(?m)^\s*(?:source|\.)\s+\S*scripts/go-env\.sh\b`)
)

// goEnvExempt holds scripts that run the go command without sourcing scripts/go-env.sh, each
// with the reason.
var goEnvExempt = map[string]string{
	".claude/skills/profile-game/scripts/collect-headless.sh": "fails in the sandbox for this reason (struggle log 1795999129); the session that wrote this check could not write under .claude/skills. Add the source line after its cd and remove this entry.",
}

func runScripts(repo *Repo) []Finding {
	var findings []Finding
	for _, file := range repo.Files("", ".sh") {
		if _, exempt := goEnvExempt[file]; exempt || file == goEnvScript || strings.Contains(file, "/testdata/") {
			continue
		}

		text := repo.Read(file)
		if !runsGo.MatchString(text) || sourcesGoEnv.MatchString(text) {
			continue
		}

		findings = append(findings, Finding{
			Check:   "scripts",
			Code:    "go-without-go-env",
			Path:    file,
			Problem: "the script runs the go command without sourcing " + goEnvScript + ", so inside the Claude sandbox it fails with \"operation not permitted\" on the build cache as soon as something is not cached",
			Fix:     "after the script changes to the repository root, add `source " + path.Clean(goEnvScript) + "`",
		})
	}

	return findings
}
