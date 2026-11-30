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

	// struggleHandled is the ledger of the entries that something now answers. Entries are
	// never deleted, so without it every reading of the log sorts the answered from the open
	// again, and an entry that repeats one already answered does not stand out.
	struggleHandled  = struggleLogDir + "/handled"
	maxStruggleChars = 300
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
		if name := path.Base(file); name != "README.md" && name != ".gitkeep" && file != struggleHandled {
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

	_, ledger := handledEntries(repo)
	return append(findings, ledger...)
}

// handledLine is one line of the ledger: the name of an entry, then what answers it.
var handledLine = regexp.MustCompile(`^(\d{10})\s+(\S.*)$`)

// handledEntries reads the ledger: what answers each entry it names, and what is wrong with
// its lines. Blank lines and lines that start with # are skipped.
func handledEntries(repo *Repo) (map[string]string, []Finding) {
	handled := map[string]string{}

	var findings []Finding
	add := func(code, problem, fix string) {
		findings = append(findings, Finding{Check: "struggle-log", Code: code, Path: struggleHandled, Problem: problem, Fix: fix})
	}

	for i, line := range strings.Split(repo.Read(struggleHandled), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		match := handledLine.FindStringSubmatch(line)
		switch {
		case match == nil:
			add("handled-line-malformed",
				fmt.Sprintf("line %d is not the name of an entry followed by what answers it", i+1),
				"write `<unix time of the entry> <the check, script, or document that now prevents it>`")
		case !repo.Exists(path.Join(struggleLogDir, match[1])):
			add("handled-entry-missing",
				fmt.Sprintf("line %d names the entry %s, which is not in the log", i+1, match[1]),
				"correct the name; entries are never deleted, so a line whose entry is gone is a mistake")
		case handled[match[1]] != "":
			add("handled-twice",
				fmt.Sprintf("line %d names the entry %s, which an earlier line already answers", i+1, match[1]),
				"keep one line for the entry and say everything that answers it there")
		default:
			handled[match[1]] = match[2]
		}
	}

	return handled, findings
}

// dumpStruggleLog prints the entries newest first, each with its name, the date the name
// stands for, and what the ledger says answers it. The entries with nothing beneath them are
// the ones still open.
func dumpStruggleLog(repo *Repo, w io.Writer) error {
	entries := struggleEntries(repo)
	slices.Reverse(entries)
	handled, _ := handledEntries(repo)

	open := 0
	for _, file := range entries {
		name := path.Base(file)

		date := "????-??-??"
		if seconds, err := strconv.ParseInt(name, 10, 64); err == nil && epochName.MatchString(name) {
			date = time.Unix(seconds, 0).UTC().Format("2006-01-02")
		}

		body := strings.Join(strings.Fields(repo.Read(file)), " ")
		if _, err := fmt.Fprintf(w, "%s  %s  %s\n", date, name, body); err != nil {
			return err
		}

		answer, ok := handled[name]
		if !ok {
			open++
			continue
		}
		if _, err := fmt.Fprintf(w, "            handled: %s\n", answer); err != nil {
			return err
		}
	}

	_, err := fmt.Fprintf(w, "%d entries, %d open (not in %s)\n", len(entries), open, struggleHandled)
	return err
}
