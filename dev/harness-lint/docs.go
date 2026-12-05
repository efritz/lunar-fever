package main

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

const (
	agentsFile = "AGENTS.md"
	skillsDir  = ".agents/skills"

	// claudeSkillsLink is where Claude Code looks for skills, and claudeSkillsTarget is what
	// it has to be a symlink to: what an agent reads is kept under .agents.
	claudeSkillsLink   = ".claude/skills"
	claudeSkillsTarget = "../.agents/skills"

	// maxAgentsBytes bounds AGENTS.md. It is loaded into every session whatever the task,
	// so what only some tasks need belongs in docs or in a skill, which load when asked for.
	// The limit is in bytes because a limit in lines cannot see one line holding a whole
	// policy.
	maxAgentsBytes = 6000
)

func runBudget(repo *Repo) []Finding {
	size := len(repo.Read(agentsFile))
	if size <= maxAgentsBytes {
		return nil
	}

	return []Finding{{
		Check:   "budget",
		Code:    "agents-too-large",
		Path:    agentsFile,
		Problem: fmt.Sprintf("the file is %d bytes; the limit is %d, because every session loads all of it", size, maxAgentsBytes),
		Fix:     "move what only some tasks need into a document under docs or into a skill, and leave a one-line pointer",
	}}
}

var (
	frontmatter     = regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n`)
	frontmatterName = regexp.MustCompile(`(?m)^name: *(\S+) *$`)
	frontmatterDesc = regexp.MustCompile(`(?m)^description: *\S`)
)

// runSkills checks that each skill can be found: Claude Code picks a skill by the name and
// description in its frontmatter, and people and other agents find it through AGENTS.md.
func runSkills(repo *Repo) []Finding {
	var findings []Finding
	add := func(code, file, problem, fix string) {
		findings = append(findings, Finding{Check: "skills", Code: code, Path: file, Problem: problem, Fix: fix})
	}

	agents := repo.Read(agentsFile)

	var dirs []string
	for _, file := range repo.Files(skillsDir, "") {
		rest := strings.TrimPrefix(file, skillsDir+"/")
		if dir, _, ok := strings.Cut(rest, "/"); ok && !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}

	if len(dirs) > 0 && repo.Readlink(claudeSkillsLink) != claudeSkillsTarget {
		add("skills-not-linked", claudeSkillsLink, "it is not a symlink to "+claudeSkillsTarget+", so Claude Code does not find the skills", "run `ln -s "+claudeSkillsTarget+" "+claudeSkillsLink+"`, and keep the skills themselves under "+skillsDir)
	}

	for _, dir := range dirs {
		file := path.Join(skillsDir, dir, "SKILL.md")
		if !repo.Exists(file) {
			add("skill-file-missing", path.Join(skillsDir, dir), "the skill directory has no SKILL.md", "add one, or remove the directory")
			continue
		}

		header := frontmatter.FindStringSubmatch(repo.Read(file))
		if header == nil {
			add("frontmatter-missing", file, "the file does not start with frontmatter, so the skill is never offered", "start it with ---, a name, a description, and ---")
			continue
		}

		if name := frontmatterName.FindStringSubmatch(header[1]); name == nil || name[1] != dir {
			add("name-differs-from-directory", file, "the name in the frontmatter is not the name of the directory", "set `name: "+dir+"`")
		}
		if !frontmatterDesc.MatchString(header[1]) {
			add("description-missing", file, "the frontmatter has no description, which is what a skill is chosen by", "add a description that says what the skill does and when to use it")
		}
		if !strings.Contains(agents, "`"+dir+"`") {
			add("skill-not-listed", agentsFile, "the skill "+dir+" is not mentioned in AGENTS.md", "add it to the list of skills with the task it is for")
		}
	}

	return findings
}

const (
	docsDir   = "docs"
	docsIndex = "docs/README.md"
)

// docKinds are the folders of docs that hold the four kinds of Diataxis, and the kind that a
// page in each says it is. A page opens with its kind, so that a reader and a writer both
// know what the page is for and what does not belong in it.
var docKinds = map[string]string{
	"tutorials":   "tutorial",
	"how-to":      "how-to guide",
	"reference":   "reference",
	"explanation": "explanation",
}

var (
	indexLink = regexp.MustCompile(`\]\(\./([^)#]+\.md)\)`)
	kindLine  = regexp.MustCompile(`\A# [^\n]*\n\n\*\*Kind:\*\* ([^\n]*?)\.?\n`)
)

// runDocsIndex checks that the index of docs lists every document and nothing else, and
// that every document is of one of the four kinds. The index is how a document is found:
// one that is not in it is read by nobody. A new document needs a row there and no line in
// AGENTS.md, which has no room for one per document. docs describes the repository as it is
// and holds nothing else, so a page directly under docs, or in a folder that is not one of
// the four kinds (docs/plans, say), is reported: the plans are in plans/, outside of docs,
// and are kept by the plans check.
func runDocsIndex(repo *Repo) []Finding {
	var findings []Finding

	linked := submatches(indexLink, repo.Read(docsIndex))
	for _, file := range repo.Files(docsDir, ".md") {
		name := strings.TrimPrefix(file, docsDir+"/")
		if file == docsIndex {
			continue
		}

		if !slices.Contains(linked, name) {
			findings = append(findings, Finding{
				Check:   "docs-index",
				Code:    "document-not-indexed",
				Path:    file,
				Problem: "the document is not in a table of " + docsIndex + ", so nothing leads a reader to it",
				Fix:     fmt.Sprintf("add a row `| [%s](./%s) | <when to read it> |` to the section of %s for its kind", name, name, docsIndex),
			})
		}

		folder, _, nested := strings.Cut(name, "/")
		if !nested {
			findings = append(findings, Finding{
				Check:   "docs-index",
				Code:    "document-has-no-kind-folder",
				Path:    file,
				Problem: "the document is directly under docs, and only the index is, so its kind is not known",
				Fix:     "move it to docs/tutorials, docs/how-to, docs/reference, or docs/explanation, whichever kind of page it is (docs/how-to/write-a-document.md)",
			})
			continue
		}

		want, ok := docKinds[folder]
		if !ok {
			findings = append(findings, Finding{
				Check:   "docs-index",
				Code:    "document-has-no-kind-folder",
				Path:    file,
				Problem: "the document is in docs/" + folder + ", which is not one of tutorials, how-to, reference, or explanation",
				Fix:     "move it to the folder of its kind (docs/how-to/write-a-document.md)",
			})
			continue
		}

		match := kindLine.FindStringSubmatch(repo.Read(file))
		switch {
		case match == nil:
			findings = append(findings, Finding{
				Check:   "docs-index",
				Code:    "kind-missing",
				Path:    file,
				Problem: "the page does not state its kind on the line after its title",
				Fix:     "write a blank line and `**Kind:** " + want + "` after the title",
			})
		case match[1] != want:
			findings = append(findings, Finding{
				Check:   "docs-index",
				Code:    "kind-differs-from-folder",
				Path:    file,
				Problem: fmt.Sprintf("the page says it is a %q, and it is in docs/%s, which holds pages that are a %q", match[1], folder, want),
				Fix:     "move the page to the folder of its kind, or correct the line",
			})
		}
	}

	for _, name := range linked {
		if !repo.Exists(path.Join(docsDir, name)) {
			findings = append(findings, Finding{
				Check:   "docs-index",
				Code:    "indexed-document-missing",
				Path:    docsIndex,
				Problem: "the index links ./" + name + ", which does not exist",
				Fix:     "remove the row, or correct the name",
			})
		}
	}

	return findings
}

var (
	inlineCode = regexp.MustCompile("`([^`\n]+)`")
	codeFence  = regexp.MustCompile("(?ms)^[ \t]*```.*?^[ \t]*```[ \t]*$")
	lineSuffix = regexp.MustCompile(`:\d+(-\d+)?$`)
)

// underGenerated reports whether a path is one that scripts/generate.sh makes, or is beneath
// one. It is not in the repository until the script has run, and a document may name it.
func underGenerated(generated []string, target string) bool {
	return slices.ContainsFunc(generated, func(g string) bool {
		return target == g || strings.HasPrefix(target, g+"/")
	})
}

// docPathAllowlist holds paths that documents name and that are deliberately not in the
// tree, each with the reason.
var docPathAllowlist = map[string]string{
	"cmd/lunar-fever/default.pgo": "built by the profile-game skill; go build picks it up when it is there",
	"cmd/simulate/default.pgo":    "built by the profile-game skill; go build picks it up when it is there",
}

// runDocPaths checks that a repository path quoted in Markdown names something that exists.
// It reads inline code only, and only spans that read as a path from the root: no spaces,
// wildcards, or placeholders, a slash, and a first segment that is a directory at the root.
// A path may also be relative to the document's directory or one above it, so a skill can
// name its own scripts. A path whose first segment is not at the root, such as
// `maps/dimensions.go`, is not checked.
//
// An entry of the struggle log is not read, because it is a record of a moment and is not
// corrected afterward.
func runDocPaths(repo *Repo) []Finding {
	top := repo.TopLevel()
	generated := generatedPaths(repo)

	var findings []Finding
	for _, file := range repo.Files("", ".md") {
		if strings.HasPrefix(file, struggleLogDir+"/") && path.Base(file) != "README.md" {
			continue
		}
		text := codeFence.ReplaceAllString(repo.Read(file), "")

		var seen []string
		for _, span := range inlineCode.FindAllStringSubmatch(text, -1) {
			quoted := span[1]
			if strings.ContainsAny(quoted, " *<>{}$=()\"'|,") || !strings.Contains(quoted, "/") {
				continue
			}

			target := strings.TrimPrefix(quoted, "./")
			target = strings.TrimSuffix(target, "/...")
			target = lineSuffix.ReplaceAllString(target, "")
			target = strings.TrimSuffix(target, "/")

			first, _, _ := strings.Cut(target, "/")
			if !slices.Contains(top, first) || strings.Contains(target, "...") {
				continue
			}
			if _, allowed := docPathAllowlist[target]; allowed || existsFrom(repo, path.Dir(file), target) || slices.Contains(seen, target) || underGenerated(generated, target) {
				continue
			}

			seen = append(seen, target)
			findings = append(findings, Finding{
				Check:   "doc-paths",
				Code:    "path-does-not-exist",
				Path:    file,
				Problem: fmt.Sprintf("`%s` names nothing in the repository", quoted),
				Fix:     "correct the path, or if it names something that is deliberately not checked in, add it to docPathAllowlist in dev/harness-lint/docs.go",
			})
		}
	}

	return append(findings, runCodePaths(repo, top, generated)...)
}

var (
	// pathToken is a word that reads as a path to a file of the repository: a slash and an
	// extension of a kind of file the repository has, with no placeholder or wildcard.
	pathToken = regexp.MustCompile(`[A-Za-z0-9_.][A-Za-z0-9_./-]*/[A-Za-z0-9_.-]+\.(?:md|go|sh|yml|yaml|json|glsl|pgo)\b`)

	// commentLine is a line that is a comment of Go, a shell script, or a workflow, from its
	// marker on. A trailing comment is not read.
	commentLine = regexp.MustCompile(`^\s*(?://|#)(.*)$`)
)

// runCodePaths reads the paths that code names in its comments and the paths in the code
// blocks of Markdown, which the inline spans of runDocPaths do not reach: moving a document
// leaves a comment that names it by its old path, and nothing compiles a comment.
func runCodePaths(repo *Repo, top, generated []string) []Finding {
	var findings []Finding

	check := func(file, text, code string) {
		var seen []string
		for _, token := range pathToken.FindAllString(text, -1) {
			target := strings.TrimPrefix(token, "./")
			first, _, _ := strings.Cut(target, "/")
			if !slices.Contains(top, first) || strings.Contains(target, "...") {
				continue
			}
			if _, allowed := docPathAllowlist[target]; allowed || existsFrom(repo, path.Dir(file), target) || slices.Contains(seen, target) || underGenerated(generated, target) {
				continue
			}

			seen = append(seen, target)
			findings = append(findings, Finding{
				Check:   "doc-paths",
				Code:    code,
				Path:    file,
				Problem: fmt.Sprintf("%s names a file that is not in the repository", target),
				Fix:     "correct the path, or if it names something that is deliberately not checked in, add it to docPathAllowlist in dev/harness-lint/docs.go",
			})
		}
	}

	for _, file := range repo.Files("", "") {
		if strings.Contains(file, "/testdata/") || strings.HasPrefix(file, struggleLogDir+"/") {
			continue
		}

		switch {
		case strings.HasSuffix(file, ".md"):
			var blocks strings.Builder
			for _, block := range codeFence.FindAllString(repo.Read(file), -1) {
				blocks.WriteString(block)
				blocks.WriteString("\n")
			}
			check(file, blocks.String(), "code-block-path-does-not-exist")

		case strings.HasSuffix(file, ".go"), strings.HasSuffix(file, ".sh"), strings.HasSuffix(file, ".yml"), strings.HasSuffix(file, ".yaml"):
			var comments strings.Builder
			for _, line := range strings.Split(repo.Read(file), "\n") {
				if match := commentLine.FindStringSubmatch(line); match != nil {
					comments.WriteString(match[1])
					comments.WriteString("\n")
				}
			}
			check(file, comments.String(), "comment-path-does-not-exist")
		}
	}

	return findings
}

// existsFrom reports whether target exists relative to the root, to dir, or to a directory
// above dir.
func existsFrom(repo *Repo, dir, target string) bool {
	for {
		if repo.Exists(path.Join(dir, target)) {
			return true
		}
		if dir == "." {
			return false
		}

		dir = path.Dir(dir)
	}
}
