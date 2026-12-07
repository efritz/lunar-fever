package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoWith writes the given files into a temporary directory and loads it.
func repoWith(t *testing.T, files map[string]string) *Repo {
	t.Helper()

	root := t.TempDir()
	for name, contents := range files {
		full := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	repo, err := WalkRepo(root)
	if err != nil {
		t.Fatal(err)
	}

	return repo
}

// with returns a copy of files with some replaced. An empty value removes the file.
func with(files map[string]string, changes map[string]string) map[string]string {
	merged := map[string]string{}
	maps.Copy(merged, files)
	for name, contents := range changes {
		if contents == "" {
			delete(merged, name)
		} else {
			merged[name] = contents
		}
	}

	return merged
}

// assertCodes checks that the findings have exactly the given codes, in order.
func assertCodes(t *testing.T, findings []Finding, codes ...string) {
	t.Helper()

	var got []string
	for _, f := range findings {
		got = append(got, f.Code)
		if f.Problem == "" || f.Fix == "" || f.Path == "" {
			t.Errorf("finding %s is missing its path, problem, or fix: %+v", f.Code, f)
		}
	}

	if strings.Join(got, ",") != strings.Join(codes, ",") {
		t.Errorf("got findings %v, want %v\n%+v", got, codes, findings)
	}
}

const goodLayeringDoc = "# Layering\n\n## The layers\n\n" +
	"### common\n\nHelpers.\n\n**Packages:** `internal/common/math`.\n**Rule:** `common-is-pure`\n**Deterministic:** yes\n\n" +
	"### world\n\nThe world.\n\n**Packages:** `internal/world`, `internal/world/sub`.\n**Rule:** `world-is-headless`\n**Deterministic:** `internal/world`\n\n" +
	"### cmd\n\nPrograms.\n\n**Packages:** `cmd/game`.\n**Rule:** none. Nothing imports a `main` package.\n\n" +
	"## Notes\n\n### not a layer\n\nNo packages line here.\n"

const goodConfig = `linters:
  settings:
    nolintlint:
      require-specific: true

    depguard:
      # A comment.
      rules:
        common-is-pure:
          list-mode: lax
          files:
            - "**/internal/common/math/*.go"
          deny:
            - pkg: example.com/game
              desc: no
        world-is-headless:
          list-mode: lax
          files:
            - "**/internal/world/*.go"
            - "**/internal/world/sub/*.go"
          allow:
            - example.com/game/internal/common

  exclusions:
    rules:
      - path: _test\.go
`

var goodLayering = map[string]string{
	layeringDoc:                      goodLayeringDoc,
	golangciFile:                     goodConfig,
	"internal/common/math/vector.go": "package math\n",
	"internal/world/world.go":        "package world\n",
	"internal/world/world_test.go":   "package world\n",
	"internal/world/sub/sub.go":      "package sub\n",
	"internal/world/testdata/x/x.go": "package x\n",
	"cmd/game/main.go":               "package main\n",
	"dev/tool/main.go":               "package main\n",
}

func TestLayering(t *testing.T) {
	tests := []struct {
		name    string
		changes map[string]string
		codes   []string
	}{
		{"agrees", nil, nil},
		{"document missing", map[string]string{layeringDoc: ""}, []string{"doc-missing"}},
		{"package in no layer", map[string]string{"internal/audio/audio.go": "package audio\n"}, []string{"package-missing-from-doc"}},
		{"listed package gone", map[string]string{"internal/world/sub/sub.go": ""}, []string{"package-missing-from-tree"}},
		{
			"package in two layers",
			map[string]string{layeringDoc: strings.Replace(goodLayeringDoc, "`cmd/game`", "`cmd/game`, `internal/world`", 1)},
			[]string{"package-in-two-layers"},
		},
		{
			"rule does not exist",
			map[string]string{layeringDoc: strings.Replace(goodLayeringDoc, "`world-is-headless`", "`world-is-pure`", 1)},
			[]string{"rule-missing", "rule-missing-from-doc"},
		},
		{
			"layer has no rule line",
			map[string]string{layeringDoc: strings.Replace(goodLayeringDoc, "**Rule:** `common-is-pure`\n", "", 1)},
			[]string{"rule-missing-from-doc", "layer-without-rule-line"},
		},
		{
			// The mistake this check exists for: the pattern needs a directory between world
			// and the file, so it skips the files of the world package itself.
			"rule pattern skips the package",
			map[string]string{golangciFile: strings.Replace(goodConfig, `"**/internal/world/*.go"`, `"**/internal/world/**/*.go"`, 1)},
			[]string{"package-not-covered-by-rule"},
		},
		{
			"rule reaches into another layer",
			map[string]string{golangciFile: strings.Replace(goodConfig, `"**/internal/common/math/*.go"`, `"**/internal/**/*.go"`, 1)},
			[]string{"rule-covers-other-layer", "rule-covers-other-layer"},
		},
		{
			// depguard tests an import against the nearest entry before it, so the longer
			// entry hides the shorter from everything that sorts after it.
			"allow list holds a prefix of another entry",
			map[string]string{golangciFile: strings.Replace(goodConfig, "            - example.com/game/internal/common\n",
				"            - example.com/game/internal/common\n            - example.com/game/internal/common/math\n", 1)},
			[]string{"rule-prefixes-overlap"},
		},
		{
			"deny list holds a prefix of another entry",
			map[string]string{golangciFile: strings.Replace(goodConfig, "              desc: no\n",
				"              desc: no\n            - pkg: example.com/game/internal/world\n              desc: nor this\n", 1)},
			[]string{"rule-prefixes-overlap"},
		},
		{
			"an entry for one package may sit beside the packages beneath it",
			map[string]string{golangciFile: strings.Replace(goodConfig, "            - example.com/game/internal/common\n",
				"            - example.com/game/internal/common$\n            - example.com/game/internal/common/math\n", 1)},
			nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := runLayering(repoWith(t, with(goodLayering, tt.changes)))
			sortFindings(findings)
			assertCodes(t, findings, tt.codes...)
		})
	}
}

func TestParseDepguardRules(t *testing.T) {
	rules := parseDepguardRules(goodConfig)

	common, world := rules["common-is-pure"], rules["world-is-headless"]
	if len(rules) != 2 || common == nil || world == nil {
		t.Fatalf("got rules %v, want common-is-pure and world-is-headless", rules)
	}

	if got := strings.Join(common.deny, ","); got != "example.com/game" {
		t.Errorf("got deny %q of common-is-pure, want the one package and not its desc", got)
	}
	if got := strings.Join(world.allow, ","); got != "example.com/game/internal/common" {
		t.Errorf("got allow %q of world-is-headless", got)
	}
	if got := len(world.files); got != 2 {
		t.Errorf("got %d files patterns of world-is-headless, want 2", got)
	}
}

func TestOverlappingPrefixes(t *testing.T) {
	tests := []struct {
		name    string
		entries []string
		want    int
	}{
		{"apart", []string{"a/b", "a/c", "a/bb/c"}, 1},
		{"siblings", []string{"a/b", "a/c"}, 0},
		{"nested", []string{"a", "a/b", "a/b/c"}, 3},
		{"exact above", []string{"a/b$", "a/b/c", "a/b/d"}, 0},
		{"exact beneath", []string{"a/b", "a/b/c$"}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := overlappingPrefixes(tt.entries); len(got) != tt.want {
				t.Errorf("got %v, want %d pairs", got, tt.want)
			}
		})
	}
}

var goodHeadlessDoc = strings.NewReplacer(
	"**Rule:** `common-is-pure`\n", "**Rule:** `common-is-pure`\n**Headless:** yes\n",
	"**Rule:** `world-is-headless`\n", "**Rule:** `world-is-headless`\n**Headless:** yes\n",
).Replace(goodLayeringDoc)

func TestDeterministicLines(t *testing.T) {
	tests := []struct {
		name    string
		changes map[string]string
		codes   []string
	}{
		{
			"names a package of another layer",
			map[string]string{layeringDoc: strings.Replace(goodLayeringDoc, "**Deterministic:** `internal/world`", "**Deterministic:** `internal/world`, `cmd/game`", 1)},
			[]string{"deterministic-package-not-in-layer"},
		},
		{
			// The linter reads these lines when it runs and fails without any.
			"no layer is deterministic",
			map[string]string{layeringDoc: strings.NewReplacer("**Deterministic:** yes\n", "", "**Deterministic:** `internal/world`\n", "").Replace(goodLayeringDoc)},
			[]string{"no-deterministic-packages"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := runLayering(repoWith(t, with(goodLayering, tt.changes)))
			sortFindings(findings)
			assertCodes(t, findings, tt.codes...)
		})
	}
}

func TestHeadlessPackages(t *testing.T) {
	good := with(goodLayering, map[string]string{layeringDoc: goodHeadlessDoc})

	var out strings.Builder
	if err := printHeadlessPackages(repoWith(t, good), &out); err != nil {
		t.Fatal(err)
	}
	if want := "./internal/common/math\n./internal/world\n./internal/world/sub\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}

	if err := printHeadlessPackages(repoWith(t, goodLayering), &out); err == nil {
		t.Error("expected an error when no layer is marked headless")
	}
}

func TestGlobMatches(t *testing.T) {
	tests := []struct {
		glob, file string
		want       bool
	}{
		{"**/internal/world/*.go", "internal/world/world.go", true},
		{"**/internal/world/*.go", "internal/world/sub/sub.go", false},
		{"**/internal/world/**/*.go", "internal/world/sub/sub.go", true},
		{"**/internal/world/**/*.go", "internal/world/world.go", false},
		{"**/internal/world/*.go", "internal/worldly/world.go", false},
		{"**/*.go", "cmd/game/main.go", true},
	}

	for _, tt := range tests {
		if got := globMatches(tt.glob, tt.file); got != tt.want {
			t.Errorf("globMatches(%q, %q) = %v, want %v", tt.glob, tt.file, got, tt.want)
		}
	}
}

const goodLinterConfig = `issues:
  max-issues-per-linter: 0
  max-same-issues: 0
  uniq-by-line: false

formatters:
  enable:
    - gofmt

linters:
  enable:
    - govet
    - span_end

  settings:
    custom:
      span_end:
        type: module
`

var goodLinters = map[string]string{
	"dev/linters/span_end.go":                  "package linters\n\nfunc init() {\n\tregister.Plugin(\"span_end\", newFactory(spanEnd))\n}\n",
	"dev/linters/testdata/src/a/a.go":          "package a\n\nfunc init() { register.Plugin(\"fixture\", nil) }\n",
	lintersTest:                                "var analyzerTests = []struct{}{\n\t{\"span_end\", spanEnd, nil},\n}\n",
	lintersReadme:                              "| Name | What |\n| --- | --- |\n| `span_end` | Spans end. |\n",
	golangciFile:                               goodLinterConfig,
	"dev/linters/README.unrelated.md":          "| `govet` | not ours |\n",
	"dev/linters/linter.go":                    "package linters\n",
	"dev/linters/testdata/src/a/unrelated.txt": "",
}

func TestLinters(t *testing.T) {
	tests := []struct {
		name    string
		changes map[string]string
		codes   []string
	}{
		{"agrees", nil, nil},
		{"not enabled", map[string]string{golangciFile: strings.Replace(goodLinterConfig, "    - span_end\n", "", 1)}, []string{"linter-not-enabled"}},
		{"enabled only as a formatter", map[string]string{golangciFile: strings.Replace(strings.Replace(goodLinterConfig, "    - span_end\n", "", 1), "    - gofmt\n", "    - gofmt\n    - span_end\n", 1)}, []string{"linter-not-enabled"}},
		{"deduplicated by line", map[string]string{golangciFile: strings.Replace(goodLinterConfig, "  uniq-by-line: false\n", "", 1)}, []string{"findings-deduplicated"}},
		{"not configured", map[string]string{golangciFile: strings.Replace(goodLinterConfig, "      span_end:\n        type: module\n", "", 1)}, []string{"linter-not-configured"}},
		{"not tested", map[string]string{lintersTest: "var analyzerTests = []struct{}{}\n"}, []string{"linter-not-tested"}},
		{"not documented", map[string]string{lintersReadme: "| Name | What |\n"}, []string{"linter-not-documented"}},
		{"capped", map[string]string{golangciFile: strings.Replace(goodLinterConfig, "  max-same-issues: 0\n", "  max-same-issues: 3\n", 1)}, []string{"findings-capped"}},
		{"capped by default", map[string]string{golangciFile: strings.Replace(goodLinterConfig, "  max-issues-per-linter: 0\n", "", 1)}, []string{"findings-capped"}},
		{
			"documented and tested but gone",
			map[string]string{"dev/linters/span_end.go": "package linters\n"},
			[]string{"linter-not-registered", "linter-not-registered", "linter-not-registered"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertCodes(t, runLinters(repoWith(t, with(goodLinters, tt.changes))), tt.codes...)
		})
	}
}

func TestStruggleLog(t *testing.T) {
	long := strings.Repeat("x", maxStruggleChars+1)

	repo := repoWith(t, map[string]string{
		struggleLogReadme:                     "# Struggle log\n\nhttps://example.com\nFix: nothing\n",
		struggleLogDir + "/.gitkeep":          "",
		struggleLogDir + "/1780000001":        "lint could not build because the sandbox blocks cgo; the script said so only after a minute\n",
		struggleLogDir + "/1780000002":        strings.Repeat("x", maxStruggleChars) + "\n",
		struggleLogDir + "/1780000003":        "first line\nsecond line\n",
		struggleLogDir + "/1780000004":        long + "\n",
		struggleLogDir + "/1780000005":        "see https://example.com for what happened\n",
		struggleLogDir + "/1780000006":        "the flag was missing. Fix: add it to the script\n",
		struggleLogDir + "/1780000007":        "\n",
		struggleLogDir + "/2026-11-28":        "named for a date\n",
		struggleLogDir + "/nested/1780000008": "in a subdirectory\n",
	})

	findings := runStruggleLog(repo)
	sortFindings(findings)
	assertCodes(t, findings,
		"more-than-one-line", "too-long", "reads-as-a-report", "reads-as-a-report", "empty", "name-is-not-a-time", "name-is-not-a-time")

	log := map[string]string{
		struggleLogReadme:              "# Struggle log\n",
		struggleLogDir + "/1780000001": "older\n",
		struggleLogDir + "/1790000000": "newer\n",
		struggleHandled:                "# What answers each entry.\n\n1780000001 the script passes the flag itself\n",
	}
	assertCodes(t, runStruggleLog(repoWith(t, log)))

	var out strings.Builder
	if err := dumpStruggleLog(repoWith(t, log), &out); err != nil {
		t.Fatal(err)
	}
	want := "2026-09-21  1790000000  newer\n" +
		"2026-05-28  1780000001  older\n" +
		"            handled: the script passes the flag itself\n" +
		"2 entries, 1 open (not in .agents/struggle-log/handled)\n"
	if out.String() != want {
		t.Errorf("dump = %q, want %q", out.String(), want)
	}

	bad := with(log, map[string]string{
		struggleHandled: "1780000001 answered\n1780000001 answered again\n1780000009 no such entry\nnot a line of the ledger\n",
	})
	assertCodes(t, runStruggleLog(repoWith(t, bad)), "handled-twice", "handled-entry-missing", "handled-line-malformed")
}

func TestScripts(t *testing.T) {
	sourced := "#!/usr/bin/env bash\ncd \"$(dirname \"$0\")/..\"\nsource scripts/go-env.sh\n"

	repo := repoWith(t, map[string]string{
		goEnvScript:              "if command -v go >/dev/null; then\n    cache=\"$(go env GOCACHE)\"\nfi\n",
		"scripts/good.sh":        sourced + "go build ./...\n",
		"scripts/no-go.sh":       "#!/usr/bin/env bash\n# go build is only named in this comment\ncurl example.com\necho go ahead\n",
		"scripts/build.sh":       "#!/usr/bin/env bash\nexec go run ./cmd/game\n",
		"scripts/nested.sh":      "#!/usr/bin/env bash\nenv GOOS=darwin \\\n    go build ./cmd/game\n",
		"scripts/in-module.sh":   "#!/usr/bin/env bash\nstep linters go -C dev/linters test ./...\n",
		"skills/a/scripts/b.sh":  "#!/bin/bash\nsource \"$root/scripts/go-env.sh\"\ngo test ./...\n",
		"dev/testdata/broken.sh": "go build ./...\n",
	})

	findings := runScripts(repo)
	sortFindings(findings)
	assertCodes(t, findings, "go-without-go-env", "go-without-go-env", "go-without-go-env")

	for i, path := range []string{"scripts/build.sh", "scripts/in-module.sh", "scripts/nested.sh"} {
		if findings[i].Path != path {
			t.Errorf("finding %d is in %s, want %s", i, findings[i].Path, path)
		}
	}
}

func TestDocsIndex(t *testing.T) {
	files := map[string]string{
		docsIndex: "| Document | Read it before |\n| --- | --- |\n" +
			"| [explanation/world.md](./explanation/world.md) | changing the world |\n" +
			"| [how-to/fix.md](./how-to/fix.md) | fixing |\n" +
			"| [reference/layering.md](./reference/layering.md) | adding a package |\n",
		"docs/explanation/world.md":  "# World\n\n**Kind:** explanation\n\nText.\n",
		"docs/how-to/fix.md":         "# How to fix\n\n**Kind:** how-to guide\n",
		"docs/reference/layering.md": "# Layering\n\n**Kind:** reference\n",
	}
	assertCodes(t, runDocsIndex(repoWith(t, files)))

	assertCodes(t, runDocsIndex(repoWith(t, with(files, map[string]string{"docs/explanation/rooms.md": "# Rooms\n\n**Kind:** explanation\n"}))), "document-not-indexed")
	assertCodes(t, runDocsIndex(repoWith(t, with(files, map[string]string{"docs/explanation/world.md": "# World\n"}))), "kind-missing")
	assertCodes(t, runDocsIndex(repoWith(t, with(files, map[string]string{"docs/how-to/fix.md": "# How to fix\n\n**Kind:** reference\n"}))), "kind-differs-from-folder")
	assertCodes(t, runDocsIndex(repoWith(t, with(files, map[string]string{"docs/how-to/fix.md": "# How to fix\n\n**Kind:** how-to guide.\n"}))))
	assertCodes(t, runDocsIndex(repoWith(t, with(files, map[string]string{
		docsIndex: files[docsIndex] + "| [world.md](./world.md) | gone |\n",
	}))), "indexed-document-missing")
	assertCodes(t, runDocsIndex(repoWith(t, with(files, map[string]string{
		docsIndex:                files[docsIndex] + "| [stray.md](./stray.md) | at the root |\n",
		"docs/stray.md":          "# Stray\n",
		"docs/notes/whatever.md": "# Notes\n\n**Kind:** reference\n",
	}))), "document-not-indexed", "document-has-no-kind-folder", "document-has-no-kind-folder")

	// docs describes the repository as it is, so plans are not kept in it.
	assertCodes(t, runDocsIndex(repoWith(t, with(files, map[string]string{
		"docs/plans/goals.md": "# Goals\n",
	}))), "document-not-indexed", "document-has-no-kind-folder")
}

func TestBudget(t *testing.T) {
	assertCodes(t, runBudget(repoWith(t, map[string]string{agentsFile: strings.Repeat("x", maxAgentsBytes)})))
	assertCodes(t, runBudget(repoWith(t, map[string]string{agentsFile: strings.Repeat("x", maxAgentsBytes+1)})), "agents-too-large")
}

func TestSkills(t *testing.T) {
	good := "---\nname: profile-game\ndescription: Find where the frame time goes. Use when the game is slow.\n---\n\n# Skill\n"

	tests := []struct {
		name  string
		files map[string]string
		codes []string
	}{
		{"agrees", map[string]string{agentsFile: "- Slow → `profile-game`\n", skillsDir + "/profile-game/SKILL.md": good, skillsDir + "/profile-game/scripts/run.sh": ""}, nil},
		{"not listed", map[string]string{agentsFile: "nothing\n", skillsDir + "/profile-game/SKILL.md": good}, []string{"skill-not-listed"}},
		{"no skill file", map[string]string{agentsFile: "`profile-game`", skillsDir + "/profile-game/notes.md": "notes"}, []string{"skill-file-missing"}},
		{"no frontmatter", map[string]string{agentsFile: "`profile-game`", skillsDir + "/profile-game/SKILL.md": "# Skill\n"}, []string{"frontmatter-missing"}},
		{
			"wrong name and no description",
			map[string]string{agentsFile: "`profile-game`", skillsDir + "/profile-game/SKILL.md": "---\nname: profiler\n---\n"},
			[]string{"name-differs-from-directory", "description-missing"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repoWith(t, tt.files)
			if err := os.MkdirAll(filepath.Join(repo.root, ".claude"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(claudeSkillsTarget, filepath.Join(repo.root, claudeSkillsLink)); err != nil {
				t.Fatal(err)
			}

			assertCodes(t, runSkills(repo), tt.codes...)
		})
	}
}

// Claude Code reads skills from .claude/skills, and they are kept under .agents.
func TestSkillsAreLinkedFromClaude(t *testing.T) {
	files := map[string]string{
		agentsFile:                           "`profile-game`",
		skillsDir + "/profile-game/SKILL.md": "---\nname: profile-game\ndescription: Find where the frame time goes.\n---\n",
	}

	assertCodes(t, runSkills(repoWith(t, files)), "skills-not-linked")

	// A copy of the skills where the link should be is not the link.
	files[claudeSkillsLink+"/profile-game/SKILL.md"] = files[skillsDir+"/profile-game/SKILL.md"]
	assertCodes(t, runSkills(repoWith(t, files)), "skills-not-linked")
}

func TestDocPaths(t *testing.T) {
	repo := repoWith(t, map[string]string{
		"internal/world/world.go":                "package world\n",
		"scripts/check.sh":                       "",
		"scripts/generate.sh":                    "# generates: internal/made\n",
		".agents/skills/profile/scripts/run.sh":  "",
		".agents/skills/profile/references/a.md": "Run `scripts/run.sh`, which is beside this skill, and `scripts/gone.sh`, which is not.\n",
		".agents/struggle-log/1780000001":        "`internal/gone` is not checked in an entry\n",
		"docs/good.md": "Paths that exist: `internal/world/world.go`, `internal/world`, `./scripts/check.sh`,\n" +
			"`internal/world/...`, `internal/world/world.go:12`, `internal/world/`.\n\n" +
			"What is generated and not committed: `internal/made` and `internal/made/a.wav`.\n\n" +
			"Not paths from the root: `world/world.go`, `go build ./internal/...`, `a/b`, `internal/*/x.go`,\n" +
			"`**/internal/world/*.go`, `internal/<layer>/x.go`, `cmd/lunar-fever/default.pgo`.\n\n" +
			"```\n./scripts/check.sh internal/world/world.go ../../assets/source and/or\n```\n",
		"docs/bad.md":    "Gone: `internal/world/gone.go` and `scripts/gone.sh`, and again `scripts/gone.sh`.\n",
		"docs/fenced.md": "```\ngo run internal/gone/in/a/fence.go\n```\n",
		"internal/world/note.go": "package world\n\n// See docs/gone.md, and scripts/check.sh, which is there.\nvar notAComment = \"docs/gone-in-code.md\"\n" +
			"var trailing = 1 // docs/gone-trailing.md is not read\n",
		"internal/world/testdata/a.go": "// docs/gone-in-testdata.md\n",
		"scripts/note.sh":              "#!/bin/bash\n# runs internal/gone/script.sh\n",
	})

	findings := runDocPaths(repo)
	sortFindings(findings)
	assertCodes(t, findings,
		"path-does-not-exist", "path-does-not-exist", "path-does-not-exist",
		"code-block-path-does-not-exist", "comment-path-does-not-exist", "comment-path-does-not-exist")

	for i, path := range []string{".agents/skills/profile/references/a.md", "docs/bad.md", "docs/bad.md", "docs/fenced.md", "internal/world/note.go", "scripts/note.sh"} {
		if findings[i].Path != path {
			t.Errorf("finding %d is in %s, want %s", i, findings[i].Path, path)
		}
	}
}

func TestDocLinks(t *testing.T) {
	files := map[string]string{
		"README.md": "[the documents](./docs/README.md) and [the world](docs/world.md#the-world-1)\n",
		"docs/README.md": "# Documents\n\n## Where a fact goes\n\n" +
			"[here](#where-a-fact-goes), [the world](./world.md), [its update](world.md#the-update-in-order),\n" +
			"[the `World`](./world.md#the-world), [a plan](../plans/goals.md#features-wanted),\n" +
			"[a directory](../plans), [the site](https://example.com/gone.md#gone), [mail](mailto:someone@example.com).\n\n" +
			"Not links: `[gone](./gone.md)`, and\n\n```\n[gone](./gone.md#gone)\n```\n",
		"docs/world.md": "# The world\n\n## The `World`\n\n## The update, in order\n\n## The world\n\n" +
			"```\n## Not a heading\n```\n",
		"plans/goals.md":                  "# Goals\n\n## Features wanted\n",
		"plans/template.md":               "For: a feature in [goals.md](../goals.md), written from where a plan is.\n",
		".agents/struggle-log/1780000001": "[gone](./gone.md) is not checked in an entry\n",
	}
	assertCodes(t, runDocLinks(repoWith(t, files)))

	bad := repoWith(t, with(files, map[string]string{
		"docs/bad.md": "[gone](./gone.md), [gone again](./gone.md), [from the root](docs/world.md),\n" +
			"[no heading](./world.md#not-a-heading), [here](#nowhere), [a fourth world](world.md#the-world-3).\n",
		"plans/template.md": "For: a feature in [goals.md](./goals.md), written from where the template is.\n",
	}))

	findings := runDocLinks(bad)
	sortFindings(findings)
	assertCodes(t, findings,
		"link-heading-missing", "link-heading-missing", "link-heading-missing",
		"link-target-missing", "link-target-missing", "link-target-missing",
	)

	for i, path := range []string{"docs/bad.md", "docs/bad.md", "docs/bad.md", "docs/bad.md", "docs/bad.md", "plans/template.md"} {
		if findings[i].Path != path {
			t.Errorf("finding %d is in %s, want %s", i, findings[i].Path, path)
		}
	}
}

const planTemplate = "# The name of the plan\n\nFor: what it serves.\n\n" +
	"## Goal\n\nWhat it is for.\n\n" +
	"## Plan of work\n\n1. **The first milestone.** ...\n\n" +
	"```\n## Not a heading\n```\n\n" +
	"## Progress\n\nOne line per milestone.\n\n- [ ] The first milestone.\n\n" +
	"## Where it went in docs\n\nOne line per page.\n\n- [ ] explanation/x.md: what it established.\n"

// plan returns a plan with the given lines of progress and of where it went in docs, and the
// box for reading the documents again after them, which is checked when the rest are.
func plan(progress, docs string) string {
	return planWithoutDocumentationBox(progress+documentationBox(progress), docs)
}

func documentationBox(progress string) string {
	if strings.Contains(progress, "- [ ]") {
		return "- [ ] Documentation: every page the work touches says what is true.\n"
	}

	return "- [x] 2026-11-30: Documentation: every page the work touches says what is true.\n"
}

func planWithoutDocumentationBox(progress, docs string) string {
	return "# Doors hold air\n\nFor: a feature.\n\n" +
		"## Goal\n\nA door holds air.\n\n" +
		"## Plan of work\n\n1. **Doors.** They hold air.\n\n" +
		"## Progress\n\n" + progress + "\n" +
		"## Where it went in docs\n\n" + docs
}

func TestPlans(t *testing.T) {
	const (
		done = "- [x] 2026-11-30: Doors.\n"
		open = "- [ ] Doors.\n"

		docsDone = "- [x] explanation/rooms.md: doors hold air.\n"
		docsOpen = "- [ ] explanation/rooms.md: doors hold air.\n"
	)

	good := map[string]string{
		"plans/README.md":   "# Plans\n\n- [ ] not a plan, so not read\n",
		"plans/template.md": planTemplate,
		"plans/goals.md": "# Goals\n\n## Features wanted\n\n- **Doors.** [the plan](./active/doors-hold-air.md#progress)\n" +
			"- **Air.** [what air is](../docs/explanation/rooms.md) and [elsewhere](https://example.com/active/air.md)\n",
		"plans/debt.md":     "# Debt\n\n## Rooms\n\n- Walls leak. [active/walls-hold-air.md](active/walls-hold-air.md)\n",
		"plans/diagram.png": "not Markdown, so not a plan",
		// In flight: a box is open, or the work is done and the docs are not.
		"plans/active/doors-hold-air.md": plan(done+"  Stopped with the test half-written.\n"+open, docsOpen),
		"plans/active/walls-hold-air.md": plan(done, docsOpen),
	}
	assertCodes(t, runPlans(repoWith(t, good)))

	// Nothing is in flight, so there is no active directory.
	assertCodes(t, runPlans(repoWith(t, with(good, map[string]string{
		"plans/active/doors-hold-air.md": "",
		"plans/active/walls-hold-air.md": "",
		"plans/goals.md":                 "# Goals\n\n## Features wanted\n\n- **Rooms.** [rooms](../docs/explanation/rooms.md)\n",
		"plans/debt.md":                  "# Debt\n",
	}))))

	// No plans at all, and no directory.
	assertCodes(t, runPlans(repoWith(t, map[string]string{"AGENTS.md": "# Game\n"})))

	tests := []struct {
		name    string
		changes map[string]string
		codes   []string
		problem string
	}{
		{
			name:    "a plan at the root",
			changes: map[string]string{"plans/doors.md": plan(open, docsOpen)},
			codes:   []string{"plan-outside-state"},
		},
		{
			name:    "a plan in a directory that is not a state",
			changes: map[string]string{"plans/proposed/doors.md": plan(open, docsOpen)},
			codes:   []string{"plan-outside-state"},
		},
		{
			name:    "a plan nested in a state",
			changes: map[string]string{"plans/active/doors/part-one.md": plan(open, docsOpen)},
			codes:   []string{"plan-outside-state"},
		},
		{
			name:    "a finished plan that is kept",
			changes: map[string]string{"plans/completed/rooms.md": plan(done, docsDone)},
			codes:   []string{"plan-completed-kept"},
		},
		{
			name: "a section is missing",
			changes: map[string]string{
				"plans/active/doors-hold-air.md": strings.Replace(plan(done, docsOpen), "## Plan of work", "## Steps", 1),
			},
			codes:   []string{"section-missing"},
			problem: "the plan has no `## Plan of work` section, which the template has after `## Goal`",
		},
		{
			name: "a section is out of order",
			changes: map[string]string{
				"plans/active/doors-hold-air.md": "# Rooms\n\n## Where it went in docs\n\n" + docsOpen + "\n## Goal\n\nRooms.\n\n## Plan of work\n\nOne.\n\n## Progress\n\n" + done + documentationBox(done+open),
			},
			codes:   []string{"section-missing"},
			problem: "line 3 has `## Where it went in docs` out of order; the template has it after `## Progress`",
		},
		{
			name: "the docs section is missing, so the state is not read",
			changes: map[string]string{
				"plans/active/doors-hold-air.md": "# Rooms\n\n## Goal\n\nRooms.\n\n## Plan of work\n\nOne.\n\n## Progress\n\n" + done,
			},
			codes: []string{"section-missing"},
		},
		{
			name:    "an active plan that is finished",
			changes: map[string]string{"plans/active/doors-hold-air.md": plan(done, docsDone)},
			codes:   []string{"active-plan-finished"},
			problem: "every box of the progress (line 13) and of where it went in docs (line 18) is checked, so the work is finished, and the plan is still in active/",
		},
		{
			name:    "work is done and the docs are not",
			changes: map[string]string{"plans/active/doors-hold-air.md": plan(done, docsOpen)},
		},
		{
			name:    "a plan with no boxes in the docs section is not finished",
			changes: map[string]string{"plans/active/doors-hold-air.md": plan(done, "Nothing yet.\n")},
		},
		{
			name: "an active plan that nothing links",
			changes: map[string]string{
				"plans/goals.md": "# Goals\n\n- **Doors.** `active/doors-hold-air.md`\n",
			},
			codes: []string{"plan-not-linked"},
		},
		{
			name: "a plan that was deleted without its line",
			changes: map[string]string{
				"plans/active/doors-hold-air.md": "",
			},
			codes:   []string{"plan-link-dead"},
			problem: "line 5 links plans/active/doors-hold-air.md, and no plan is there",
		},
		{
			name: "a link to a plan that is not there, with no plan left at all",
			changes: map[string]string{
				"plans/active/doors-hold-air.md": "",
				"plans/active/walls-hold-air.md": "",
				"plans/goals.md":                 "# Goals\n\n- **Doors.** [the plan](./active/doors-hold-air.md)\n",
				"plans/debt.md":                  "# Debt\n",
			},
			codes:   []string{"plan-link-dead"},
			problem: "line 3 links plans/active/doors-hold-air.md, and no plan is there",
		},
		{
			name: "a done list in the debt",
			changes: map[string]string{
				"plans/debt.md": "# Debt\n\n## Rooms\n\n- Walls leak. [active/walls-hold-air.md](active/walls-hold-air.md)\n\n" +
					"## Done\n\n- Windows. [rooms](../docs/explanation/rooms.md)\n",
			},
			codes:   []string{"done-list-kept"},
			problem: "line 7 is `## Done`, and a line whose work is finished is deleted: docs describes what is built, git keeps what was, and a list of finished work reads as what to build",
		},
		{
			name: "a done list in the goals, with nothing in flight",
			changes: map[string]string{
				"plans/active/doors-hold-air.md": "",
				"plans/active/walls-hold-air.md": "",
				"plans/goals.md":                 "# Goals\n\n## Done\n\n- **Rooms.** [rooms](../docs/explanation/rooms.md)\n",
				"plans/debt.md":                  "# Debt\n",
			},
			codes: []string{"done-list-kept"},
		},
		{
			name: "a link to a finished plan that was kept, under a done list",
			changes: map[string]string{
				"plans/goals.md": "# Goals\n\n- **Doors.** [the plan](./active/doors-hold-air.md)\n\n## Done\n\n- **Rooms.** [completed/rooms.md](./completed/rooms.md)\n",
			},
			codes: []string{"done-list-kept", "plan-link-dead"},
		},
		{
			name: "boxes checked with no date, a date that does not exist, and a date that is not first",
			changes: map[string]string{
				"plans/active/doors-hold-air.md": plan("- [x] Doors.\n- [x] 2026-13-45: Walls.\n- [x] Windows, 2026-11-30.\n"+open, docsOpen),
			},
			codes:   []string{"progress-undated", "progress-undated", "progress-undated"},
			problem: "line 15 checks a box off without the date it was finished",
		},
		{
			name:    "a plan with no box for the documents",
			changes: map[string]string{"plans/active/doors-hold-air.md": planWithoutDocumentationBox(done+open, docsOpen)},
			codes:   []string{"documentation-step-missing"},
		},
		{
			name:    "a box for the documents that is not first or is dated is still one",
			changes: map[string]string{"plans/active/doors-hold-air.md": planWithoutDocumentationBox("- [x] 2026-11-30: Documentation: read.\n"+open, docsOpen)},
		},
		{
			name:    "a template with no progress",
			changes: map[string]string{"plans/template.md": strings.Replace(planTemplate, "## Progress", "## Log", 1)},
			codes:   []string{"template-unreadable"},
		},
		{
			name:    "a template with no docs section",
			changes: map[string]string{"plans/template.md": strings.Replace(planTemplate, "## Where it went in docs", "## Outcome", 1)},
			codes:   []string{"template-unreadable"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := runPlans(repoWith(t, with(good, tt.changes)))
			sortFindings(findings)
			assertCodes(t, findings, tt.codes...)

			if tt.problem != "" && len(findings) > 0 && findings[0].Problem != tt.problem {
				t.Errorf("problem = %q, want %q", findings[0].Problem, tt.problem)
			}
		})
	}
}

func TestGenerated(t *testing.T) {
	script := "#!/usr/bin/env bash\n# purpose: x\n# generates: assets/sounds\n\ngo run .\n"
	check := "step generate ./scripts/generate.sh\n"

	tests := []struct {
		name  string
		files map[string]string
		codes []string
	}{
		{"no generator", map[string]string{"assets/textures/a.png": ""}, nil},
		{"made, ignored, and made by check", map[string]string{generateScript: script, checkScript: check, gitignoreFile: "/assets/sounds/\n"}, nil},
		{"ignored without the slashes", map[string]string{generateScript: script, checkScript: check, gitignoreFile: "assets/sounds\n"}, nil},
		{"other files beside it are fine", map[string]string{generateScript: script, checkScript: check, gitignoreFile: "/assets/sounds/\n", "assets/textures/a.png": "", "assets/sounds.go": ""}, nil},
		{"not ignored", map[string]string{generateScript: script, checkScript: check, gitignoreFile: "map.dat\n"}, []string{"generated-not-ignored"}},
		{"only a comment names it", map[string]string{generateScript: script, checkScript: check, gitignoreFile: "# /assets/sounds/\n"}, []string{"generated-not-ignored"}},
		{
			"committed, or made and not ignored",
			map[string]string{generateScript: script, checkScript: check, gitignoreFile: "/assets/sounds/\n", "assets/sounds/breach.wav": ""},
			[]string{"generated-file-committed"},
		},
		{"names nothing", map[string]string{generateScript: "#!/usr/bin/env bash\n", checkScript: check, gitignoreFile: ""}, []string{"generates-nothing"}},
		{"check does not run it", map[string]string{generateScript: script, checkScript: "step build\n", gitignoreFile: "/assets/sounds/\n"}, []string{"generate-not-run-by-check"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertCodes(t, runGenerated(repoWith(t, tt.files)), tt.codes...)
		})
	}
}

var goodReferences = map[string]string{
	"scripts/run.sh":           "#!/bin/bash\n",
	scriptsReference:           "| `scripts/run.sh` | runs |\n| `scripts/check.sh` | checks |\n\n### The flags of `cmd/simulate`\n\n| Flag | Default |\n| --- | --- |\n| `-out` | tmp |\n| `-cpuprofile`, `-memprofile` | none |\n\n### The flags of `cmd/scale`\n\n| `-rooms` | 16 |\n",
	checkScript:                "step build go build ./...\nstep test go test ./...\n",
	conventionsPage:            "## What is checked\n\n| Step | Holds |\n| --- | --- |\n| `build` | compiles |\n| `test` | tests |\n\n## Generated files\n\n| `other` | not a step |\n",
	"cmd/simulate/main.go":     "flags.String(\"out\", \"\", \"\")\nflags.String(\"cpuprofile\", \"\", \"\")\nflags.String(\"memprofile\", \"\", \"\")\n",
	"cmd/scale/main.go":        "flags.Int(\"rooms\", 16, \"\")\n",
	"internal/x/x.go":          "package x\n\nconst VolumeEnvVar = \"LUNAR_FEVER_VOLUME\"\n\nvar _ = os.Getenv(\"LUNAR_FEVER_START\")\n",
	environmentPage:            "| `LUNAR_FEVER_VOLUME` | volume |\n| `LUNAR_FEVER_START` | start |\n",
	"docs/how-to/something.md": "Run `./scripts/go.sh test ./...` and a bare `go build` is prose.\n\n```\n./scripts/go.sh run ./cmd/simulate\n```\n",
}

func TestReferences(t *testing.T) {
	tests := []struct {
		name    string
		changes map[string]string
		codes   []string
	}{
		{"agrees", nil, nil},
		{"a script with no row", map[string]string{"scripts/new.sh": "#!/bin/bash\n"}, []string{"script-not-in-reference"}},
		{"a step with no row", map[string]string{checkScript: goodReferences[checkScript] + "step atlaspack go test ./...\n"}, []string{"step-not-in-conventions"}},
		{"a step in another table is not a row", map[string]string{checkScript: goodReferences[checkScript] + "step other go test ./...\n"}, []string{"step-not-in-conventions"}},
		{"a flag with no row", map[string]string{"cmd/simulate/main.go": goodReferences["cmd/simulate/main.go"] + "flags.Bool(\"trace\", false, \"\")\n"}, []string{"flag-not-in-reference"}},
		{"a row with no flag", map[string]string{"cmd/scale/main.go": "flags.Int(\"npcs\", 1, \"\")\n"}, []string{"flag-not-in-reference", "flag-not-in-code"}},
		{"a variable with no row", map[string]string{"internal/x/y.go": "package x\n\nvar _ = os.LookupEnv(\"LUNAR_FEVER_NEW\")\n"}, []string{"variable-not-in-reference"}},
		{"a bare go command in a block", map[string]string{"docs/how-to/bare.md": "```\ngo test ./...\n```\n"}, []string{"bare-go-command"}},
		{"a bare go command inline", map[string]string{"docs/how-to/bare.md": "Run `go run ./cmd/simulate -random 2`.\n"}, []string{"bare-go-command"}},
		{"a bare go command in AGENTS.md is the rule", map[string]string{agentsFile: "Run `go build -ldflags -linkmode=external ./cmd/lunar-fever`.\n"}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := repoWith(t, with(goodReferences, tt.changes))
			assertCodes(t, append(runReferences(repo), runBareGo(repo)...), tt.codes...)
		})
	}
}
