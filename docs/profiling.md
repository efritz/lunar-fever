# Telemetry and profiling

What measures the game and how to turn it on. The `profile-game` skill
(`.claude/skills/profile-game`) is the procedure for finding and fixing a hot spot; this is
the reference for what exists.

Two linters in `dev/linters` hold the rules for spans: `telemetry_span_end` (a span that is
started is ended on every path) and `telemetry_span_name` (a name is a lower_snake_case
constant).

- Telemetry (`internal/engine/core/telemetry`) times spans that nest: `frame` holds `sleep`, `update`, and `render`, and the system and view managers add one span per system and view. It records only when asked to and a span costs about 2 ns when it is not. Bracket new work with `telemetry.Start(name)` and `span.End()` on the game loop's goroutine.
- `internal/engine/core/profiling` reads environment variables so the game needs no flags: `LUNAR_FEVER_PPROF=1` serves pprof and `/debug/telemetry` on `localhost:6060`, `LUNAR_FEVER_PROFILE_DIR` writes cpu, heap, and allocation profiles and the telemetry report on exit, `LUNAR_FEVER_PROFILE_SECONDS` makes an unattended run exit by itself, `LUNAR_FEVER_CPUPROFILE` writes a CPU profile without telemetry, and `LUNAR_FEVER_START=gameplay` skips the menu.
- `cmd/simulate` takes `-cpuprofile`, `-memprofile`, and `-telemetry`. Its workload is deterministic for a seed, so it is how a change to the update systems is measured before and after. Its output is also the check that a refactor of npc movement changed nothing: run it with `-random` and `-crowd` before and after and compare the text. Everything it prints but the last line, which names the directory the images went to, is the same for the same flags; `cmd/simulate/main_test.go` runs the command (`run`) to hold it to that.
- The fixed scenarios (`simulation.FixedScenarios` in `internal/game/world/simulation`) only mean something on the map built by `maps.NewTestMap`. `TestFixedScenarios` runs them all and lists the ones whose npc is not expected to arrive.
- The frame budget is 8 ms. The game sleeps for most of it, and in the real game most CPU samples are `runtime.cgocall` into GL, so read render cost from telemetry and not from a CPU profile.
- The `profile-game` skill (`.claude/skills/profile-game`) covers collecting, reading, validating a fix, and building a PGO profile (`cmd/lunar-fever/default.pgo`).
