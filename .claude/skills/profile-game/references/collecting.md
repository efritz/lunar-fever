# Collecting profiles and telemetry

## Environment variables (the game)

Nothing is recorded, served, or written unless one of these is set. They are read in
`window.Run` through `profiling.OptionsFromEnv` (`internal/engine/core/profiling`).

| Variable                      | Effect                                                                                                             |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `LUNAR_FEVER_PPROF=<addr>`    | Serve pprof and telemetry over http while the game runs. `1` means `localhost:6060`. Loopback by default; do not expose it. |
| `LUNAR_FEVER_PROFILE_DIR=dir` | On exit write `cpu.pprof`, `heap.pprof`, `allocs.pprof`, `telemetry.txt`, `telemetry.json` to `dir`. CPU profiling runs from startup to exit. |
| `LUNAR_FEVER_PROFILE_SECONDS=n` | Exit by itself after `n` seconds so an unattended run ends and writes its files. Control-C does the same.         |
| `LUNAR_FEVER_CPUPROFILE=file` | On exit write a CPU profile to `file` and **do not record telemetry**. A pure profile, for PGO or for reading. |
| `LUNAR_FEVER_MEMPROFILE=file` | On exit write an allocation profile to `file`, also without telemetry.                                             |
| `LUNAR_FEVER_TELEMETRY=1`     | Record telemetry and print it to stderr on exit, with no profiles.                                                 |
| `LUNAR_FEVER_START=gameplay`  | Skip the main menu and start in gameplay. Without it an unattended run sits in the menu.                           |
| `LUNAR_FEVER_MAP=default`     | Use the default map (ten npcs) even when `map.dat` exists, so runs are comparable between machines.                |

`LUNAR_FEVER_PROFILE_DIR` and `LUNAR_FEVER_PPROF` record telemetry as well, so their CPU profiles include the cost of
measuring (small, but it is there). For a profile you will treat as the truth about the code, use `LUNAR_FEVER_CPUPROFILE`.

Allocation sampling is raised to one sample per 4 KB whenever profiles are written or served, because the
runtime default of 512 KB leaves a small game's allocation profile nearly empty.

An unattended real-game run opens a window and the npcs stand still (they only move when clicked), so it
measures the render path and an idle update path. Use the simulator for a busy update path.

## HTTP endpoints (`LUNAR_FEVER_PPROF`)

```bash
curl -s localhost:6060/debug/telemetry                      # text tree since the window began
curl -s 'localhost:6060/debug/telemetry?format=json'        # the same as json, for scripts
curl -s 'localhost:6060/debug/telemetry?reset=1'            # answer, then begin a new window
go tool pprof -top 'http://localhost:6060/debug/pprof/profile?seconds=30'   # live CPU profile
go tool pprof -top -sample_index=alloc_space http://localhost:6060/debug/pprof/allocs
go tool pprof -top -sample_index=inuse_space http://localhost:6060/debug/pprof/heap
curl -s 'localhost:6060/debug/pprof/trace?seconds=5' > trace.out && go tool trace trace.out
```

Telemetry accumulates from process start. For a measurement of one situation (the player crowding a
doorway, say), hit `?reset=1`, let the situation run, then read it, so the window holds only that.
Telemetry and the CPU profile are separate windows; take the 30 second CPU profile over the same period.

## The simulator (headless)

`cmd/simulate` runs scripted npc scenarios against the update systems with no window.

```bash
bash .claude/skills/profile-game/scripts/collect-headless.sh <out-dir>
```

It builds the simulator and runs the default map with a mixed crowd, twice with one seed: a pure run that
writes `cpu.pprof` and `allocs.pprof`, and a telemetry run that writes `telemetry.txt`. The workload is
tunable through the environment (`RANDOM_SCENARIOS`, `CROWD`, `SEED`) and extra arguments go to the
simulator. Compare runs only when they used the same values.

Flags the profiling work added to `cmd/simulate`: `-cpuprofile file`, `-memprofile file` (an allocation profile),
`-telemetry` (print the span table at the end). `-cpuprofile` and `-memprofile` alone leave telemetry off.

The simulator has no frame loop, so its telemetry tree is rooted at `systems` and its `wall%` is
the share of the whole run, which also includes building the mesh and drawing images. Compare the `mean ms`
column, not `wall%`.

## Instrumenting something new

Bracket the work in a span, and name it for what it is:

```go
span := telemetry.Start("replan")
...
span.End()
```

`telemetry.StartFor(value)` names the span for the value's type, which is how the system and view managers
label each system and view. A span nests under whichever span is open, so the same name in two places is two
rows. Disabled, a span costs about 2 ns and allocates nothing; enabled, about 80 ns and allocates only the
first time a name appears. Spans must start and end on the game loop's goroutine, in matching order.
Do not add spans inside per-entity inner loops; they would measure themselves.
