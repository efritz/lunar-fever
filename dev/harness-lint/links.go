package main

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	// docLink is a Markdown link, with its target split at the first #. A target with a
	// space in it is not one a renderer follows, and is left alone.
	docLink    = regexp.MustCompile(`\]\(([^)#\s]*)(#[^)\s]*)?\)`)
	docHeading = regexp.MustCompile(`(?m)^#{1,6} +(\S.*?) *$`)
	linkScheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
)

// runDocLinks checks that a link from one Markdown file to another file of the repository
// leads somewhere: the file exists, and if the link names a heading, the file has it. A
// renderer shows such a link as it shows any other, so a heading that is renamed breaks
// every link to it without anything failing. Links to somewhere else (https, mailto) are
// not followed, and neither is anything inside code.
//
// The same two kinds of file as in runDocPaths are not read, as each is a record that is not
// corrected afterward. A link into one of them is still checked. The template of a plan is
// read as the plan it will be copied to, since its links are written from there.
func runDocLinks(repo *Repo) []Finding {
	anchors := map[string][]string{}
	anchorsOf := func(file string) []string {
		if _, ok := anchors[file]; !ok {
			anchors[file] = headingAnchors(repo.Read(file))
		}

		return anchors[file]
	}

	var findings []Finding
	for _, file := range repo.Files("", ".md") {
		if strings.HasPrefix(file, struggleLogDir+"/") && path.Base(file) != "README.md" {
			continue
		}
		if strings.HasPrefix(file, plansCompleted+"/") {
			continue
		}

		dir := path.Dir(file)
		if file == plansTemplate {
			dir = plansActive
		}

		text := inlineCode.ReplaceAllString(codeFence.ReplaceAllString(repo.Read(file), ""), "")

		var seen []string
		for _, link := range docLink.FindAllStringSubmatch(text, -1) {
			written := link[1] + link[2]
			if written == "" || linkScheme.MatchString(link[1]) || slices.Contains(seen, written) {
				continue
			}
			seen = append(seen, written)

			target := file
			if link[1] != "" {
				target = path.Join(dir, link[1])
			}

			if !repo.Exists(target) {
				findings = append(findings, Finding{
					Check:   "doc-links",
					Code:    "link-target-missing",
					Path:    file,
					Problem: fmt.Sprintf("the link (%s) leads to %s, which does not exist", written, target),
					Fix:     "correct the path, which is read from the directory of this file, or remove the link",
				})

				continue
			}

			anchor := strings.TrimPrefix(link[2], "#")
			if anchor == "" || !strings.HasSuffix(target, ".md") || slices.Contains(anchorsOf(target), anchor) {
				continue
			}

			findings = append(findings, Finding{
				Check:   "doc-links",
				Code:    "link-heading-missing",
				Path:    file,
				Problem: fmt.Sprintf("the link (%s) names a heading that %s does not have", written, target),
				Fix:     "name a heading that is there, in lower case with hyphens for spaces and no punctuation, or link the file alone; its headings are: " + strings.Join(anchorsOf(target), ", "),
			})
		}
	}

	return findings
}

// headingAnchors returns what a link names each heading of a Markdown text by, as GitHub
// works it out: in lower case, without anything but letters, digits, hyphens, underscores,
// and spaces, and with a hyphen for each space. The second heading of the same text is
// given -1, the third -2.
func headingAnchors(text string) []string {
	var anchors []string
	count := map[string]int{}

	for _, heading := range docHeading.FindAllStringSubmatch(codeFence.ReplaceAllString(text, ""), -1) {
		anchor := strings.Map(func(r rune) rune {
			switch {
			case r == ' ':
				return '-'
			case r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r > 127:
				return r
			default:
				return -1
			}
		}, strings.ToLower(heading[1]))

		if n := count[anchor]; n > 0 {
			anchors = append(anchors, fmt.Sprintf("%s-%d", anchor, n))
		} else {
			anchors = append(anchors, anchor)
		}
		count[anchor]++
	}

	return anchors
}
