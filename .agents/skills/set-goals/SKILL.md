---
name: set-goals
description: Turn something wanted for Lunar Fever into the right line of plans (a feature in goals.md, an item in debt.md, or an entry under Not wanted for now), marked with where it came from, decided by the owner, and without duplicating a line that is already there. Use when asked to set, add, propose, review, reorder, or strike goals, when asked what should be worked on next or what the roadmap is, after harvesting player feedback, and when a plan finishes with work left over.
---

# Skill: set the goals

`plans/goals.md` says what the game is, what it is to become, and the features wanted.
`plans/debt.md` lists what is unfinished or wrong in what is built. This skill is how
a line gets onto either, and `plans/README.md` is how a line then becomes a plan. `plans` is
project management outside of `docs`: what is wanted goes there, and `docs` describes only
what is.

**The owner decides what is on the goals page.** An agent gathers, proposes, and writes
down what was decided, with its reason. It does not decide what the game is to become.

## 1. Gather what is being asked for

A goal comes from one of four places, and its line says which:

| Mark       | It comes from                                         | Before the owner decides, it is |
| ---------- | ----------------------------------------------------- | ------------------------------- |
| *stated*   | the owner, in this session or in a document, with where and when | already decided       |
| *reported* | players, in feedback (`harvest-feedback`), with how many reported it | a question to the owner |
| *inferred* | a gap in the code or a document: a `TODO`, a limit a page admits to, an empty panel | a question to the owner |
| left over  | a plan that finished with work left                   | debt, which needs no decision   |

For feedback, run `harvest-feedback` first. It consolidates what says the same thing, so
that a count of reports means something.

## 2. Find where it already is

Read all of `plans/goals.md` and the section of `plans/debt.md` for the area, and search
both, the plans in flight, and the page of `docs` for that part for the words of the thing.

- **Already wanted:** add nothing. If players reported it, add the count to its line
  (`reported by 3, 2026-12-01`), which is what the owner weighs it by.
- **Under "Not wanted for now":** it was put aside for a reason that is written there. Do
  not propose it again unless the reason no longer holds, and then say what changed.
- **Done:** if it is still being asked for, what was built did not answer it. That is
  debt, with the reports as its evidence, and not a new feature.

## 3. Say what it is

- **A feature** is something the game does not do. It goes in `goals.md`.
- **Debt** is something built that is wrong, unfinished, or untried. It goes in `debt.md`,
  as one line that says what is wrong and where it is written down, and the topic document
  may say it too, as a present fact where the rule is stated
  (`docs/how-to/write-a-document.md`, under where a fact goes).
- **Neither:** friction with the harness goes in the struggle log, and a question about
  how something works is answered from the topic document.

Write a feature as what will be true, in bold, and then what is there today and what is
missing, naming the file that shows the gap. Keep to what was asked. A sentence or two is
enough: how it will be built belongs in its plan, which is written when the work starts
and not before.

```markdown
- **Doors open as fast as a scientist walks.** *Reported* by 3 players, 2026-12-01: a
  door takes longer to open than it does to reach, so a body running from a breach stops
  at it (`internal/game/world/door.go`).
```

## 4. Put the question to the owner

Bring everything that is not *stated* to the owner at once, as a short list, and ask of
each: keep it, strike it, or put it aside. For each, give what it is in a line, where it
came from and how many asked, what it would cost in rough terms, what it depends on, and
what you would do.

- Do not write a *reported* or *inferred* feature under "Features wanted" as though it
  were wanted. Until the owner answers it carries its mark, which is the question.
- Do not rank the page. "No order is meant" there. If asked what to do next, answer from
  what the objective needs first, what unblocks other features, and what players report
  most, and say that it is your reading.
- If the owner is not there to ask, write the proposals with their marks, say in your
  report that they are waiting, and change nothing else.

## 5. Write down what was decided

| The owner            | Then                                                                          |
| -------------------- | ----------------------------------------------------------------------------- |
| keeps it             | the line goes under "Features wanted", marked *stated*, with the date, and what it was reported or inferred from |
| strikes it           | the line is removed. The commit message is its record                         |
| puts it aside        | it goes under "Not wanted for now", with the owner's reason and the date      |
| says what the game is to become | "What it is to become" is rewritten, in the owner's words, dated   |

- One commit for the page, with a message that says what was decided.
- Run `./scripts/harness-lint.sh`: a path in backticks must exist, and a plan must be
  linked from the page.
- If this came from feedback, go back to `harvest-feedback` and mark each entry with the
  line it became. Only then is it safe to clear.

## 6. When a goal is started

A goal becomes a plan when someone starts it, by the steps of `plans/README.md`: the
plan is copied from the template, and the line here links to it in the same commit. When
the work finishes, what the plan taught is merged into `docs` and the plan is deleted, in
one commit; the line moves to "Done", linking the page of `docs` that describes the work
(never the plan), and what is left over becomes debt with no link to the plan.

When the game comes to do something it did not, "What the game is" gains a bullet in the
commit that built it. That list is what can be done in the game today, and is not a place
for what is wanted.
