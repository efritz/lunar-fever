# Collecting profiles and telemetry

## Environment variables (the game)

Nothing is recorded, served, or written unless one of the profiling variables is set. They
are in `docs/reference/environment-variables.md`, with what each records. An unattended run
also wants `LUNAR_FEVER_START=gameplay`, or it sits in the menu, and `LUNAR_FEVER_MAP=default`,
so that runs are comparable between machines. Use the simulator for a busy update path: the
npcs of an unattended real-game run stand still.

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
bash .agents/skills/profile-game/scripts/collect-headless.sh <out-dir>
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
