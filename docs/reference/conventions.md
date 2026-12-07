# Conventions

**Kind:** reference

How code and tests here are written, where no tool says so. The units and coordinates
everything is written in are in [units and coordinates](./units-and-coordinates.md). Read
this before writing a new package or a new kind of test, and when unsure how something is
usually done. What a tool does hold is listed first, so that it is not repeated in prose: a rule
that can be checked belongs in a linter (`add-a-linter` skill) and not here.

## What is checked

`./scripts/check.sh` is what a change has to pass. Its steps, in order:

| Step           | Holds                                                                                      |
| -------------- | ------------------------------------------------------------------------------------------ |
| `generate`     | `scripts/generate.sh` makes the files that are generated and not committed ([below](#generated-files)) |
| `harness`      | documents, lint configuration, skills, and the struggle log (`dev/harness-lint/README.md`) |
| `build`        | every package under `internal` and `dev` compiles                                           |
| `headless`     | the headless layers vet, tests included, and the simulator and scale commands build, without cgo            |
| `programs`     | the game, the simulator, the server, and `cmd/relsign` link                                |
| `cross`        | the updater, the server, and `cmd/relsign` vet, tests included, for windows, linux, and darwin on amd64 without cgo |
| `lint`         | golangci-lint with the custom linters (`dev/linters/README.md`), on the game               |
| `lint-linters` | the same configuration, on the linters themselves                                          |
| `linters`      | the linters' own tests                                                                     |
| `atlaspack`    | the tests of the packer that makes the atlases (`dev/atlaspack`)                           |
| `test`         | every test of the game; `--short` skips the scenarios that simulate several minutes        |

- Layers and imports are held by depguard ([layering.md](./layering.md)).
- `govet`'s check of unkeyed struct literals is off on purpose: vectors, matrices, and
  colors are written by position. That is why bare `go vet` reports what lint does not.
- A standard package imported beside one of ours with the same name is given the alias
  `std` and its name, as in `stdmath`.
- A `//nolint` names its linter and gives a reason that is true of that line.

## Generated files

**A file that code can make is not committed.** It is built where it is needed, from the
generator that is committed, so that a clone carries the generator and a diff carries a
change to it, and neither carries megabytes that say nothing the generator does not. The
sounds of the game are the first ([audio.md](../explanation/audio.md)): `dev/soundgen` writes
`assets/sounds/*.wav`, and the files are not in git. The atlases are the second
([engine.md](../explanation/engine.md#atlases)): `dev/atlaspack` packs `assets/source` into
`assets/atlases`.

- **`scripts/generate.sh` is the one place that makes them.** It names what it writes on
  `# generates: <path>` lines, and runs each generator. `check.sh` runs it first, so that
  CI and a release build and test with what it makes; `run.sh` and `release-build.sh` run
  it too. Run it yourself before a bare `go build` or `go test`.
- **A generator is deterministic.** The same code gives the same bytes, so that running it
  again changes nothing and two machines build the same game. Randomness comes from a seed.
- **What a generator makes is ignored**: a line in `.gitignore`, for the path it writes.
  `harness-lint --check generated` fails when a path named in `generate.sh` is not ignored
  or has a file in it that git would commit, when `generate.sh` names nothing, and when
  `check.sh` does not run it.
- **Adding one**: write the generator (a module of its own under `dev/` if it has no use
  in the game, so that no build of the game compiles it), add its command and a
  `# generates:` line to `scripts/generate.sh`, add the path to `.gitignore`, and say in
  the topic document how to run it by hand.
- **What is not generated stays committed**: a texture, a font, a recording. It lives in a
  directory that is not a generated one, as the whole of a generated path is ignored.

## Code

- **A comment says why the code is the way it is**, in whole sentences, and not what the
  next line does or how the code came to be. A constant's comment says what the number
  means ("how far ahead a collision matters"), and a function's what it returns or does.
  When a comment and the code disagree, one of them is a bug.
- **A name carries its unit.** Milliseconds end in `Ms`. Velocities are in units per
  millisecond and distances in world units throughout, so those are not marked
  ([units](./units-and-coordinates.md)). A `time.Duration` is for the clock on the wall (a
  timeout, how long to profile) and never for the time of the world.
- **A number that tunes the world is a field of a group of `world.Tuning`**, beside the package
  that reads it, with a comment, named for the idea it belongs to and carrying its unit
  (`InfectionMs`), so that a file, the console's `get` and `set`, and the simulator's `-tuning`
  can change it. **A feature that adds such a number adds it there in its first commit**, and
  never as a constant to move later. What stays a constant is a shape or a size (a collider, a
  wall, the room a thing needs) and a number that two packages share, which is in
  `internal/constants` ([world.md](../explanation/world.md#motes)). A constant is named
  constant beside the code that uses it, with a comment, named for the idea it belongs to
  (`avoidanceRadius`, `destinationSpacing`), and derived from the shared sizes where it depends
  on them (`2*constants.AgentRadius + 4`). The numbers of the client, which the world does not
  run on, are such constants.
- **A feature that adds a state adds the console command that sets it**, as one entry of
  `commandTable` (`debug/command_table.go`) that calls a function of the world, so that a check in
  the game starts from a line and not from a walk. A command that changes the game is marked
  `Changes`, and works only with the `cheats` display up. A new kind of object needs no command,
  as `give` takes every kind that has a name. A test holds that `help` lists every entry
  ([client.md](../explanation/client.md#the-debug-overlay)).
- **A panic is for an invariant that code broke** (a triangle that is not one, a batch drawn
  outside `Begin` and `End`) and for a failure at startup that leaves nothing to run. What
  can fail because of the world outside (a file, the network, a flag) returns an error,
  lowercase, saying what was being done. A view has nowhere to return one, and gives it to
  `Context.Fail` ([engine.md](../explanation/engine.md)), which ends the game with it.
- A program's `main` does little: `cmd/simulate/main.go` hands its arguments and output to a
  `run` function that a test calls.
- `NewX` constructs a value. `CreateX`, or `Create` in a package named for the thing, makes
  entities in a world.
- A file is named for what it holds, in snake case (`door_opener_system.go`,
  `health_component.go`), with its test beside it.
- **A system is an unexported struct that embeds its context** (`*world.World` in the world,
  `*client.GameContext` in the client) and is made by an exported `NewXSystem` that returns
  a `system.System`. It has `Process(elapsedMs int64)`, and `Init` and `Exit` only if it
  needs them. The `add-a-system` skill is the procedure.
- **A component is three things together**: the struct `XComponent`, an empty
  `XComponentType` that its `ComponentType` method returns, and a typed manager for it that
  is a field of the `World` (`HealthComponentManager`).
- A receiver is one letter, the first of the last word of its type: `s` for a system, `m`
  for a manager or a menu, `c` for a component.
- Options that are functions (`WithRotation`, `WithColor`) are for draws alone, where most
  calls give none. Whatever is set up once takes a struct (`window.Config`,
  `profiling.Options`).
- The game has no logger. What goes wrong and does not stop the game is, where a menu is up,
  a notice of it (`Screens.Report`, with what it was about: `update check: ...`), and
  otherwise printed to stderr. The release server, which runs unattended,
  logs with `log/slog`.
- **A setting from outside is an environment variable named `LUNAR_FEVER_...`**, so that
  the game takes no flags. Each is read in one place, where the program starts or where the
  choice it makes is made, and never deep in a system. They are listed in
  [environment variables](./environment-variables.md).
- Generics are used for containers and small numeric helpers in `internal/common` and the
  engine core, and not in the game.
- Nothing in a deterministic package ranges over a map where order could matter. Where two
  candidates tie, the code says how the tie breaks (the lower id).

## Tests

- Assertions are testify's: `require` for what the rest of the test cannot go on without,
  `assert` for the rest. There is no mocking library. A test builds the real thing over a
  small map, and where the engine needs something to call (a view, a system, a delegate) a
  test writes the few lines of one by hand.
- Most tests are in the package they test. A few are in `x_test`, and what those need of
  the inside is handed to them by an `export_test.go` in the package.
- **A test's name says what is true**, as a sentence where it helps:
  `TestGameplayUpdateWithoutFocusDoesNothing`. An assertion's message says the state that
  was expected ("the game is still there beneath"), and a comment above a test says the
  property when the name cannot.
- Cases that differ only in their values are a table: a slice of anonymous structs, each run
  with `t.Run`.
- Helpers call `t.Helper()`. One that several test files of a package share lives in its
  `fixtures_test.go`, and one that a single file uses stays in that file. A helper used by
  the tests of several packages of the client is in `internal/game/client/clienttest`
  ([client.md](../explanation/client.md)), and the world with every system running, an npc in it, and
  the loop that steps it are in `internal/game/world/worldtest`. A test that uses it is in
  an external test package (`systems_test`, `world_test`), since `worldtest` imports the
  world's packages; the tests beside a system, which call its unexported helpers and run
  nothing, stay in its package with a scene of their own. `maps.NewTestMap` and
  `level.Default` are the maps most tests stand on.
- **Windowed code is tested without a window** by building a context that has input and
  nothing else, driving the keys, and calling `Update` or `Process`. Nothing is rendered.
- **A world test advances time in whole steps**: it processes the systems with
  `constants.StepMs` until the time it means to cover has passed, as the simulator does
  (`worldtest.Scene.Run`).
- **Determinism is tested by running twice.** A scenario, or the simulator's command, is run
  again and what it produced compared with the first. Anything random takes a seed.
- **The navigation mesh is held by hashes.** `internal/game/maps/navmesh/golden_test.go` and
  `internal/game/world/level/mesh_golden_test.go` compare a hash of the mesh written out as
  text. A change that means to alter the mesh updates the hash, after reading what changed:
  setting `NAVMESH_GOLDEN_DIR` writes the text to compare before and after.
- A change to npc movement is also checked by eye and by text: `cmd/simulate` with `-random`
  and `-crowd` before and after ([navigation.md](../explanation/navigation.md)).
- Benchmarks report allocations. The ones for the mesh, the lanes, planning, and a breach
  are in `internal/game/maps/navmesh/benchmark_test.go` and
  `internal/game/world/level/benchmark_test.go` ([profiling.md](../explanation/profiling.md)).
- A custom linter is tested with fixtures: a line that should be reported carries a
  `// want` comment, and a line without one is asserted clean (`dev/linters/README.md`).
