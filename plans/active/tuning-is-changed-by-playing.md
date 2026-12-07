# Tuning is changed by playing: the numbers of the motes are one struct that a file, the console, and the simulator set

For: the line "The numbers that tune the game are constants spread over `internal/game/world`"
under Mechanics in [debt.md](../debt.md). The owner filed it on 2026-12-07 after two outside
reviews, and asked on 2026-12-07 for it to be done with two other lines of the debt.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

The wind and the dust of the air have never been tuned in motion, because changing a number means
editing Go and running the game again. When this is done a number of the motes is changed while the
game runs: by saving a file, or by `set motes.dust_density 3` in the debug console, and the dust
thickens in the next frame. The simulator takes the same numbers with `-tuning file.json`, so a
setting that was found by playing is run headless and gives the same run twice. Only the motes
are moved onto the struct by this plan; the rest of the constants of the world follow the same
path one group at a time, and are left in the debt.

## Context

- `internal/game/world/motes/motes.go` holds the numbers as exported constants (`DustDensity`,
  `WindSpeed`, `WakeDrag`, and so on, twenty-one of them), read by `motes.go`, `vent.go`, and
  `spore.go`, and by `internal/game/world/motes_system.go` (`WakeSpeed`) and one test of
  `internal/game/world/systems` (`PoisonCap`).
- `world.New` (`internal/game/world/world.go`) builds the `Motes`, with the options `WithSeed`.
  The game makes its world in `client.NewGameContext`, the simulator in `simulation.Run` and
  `systems.NewWorld`, which pass the options on.
- The world is deterministic: no clock, no shared random source, no map order
  ([world.md](../../docs/explanation/world.md)). A tuning is a value handed in when the world is
  made, so two worlds with the same one and the same updates are the same. The windowed game
  may change it while it runs, since it is not run twice.
- The debug console runs one line of `execute` in `internal/game/client/debug/commands.go`.
- Documents: [world.md](../../docs/explanation/world.md), [client.md](../../docs/explanation/client.md#the-debug-overlay),
  [profiling.md](../../docs/explanation/profiling.md), [layering.md](../../docs/reference/layering.md),
  and [environment-variables.md](../../docs/reference/environment-variables.md).
- A **path** is the name of one number: the snake case names of the fields from the top, joined
  with dots (`motes.dust_density`).

## Plan of work

1. **A package that reads and writes the numbers of a struct by path** (`internal/game/world/tuning`).
   `Paths(v)` lists every path of a struct of structs of numbers in the order of its fields,
   `Get(v, path)` and `Set(v, path, value)` read and write one, and `Overlay(v, json)` sets every
   number a JSON object of the same shape names and returns an error for a path that is not one,
   a value that is not a number, or a number out of the range of its field. Tests hold each, with
   a struct of its own. Nothing here depends on the world.
2. **The numbers of the motes are a struct.** `motes.Tuning` holds the twenty-one, each with the
   comment its constant had, and `motes.DefaultTuning()` returns the values the constants had.
   `Motes` keeps a pointer to the tuning it was given and reads every number through it.
   `world.Tuning` holds `Motes motes.Tuning`, `world.DefaultTuning()` returns it,
   `world.WithTuning` hands one to `world.New`, and `World.Tuning` is the one the world runs on.
   The simulator's runs on the default tuning print what they printed.
3. **The simulator and the scale tool take `-tuning file.json`**, a JSON object of the paths to
   change, laid over the defaults. A path that is not one is an error that says which.
4. **The game reloads a file while it runs.** When `LUNAR_FEVER_TUNING` names a file, a system
   of the debug package looks at its modification time about once a second and, when it changed,
   lays it over the defaults on `World.Tuning`, so that a number taken out of the file is the
   default again. A file that cannot be read or has a wrong path is written to the console and
   leaves the tuning as it was.
5. **`get` and `set` in the debug console.** `get` lists every path and its number, or one;
   `set <path> <number>` changes one. A path is checked as it is typed, and the answer says the
   number it holds now.
6. **Bring the documentation up to date.** Read every page named under *Where it went in docs*,
   and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work
   touched (a name, a path, a command, a number), and make each say what is now true.

## Validation

- `./scripts/check.sh` passes.
- `go run ./cmd/simulate` (with the sandbox's `./scripts/go.sh run`) prints what it printed
  before, for the fixed scenarios and for `-random 5 -crowd 10 -map default`.
- `-tuning` with `{"motes": {"dust_density": 0}}` runs with no dust (`-telemetry` or a test
  shows the count), and with a path that does not exist exits with an error naming it.
- In the game, with `LUNAR_FEVER_TUNING=/tmp/tune.json` and the file saved with a new
  `motes.dust_density`, the dust is thicker within about a second, and removing the number from
  the file brings the default back.
- In the console, `set motes.wind_speed 260` is answered with the number, `get motes.wind_speed`
  gives 260, and a path with a typo is refused with the closest names.

## Progress

- [x] 2026-12-07: A package reads and writes the numbers of a struct by path.
- [x] 2026-12-07: The numbers of the motes are a struct, on the world.
- [x] 2026-12-07: The simulator and the scale tool take `-tuning`.
- [ ] The game reloads a file while it runs.
- [ ] `get` and `set` in the debug console.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07: Only the motes are moved onto the struct by this plan. They are the numbers that the
  debt says nobody has tuned in motion, and the path (struct, file, console, flag) is the same for
  every group that follows. Moving a hundred constants at once would be a change nobody could
  review, and what is left stays a line in the debt.
- 2026-12-07: A path is made from the field names by the reflection of `tuning`, and has no tag
  of its own to keep in step with the field. Chosen over a table of names beside the struct, which
  is a second list to forget.
- 2026-12-07: The file that the game reloads is named by an environment variable and is not looked
  for in the working directory. Chosen over a file that is always read, so that a release never
  reads one, and a player has to ask for it.

## Discoveries

## Where it went in docs

- [ ] `docs/explanation/world.md`: the tuning of the world, and why it is handed in.
- [ ] `docs/explanation/client.md`: the reload system and the console commands.
- [x] `docs/reference/layering.md`: the `tuning` package.
- [ ] `docs/reference/environment-variables.md`: `LUNAR_FEVER_TUNING`.
- [x] `docs/reference/scripts-and-commands.md`: the `-tuning` flag of `cmd/simulate` and `cmd/scale`.
