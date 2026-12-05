# The name of the plan: what will be true when it is done

For: the feature in [goals.md](../goals.md) or the item in [debt.md](../debt.md) this
serves, by name. That line links to this plan. If the work was only asked for, add a line
for it there first, and say here who asked.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

What someone can do when this is finished that they cannot do now, and how they would see
it: in the game, in the simulator's output, or in a test. Two or three sentences. A plan
whose goal is only a change to the code ("add a component") has not said what it is for.

## Context

What someone who has never seen this part of the code needs in order to start: the packages
and files involved, by path, how they behave today, and the topic documents to read. Link
to the documents and do not repeat them. Define any word that is this plan's own.

## Plan of work

The milestones, in order. Each is a paragraph: what is changed and where, and what can be
checked when it is done. A milestone leaves `./scripts/check.sh` passing and is small
enough to be a commit or a few.

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so
the commit that finishes a milestone also changes every page of `docs` that the milestone
makes untrue, and a page is not left to say what the code no longer does until the end. What
a page says of work that is not built yet is nothing: it is written when the work lands.

1. **The first milestone.** ...
2. **The second.** ...
3. **Bring the documentation up to date.** Read every page named under *Where it went in
   docs*, and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what
   this work touched (a name, a path, a command, a number), and make each say what is now
   true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold
   paths, links, and the reference pages; the rest is read.

## Validation

How the whole is shown to work, as something to run and what to expect of it: a test and
what it holds, a simulator run and the lines that should change or stay the same, or what to
do in the game and what should happen. Say also what must not change (the mesh hashes, the
`-random` runs, the frame time).

## Progress

One line per milestone, checked off with the date by the commit that finishes it. A session
that stops partway adds a line below the milestone saying what is done and what is left.
A milestone that is dropped is checked off with the date and says that it was dropped.

- [ ] The first milestone.
- [ ] The second.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

What was decided that the plan did not already say, and why, newest last.

- YYYY-MM-DD: what was decided. Why, and what else was considered.

## Discoveries

What turned out to be true of the code that the plan did not expect, with what showed it.

- YYYY-MM-DD: what was found. What showed it.

## Where it went in docs

Filled in as the work lands, and finished with it. One box for each page of `docs/` that the
work changes, with what went into it, as a statement of how things are. A fact that is
history (what was tried, who asked, what the code used to be) has no box: it is dropped.
When every box here and every box of the progress is checked, delete this plan.

- [ ] `docs/explanation/<page>.md`: how it works, and why it is that way.
- [ ] `docs/reference/<page>.md`: what a reader looks up.
