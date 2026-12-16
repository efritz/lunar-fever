# Plans

**This directory is project management, and it is not documentation.** `docs/` describes the
repository as it is now, and never holds a plan, progress, history, or an intention. This
directory, outside of `docs/`, holds what is wanted (the goals and the debt) and the work in
flight (a plan for each), and it is expected to go stale and to be short-lived: nothing here
describes the code, and nobody should have to read it to learn how the code works. **When
work finishes, what it taught moves into `docs/` as a statement of how things are, and the
plan is deleted.** Git keeps what it said.

Read this before starting work that will take more than one session, before picking up work
someone else began, and when asked what is planned or what state something is in.

| File                         | What it holds                                                       |
| ---------------------------- | ------------------------------------------------------------------- |
| [goals.md](./goals.md)       | What the game is, what it is to become, the features wanted, and the order the active plans are built in. |
| [debt.md](./debt.md)         | What is known to be unfinished or wrong in what is already there.   |
| [template.md](./template.md) | The shape of a plan. Copy it to start one.                          |
| `active/`                    | One file per piece of work in flight. Made with the first plan put in it. |

## What gets a plan

- **Work that will not fit in one session, or that someone else may have to finish, gets a
  plan.** A feature from [goals.md](./goals.md) nearly always does. So does a refactor that
  crosses packages, and anything the owner asks to have planned.
- A fix, a rename, or a change of a few commits does not. Its commit message is its record.
- **A plan is written when the work starts, unless the owner asks for it ahead.** A plan names
  files and functions, and one written ahead describes code that moves before anyone reads it.
  Until then the work is a line in [goals.md](./goals.md) or [debt.md](./debt.md), which may
  carry a sentence or two of what is wanted.
- **A plan written ahead is a draft, says so at its top, and is kept up to date** (the owner,
  2026-12-07). It lives in `active/` like any other. When work lands that a draft names (a file,
  a function, a plan it waits on), the commit that lands it changes the draft to match, and a
  draft is read against the code again before its first milestone.

## The states

| State  | Where it is                       | It moves on when                                                            |
| ------ | --------------------------------- | --------------------------------------------------------------------------- |
| wanted | a line in `goals.md` or `debt.md` | someone starts it, and writes its plan                                      |
| active | a file in `active/`               | the work is finished, what it taught is in `docs/`, and the plan is deleted |

**There is no done state.** Finished work is not listed anywhere here: `docs/` describes what is
built, git keeps what was, and a list of finished work beside what is wanted reads as more to
build. There is no `completed/`, and no `## Done` in `goals.md` or `debt.md`. A plan that is put
down for something else stays in `active/`: its progress says where it stopped. One that is
given up is deleted with the decisions that still constrain the code written into `docs/` and
the rest dropped, and its line is deleted, or moved to the not-wanted list of `goals.md` with
the reason, if it should not be proposed again.

## Starting a plan

1. Copy [template.md](./template.md) to `active/<name>.md`, named for what will be true when
   it is done, in lower case with hyphens: `rooms-empty-through-open-doors.md`.
2. Fill in everything but where it went in docs. Read the pages of
   [docs](../docs/README.md) that the work touches first, and link to them instead of
   repeating them.
3. Link the line in `goals.md` or `debt.md` to the plan, in the same commit. If the work
   has no line in either, because it was only asked for, add the line first.

## While the work goes on

**The plan is where progress and decisions are written down, as they happen.** Whoever
reads it next has the repository and the plan and nothing else: not the conversation, and
not what the last session had in mind.

- **Progress is updated in the commit that does the work.** A milestone is checked off, with
  the date, by the commit that finishes it.
- **The documents are updated in that commit too.** `docs` describes the code as it is after
  every commit, never what is planned, so a milestone changes each page it makes untrue
  where it lands, and the last milestone of every plan is a read of all of them
  ([template.md](./template.md)). A plan has a box of progress that starts with
  `Documentation`, and `harness-lint` reports one without.
- **A session that stops partway says so before it ends**: what of the milestone is done,
  what is left, and anything half-made in the tree. This is the line the next session
  starts from.
- **A decision that was not in the plan goes in the decisions**, with why, and the plan of
  work is changed to match. The plan always reads as what is now intended.
- **Something learned about the code goes in the discoveries**, with what showed it: a test,
  a number from the simulator, a line of a file. If it is true of the code and not only of
  this work, it also goes in the page of `docs/` that describes that part, in the commit that
  learns it.
- Friction with the harness still goes in the struggle log
  (`.agents/struggle-log/README.md`), not here.

## Finishing a plan

All of this is one commit, the one that finishes the work.

1. Every milestone is checked off, or dropped with a decision that says why. A dropped
   milestone is checked off too, with the date, and its line says that it was dropped:
   `- [x] 2026-11-30: Dropped: the second.`
2. What the validation section asks for has been done, and `./scripts/check.sh` passes.
3. **What the plan established goes into `docs/`**, and the plan lists where under
   `## Where it went in docs`, a box for each page, checked off when it is there:
   - how the thing works, as a statement of how it is, in the explanation or reference page
     of that part;
   - why it is that way, and what it was chosen over, in the `Decisions` section that ends
     the explanation page;
   - the measured numbers the documents cite, in the page that cites them.

   Verify each statement against the code before it is written. Progress, what was tried,
   who asked when, and what the work used to be are history, and are dropped: they are in git.
   The page says "is", and never "was changed from", "used to", or "not done yet"
   ([how to write a document](../docs/how-to/write-a-document.md#where-a-fact-goes)).
4. What is left over is a line in [debt.md](./debt.md), or a feature in
   [goals.md](./goals.md), with no link to the plan.
5. The line of the feature or item is deleted. If the feature is something a player can do,
   the summary of the game at the top of `goals.md` says so in a few words, linking the page
   of `docs/` that describes it.
6. `git rm` the plan.

## What is checked

`./scripts/harness-lint.sh --check plans` holds the following, and `./scripts/check.sh`
runs it. Each finding says what to change (`dev/harness-lint/README.md`).

- A Markdown file here is one of the four at the root or is directly in `active/`. A file in
  `completed/` is reported: a finished plan is not kept.
- A plan has the headings of [template.md](./template.md), in order. It may have others
  between them. A section with nothing in it yet keeps its heading.
- A plan in `active/` is linked from `goals.md` or `debt.md`.
- A link from `goals.md` or `debt.md` into `active/` names a plan that is there, so a plan
  deleted without its line is reported.
- Neither `goals.md` nor `debt.md` has a `## Done` section: a line whose work is finished is
  deleted.
- A plan whose boxes of progress and of where it went in docs are all checked is finished,
  and is reported until it is deleted.
- A checked box of progress starts with its date: `- [x] 2026-11-30: The convention.`
- A plan has a box of progress that starts with `Documentation`, for the milestone that reads
  every page the work touched again.

## Where this comes from

The layout follows two pieces by OpenAI: "Harness engineering: leveraging Codex in an
agent-first world", which keeps active plans and a tracker of technical debt in the
repository, and the Cookbook article "Using PLANS.md for multi-hour problem solving", whose
plans are living documents with progress, discoveries, and a decision log. It differs from
them in three ways. Wanted work is a line in the goals or the debt, and a plan is written
when the work starts, because the code moves daily and a plan written ahead is wrong before
it is read. A plan links to the pages of `docs/` and does not repeat them, since they are
held to the tree by lint and a plan that restated them would be a second copy to go stale.
And a finished plan is deleted after its lasting knowledge is merged into `docs/`, so the
description of the code is in one place and is never spread over records that nobody keeps
true.
