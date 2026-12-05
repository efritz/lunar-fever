# How to write or change a document

**Kind:** how-to guide

This guide shows you how to put a fact into `docs` so that the person who needs it finds it
once, in the right kind of page. The documents follow [Diataxis](https://diataxis.fr/): four
kinds, each for a different need, and a page is of one kind and does not drift into another.

## Choose the kind

Ask what the reader is doing, and what they need from the page.

| The reader is...                          | They need                                         | The page is a      | It lives in          | It does not                                         |
| ----------------------------------------- | ------------------------------------------------- | ------------------ | -------------------- | --------------------------------------------------- |
| new, and learning by doing                | a lesson that works when followed exactly         | tutorial           | `docs/tutorials`     | explain why, or offer choices                       |
| at work, with a goal                      | steps to a result, for the case they have         | how-to guide       | `docs/how-to`        | teach, or list every option                         |
| at work, looking something up             | the facts, complete and in a fixed order          | reference          | `docs/reference`     | argue, advise, or tell the story behind a fact      |
| studying, to understand                   | how it fits together and why it is this way       | explanation        | `docs/explanation`   | give steps, or hold tables meant for lookup         |

- **A page opens with its kind**, on the line after the title: `**Kind:** tutorial`,
  `how-to guide`, `reference`, or `explanation`. `harness-lint --check docs-index` holds that
  the line is there and agrees with the folder.
- **A page with two kinds in it is two pages.** When a section of an explanation turns into a
  table that people look things up in, move it to a reference page and leave a link; when it
  turns into steps, make it a how-to guide. The Controls table of the client and the
  environment variables of profiling were split off that way.
- **A how-to guide for something a skill covers points to the skill** (`.agents/skills`) and
  does not repeat it.
- **A new page needs a row in [the index](../README.md)**, and no line in `AGENTS.md`, which
  has no room for one per document.
- **Every page is in a folder of its kind**, and `docs` holds nothing else: no page is
  directly under it but the index, and none is for a plan. The pages that tools read have
  paths of their own, such as [layering](../reference/layering.md), which `harness-lint` and a
  linter read; a tool that reads a page names its path in a constant, and the move of a
  page changes it there.
- **`docs` describes the repository as it is now.** It never holds a plan, progress,
  history, or an intention: not "planned", "not done yet", "was changed from", "used to",
  or a milestone. A limit of what exists is a present fact and is written as one ("an npc
  cannot work at anything"). Work that is wanted, or in flight, is in [plans](../../plans/README.md),
  outside of `docs`, where it is expected to go stale. When work finishes, what it
  established moves into the page that describes that part, as a statement of how things
  are, and the plan is deleted.

## Where a fact goes

Each fact is written once, in the place that the person who needs it will be reading, and
everything else points there.

| The fact is                                                              | It goes in                                                         |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------ |
| a rule every change follows                                              | `AGENTS.md`, which is short on purpose                             |
| how a part of the game behaves                                           | the section of the explanation page that describes that part         |
| something a change must keep true                                        | the same section, as a bullet that opens in bold                   |
| a choice between alternatives, with what it was chosen over and its cost | the `Decisions` section that ends the explanation page               |
| a unit, an axis, or what a number is counted in                          | [units and coordinates](../reference/units-and-coordinates.md)           |
| how code or a test is usually written                                    | [conventions.md](../reference/conventions.md)                                 |
| why these lines of code are as they are                                  | a comment on them                                                  |
| something the code does not do, or does against its own rule             | the document of that part, said plainly as a present fact, where the rule is stated |
| something that is wanted, a known flaw to fix, or work in flight         | [plans](../../plans/README.md): a line in `goals.md` or `debt.md`, or a plan in `active/`, and not `docs` |
| what a finished piece of work taught                                     | the page of `docs` for that part, in the commit that finishes the work, and not left in its plan |

- **A decision is written with its reason, or not at all.** An entry under `Decisions` says
  what was chosen, what it was chosen over, why, and what it costs. A choice whose reason
  nobody can give is a question for whoever made it, not an entry. One already explained
  where the behavior is described is not repeated there.
- A decision is written in the present, as the reason the code is the way it is. When it is
  reversed its entry is rewritten, not kept beside the new one: the history is in git.
- A number that tunes something is read in the code, beside its comment. A document gives
  one only where a reader has to reason with it (the step, the size of a tile, the inset
  of the mesh), and names the constant so that the two can be told apart when they differ.
- A rule that a tool can check goes in the tool, and the document says only that it is
  checked ([conventions.md](../reference/conventions.md#what-is-checked)).
