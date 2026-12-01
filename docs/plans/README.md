# Plans

Where the goals of the game, the work wanted, the work in flight, and the work finished are
kept, beside the code they describe. Read this before starting work that will take more than
one session, before picking up work someone else began, and when asked what is planned or
what state something is in.

| File                         | What it holds                                                               |
| ---------------------------- | --------------------------------------------------------------------------- |
| [goals.md](./goals.md)       | What the game is, what it is to become, and the features wanted.            |
| [debt.md](./debt.md)         | What is known to be unfinished or wrong in what is already there.           |
| [template.md](./template.md) | The shape of a plan. Copy it to start one.                                  |
| `active/`                    | One file per piece of work in flight. Made with the first plan put in it.   |
| `completed/`                 | The plans of finished work, as they stood when it finished.                 |

## What gets a plan

- **Work that will not fit in one session, or that someone else may have to finish, gets a
  plan.** A feature from [goals.md](./goals.md) nearly always does. So does a refactor that
  crosses packages, and anything the owner asks to have planned.
- A fix, a rename, or a change of a few commits does not. Its commit message is its record.
- **A plan is written when the work starts, not before.** A plan names files and functions,
  and one written ahead describes code that has moved by the time anyone reads it. Until
  then the work is a line in [goals.md](./goals.md) or [debt.md](./debt.md), which may
  carry a sentence or two of what is wanted.

## The states

| State     | Where it is                             | It moves on when                                  |
| --------- | --------------------------------------- | ------------------------------------------------- |
| wanted    | a line in `goals.md` or `debt.md`       | someone starts it, and writes its plan            |
| active    | a file in `active/`                     | every milestone is done or dropped, and it is shown to work |
| completed | the same file, moved to `completed/`    | never                                             |

A plan that is put down for something else stays in `active/`. Its progress says where it
stopped. One that is given up is completed: its outcome says that it was, and why.

## Starting a plan

1. Copy [template.md](./template.md) to `active/<name>.md`, named for what will be true when
   it is done, in lower case with hyphens: `rooms-empty-through-open-doors.md`.
2. Fill in everything but the outcome. Read the topic documents the work touches first
   ([../README.md](../README.md) lists them), and link to them instead of repeating them.
3. Link the line in `goals.md` or `debt.md` to the plan, in the same commit. If the work
   has no line in either, because it was only asked for, add the line first.

## While the work goes on

**The plan is where progress and decisions are written down, as they happen.** Whoever
reads it next has the repository and the plan and nothing else: not the conversation, and
not what the last session had in mind.

- **Progress is updated in the commit that does the work.** A milestone is checked off, with
  the date, by the commit that finishes it.
- **A session that stops partway says so before it ends**: what of the milestone is done,
  what is left, and anything half-made in the tree. This is the line the next session
  starts from.
- **A decision that was not in the plan goes in the decisions**, with why, and the plan of
  work is changed to match. The plan always reads as what is now intended. What it used to
  say is in the decision and in git.
- **Something learned about the code goes in the discoveries**, with what showed it: a test,
  a number from the simulator, a line of a file. If it is true of the code and not only of
  this work, it also goes in the topic document, which outlives the plan.
- Friction with the harness still goes in the struggle log
  (`.agents/struggle-log/README.md`), not here.

## Finishing a plan

1. Every milestone is checked off, or dropped with a decision that says why. A dropped
   milestone is checked off too, with the date, and its line says that it was dropped:
   `- [x] 2026-11-30: Dropped: the second.` An unchecked box means work is left.
2. What the validation section asks for has been done, and `./scripts/check.sh` passes.
3. The topic documents describe what was built. **Nobody should have to read a completed
   plan to learn how the code works**: it is a record of how the work went.
4. The outcome is written: what was built, what was not, and what was learned.
5. What is left over is a line in [debt.md](./debt.md), or a feature in
   [goals.md](./goals.md).
6. `git mv` the file to `completed/`, and move its line in `goals.md` or `debt.md` to the
   done list there, in the same commit.

A completed plan is not edited again. It names the files as they were when the work
finished, and `doc-paths` does not read `completed/`, so a file that moves afterward leaves
it alone.

## What is checked

`./scripts/harness-lint.sh --check plans` holds the following, and `./scripts/check.sh`
runs it. Each finding says what to change (`dev/harness-lint/README.md`).

- A Markdown file here is one of the four at the root or is directly in `active/` or
  `completed/`.
- A plan has the headings of [template.md](./template.md), in order. It may have others
  between them. A section with nothing in it yet keeps its heading.
- A plan in `active/` is linked from `goals.md` or `debt.md`.
- A plan in `completed/` is linked from under `## Done` of `goals.md` or `debt.md`.
- A link from `goals.md` or `debt.md` into `active/` or `completed/` names a plan that is
  there, so a plan moved without its line is reported twice: for the link it left behind,
  and for the done list it is not in.
- A plan in `active/` whose boxes are all checked and whose outcome is written is finished,
  and is moved.
- A plan in `completed/` has no unchecked box, and an outcome that is not empty and not the
  template's text.
- A checked box starts with its date: `- [x] 2026-11-30: The convention.`

## Where this comes from

The layout follows two pieces by OpenAI: "Harness engineering: leveraging Codex in an
agent-first world", which keeps active plans, completed plans, and a tracker of technical
debt in the repository, and the Cookbook article "Using PLANS.md for multi-hour problem
solving", whose plans are living documents with progress, discoveries, a decision log, and
an outcome. How it was fitted to this repository, and what was left out, is in
[completed/plans-in-the-repository.md](./completed/plans-in-the-repository.md).
