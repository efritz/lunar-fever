package main

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The plans check holds what docs/plans/README.md says of a plan and that nothing else
// reads: that the directory a plan is in is its state, and that a plan has the sections the
// next session resumes from. A finished plan left in active/ reads as work in flight, and a
// plan in completed/ with a box unchecked reads as a record of something that did not happen.
// A plan that was moved without its line leaves goals.md or debt.md pointing at nothing, and
// saying that work is wanted or in flight which is finished.
const (
	plansDir       = "docs/plans"
	plansActive    = plansDir + "/active"
	plansCompleted = plansDir + "/completed"
	plansReadme    = plansDir + "/README.md"
	plansTemplate  = plansDir + "/template.md"
	plansGoals     = plansDir + "/goals.md"
	plansDebt      = plansDir + "/debt.md"

	// The two sections the check reads into. They are looked up in the template like any
	// other heading, so renaming one there is reported and not silently ignored.
	planProgress = "Progress"
	planOutcome  = "Outcome"

	// The section of goals.md and of debt.md that lists what is finished.
	plansDone = "Done"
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

// prose returns the text of a section with its white space collapsed, so that an outcome
// that was only rewrapped still compares equal to the template's.
func (s planSection) prose() string {
	var words []string
	for _, line := range s.body {
		words = append(words, strings.Fields(line.text)...)
	}

	return strings.Join(words, " ")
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
		case path.Dir(file) == plansActive || path.Dir(file) == plansCompleted:
			plans = append(plans, file)
		default:
			add("plan-outside-state", file,
				"the file is neither one of the four documents at the root of "+plansDir+" nor directly in active/ or completed/, so no state can be read from where it is",
				"`git mv` it to "+plansActive+" if the work is in flight or to "+plansCompleted+" if it is finished; what is only wanted is a line in goals.md or debt.md ("+plansReadme+")")
		}
	}

	// Read before the plans are, since a link is dead whether or not any plan is left.
	links := planLinks(repo)
	for _, link := range links {
		if !slices.Contains(plans, link.target) {
			add("plan-link-dead", link.file,
				fmt.Sprintf("line %d links %s, and no plan is there", link.line, link.target),
				"if the plan was moved, link where it is now, and move the line to the done list if it went to completed/ ("+plansReadme+", under finishing a plan); if it was never written, take the link out")
		}
	}

	if len(plans) == 0 {
		return findings
	}

	template := planSections(repo.Read(plansTemplate))
	_, hasProgress := findSection(template, planProgress)
	templateOutcome, hasOutcome := findSection(template, planOutcome)
	if !hasProgress || !hasOutcome {
		add("template-unreadable", plansTemplate,
			"the template has no `## "+planProgress+"` or no `## "+planOutcome+"` section, and the sections a plan must have are read from it, so no plan was checked",
			"restore the headings, or if a section was renamed on purpose, rename planProgress or planOutcome in dev/harness-lint/plans.go to match")

		return findings
	}

	for _, file := range plans {
		sections := planSections(repo.Read(file))
		active := path.Dir(file) == plansActive

		for _, problem := range missingSections(template, sections) {
			add("section-missing", file, problem,
				"give the plan every `## ` heading of "+plansTemplate+", in the order they have there; a section with nothing to say yet keeps its heading")
		}

		linked := slices.ContainsFunc(links, func(l planLink) bool { return l.target == file })
		listed := slices.ContainsFunc(links, func(l planLink) bool { return l.target == file && l.done })

		if !active && !listed {
			name := path.Base(file)
			add("completed-plan-not-listed", file,
				"no line under `## "+plansDone+"` of goals.md or debt.md links the plan, so what it built still reads as wanted or in flight, or is not on either page",
				fmt.Sprintf("move the line of the feature in %s or the item in %s that it served to the done list there, linking `[completed/%s](./completed/%s)`", plansGoals, plansDebt, name, name))
		}

		if active && !linked {
			name := path.Base(file)
			add("plan-not-linked", file,
				"no line of goals.md or debt.md links the plan, so someone reading what is wanted cannot see that this is in flight",
				fmt.Sprintf("link it from the feature in %s or the item in %s that it serves: `[active/%s](./active/%s)`; if it serves neither, add the line first", plansGoals, plansDebt, name, name))
		}

		progress, hasProgress := findSection(sections, planProgress)
		outcome, hasOutcome := findSection(sections, planOutcome)
		if !hasProgress || !hasOutcome {
			// Already reported as a missing section, and the state cannot be read without both.
			continue
		}

		boxes, unchecked := 0, 0
		for _, line := range progress.body {
			match := planBox.FindStringSubmatch(line.text)
			if match == nil {
				continue
			}

			boxes++
			switch {
			case match[1] == " ":
				unchecked++
				if !active {
					add("completed-plan-unfinished", file,
						fmt.Sprintf("line %d is an unchecked box of the progress, and the plan is in completed/", line.number),
						"if the milestone was done or dropped, check it off with the date (a dropped one says so and a decision says why); if work is left, `git mv` the plan back to "+plansActive)
				}
			case !startsWithDate(match[2]):
				add("progress-undated", file,
					fmt.Sprintf("line %d checks a box off without the date it was finished", line.number),
					"start the text of the box with the date: `- [x] YYYY-MM-DD: what was done.`")
			}
		}

		prose := outcome.prose()
		filled := prose != "" && prose != templateOutcome.prose()

		switch {
		case active && boxes > 0 && unchecked == 0 && filled:
			add("active-plan-finished", file,
				fmt.Sprintf("every box of the progress is checked and the outcome (line %d) is written, so the plan is finished, and it is still in active/", outcome.line),
				"`git mv` it to "+plansCompleted+" and move its line in goals.md or debt.md to the done list there, in the same commit ("+plansReadme+", under finishing a plan)")
		case !active && !filled:
			add("completed-plan-unfinished", file,
				fmt.Sprintf("the outcome (line %d) is empty or is still the text of the template, and the plan is in completed/", outcome.line),
				"write what was built, what was left out and where that is recorded, and what was learned; a plan that was given up says so and why")
		}
	}

	return findings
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

// planLink is a link from goals.md or debt.md to a file in active/ or completed/.
type planLink struct {
	file   string
	line   int
	target string

	// done is true if the link is under the heading of what is finished.
	done bool
}

// planLinks returns the links of goals.md and debt.md to where plans are kept, in the order
// they are written. A link to anything else is not one to a plan, and is not read here.
func planLinks(repo *Repo) []planLink {
	var links []planLink
	for _, file := range []string{plansGoals, plansDebt} {
		// Not planSections, which drops what is above the first heading: a link there is
		// one too.
		section, fenced := "", false
		for i, line := range strings.Split(repo.Read(file), "\n") {
			if planFence.MatchString(line) {
				fenced = !fenced
			}
			if fenced {
				continue
			}

			if match := planHeading.FindStringSubmatch(line); match != nil {
				section = match[1]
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

				links = append(links, planLink{file: file, line: i + 1, target: target, done: section == plansDone})
			}
		}
	}

	return links
}
