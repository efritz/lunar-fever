# Conventions

How code and tests here are written, where no tool says so. Read this before writing a new
package or a new kind of test, and when unsure how something is usually done. What a tool
does hold is listed first, so that it is not repeated in prose: a rule that can be checked
belongs in a linter (`add-a-linter` skill) and not here.

## What is checked

`./scripts/check.sh` is what a change has to pass. Its steps, in order:

| Step           | Holds                                                                              |
| -------------- | ---------------------------------------------------------------------------------- |
| `harness`      | documents, lint configuration, and skills agree (`dev/harness-lint/README.md`)      |
| `build`        | every package compiles                                                             |
| `headless`     | the headless layers vet, and `cmd/simulate` builds, without cgo                     |
| `programs`     | the game, the simulator, and the server link                                       |
| `lint`         | golangci-lint with the custom linters (`dev/linters/README.md`), on the game        |
| `lint-linters` | the same configuration, on the linters themselves                                  |
| `linters`      | the linters' own tests                                                             |
| `test`         | every test; `--short` skips the scenarios that simulate several minutes            |

- Layers and imports are held by depguard ([layering.md](./layering.md)).
- `govet`'s check of unkeyed struct literals is off on purpose: vectors, matrices, and
  colors are written by position. That is why bare `go vet` reports what lint does not.
- A standard package imported beside one of ours with the same name is given the alias
  `std` and its name, as in `stdmath`.
- A `//nolint` names its linter and gives a reason that is true of that line.

## Code

- **A comment says why the code is the way it is**, in whole sentences, and not what the
  next line does or how the code came to be. A constant's comment says what the number
  means ("how far ahead a collision matters"), and a function's what it returns or does.
  When a comment and the code disagree, one of them is a bug.
- **A name carries its unit.** Milliseconds end in `Ms`. Velocities are in units per
  millisecond and distances in world units throughout, so those are not marked.
- **A tuning value is a named constant beside the code that uses it**, with a comment, named
  for the idea it belongs to (`avoidanceRadius`, `avoidanceHorizonMs`), and derived from the
  shared sizes where it depends on them (`2*constants.AgentRadius + 4`). It moves to
  `internal/constants` only when a second package reads it.
- **A panic is for an invariant that code broke** (a triangle that is not one, a batch drawn
  outside `Begin` and `End`) and for a failure at startup that leaves nothing to run. What
  can fail because of the world outside (a file, the network, a flag) returns an error,
  lowercase, saying what was being done.
- A program's `main` does little: `cmd/simulate/main.go` hands its arguments and output to a
  `run` function that a test calls.
- `NewX` constructs a value. `CreateX` makes an entity in a world.
- A file is named for what it holds, in snake case (`door_opener_system.go`,
  `health_component.go`), with its test beside it.
- Generics are used for containers and small numeric helpers in `internal/common` and the
  engine core, and not in the game.
- Nothing in a deterministic package ranges over a map where order could matter. Where two
  candidates tie, the code says how the tie breaks (the lower id).

## Tests

- Assertions are testify's: `require` for what the rest of the test cannot go on without,
  `assert` for the rest. There are no mocks. A test builds the real thing over a small map.
- **A test's name says what is true**, as a sentence where it helps:
  `TestGameplayUpdateWithoutFocusDoesNothing`. An assertion's message says the state that
  was expected ("the game is still there beneath"), and a comment above a test says the
  property when the name cannot.
- Cases that differ only in their values are a table: a slice of anonymous structs, each run
  with `t.Run`.
- Helpers call `t.Helper()` and live in the package's `fixtures_test.go`. A helper used by
  the tests of several packages of the client is in `internal/game/client/clienttest`
  ([client.md](./client.md)). `maps.NewTestMap` and `level.Default` are the maps most tests
  stand on.
- **Windowed code is tested without a window** by building a context that has input and
  nothing else, driving the keys, and calling `Update` or `Process`. Nothing is rendered.
- **A world test advances time in whole steps**: it processes the systems with
  `constants.StepMs` until the time it means to cover has passed, as the simulator does.
- **Determinism is tested by running twice.** A scenario, or the simulator's command, is run
  again and what it produced compared with the first. Anything random takes a seed.
- **The navigation mesh is held by hashes.** `internal/game/maps/navmesh/golden_test.go` and
  `internal/game/world/level/mesh_golden_test.go` compare a hash of the mesh written out as
  text. A change that means to alter the mesh updates the hash, after reading what changed:
  setting `NAVMESH_GOLDEN_DIR` writes the text to compare before and after.
- A change to npc movement is also checked by eye and by text: `cmd/simulate` with `-random`
  and `-crowd` before and after ([navigation.md](./navigation.md)).
- Benchmarks report allocations. The ones for the mesh, the lanes, planning, and a breach
  are in `internal/game/maps/navmesh/benchmark_test.go` and
  `internal/game/world/level/benchmark_test.go` ([profiling.md](./profiling.md)).
- A custom linter is tested with fixtures: a line that should be reported carries a
  `// want` comment, and a line without one is asserted clean (`dev/linters/README.md`).
