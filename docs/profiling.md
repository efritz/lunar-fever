# Telemetry and profiling

What measures the game and how to turn it on. The `profile-game` skill
(`.agents/skills/profile-game`) is the procedure for finding and fixing a hot spot; this is
the reference for what exists.

Two linters in `dev/linters` hold the rules for spans: `telemetry_span_end` (a span that is
started is ended on every path) and `telemetry_span_name` (a name is a lower_snake_case
constant).

- Telemetry (`internal/engine/core/telemetry`) times spans that nest. `frame` holds `sleep`, `update`, and `render`. Under `update` the window adds `input`, and under `render` it adds `clear`, `swap`, and `poll`. A system manager adds `systems` with one span for each system under it, and the view manager one for each view, named for the type (`telemetry.StartFor`). `init` is the one span outside a frame. It records only when asked to and a span costs about 2 ns when it is not. Bracket new work with `telemetry.Start(name)` and `span.End()`.
- **Spans are started and ended on the game loop's goroutine, and end in the opposite order to the one they began in.** Taking a report (`telemetry.Take`) and starting a new window (`Reset`) are safe from any goroutine.
- The report is a table with a row for each span, indented under the span that holds it, costliest first: calls, share of the time, share not spent in spans under it, mean, percentiles over its last 1024 calls, and the longest. Above it are the rates of updates and frames, which are zero without a window, and what the garbage collector did.
- `internal/engine/core/profiling` reads environment variables so the game needs no flags.

  | Variable                      | Does                                                                                                         |
  | ----------------------------- | ------------------------------------------------------------------------------------------------------------ |
  | `LUNAR_FEVER_PPROF`           | serves pprof and `/debug/telemetry` at the address it is set to; `1` or `true` mean `localhost:6060`         |
  | `LUNAR_FEVER_PROFILE_DIR`     | writes `cpu.pprof`, `heap.pprof`, `allocs.pprof`, `telemetry.txt`, and `telemetry.json` there on exit        |
  | `LUNAR_FEVER_PROFILE_SECONDS` | makes an unattended run exit by itself after that long                                                       |
  | `LUNAR_FEVER_CPUPROFILE`      | writes a CPU profile to that file, without telemetry                                                         |
  | `LUNAR_FEVER_MEMPROFILE`      | writes an allocation profile to that file, without telemetry                                                 |
  | `LUNAR_FEVER_TELEMETRY`       | records telemetry and prints the report to stderr on exit, when nothing else asked for it                    |

  `/debug/telemetry?format=json` is the report as JSON, and `reset=1` starts a new window after answering. `LUNAR_FEVER_START=gameplay`, which skips the menu for such a run, is read by `cmd/lunar-fever/main.go` and not here.
- A profile asked for by itself does not turn telemetry on, so that a profile used to guide optimization does not include the cost of measuring. Anything that writes an allocation profile samples one allocation in every 4 KB, where the default of one in 512 KB leaves the profile of a game almost empty.
- An interrupt (control-C) stops a profiled run the way closing the window does, so that the profiles are still written.
- `cmd/simulate` takes `-cpuprofile`, `-memprofile`, and `-telemetry`. Its workload is deterministic for a seed, so it is how a change to the update systems is measured before and after. Its output is also the check that a refactor of npc movement changed nothing: run it with `-random` and `-crowd`, each with a count, before and after and compare the text. Everything it prints but the last line, which names the directory the images went to, is the same for the same flags; `cmd/simulate/main_test.go` runs the command (`run`) to hold it to that.
- The rest of its flags:

  | Flag                  | Does                                                                                               |
  | --------------------- | -------------------------------------------------------------------------------------------------- |
  | `-random n`           | adds `n` scenarios between random points of the mesh                                               |
  | `-crowd n`            | adds `n` npcs walking between random points to each random scenario                                |
  | `-seed n`             | seeds the random scenarios (1)                                                                     |
  | `-mixed`              | gives the npcs of a random scenario a mix of behaviors, where they would all reroute               |
  | `-remove-arrived`     | takes an npc of a random scenario off the map once it has nowhere left to go                       |
  | `-map file`           | simulates that map, or the game's with `default`, in place of the test map; no fixed scenarios run |
  | `-fixed=false`        | leaves the fixed scenarios out                                                                     |
  | `-breach`             | adds the breach scenarios; not with `-map`                                                         |
  | `-scenario name`      | runs only the scenario of that name                                                                |
  | `-walk x1,y1:x2,y2`   | runs one walk between two points of the world, and nothing else                                    |
  | `-trace ms`           | prints where every body is at that interval                                                        |
  | `-out dir`            | writes the images there (a directory under the system's temporary one)                             |
  | `-closeups n`         | writes at most `n` closeups of contacts for each scenario (3)                                      |

- Measuring and presenting are two packages. `internal/game/world/simulation` runs a scenario and measures it (`Track.Metrics`, `Summary`), and `simulation/report` turns what was measured into the lines `cmd/simulate` prints and the images it writes (`report.Metrics`, `report.Summary`, `report.Render`). A new number is added to the first and printed by the second, and the simulator does not import the report.
- It prints a line for each npc of each scenario, and then totals: how many arrived and how long they took, frames in contact with an obstacle and with a body, time stuck (slower than `constants.RestingSpeed` for a quarter of a second with somewhere to go), how many ended blocked and behind what, and the number of updates. It writes a picture of each scenario: the mesh, the walls, the path first planned, the trail each body left (orange where it was off the mesh), and its collider wherever it touched something.
- The fixed scenarios (`simulation.FixedScenarios` in `internal/game/world/simulation`) only mean something on the map built by `maps.NewTestMap`. `TestFixedScenarios` runs them all and lists the ones whose npc is not expected to arrive.
- `cmd/simulate -breach` adds the scenarios in which a wall or door goes during the run (`simulation.BreachScenarios`): a hole in the hull of a room of npcs that are standing and of ones that are walking, a wall between two rooms, a door with an npc under it, a hull and then a wall, an edge with nothing on it, and a breach before the first update. They are of the test map too, so `-breach` with `-map` is an error. They are not part of the fixed scenarios, and a run without a breach prints nothing of breaches, so the text that a change to npc movement is compared by is as it was.
- A scenario lists its breaches (`Scenario.Breaches`: a time and an edge, named as `maps.TileMap.SetEdge` is told). Each is made by `world.Breach` between two updates, before the first that begins at or after its time. A breach cannot be undone, so `Simulation.Run` gives a scenario with any a world of its own on a copy of the map, and the simulation it was asked of is never breached. The image of such a run is drawn over that world as the run left it: the mesh and walls of the end, with each edge that went in pink.
- A run with a breach prints, after its bodies, a `breach` line for each (when, which edge, the room on each side and its pressure before, the rooms merged, how many rooms are left), an `air` line (rooms left with less air than a sealed room, bodies that ended outside, the fastest a burst carried one), and a `swept` line for each body a burst pushed on (for how long, how far in a straight line, its peak speed, where it ended). The totals gain a line counting breaches and bodies outside. The other numbers are measured against the world as it is at each update: off-mesh distance is to the mesh of that moment, so a body carried outside is off the mesh for the rest of the run, and a wall that has gone is not an obstacle to be in contact with. An npc that was sent nowhere prints as `never arrived`, with how far it ended from where it started.
- What a breach costs is the `breach` span, which is mostly `navmesh.Construct` and then `navmesh.NewLaneMap`. `BenchmarkBreachDefaultMap` (`internal/game/world/level`) measures one on the default map. It builds a world for each breach with the timer stopped, so its time per op is the breach alone, and its CPU profile is mostly the building of worlds. In the simulator a breach is made between updates, so with `-telemetry` it is at the top of the report and not under a system: `go run ./cmd/simulate -fixed=false -breach -telemetry`.
- There is no frame budget to sleep out: the game updates and renders as fast as it can ([engine.md](./engine.md#the-loop)), and `sleep` is only the wait for a whole millisecond to tell an update of. Read the cost of a frame from the means of `update` and `render` and the rate at the top of the report, which rises as they fall. In the real game most CPU samples are `runtime.cgocall` into GL, so read render cost from telemetry and not from a CPU profile.
- The `profile-game` skill (`.agents/skills/profile-game`) covers collecting, reading, validating a fix, and building a PGO profile. The profile goes beside the game's `main.go` as `default.pgo`, where `go build` finds it. None is checked in today.
