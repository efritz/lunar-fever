# Documentation

`AGENTS.md` at the root holds what every task needs. These hold the rest. They follow
[Diataxis](https://diataxis.fr/): four kinds of page, each for a different need, so find the
section that matches what you are doing.

| You want to...                       | Section                         | It is                                                  |
| ------------------------------------ | ------------------------------- | ------------------------------------------------------ |
| learn by doing, as a newcomer        | [Tutorials](#tutorials)         | a lesson to follow exactly, start to finish            |
| get something done                   | [How-to guides](#how-to-guides) | steps to a result, for someone who knows the basics    |
| look something up                    | [Reference](#reference)         | facts, complete and in a fixed order                   |
| understand why it is as it is        | [Explanation](#explanation)     | how the parts fit and the reasons, to read and think over |

Each page opens with its kind. `docs/plans` is not one of the four: it is the record of work
planned, in flight, and done ([plans/README.md](./plans/README.md)). Two pages stay at the
root of `docs` because tools read their paths: [layering.md](./layering.md) is listed under
Reference and [audio.md](./audio.md) under Explanation.

## Tutorials

| Document                                            | Read it when                                                                    |
| --------------------------------------------------- | ------------------------------------------------------------------------------- |
| [tutorials/first-change.md](./tutorials/first-change.md) | you are new: run the tools, make one change, watch a test catch it, and see it |

## How-to guides

| Document                                                                   | Read it before                                                                |
| -------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| [how-to/check-a-change.md](./how-to/check-a-change.md)                     | committing: run what a change has to pass and read its answer                 |
| [how-to/add-a-system-or-component.md](./how-to/add-a-system-or-component.md) | adding something that runs every update, or new data on an entity          |
| [how-to/add-a-linter.md](./how-to/add-a-linter.md)                         | making a convention that keeps being broken fail, or changing a linter        |
| [how-to/add-an-editor-tool.md](./how-to/add-an-editor-tool.md)             | adding a tool, or a thing to place, to the map editor                         |
| [how-to/add-a-sound.md](./how-to/add-a-sound.md)                           | adding a sound                                                                |
| [how-to/take-a-screenshot.md](./how-to/take-a-screenshot.md)               | looking at what a change draws, with no one at a window                       |
| [how-to/profile-a-slow-frame.md](./how-to/profile-a-slow-frame.md)         | finding where a frame goes, or checking that a fix helped                     |
| [how-to/cut-a-release.md](./how-to/cut-a-release.md)                       | publishing a build to every player                                            |
| [how-to/write-a-document.md](./how-to/write-a-document.md)                 | writing or changing a page of `docs`, or deciding where a fact goes           |

Where a skill covers a task (`.agents/skills`, listed in `AGENTS.md`), the guide points to it
and does not repeat it.

## Reference

| Document                                                                         | Look up                                                                          |
| -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| [layering.md](./layering.md)                                                     | the packages, the layers they are in, what each may import, and where new code goes |
| [reference/scripts-and-commands.md](./reference/scripts-and-commands.md)         | a script or a program, its arguments, flags, and exit codes                      |
| [reference/environment-variables.md](./reference/environment-variables.md)       | `LUNAR_FEVER_MAP`, `LUNAR_FEVER_VOLUME`, the profiling variables, and the rest   |
| [reference/controls.md](./reference/controls.md)                                 | the keys and buttons of the game, the menus, and the editor                      |
| [reference/screenshot-tool.md](./reference/screenshot-tool.md)                   | the verbs, screens, and flags of `cmd/screenshot`                                |
| [reference/events-and-topics.md](./reference/events-and-topics.md)               | every topic, what it carries, who publishes and who subscribes                   |
| [reference/components-and-entities.md](./reference/components-and-entities.md)   | the components, the entities that carry them, and the collections                |
| [reference/constants.md](./reference/constants.md)                               | the values and names in `internal/constants`                                     |
| [reference/units-and-coordinates.md](./reference/units-and-coordinates.md)       | what a number is counted in, the axes, angles, and ids                           |
| [reference/conventions.md](./reference/conventions.md)                           | how code and tests are written, what `check.sh` holds, and generated files       |

## Explanation

| Document                                                       | Read it before                                                                                                    |
| -------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| [explanation/engine.md](./explanation/engine.md)               | changing the engine, or relying on how the loop, entities, physics, views, or drawing behave                      |
| [explanation/world.md](./explanation/world.md)                 | adding a kind of entity, a component, or an update system, or changing levels, the tile map, health, or doors     |
| [explanation/navigation.md](./explanation/navigation.md)       | changing pathfinding, steering, avoidance, lanes, or how the mesh is built                                        |
| [explanation/rooms.md](./explanation/rooms.md)                 | changing rooms, door locks, breaches, pressure, or decompression                                                  |
| [audio.md](./audio.md)                                         | adding a sound, changing when one is played, or touching the sound device or the mixer                            |
| [explanation/interaction.md](./explanation/interaction.md)     | changing what the player can work at, or the radial menu it is chosen from                                        |
| [explanation/client.md](./explanation/client.md)               | adding a control, a render system, a menu, or a screen, or testing one                                            |
| [explanation/editor.md](./explanation/editor.md)               | adding an editor tool or a map edit                                                                               |
| [explanation/profiling.md](./explanation/profiling.md)         | measuring anything, or adding a telemetry span                                                                    |
| [explanation/releases.md](./explanation/releases.md)           | changing the release scripts or workflow, the release server, the update check, or how feedback is sent and read  |

## Plans

| Document                             | Read it before                                                                              |
| ------------------------------------ | ------------------------------------------------------------------------------------------- |
| [plans/README.md](./plans/README.md) | starting work that takes more than one session, picking up work in flight, or asking what is planned |

## The tools that check the code and these documents

| Tool                      | What it is                                                                                    |
| ------------------------- | --------------------------------------------------------------------------------------------- |
| `scripts/check.sh`        | Everything a change has to pass.                                                              |
| `scripts/lint.sh`         | golangci-lint with the layer rules and the custom linters (`dev/linters/README.md`).          |
| `scripts/screenshot.sh`   | Plays the real game by script and saves screenshots, for something other than a person ([the tool](./reference/screenshot-tool.md)). |
| `scripts/harness-lint.sh` | Checks that the documents, the lint rules, and the tree agree (`dev/harness-lint/README.md`). |
| `.agents/struggle-log`    | Where friction gets written down (`.agents/struggle-log/README.md`).                          |

Every script and program is in [scripts and commands](./reference/scripts-and-commands.md).
Where a fact goes, and how to write a page, is [how to write a document](./how-to/write-a-document.md).
