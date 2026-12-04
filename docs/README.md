# Documentation

`AGENTS.md` at the root holds what every task needs. These hold the rest, and each says
when to read it.

| Document                           | Read it before                                                                                                          |
| ---------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| [layering.md](./layering.md)       | adding a package or an import, or deciding where new code goes                                                          |
| [engine.md](./engine.md)           | changing the engine, or relying on how the loop, entities, physics, views, or drawing behave                            |
| [world.md](./world.md)             | adding a kind of entity, a component, or an update system, or changing levels, the tile map, health, or doors           |
| [navigation.md](./navigation.md)   | changing pathfinding, steering, avoidance, lanes, or how the mesh is built                                              |
| [rooms.md](./rooms.md)             | changing rooms, door locks, breaches, pressure, or decompression                                                        |
| [audio.md](./audio.md)             | adding a sound, changing when one is played, or touching the sound device or the mixer                                  |
| [interaction.md](./interaction.md) | changing what the player can work at, or the radial menu it is chosen from                                              |
| [client.md](./client.md)           | adding a control, a render system, a menu, or a screen, or testing one                                                  |
| [editor.md](./editor.md)           | adding an editor tool or a map edit                                                                                     |
| [profiling.md](./profiling.md)     | measuring anything, or adding a telemetry span                                                                          |
| [releases.md](./releases.md)       | changing the release scripts or workflow, the release server, the update check, or how feedback is sent and read        |
| [conventions.md](./conventions.md) | writing a new package or a new kind of test, writing down a number with a unit, or unsure how something is usually done |
| [plans/README.md](./plans/README.md) | starting work that takes more than one session, picking up work in flight, or asking what is planned |

The tools that check the code and these documents:

| Tool                      | What it is                                                                                    |
| ------------------------- | --------------------------------------------------------------------------------------------- |
| `scripts/check.sh`        | Everything a change has to pass.                                                              |
| `scripts/lint.sh`         | golangci-lint with the layer rules and the custom linters (`dev/linters/README.md`).          |
| `scripts/screenshot.sh`   | Plays the real game by script and saves screenshots, for something other than a person ([client.md](./client.md#screenshots)). |
| `scripts/harness-lint.sh` | Checks that the documents, the lint rules, and the tree agree (`dev/harness-lint/README.md`). |
| `.agents/struggle-log`    | Where friction gets written down (`.agents/struggle-log/README.md`).                          |

## Where a fact goes

Each fact is written once, in the place that the person who needs it will be reading, and
everything else points there.

| The fact is                                                              | It goes in                                                         |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------ |
| a rule every change follows                                              | `AGENTS.md`, which is short on purpose                             |
| how a part of the game behaves                                           | the section of the topic document that describes that part         |
| something a change must keep true                                        | the same section, as a bullet that opens in bold                   |
| a choice between alternatives, with what it was chosen over and its cost | the `Decisions` section that ends the topic document               |
| a unit, an axis, or what a number is counted in                          | [conventions.md](./conventions.md#units-and-coordinates)           |
| how code or a test is usually written                                    | [conventions.md](./conventions.md)                                 |
| why these lines of code are as they are                                  | a comment on them                                                  |
| something the code does not do yet, or does against its own rule         | the document of that part, said plainly, where the rule is stated  |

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
  checked ([conventions.md](./conventions.md#what-is-checked)).
