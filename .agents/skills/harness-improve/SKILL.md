---
name: harness-improve
description: Turn recurring friction into a guardrail for Lunar Fever by reading the struggle log, grouping entries that describe the same problem, and fixing each group with the cheapest thing that prevents it (a script, a linter, a harness-lint check, a document, a skill). Use when asked to review or consolidate the struggle log, when the same mistake or confusion has come up again, when changing AGENTS.md, docs, scripts, linters, or skills, or when asked to improve the agent setup of this repository.
---

# Skill: improve the harness

The harness is everything that tells an agent how to work here and checks that it did:
`AGENTS.md`, `docs`, `scripts`, `dev/linters`, `dev/harness-lint`, the skills, and the
struggle log. It is changed for a reason that has been seen, and not on a hunch about what
might help.

## 1. Read the evidence

```bash
./scripts/harness-lint.sh struggle-log
```

Each entry is printed with its name, and under it the line of `.agents/struggle-log/handled`
that says what answers it. Entries with nothing under them are open. A new entry that repeats
a handled one means that fix did not work.

Group entries that describe the same friction, whatever words they use. Then look for
evidence the log does not hold: `git log` for fixes of the same kind made twice, and
`//nolint` comments whose reasons repeat (a linter that is wrong the same way in several
places).

Act on a group of **two or more**, or on a single entry whose cost was high and whose cause
is certain. Leave the rest. One entry does not show what the fix should be, and a harness
that grows a rule for every slip stops being read.

## 2. Pick the fix that makes the mistake impossible, then the next best

In order. Stop at the first that works:

1. **Remove the cause.** A script that needed a flag passes it itself. A function that was
   easy to call wrongly is given a signature that cannot be.
2. **Make it fail loudly and early.** A layer rule, a custom linter (`add-a-linter` skill),
   a harness-lint check, a test. The message says how to fix it.
3. **Put the knowledge where the work happens.** An error message, a comment at the site, a
   script's usage text.
4. **A skill**, when it is a procedure with several steps that only some tasks need.
5. **A document under `docs`**, when it is knowledge about one area.
6. **A line in `AGENTS.md`**, only when every task needs it. It is capped at 6000 bytes
   because all of it is loaded every session, so a line added usually means a line moved
   out. Prose that asks for care is the weakest guardrail there is: it is read once and
   forgotten under load.

Prefer changing something that exists over adding something. Two documents that say nearly
the same thing are worse than one.

## 3. Make the change

Rules for each kind of change:

- **`AGENTS.md`**: one line per rule, the rule first in bold, then the reason or the tool
  that holds it. Name the linter or script that enforces a rule next to it.
- **`docs`**: say at the top when to read it, and add a row to `docs/README.md` (`docs-index`
  fails without it). Add a line to `AGENTS.md` only if every task needs the pointer. Quote repository paths from the root in backticks so that `doc-paths`
  checks them.
- **Scripts**: a header comment with purpose, usage, and exit codes. Exit 0 for clean, 1 for
  found something, 2 for could not run, and never 0 when a step was skipped.
- **A skill**: a directory under `.agents/skills` (what an agent reads is kept under
  `.agents`, and `.claude/skills` is a symlink to it) with a `SKILL.md` whose frontmatter has
  the directory's name and a description that says what it does and when to use it, written
  with the words someone asking for it would use. Add a line to the skills list in
  `AGENTS.md`. In the Claude sandbox a shell command cannot write under `.agents/skills`;
  the Edit and Write tools can. Keep it to the procedure and the judgment, and link to the reference.
- **A harness-lint check**: `dev/harness-lint/README.md`.

## 4. Check that it would have worked

Take the entries that prompted the change and ask, for each: starting from nothing, would an
agent now be stopped or told before losing the time? If the answer rests on the agent
reading a paragraph, pick a stronger fix from the list.

Then `./scripts/check.sh`.

## 5. Leave the log alone

Do not delete or edit the entries that were acted on. If the same friction shows up again
after the fix, the new entry next to the old ones is how that gets noticed, and it means the
fix did not work.

In the commit that makes the fix, add a line to `.agents/struggle-log/handled` for each entry
it answers: the entry's name, then the check, script, or document that now prevents it. Say
in the commit message what friction the change answers.
