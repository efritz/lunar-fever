# How to profile a slow frame

**Kind:** how-to guide

This guide shows you how to find where the game spends a frame, and whether a change helped.
The full procedure, with how to read the results and write the report, is the `profile-game`
skill (`.agents/skills/profile-game/SKILL.md`). A frame is slow past 8 ms, which is one of a
120 Hz display. Names of the variables are in
[environment variables](../reference/environment-variables.md#profiling).

1. **Check the load first.** If `uptime` shows a busy machine, a time is only the least of
   several runs. Bytes and allocations an op, and a function's share of the samples, do not
   move with the load.
2. **If the slow part is in the update systems,** use the simulator, which is deterministic
   and headless:
   `go run ./cmd/simulate -fixed=false -random 20 -crowd 6 -telemetry`. For one profile, add
   `-cpuprofile "$TMPDIR/cpu.pprof"` or `-memprofile "$TMPDIR/allocs.pprof"`.
3. **If the slow part is in the real game or in drawing,** run it unattended, skipping the menu,
   without sound, for a fixed time:
   `LUNAR_FEVER_START=gameplay LUNAR_FEVER_MAP=default LUNAR_FEVER_VOLUME=0 LUNAR_FEVER_PROFILE_SECONDS=30 LUNAR_FEVER_PROFILE_DIR="$TMPDIR/profile" ./scripts/run.sh`.
   This opens a window, so it needs the sandbox off. The files are `telemetry.txt` (time per
   span) and `cpu.pprof`, `heap.pprof`, `allocs.pprof`.
4. **Read the telemetry first to pick the subsystem,** then the profile to pick the function:
   `go tool pprof -top "$TMPDIR/profile/cpu.pprof"`. In the real game most CPU samples are
   `runtime.cgocall` into GL, so read the cost of drawing from telemetry.
5. **If you want a profile you will treat as the truth,** use `LUNAR_FEVER_CPUPROFILE=file`
   alone: `LUNAR_FEVER_PROFILE_DIR` and `LUNAR_FEVER_PPROF` also record telemetry, whose cost
   is in the profile.
6. **If the question is whether it will scale,** use the `engine-scale` skill (`cmd/scale`).
7. **After the fix, run the same command again** and compare, then run
   `./scripts/check.sh --short`.

What the spans are, and what is expensive today, is in
[telemetry and profiling](../explanation/profiling.md).
