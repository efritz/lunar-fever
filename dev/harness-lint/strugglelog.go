package main

import (
	"fmt"
	"io"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The struggle-log check keeps entries in the shape that makes repetition visible: one short
// line in a file named for the time it was written. A long entry is an incident report, and
// no two incident reports read alike, so the friction they share is never noticed.
const (
	struggleLogDir    = ".agents/struggle-log"
	struggleLogReadme = struggleLogDir + "/README.md"
	maxStruggleChars  = 300
)

// epochName matches the output of `date +%s`: ten digits covers 2001 through 2286.
var epochName = regexp.MustCompile(`^\d{10}$`)

// reportMarkers are shapes that mean an entry has become a report or has settled on a remedy.
var reportMarkers = []struct{ marker, kind string }{
	{"http://", "a link"},
	{"https://", "a link"},
	{"Fix:", "a prescribed remedy"},
	{"Lesson:", "an essay"},
	{"Summary:", "a report"},
}

func struggleEntries(repo *Repo) []string {
	var entries []string
	for _, file := range repo.Files(struggleLogDir, "") {
		if name := path.Base(file); name != "README.md" && name != ".gitkeep" {
			entries = append(entries, file)
		}
	}

	return entries
}

func runStruggleLog(repo *Repo) []Finding {
	var findings []Finding
	add := func(code, file, problem, fix string) {
		findings = append(findings, Finding{Check: "struggle-log", Code: code, Path: file, Problem: problem, Fix: fix})
	}

	for _, file := range struggleEntries(repo) {
		if !epochName.MatchString(path.Base(file)) || path.Dir(file) != struggleLogDir {
			add("name-is-not-a-time", file,
				"the file is not named for a unix time, so the entry has no place in the order of the log",
				"rename it to the output of `date +%s`, with no extension, directly in "+struggleLogDir)
		}

		body := strings.TrimRight(repo.Read(file), "\n")
		switch {
		case strings.TrimSpace(body) == "":
			add("empty", file, "the entry is empty", "write one line saying what got in the way, or delete the file")
		case strings.Contains(body, "\n"):
			add("more-than-one-line", file,
				"the entry has more than one line; entries are compared with each other, and reports do not compare",
				"cut it down to one line that names the friction; put the rest where a fix would go ("+struggleLogReadme+")")
		case len([]rune(body)) > maxStruggleChars:
			add("too-long", file,
				fmt.Sprintf("the entry is %d characters; the limit is %d", len([]rune(body)), maxStruggleChars),
				"name the friction in one or two clauses and drop the account of what happened")
		}

		for _, m := range reportMarkers {
			if strings.Contains(body, m.marker) {
				add("reads-as-a-report", file,
					fmt.Sprintf("the entry holds %s (%q); an entry records that something got in the way and not what to do about it", m.kind, m.marker),
					"remove it; the fix is designed once the friction has come up more than once")
				break
			}
		}
	}

	return findings
}

// dumpStruggleLog prints the entries newest first, each with the date its name stands for.
func dumpStruggleLog(repo *Repo, w io.Writer) error {
	entries := struggleEntries(repo)
	slices.Reverse(entries)

	for _, file := range entries {
		date := "????-??-??"
		if seconds, err := strconv.ParseInt(path.Base(file), 10, 64); err == nil && epochName.MatchString(path.Base(file)) {
			date = time.Unix(seconds, 0).UTC().Format("2006-01-02")
		}

		body := strings.Join(strings.Fields(repo.Read(file)), " ")
		if _, err := fmt.Fprintf(w, "%s  %s\n", date, body); err != nil {
			return err
		}
	}

	return nil
}
