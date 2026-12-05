# Profile-guided optimization

Go's PGO uses a CPU profile to inline hot call sites and devirtualize hot interface calls.
A file named `default.pgo` in a main package's directory is used by `go build` and `go run`
of that package automatically (`-pgo=auto`, the default). The binary that benefits is the one
whose directory holds the file:

| Binary             | Profile                          | Hot code it should cover                              |
| ------------------ | -------------------------------- | ----------------------------------------------------- |
| `cmd/lunar-fever`  | `cmd/lunar-fever/default.pgo`    | update systems (physics, pathfinding), render systems |
| `cmd/simulate`     | `cmd/simulate/default.pgo`       | the update systems only; a dev tool, rarely worth it  |

A profile applies to every package the binary links, so one profile from a representative
run is enough. It is a few tens of KB and is committed, unlike a profile you are only reading.

## What to expect

Expect low single digits, and only on CPU-bound code. The game is asleep for most of each
frame, so even a good profile barely moves the frame rate. Where it can matter is the update path
on a busy map. One measurement on the simulator (4 scenarios, 9 npc crowd, seed 1): the
`systems` mean was 0.946 and 0.922 ms per step on two runs without PGO, and 0.900 ms with a profile
of the same run merged with an idle game session. That is 2 to 5%, and the first two runs differ
by 2.5% by themselves. So **measure, repeat, and report it as small**. A profile that does not
beat the noise is not worth a binary in the repository.

## Generate

1. **A pure CPU profile of the update path**: `cpu.pprof` from pass 1 of
   `.agents/skills/profile-game/scripts/collect-headless.sh`. Telemetry must be off, or `telemetry.Start` and `time.Now` end up
   in the profile and PGO optimizes the instrument.
2. **A CPU profile of the render path**: an unattended game run that writes a pure profile,
   `LUNAR_FEVER_START=gameplay LUNAR_FEVER_MAP=default LUNAR_FEVER_PROFILE_SECONDS=30 LUNAR_FEVER_CPUPROFILE=<out>/game.pprof ./scripts/run.sh`.
   Most of it is `runtime.cgocall` into GL, which PGO cannot do much with, so this one is optional.
3. **Merge** them. pprof sums samples, so a longer profile weighs more; keep the two comparable in length:

   ```bash
   go tool pprof -proto <out>/base/cpu.pprof <out>/game.pprof > cmd/lunar-fever/default.pgo
   ```

   With one profile, copy it: `cp <out>/base/cpu.pprof cmd/lunar-fever/default.pgo`.

## Measure

Build the simulator both ways and run the same workload through the script; the explicit `-pgo` path
makes it independent of any `default.pgo` on disk:

```bash
bash .agents/skills/profile-game/scripts/collect-headless.sh <out>/off     # PGO=off is the default
PGO=cmd/lunar-fever/default.pgo bash .agents/skills/profile-game/scripts/collect-headless.sh <out>/on
```

Run each at least three times, interleaved, and compare `systems` and `collisionResolutionSystem`
`mean ms` in `telemetry.txt`. Also diff the simulator's summary lines in `simulate-pure.txt`: PGO must not
change behavior, and different `arrived` or contact counts mean something else is wrong.

Check the binary used the profile: `go version -m <binary> | grep pgo` shows `-pgo=<path>`.

## Refresh

A profile goes stale as hot code changes; stale profiles still build and quietly stop helping. Refresh it
after a change to the physics, pathfinding, or avoidance code, or when `go tool pprof -top` of a fresh run
shows hot functions that are not in the committed profile. Compare:

```bash
go tool pprof -top -nodecount=15 cmd/lunar-fever/default.pgo
go tool pprof -top -nodecount=15 <fresh>/cpu.pprof
```

Building with `-pgo=off` turns it off without deleting the file, for bisecting a suspected miscompile
or timing the difference.

## Notes

- A changed profile invalidates the build cache of every package, so the first build after one is slow.
- `go run` of a main package that has a `default.pgo` uses it too; `./scripts/run.sh` does.
- Do not profile for PGO from a build that already used a different profile when you want to know what the code does without it; build with `-pgo=off` first.
