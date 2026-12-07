package main

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The plans check holds what plans/README.md says of a plan and that nothing else reads:
// that plans are only in flight (a file in active/), that a plan has the sections the next
// session resumes from, and that a plan whose work is finished is deleted. A plan is deleted
// when its work finishes, after what it taught has gone into docs, so a plan left in active/
// with every box checked reads as work in flight which is finished, and a plans/completed/
// that keeps a plan reads as documentation that is not in docs. goals.md and debt.md keep no
// list of what is finished either: a line is deleted when its work is, since docs describes
// what is built and git keeps what was, and a list of finished work reads as what to build.
const (
	plansDir       = "plans"
	plansActive    = plansDir + "/active"
	plansCompleted = plansDir + "/completed"
	plansReadme    = plansDir + "/README.md"
	plansTemplate  = plansDir + "/template.md"
	plansGoals     = plansDir + "/goals.md"
	plansDebt      = plansDir + "/debt.md"

	// The sections the check reads into. They are looked up in the template like any other
	// heading, so renaming one there is reported and not silently ignored.
	planProgress = "Progress"
	planDocs     = "Where it went in docs"

	// The heading of a list of what is finished, which goals.md and debt.md do not keep.
	plansDone = "Done"

	// A plan has a box of progress that starts with this, for the milestone that reads the
	// documents again, so that docs describes the code as it is when the work is done.
	planDocumentation = "Documentation"
)

// plansRootFiles are the Markdown files at the root of the directory, which are not plans.
var plansRootFiles = []string{plansReadme, plansTemplate, plansGoals, plansDebt}

var (
	planHeading   = regexp.MustCompile(`^## +(\S.*?) *$`)
	planFence     = regexp.MustCompile("^[ \t]*```")
	planBox       = regexp.MustCompile(`^\s*[-*+] \[([ xX])\]\s*(.*)$`)
	planBoxDate   = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})(\W|$)`)
	planLinkedDoc = regexp.MustCompile(`\]\(([^)#\s]+)(#[^)]*)?\)`)
)

// planSection is one second-level heading of a document and the lines beneath it, up to the
// next. Lines are numbered from 1.
type planSection struct {
	name string
	line int
	body []planLine
}

type planLine struct {
	number int
	text   string
}

// planSections splits a document at its second-level headings. A heading inside a code fence
// is not one.
func planSections(text string) []planSection {
	var sections []planSection

	fenced := false
	for i, line := range strings.Split(text, "\n") {
		if planFence.MatchString(line) {
			fenced = !fenced
			continue
		}

		if match := planHeading.FindStringSubmatch(line); match != nil && !fenced {
			sections = append(sections, planSection{name: match[1], line: i + 1})
			continue
		}

		if len(sections) > 0 && !fenced {
			last := &sections[len(sections)-1]
			last.body = append(last.body, planLine{number: i + 1, text: line})
		}
	}

	return sections
}

func findSection(sections []planSection, name string) (planSection, bool) {
	i := slices.IndexFunc(sections, func(s planSection) bool { return s.name == name })
	if i < 0 {
		return planSection{}, false
	}

	return sections[i], true
}

func runPlans(repo *Repo) []Finding {
	var findings []Finding
	add := func(code, file, problem, fix string) {
		findings = append(findings, Finding{Check: "plans", Code: code, Path: file, Problem: problem, Fix: fix})
	}

	// git does not track an empty directory, so active/ is absent whenever nothing is in
	// flight. A directory with no file in it lists nothing here, which is the same thing.
	var plans []string
	for _, file := range repo.Files(plansDir, ".md") {
		switch {
		case slices.Contains(plansRootFiles, file):
		case path.Dir(file) == plansActive:
			plans = append(plans, file)
		case path.Dir(file) == plansCompleted:
			add("plan-completed-kept", file,
				"a finished plan is not kept: there is no completed/, so what the plan taught is not in docs, or the plan was not deleted when it was",
				"merge what the plan established into the pages of docs that describe it, as a statement of how things are (docs/how-to/write-a-document.md), and `git rm` the plan, in the commit that finishes the work ("+plansReadme+", under finishing a plan)")
		default:
			add("plan-outside-state", file,
				"the file is neither one of the four documents at the root of "+plansDir+" nor directly in active/, so no state can be read from where it is",
				"`git mv` it to "+plansActive+" if the work is in flight; what is only wanted is a line in goals.md or debt.md ("+plansReadme+")")
		}
	}

	// A list of what is finished is reported wherever it is, whether or not any plan is left.
	for _, file := range []string{plansGoals, plansDebt} {
		if done, ok := findSection(planSections(repo.Read(file)), plansDone); ok {
			add("done-list-kept", file,
				fmt.Sprintf("line %d is `## %s`, and a line whose work is finished is deleted: docs describes what is built, git keeps what was, and a list of finished work reads as what to build", done.line, plansDone),
				"delete the section, once the page of docs that each of its lines names describes that work ("+plansReadme+", under finishing a plan)")
		}
	}

	// Read before the plans are, since a link is dead whether or not any plan is left.
	links := planLinks(repo)
	for _, link := range links {
		if !slices.Contains(plans, link.target) {
			add("plan-link-dead", link.file,
				fmt.Sprintf("line %d links %s, and no plan is there", link.line, link.target),
				"if the work is finished, its plan is deleted and so is the line, once docs describes the work ("+plansReadme+", under finishing a plan); if the plan was never written, take the link out")
		}
	}

	if len(plans) == 0 {
		return findings
	}

	template := planSections(repo.Read(plansTemplate))
	_, hasProgress := findSection(template, planProgress)
	_, hasDocs := findSection(template, planDocs)
	if !hasProgress || !hasDocs {
		add("template-unreadable", plansTemplate,
			"the template has no `## "+planProgress+"` or no `## "+planDocs+"` section, and the sections a plan must have are read from it, so no plan was checked",
			"restore the headings, or if a section was renamed on purpose, rename planProgress or planDocs in dev/harness-lint/plans.go to match")

		return findings
	}

	for _, file := range plans {
		sections := planSections(repo.Read(file))

		for _, problem := range missingSections(template, sections) {
			add("section-missing", file, problem,
				"give the plan every `## ` heading of "+plansTemplate+", in the order they have there; a section with nothing to say yet keeps its heading")
		}

		if !slices.ContainsFunc(links, func(l planLink) bool { return l.target == file }) {
			name := path.Base(file)
			add("plan-not-linked", file,
				"no line of goals.md or debt.md links the plan, so someone reading what is wanted cannot see that this is in flight",
				fmt.Sprintf("link it from the feature in %s or the item in %s that it serves: `[active/%s](./active/%s)`; if it serves neither, add the line first", plansGoals, plansDebt, name, name))
		}

		progress, hasProgress := findSection(sections, planProgress)
		docs, hasDocs := findSection(sections, planDocs)
		if !hasProgress || !hasDocs {
			// Already reported as a missing section, and the state cannot be read without both.
			continue
		}

		if !slices.ContainsFunc(progress.body, func(l planLine) bool {
			match := planBox.FindStringSubmatch(l.text)
			return match != nil && isDocumentationBox(match[2])
		}) {
			add("documentation-step-missing", file,
				"the progress has no box that starts with `"+planDocumentation+"`, so nothing says that the documents are read again before the work is finished, and `docs` is left describing what the code was",
				"add a milestone that reads every page of docs the work touched, and a box `- [ ] "+planDocumentation+": every page of docs that the work touches says what is now true.` ("+plansTemplate+")")
		}

		boxes, unchecked := 0, 0
		for _, section := range []planSection{progress, docs} {
			for _, line := range section.body {
				match := planBox.FindStringSubmatch(line.text)
				if match == nil {
					continue
				}

				boxes++
				switch {
				case match[1] == " ":
					unchecked++
				case section.name == planProgress && !startsWithDate(match[2]):
					add("progress-undated", file,
						fmt.Sprintf("line %d checks a box off without the date it was finished", line.number),
						"start the text of the box with the date: `- [x] YYYY-MM-DD: what was done.`")
				}
			}
		}

		if boxes > 0 && unchecked == 0 && hasBoxes(progress) && hasBoxes(docs) {
			add("active-plan-finished", file,
				fmt.Sprintf("every box of the progress (line %d) and of where it went in docs (line %d) is checked, so the work is finished, and the plan is still in active/", progress.line, docs.line),
				"`git rm` the plan, and delete its line in goals.md or debt.md, in the same commit, once docs describes the work ("+plansReadme+", under finishing a plan)")
		}
	}

	return findings
}

// hasBoxes reports whether a section has a checkbox in it, checked or not.
func hasBoxes(s planSection) bool {
	return slices.ContainsFunc(s.body, func(l planLine) bool { return planBox.MatchString(l.text) })
}

// missingSections says which headings of the template a plan lacks or has out of order. A
// plan may have headings of its own between them.
func missingSections(template, plan []planSection) []string {
	var problems []string

	next, previous := 0, ""
	for _, want := range template {
		at := -1
		for i := next; i < len(plan); i++ {
			if plan[i].name == want.name {
				at = i
				break
			}
		}

		after := "first"
		if previous != "" {
			after = "after `## " + previous + "`"
		}
		previous = want.name

		if at >= 0 {
			next = at + 1
			continue
		}

		if misplaced, ok := findSection(plan, want.name); ok {
			problems = append(problems, fmt.Sprintf("line %d has `## %s` out of order; the template has it %s", misplaced.line, want.name, after))
		} else {
			problems = append(problems, fmt.Sprintf("the plan has no `## %s` section, which the template has %s", want.name, after))
		}
	}

	return problems
}

// startsWithDate reports whether text begins with a date that exists. Parsing a date does not
// read the clock.
func startsWithDate(text string) bool {
	match := planBoxDate.FindStringSubmatch(text)
	if match == nil {
		return false
	}

	_, err := time.Parse("2006-01-02", match[1])
	return err == nil
}

// planLink is a link from goals.md or debt.md to a file in active/ or in the completed/ that
// no longer exists.
type planLink struct {
	file   string
	line   int
	target string
}

// planLinks returns the links of goals.md and debt.md to where plans are kept, in the order
// they are written. A link to anything else is not one to a plan, and is not read here.
func planLinks(repo *Repo) []planLink {
	var links []planLink
	for _, file := range []string{plansGoals, plansDebt} {
		// Not planSections, which drops what is above the first heading: a link there is
		// one too.
		fenced := false
		for i, line := range strings.Split(repo.Read(file), "\n") {
			if planFence.MatchString(line) {
				fenced = !fenced
			}
			if fenced {
				continue
			}

			if planHeading.MatchString(line) {
				continue
			}

			for _, match := range planLinkedDoc.FindAllStringSubmatch(line, -1) {
				if strings.Contains(match[1], "://") {
					continue
				}

				target := path.Join(plansDir, match[1])
				if dir := path.Dir(target); dir != plansActive && dir != plansCompleted {
					continue
				}

				links = append(links, planLink{file: file, line: i + 1, target: target})
			}
		}
	}

	return links
}

// isDocumentationBox reports whether the text of a box of progress is the one for reading
// the documents again: it starts with the word, after the date a checked box starts with.
func isDocumentationBox(text string) bool {
	text = strings.TrimSpace(text)
	if loc := planBoxDate.FindStringIndex(text); loc != nil {
		text = strings.TrimSpace(strings.TrimLeft(text[loc[1]:], ": "))
	}

	return strings.HasPrefix(text, planDocumentation)
}
