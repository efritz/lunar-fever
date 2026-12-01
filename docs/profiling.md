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
- What a breach costs is the `breach` span, which is mostly `navmesh.Base.Rebuild` of the rooms beside the edge. `BenchmarkBreachDefaultMap` (`internal/game/world/level`) measures one on the default map. It builds a world for each breach with the timer stopped, so its time per op is the breach alone, and its CPU profile is mostly the building of worlds. In the simulator a breach is made between updates, so with `-telemetry` it is at the top of the report and not under a system: `go run ./cmd/simulate -fixed=false -breach -telemetry`.
- There is no frame budget to sleep out: the game updates and renders as fast as it can ([engine.md](./engine.md#the-loop)), and `sleep` is only the wait for a whole millisecond to tell an update of. Read the cost of a frame from the means of `update` and `render` and the rate at the top of the report, which rises as they fall. In the real game most CPU samples are `runtime.cgocall` into GL, so read render cost from telemetry and not from a CPU profile.
- The `profile-game` skill (`.agents/skills/profile-game`) covers collecting, reading, validating a fix, and building a PGO profile. The profile goes beside the game's `main.go` as `default.pgo`, where `go build` finds it. None is checked in today.

## What is expensive today

Measured on 2026-12-01. **This section says what is costly now and nothing of how it came
to be.** A fix takes its row out, a new measurement replaces the numbers and the date, and
what was found and fixed before is in the history of this file. Each row has a line in
[plans/debt.md](./plans/debt.md).

- **Nothing in the update is felt today.** Ten npcs on the default map cost 0.008 ms an
  update and forty cost 0.036 ms, where a frame of the game is about a millisecond. What
  grows with the crowd is the movement of the npcs, which is three quarters of the update
  with forty. The one thing that takes milliseconds is a breach beside a large room.
- **The times here are high, by an amount that is not known.** Other sessions kept the
  machine (Apple M4 Pro, 14 cores, Go 1.26.10) at a load average of 12 to 19 through every
  run. A time is the mean of a span, or the least of three runs of a benchmark. The `max`
  of a span was the machine and not the game, and none is quoted. A share of CPU samples
  and a count of bytes or allocations do not move with load, so the ranking rests on
  those. Measure again on a quiet machine before quoting a time from this section.
- The runs, by the letter the tables name them with. The `go` command also takes
  `-ldflags -linkmode=external`.

  | Run | Command                                                                                                             | Workload                                                                  |
  | --- | ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
  | A   | `bash .agents/skills/profile-game/scripts/collect-headless.sh <out-dir>`                                            | default map, 6 random scenarios of 10 npcs, mixed, seed 1: 20,060 updates |
  | C   | A with `CROWD=39` in the environment                                                                                | 40 npcs: 45,000 updates                                                   |
  | D   | `go test -run NONE -bench . -benchmem -count 3 ./internal/game/maps/navmesh ./internal/game/world/level`            | the benchmarks of the mesh, the lanes, planning, and a breach             |
  | W   | `LUNAR_FEVER_START=gameplay LUNAR_FEVER_PROFILE_DIR=<out-dir> LUNAR_FEVER_PROFILE_SECONDS=30 ./scripts/run.sh`      | the default map with its ten npcs, in a window, for 30 seconds            |

- Time in each system, as the mean of its span in ms an update. The other six systems
  round to 0.000 in both runs.

  | Span                                            | A, 10 npcs | C, 40 npcs |
  | ----------------------------------------------- | ---------- | ---------- |
  | `systems`                                       | 0.008      | 0.036      |
  | `game/world/npc.npcMovementSystem`              | 0.004      | 0.027      |
  | `engine/core/physics.collisionResolutionSystem` | 0.001      | 0.005      |
  | `game/world.doorOpenerSystem`                   | 0.000      | 0.002      |
  | `engine/core/physics.movementSystem`            | 0.001      | 0.001      |

- The systems allocate 0.6 KB on each update of A (11.4 MB over the run, by the allocation
  profile) and 2.1 KB on each of C (93 MB). The `allocs/s` the simulator's report gives
  counts its own tracks and images too, and is not the game's.
- Ranked by what a larger base or crowd will pay. "The systems" is everything under
  `system.(*Manager).Process`: 0.07 s of the 1.10 s of CPU samples in A, and 1.30 s of the
  15.92 s in C.

  | #   | What                                                           | Where                                                                                                                                     | Measured                                                                                                                                                                                                                       | Why                                                                                                                                                                                                                                              | A fix would probably                                                                                                                                             |
  | --- | -------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | 1   | Keeping clear of the others is the largest part of an npc      | `npcUpdate.avoidBodies` and `avoid` in `internal/game/world/npc/avoidance.go`, `npcMovementSystem.neighbors`, `navmesh.OnMesh`           | C: `avoidBodies` is 0.54 s of the systems' 1.30 s (42%), 0.47 s of it in `avoid` and 0.14 s in `OnMesh`                                                                                                                        | Each npc reads every other scientist on every update to find the few it could meet inside the avoidance horizon, which is quadratic though it is one comparison for each. `OnMesh` looks at every triangle that `Mesh.Within` hands it           | ask `physics.BodyIndex` for the bodies within reach, which changes who an npc sees: the one it waits on for a lane is found among its neighbors wherever it is (`npcUpdate.laneBlocker`). Have `OnMesh` ask the grid of the mesh |
  | 2   | Lanes and steering are what the update allocates               | `LaneMap.Next` in `internal/game/maps/navmesh/lanes.go`; `negotiateLane`, `SteeringManager.AddBehavior`, `askers`, and `steer` in `internal/game/world/npc` | C: 31 MB, 16 MB, 14 MB, 11 MB, and 10 MB of the systems' 93 MB, in that order                                                                                                                                | Taken from the profile and not read further                                                                                                                                                                                                      | keep what each builds on the system or the lane map, as the neighbors and the waypoints are kept                                                                 |
  | 3   | An npc that follows its nodes still works out its way          | `npcUpdate.planRoute` in `internal/game/world/npc/npc_update.go`, into `Mesh.FollowInto` and `Mesh.Locate`                                | C: 0.23 s of the systems' 1.30 s (18%), of which 0.09 s is the searches (`Mesh.PlanWhere`) and 0.07 s the lanes (`negotiateLane`)                                                                                              | It finds the node it stands in and the points through its nodes on every update. The node the nearest triangle gives is not the one a cheaper test of the node it last stood in would give, at an edge that two share ([navigation.md](./navigation.md#decisions)) | be left alone until it is more than this                                                                                                                         |
  | 4   | A breach beside a large room builds all of that room again     | `world.Breach` in `internal/game/world/breach.go`, into `navmesh.Base.Rebuild`                                                            | D: `BenchmarkBreachDefaultMap`, the wall between the two largest rooms, 2.8 ms, 1.57 MB, 24,521 allocations. Over the 179 walls and doors of the default map, 0.15 to 2.5 ms and 1.1 ms in the mean                            | The triangles of a room are cut from its whole outline, so less than a room cannot be built, and the default map is four rooms of the mesh with one most of the base ([rooms.md](./rooms.md#breaching-a-wall)). `diffAll` is 60% of the bytes and `mergeBounds` 28% | allocate less in those two. A base of many rooms behind doors already pays only for the rooms at the hole                                                        |
  | 5   | Every door is held against every scientist                     | `doorOpenerSystem.Process` in `internal/game/world/door_opener_system.go`                                                                 | C: 0.002 ms an update                                                                                                                                                                                                          | Doors times scientists, from what it read of the scientists once an update: a few comparisons of numbers for each pair. Both counts grow with the base                                                                                           | ask the body index for the bodies near each door                                                                                                                 |
  | 6   | The simulator spends more measuring than the game spends       | `Simulation.snapshot` and `Simulation.offMeshDistance` in `internal/game/world/simulation/simulation.go`                                  | C: `snapshot` is 11.64 s of 15.92 s (73%), 8.47 s of it in `physics.NewContact` and 1.75 s in `offMeshDistance`, against 1.30 s for the systems. A: 0.43 s of 1.10 s (39%)                                                    | After each update it asks for a contact between each actor and each obstacle and scientist whose bounds overlap its own, and measures the distance to every node of the graph. It is not a cost of the game. It is why a large crowd is slow to simulate, and `physics.getSupportPoint` at the top of a simulator's profile is this and not the collision system | ask the world's body index for what is near each actor, and the grid of the mesh for where it is                                                                 |

- The benchmarks of D, as the least of three. The allocations are the same on every run.

  | Benchmark                                  | Time an op | Allocated an op         |
  | ------------------------------------------ | ---------- | ----------------------- |
  | `BenchmarkBreachDefaultMap`                | 2.77 ms    | 1.57 MB, 24,521 allocs  |
  | `BenchmarkConstructDefaultMap`             | 2.06 ms    | 1.43 MB, 25,032 allocs  |
  | `BenchmarkNewWorldWithMapBodiesDefaultMap` | 0.37 ms    | 249 KB, 2,981 allocs    |
  | `BenchmarkNewLaneMapDefaultMap`            | 0.11 ms    | 0.8 KB, 4 allocs        |
  | `BenchmarkBuildRoomsDefaultMap`            | 32 µs      | 21 KB, 21 allocs        |
  | `BenchmarkNewMeshDefaultMap`               | 17 µs      | 38 KB, 807 allocs       |
  | `BenchmarkPlanDefaultMapLongRoute`         | 5.6 µs     | 423 B, 3 allocs         |
  | `BenchmarkPlanDefaultMapShortRoute`        | 1.1 µs     | 57 B, 2 allocs          |
  | `BenchmarkConstructTestMap`                | 0.75 ms    | 677 KB, 15,588 allocs   |
  | `BenchmarkNewLaneMapTestMap`               | 86 µs      | 0.5 KB, 3 allocs        |
  | `BenchmarkNewMeshTestMap`                  | 7.8 µs     | 18 KB, 311 allocs       |
  | `BenchmarkPlanTestMapLongRoute`            | 3.4 µs     | 226 B, 2 allocs         |
  | `BenchmarkPlanTestMapShortRoute`           | 0.25 µs    | 16 B, 2 allocs          |
  | `BenchmarkPlanTestMapUnreachable`          | 0.13 µs    | none                    |

- The collision system is not in the table. It asks `physics.BodyIndex` for the bodies near
  each one that can be pushed, and is a seventh of the update with forty npcs.

### Drawing

Run W. **Nothing drawn is near a frame of the display**: a frame of the game was 1.15 ms
in the mean and 3.8 ms at p99, of which 0.52 ms was the swap, 0.55 ms the wait for a whole
millisecond, 0.16 ms the render systems, and 0.03 ms the update. `baseRenderSystem`, the
costliest of the render systems, is 0.038 ms. A frame makes 38 draw calls, and the game
allocates 1.35 MB a second, nearly all of it the npcs, with 14 collections in the run.

What is left comes from reading `internal/game/client/render`,
`internal/game/client/maprender`, and `internal/engine/window/rendering`. No number stands
behind a row but the count of draw calls.

| What                                                            | Where                                                                                           | Why it looks costly                                                                                                                                                                                                                                                              | A fix would probably                                                                                              |
| --------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| The tiles are compared on every frame                           | `BaseRenderer.decoratedTileMap` in `internal/game/client/maprender/base_renderer.go`            | The bits that exist only for drawing are kept for as long as the tiles are what they were, which the renderer finds by comparing them, since neither an edit nor a breach tells it. The cost follows the size of the map and not of the view                                     | have the tile map count its changes, and compare the count                                                        |
| Each tile in view is asked for every kind of bit, twice         | `BaseRenderer.drawTiles` in the same file                                                       | For each tile in view it walks all of `maps.TileBitIndexes`, looks each up in a map of textures, and tests the bit, once for the floor and once for the rest. Only the tiles in view are walked (`maps.TilesIn`)                                                                 | read the bits of a tile once and walk the ones set, with the textures in a slice by bit                           |
| Every render system flushes a batch of its own                  | `SpriteBatch.Begin`, `End`, and `render` in `internal/engine/window/rendering/spritebatch.go`   | Gameplay adds about twenty render systems (`internal/game/client/gameplay/gameplay.go`), and each of the ones read has a `Begin` and an `End` of its own. `Begin` sets the program and its uniforms, and each flush uploads the buffer and draws. A change of texture flushes too | begin and end once around all of them, so that a flush happens only when the texture changes or the batch is full |
| The prompt beside the player searches every door on every frame | `interactionRenderSystem.Process` in `internal/game/client/render/interaction_render_system.go` | `world.InteractableFor` measures the distance to every door and rover, and `world.Choices` builds a slice, each frame, to decide whether one key is drawn                                                                                                                        | ask the body index for what is in reach, or keep what the update worked out                                       |
