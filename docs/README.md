# Documentation

`AGENTS.md` at the root holds what every task needs. These hold the rest, and each says
when to read it.

| Document                           | Read it before                                                                               |
| ---------------------------------- | -------------------------------------------------------------------------------------------- |
| [layering.md](./layering.md)       | adding a package or an import, or deciding where new code goes                               |
| [engine.md](./engine.md)           | changing the engine, or relying on how the loop, entities, physics, views, or drawing behave |
| [world.md](./world.md)             | adding a kind of entity, a component, or an update system, or changing levels or doors       |
| [navigation.md](./navigation.md)   | changing pathfinding, steering, avoidance, lanes, or how the mesh is built                   |
| [rooms.md](./rooms.md)             | changing rooms, door locks, breaches, pressure, or decompression                             |
| [interaction.md](./interaction.md) | changing what the player can work at, or the radial menu it is chosen from                   |
| [client.md](./client.md)           | adding a control, a render system, a menu, or a screen, or testing one                       |
| [editor.md](./editor.md)           | adding an editor tool or a map edit                                                          |
| [profiling.md](./profiling.md)     | measuring anything, or adding a telemetry span                                               |
| [releases.md](./releases.md)       | changing the release scripts or workflow, the release server, or the update check            |
| [conventions.md](./conventions.md) | writing a new package or a new kind of test, or unsure how something is usually done         |
| [plans/README.md](./plans/README.md) | starting work that takes more than one session, picking up work in flight, or asking what is planned |

The tools that check the code and these documents:

| Tool                      | What it is                                                                                    |
| ------------------------- | --------------------------------------------------------------------------------------------- |
| `scripts/check.sh`        | Everything a change has to pass.                                                              |
| `scripts/lint.sh`         | golangci-lint with the layer rules and the custom linters (`dev/linters/README.md`).          |
| `scripts/harness-lint.sh` | Checks that the documents, the lint rules, and the tree agree (`dev/harness-lint/README.md`). |
| `.agents/struggle-log`    | Where friction gets written down (`.agents/struggle-log/README.md`).                          |
