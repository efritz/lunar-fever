# Conventions

How code and tests here are written, where no tool says so, and the units and coordinates
everything is written in. Read this before writing a new package or a new kind of test,
before writing down a number that has a unit, and when unsure how something is usually
done. What a tool does hold is listed first, so that it is not repeated in prose: a rule
that can be checked belongs in a linter (`add-a-linter` skill) and not here.

## What is checked

`./scripts/check.sh` is what a change has to pass. Its steps, in order:

| Step           | Holds                                                                                      |
| -------------- | ------------------------------------------------------------------------------------------ |
| `generate`     | `scripts/generate.sh` makes the files that are generated and not committed ([below](#generated-files)) |
| `harness`      | documents, lint configuration, skills, and the struggle log (`dev/harness-lint/README.md`) |
| `build`        | every package under `internal`, and harness-lint, compiles                                 |
| `headless`     | the headless layers vet, tests included, and the simulator and scale commands build, without cgo            |
| `programs`     | the game, the simulator, and the server link                                               |
| `lint`         | golangci-lint with the custom linters (`dev/linters/README.md`), on the game               |
| `lint-linters` | the same configuration, on the linters themselves                                          |
| `linters`      | the linters' own tests                                                                     |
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
sounds of the game are the first ([audio.md](./audio.md)): `dev/soundgen` writes
`assets/sounds/*.wav`, and the files are not in git. The atlases are the second
([engine.md](./engine.md#atlases)): `dev/atlaspack` packs `assets/source` into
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

## Units and coordinates

The one statement of each. Other documents and comments point here and do not restate them.

| What              | Is                                                                                                        |
| ----------------- | --------------------------------------------------------------------------------------------------------- |
| a position        | world units, `float32`. A unit is a pixel of the window at a zoom of one                                  |
| the axes          | the origin is the top left, x goes right and **y goes down**, in the world and in the window              |
| a tile            | 64 units (`constants.TileSize`), named by row and then column; a point is x and then y                    |
| an edge of a map  | the south or the east edge of a tile (`maps.EdgeRef`), which need not be on the map                       |
| time              | whole milliseconds, `int64`, in a name that ends in `Ms`                                                  |
| the step          | `constants.StepMs`, 8 ms, in the simulator and the tests only. The game has none ([engine.md](./engine.md)) |
| a speed           | units per millisecond. `constants.WalkSpeed` is 0.35: 350 units, about five tiles, a second               |
| a rate of change  | per second, where a comment says so (`LinearDamping`, `walkBlend`): the code divides by 1000              |
| an angle          | radians, `float32`. With y down, **a positive angle turns clockwise** on screen                           |
| an orientation    | zero faces up the screen. A body facing `d` has `atan2(d.Y, d.X) + π/2` (`walking.Facing`)                  |
| the size of a box | its middle and its half-extents (`NewBasicFixture`). An octagon is given by its apothem                   |
| a color           | `rendering.Color`, red, green, blue, and alpha from 0 to 1, written by position                           |
| pressure          | 1 in a sealed room, 0 outside                                                                             |
| health            | 100 at the start, dead at 0 or less                                                                       |
| an id             | counted up in the order things are made. Entities from 1; nodes of the mesh from 0; room 0 is the outside |

- **A window pixel and a world unit are the same length at a zoom of one**, so the size of
  the window (`constants.DisplayWidth` by `DisplayHeight`, 1024 by 576) is also how much of
  the world a camera shows. The window cannot be resized.
- Numbers of the world are `float32` throughout. `internal/common/math` has the functions
  of the standard `math` for it (`Sin32`, `Atan232`), so that code does not convert at
  every call.
- A vector is a value: `math.Vector` is passed and returned by value and none of its
  methods changes it. A `*math.Vector` means one that may be absent, such as a target.
- A sprite is drawn facing up, which is why an orientation of zero does. Art that faces
  another way is turned where it is drawn, not in the world.

## Code

- **A comment says why the code is the way it is**, in whole sentences, and not what the
  next line does or how the code came to be. A constant's comment says what the number
  means ("how far ahead a collision matters"), and a function's what it returns or does.
  When a comment and the code disagree, one of them is a bug.
- **A name carries its unit.** Milliseconds end in `Ms`. Velocities are in units per
  millisecond and distances in world units throughout, so those are not marked
  ([above](#units-and-coordinates)). A `time.Duration` is for the clock on the wall (a
  timeout, how long to profile) and never for the time of the world.
- **A tuning value is a named constant beside the code that uses it**, with a comment, named
  for the idea it belongs to (`avoidanceRadius`, `avoidanceHorizonMs`), and derived from the
  shared sizes where it depends on them (`2*constants.AgentRadius + 4`). It moves to
  `internal/constants` only when a second package reads it.
- **A panic is for an invariant that code broke** (a triangle that is not one, a batch drawn
  outside `Begin` and `End`) and for a failure at startup that leaves nothing to run. What
  can fail because of the world outside (a file, the network, a flag) returns an error,
  lowercase, saying what was being done. A view has nowhere to return one, and gives it to
  `Context.Fail` ([engine.md](./engine.md)), which ends the game with it.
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
- The game has no logger. What goes wrong and does not stop the game is printed to stderr
  with what it was about (`update check: ...`). The release server, which runs unattended,
  logs with `log/slog`.
- **A setting from outside is an environment variable named `LUNAR_FEVER_...`**, so that
  the game takes no flags. Each is read in one place, where the program starts or where the
  choice it makes is made, and never deep in a system:

  | Variable                                                                                            | Read by                                                   | Described in                   |
  | --------------------------------------------------------------------------------------------------- | --------------------------------------------------------- | ------------------------------ |
  | `LUNAR_FEVER_START`                                                                                 | `cmd/lunar-fever/main.go`                                 | [client.md](./client.md)       |
  | `LUNAR_FEVER_MAP`                                                                                   | `internal/game/client/gameplay/gameplay.go`               | [world.md](./world.md)         |
  | `LUNAR_FEVER_VOLUME`                                                                                | `internal/engine/window/audio`                            | [audio.md](./audio.md)         |
  | `LUNAR_FEVER_PPROF`, `_PROFILE_DIR`, `_PROFILE_SECONDS`, `_CPUPROFILE`, `_MEMPROFILE`, `_TELEMETRY` | `internal/engine/core/profiling`                          | [profiling.md](./profiling.md) |

  The simulator, which is run by hand and by scripts, takes flags. `NAVMESH_GOLDEN_DIR` is
  read by tests and `AUTH_PASSWORD` by the release server and the upload script.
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
  ([client.md](./client.md)), and the world with every system running, an npc in it, and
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
  and `-crowd` before and after ([navigation.md](./navigation.md)).
- Benchmarks report allocations. The ones for the mesh, the lanes, planning, and a breach
  are in `internal/game/maps/navmesh/benchmark_test.go` and
  `internal/game/world/level/benchmark_test.go` ([profiling.md](./profiling.md)).
- A custom linter is tested with fixtures: a line that should be reported carries a
  `// want` comment, and a line without one is asserted clean (`dev/linters/README.md`).
