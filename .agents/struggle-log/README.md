# Struggle log

A log of the moments where working in this repository was harder than it should have been:
a missing tool, a missing or wrong document, a check that should have caught something, a
convention that had to be worked out from the code.

The point is to notice repetition. One agent losing ten minutes to a linker flag is noise.
The third agent losing the same ten minutes is a hole in the harness, and without a record
each of them complains in a conversation that then ends. The `harness-improve` skill reads
this log and turns what recurs into a check, a script, a document, or a skill.

## When to add an entry

Before finishing a session in which you:

- lost three or more attempts to something the repository could have told you
- had to ask the user a question the repository could have answered
- learned a convention by reading code, and the next agent will have to do the same
- ran the wrong check, skipped one that was needed, or misread what a script reported
- worked out by hand a procedure with several steps that ought to be a skill
- got a finding from a linter or from harness-lint that was wrong, or that you could not
  act on from its message

Not for one-off slips such as a mistyped path, not for disagreements with a convention, and
not for bugs in the game.

## What an entry is

One file per entry, named for the unix time it was written (`date +%s`), with no extension.
One file each means two sessions never edit the same file, so the log never conflicts.

The file holds **one line of at most 300 characters** that says what got in the way, in
your own words. One clause is ideal. A second, after a semicolon, can say why it bit.

```bash
ts=$(date +%s)
printf '%s\n' 'go test of internal/game/client failed at link with Objective-C relocation errors; the external linking flag is only mentioned for go build' > .agents/struggle-log/"$ts"
git add .agents/struggle-log/"$ts"
```

Add the file by path, so that an entry another session is writing stays out of your commit.

`./scripts/harness-lint.sh --check struggle-log` enforces the shape:

| Rule                                          | Why                                                                                              |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| One line, at most 300 characters              | Entries are compared with each other. An account of what happened never reads like another one. |
| Named for a ten-digit unix time               | The name is the only date an entry has.                                                          |
| No links, `Fix:`, `Lesson:`, or `Summary:`    | Those mean the entry has become a report, or has settled on a remedy.                            |
| A line of `handled` names an entry, once      | The line is shown under its entry, and one that names nothing is shown nowhere.                  |

Do not say how to fix it. One occurrence rarely shows what the right fix is, and an entry
that names one gets read as a task. Say what happened; the fix is designed once the same
thing has come up again.

Do not delete entries, including ones whose cause has been fixed: the order of the log is
how recurrence after a fix is noticed.

## Reading it

`./scripts/harness-lint.sh struggle-log` prints every entry with its date and name, newest
first, and ends with how many are open. The `harness-improve` skill says what to do with
what it shows.

## What has been answered

Entries stay, so the file `handled` beside them records which ones something now prevents.
Each line is the name of an entry and then the check, script, or document that answers it:

```
1795985099 ./scripts/check.sh --staged checks the index in a scratch tree
```

The printed log shows that line under its entry. An entry with nothing under it is open. A
new entry that describes what a handled one did means the answer did not work: fix the
answer, and leave both entries and the line.

Only the session that made the fix adds the line, in the commit that makes it. Writing an
entry never touches `handled`, so the log still cannot conflict.
