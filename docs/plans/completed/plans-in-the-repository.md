# Goals, plans, and debt are kept in the repository

For: the owner, who asked that the goals and progress of features live in the repository,
after the way OpenAI has described doing it.

This plan was written with the work and not before it, since the work was one session. It
is here as the record of what was decided, and as a plan filled in.

## Goal

An agent handed a feature can find, from the repository alone, what the game is trying to
become, what is wanted, what is in flight and how far it got, and what was finished and
why it was done the way it was. An agent that stops partway leaves the next one able to go
on from a file.

## Context

- `AGENTS.md` is loaded into every session, is capped at 6000 bytes, and points to topic
  documents under `docs`, which [../../README.md](../../README.md) lists with when to read
  each.
- `dev/harness-lint` checks the documents. Its `doc-paths` check holds that a path quoted
  in backticks in any Markdown file exists.
- The work is done by one owner and their agents, in small commits straight to `main`.
  There are no pull requests and no issue tracker.
- The two sources are named in [../README.md](../README.md), under where this comes from.

## Plan of work

1. **The convention.** [../README.md](../README.md) says what gets a plan, the states, and
   what is written down when. [../template.md](../template.md) is the shape of one.
2. **The goals and the debt.** [../goals.md](../goals.md) and [../debt.md](../debt.md),
   seeded with what the README, the documents, the `TODO`s, and the history show, each
   item marked as stated or inferred.
3. **A check, proposed.** What `harness-lint` could hold of this directory, described and
   not built: `dev/harness-lint` was another session's to change.

## Validation

`./scripts/check.sh --short` passes with the directory in place, which holds every path
the new documents quote. Nothing else can be run: the rest is whether the next plan is
resumed from its file.

## Progress

- [x] 2026-11-30: The convention and the template.
- [x] 2026-11-30: The goals and the debt, seeded.
- [x] 2026-11-30: A check, proposed below.

## Decisions

- 2026-11-30: Plans live in `docs/plans`, with `active/` and `completed/` beneath it and
  the debt beside them. This is the layout of the harness engineering piece
  (`exec-plans/active`, `exec-plans/completed`, `tech-debt-tracker.md`) under a plainer
  name. The state of a plan is the directory it is in, so listing a directory answers what
  is in flight, and a check can hold it.
- 2026-11-30: There is no directory of proposed plans. Wanted work is a line in the goals
  or the debt, and a plan is written when the work starts. A plan names files and
  functions, and this code moves daily: one written ahead would be wrong before it was
  read. The sources do not say where unstarted work is kept.
- 2026-11-30: The template has eight sections where the Cookbook's has fourteen. Kept: the
  purpose, the context, the plan of work as milestones that can each be checked, the
  validation, and the four living sections (progress, discoveries, decisions, outcome).
  Folded into the plan of work, or dropped: concrete steps with transcripts, idempotence
  and recovery, artifacts, and interfaces. Those serve a run of many hours with nobody
  watching. Here a milestone is a commit or a few and `./scripts/check.sh` says whether it
  held.
- 2026-11-30: A plan links to the topic documents and does not repeat them. The Cookbook
  asks that a plan be wholly self-contained and cite no other document. Here the documents
  are checked in and held to the tree by lint, and a plan that restated them would be a
  second copy to go stale. What is kept of the rule: nothing a plan needs may live only in
  a conversation.
- 2026-11-30: Progress is updated in the commit that does the work. Neither source says
  when. `AGENTS.md` already asks that a document change in the commit that changes what it
  describes, and this is the same rule.
- 2026-11-30: A completed plan is a record and the topic documents stay the description of
  the code. Without this, the way a feature works would be spread over plans that nobody
  keeps true.
- 2026-11-30: Left out of the harness engineering layout: product specs, design documents,
  a quality score per domain, and generated references. The game has one owner and the
  topic documents already do the work of the design documents.
- 2026-11-30: Plans are named for what they make true, with no number or date in the name.
  Sessions work at once in separate trees and would take the same number. Git has the dates.

## Discoveries

- 2026-11-30: `AGENTS.md` is 5958 bytes of its 6000, so a pointer to this directory does
  not fit without cutting something. `wc -c AGENTS.md`. The same was found for another
  document in the struggle log.
- 2026-11-30: A directory with no file in it is not in git, and `doc-paths` reports a
  quoted path that names nothing. So `active/` is named only relative to this directory,
  which the check does not read, until the first plan is in it.
- 2026-11-30: The repository states almost no intended features. There are two in
  [../../rooms.md](../../rooms.md) and a list of what releases lack in
  [../../releases.md](../../releases.md). The README says what the game is in one line.
  The goals are short because of it.

## Outcome

The directory is in place and seeded. What it is for cannot be shown until a feature is
planned and picked up by a second session.

Left over, each in [../debt.md](../debt.md) or for the owner:

- `AGENTS.md` and [../../README.md](../../README.md) do not point here yet. They were not
  this session's to edit.
- What the game is to become is unwritten in [../goals.md](../goals.md).
- The check, proposed. A `plans` check in `dev/harness-lint` that reads `docs/plans`:
  - `plan-outside-state`: a Markdown file under `docs/plans` that is not one of the four
    at its root is in `active/` or `completed/`.
  - `section-missing`: a plan has the eight headings of the template, in order.
  - `active-plan-finished`: a plan in `active/` does not have both every box of its
    progress checked and an outcome that is filled in. It is finished and wants moving.
  - `completed-plan-unfinished`: a plan in `completed/` has no unchecked box and its
    outcome is not empty or the template's text.
  - `plan-not-linked`: a plan in `active/` is linked from `goals.md` or `debt.md`.
  - `progress-undated`: a checked box of the progress begins with a date.

  And `doc-paths` would skip `docs/plans/completed`, so that a completed plan need never
  be edited for a file that moved after it.
