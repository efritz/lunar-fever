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

## What is expensive today

An audit of 2026-11-30: what was measured, and nothing fixed. Each row worth doing has a line in [plans/debt.md](./plans/debt.md). A fix takes its row out, and a new measurement replaces the numbers and the date.

- **The update is cheap on the default map, and it does not stay cheap.** Ten npcs cost 0.05 ms an update, under 1% of the 8 ms of a frame at 120 Hz. Forty cost 0.34 ms: the crowd grew four times and the cost nearly seven, and what the systems allocate grew eight times. What hitches today is a breach.
- **The times here are high, by an amount that is not known.** Other sessions kept the machine (Apple M4 Pro, 14 cores, Go 1.26.10) at a load average of 16 to 42 through every run. A time is of the clock, and is given as the range over the runs, or as the mean of a span. The `max` of a span was the machine and not the game, and none is quoted. A share of CPU samples and a count of bytes or allocations do not move with load, so the ranking rests on those. Measure again on a quiet machine before quoting a time from this section.
- The runs, by the letter the tables name them with. The `go` commands also take `-ldflags -linkmode=external`.

  | Run | Command                                                                                                                                 | Workload                                                                   |
  | --- | --------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
  | A   | `bash .agents/skills/profile-game/scripts/collect-headless.sh <out-dir>`                                                                | default map, 6 random scenarios of 10 npcs, mixed, seed 1: 20,060 updates  |
  | B   | the simulator as A runs it, with `-crowd 19` and `-telemetry`                                                                           | 20 npcs: 40,449 updates                                                    |
  | C   | the simulator as A runs it, with `-crowd 39`: once with `-telemetry`, once with `-cpuprofile` and `-memprofile`                         | 40 npcs: 45,000 updates                                                    |
  | D   | `go test -run NONE -bench . -benchmem -count 3 ./internal/game/maps/navmesh ./internal/game/world/level`, and the breach ones again     | the benchmarks of the mesh, the lanes, planning, and a breach              |
  | E   | D with `-bench BreachDefaultMap -benchtime 300x -cpuprofile <file>`, read with `go tool pprof -top -cum -focus world.Breach`            | 300 breaches of the default map                                            |
  | F   | `go run ./cmd/simulate -fixed=false -breach -telemetry`, three times                                                                    | the 7 breaches of the test map                                             |
  | G   | `go run ./cmd/simulate -telemetry`                                                                                                      | the fixed scenarios on the test map: 53,048 updates                        |

- Time in each system, as the mean of its span in ms an update. The other four systems round to 0.000 in every run. In G the whole of `systems` is 0.011.

  | Span                                            | A, 10 npcs | B, 20 npcs | C, 40 npcs |
  | ----------------------------------------------- | ---------- | ---------- | ---------- |
  | `systems`                                       | 0.050      | 0.096      | 0.335      |
  | `game/world/npc.npcMovementSystem`              | 0.037      | 0.071      | 0.287      |
  | `game/world.doorOpenerSystem`                   | 0.005      | 0.011      | 0.022      |
  | `engine/core/physics.movementSystem`            | 0.005      | 0.008      | 0.012      |
  | `engine/core/physics.collisionResolutionSystem` | 0.002      | 0.005      | 0.011      |

- The systems allocate 22 KB in about 265 allocations on each update of A (444 MB over the run, by the allocation profile) and 185 KB on each of C (8.32 GB). Nearly all of it is rows 1, 2, and 4 below. The `allocs/s` the simulator's report gives counts its own tracks and images too, and is not the game's.
- Ranked by what a larger base or crowd will pay, then by how local the fix is. "The systems" is everything under `system.(*Manager).Process`: 0.82 s of CPU samples in A and 12.89 s in C.

  | #   | What                                                                 | Where                                                                                                                                                                                       | Measured (2026-11-30)                                                                                                                                                                                                                                                                                                                                      | Why                                                                                                                                                                                                                                                                                                                  | A fix would probably                                                                                                                                                     |
  | --- | -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
  | 1   | Every npc with somewhere to go plans its whole route on every update | `npcUpdate.planRoute` in `internal/game/world/npc/npc_update.go`, into `Mesh.PlanWhere`                                                                                                     | A: 0.48 s of the systems' 0.82 s of CPU (59%), and 228 MB of their 444 MB (51%), which is 11 KB an update. C: 6.13 s of 12.89 s (48%)                                                                                                                                                                                                                      | The route is not kept: a search and a smoothing for each npc on each update, though the mesh changes only on a breach, and the goal and the blocked spots seldom. [navigation.md](./navigation.md) and [rooms.md](./rooms.md) rely on the replan, so this is a change of design and not a local fix                  | keep the route, and plan again when the goal, the blocked spots, the node the npc stands in, or `World.Navigation` changes                                               |
  | 2   | Each npc gathers every other scientist into a new slice              | `npcMovementSystem.neighbors` in `internal/game/world/npc/movement_system.go`                                                                                                               | A: 153 MB (34% of the systems' bytes), 7.6 KB an update. C: 5.61 GB (67%), 125 KB an update, and 3.02 s of 12.89 s of CPU (23%)                                                                                                                                                                                                                            | Quadratic in scientists, and it allocates twice for each npc: a copy of the collection, and the slice of neighbors. Every step after it then weighs every neighbor, however far away. `physics.BodyIndex` already finds the bodies near a place                                                                      | gather positions and velocities once an update into scratch space kept on the system, and ask the body index for the ones within reach                                   |
  | 3   | A breach builds the whole mesh and every lane again                  | `world.Breach` in `internal/game/world/breach.go`, into `navmesh.Construct` and `navmesh.NewLaneMap`                                                                                        | D: `BenchmarkBreachDefaultMap` 6.9 to 13.7 ms an op, 5.17 MB in 105,457 allocations. E: 2.5 ms of CPU samples inside `Breach` for each breach, 56% of it `Construct` (the polygon differences of `subtract`, then `mergeBounds`) and 43% `NewLaneMap` (all of it `OnMesh`). F: the `breach` span has a mean of 2.4 to 2.9 ms on the test map. Parts below   | Nothing of the old mesh is kept, so the cost follows the size of the base and not of the hole. More of the clock goes to the runtime than to the work: the benchmark takes 6.9 ms or more where 2.5 ms of samples are in `Breach`, and `Construct` alone took 3.5 to 3.9 ms with the collector off (`GOGC=off`)      | build again only the rooms beside the edge, as [rooms.md](./rooms.md) says a larger base will want, and allocate less while doing it                                     |
  | 4   | A collection copies its entities for every caller                    | `Collection.Entities` in `internal/engine/core/ecs/entity/collection.go`                                                                                                                    | A: 73 MB (16% of the systems' bytes), 3.6 KB an update. C: 0.81 GB                                                                                                                                                                                                                                                                                         | The copy is there so that a caller may add or remove an entity while it iterates. About thirty call sites take one on every update or frame, few of them change anything, and several ask inside a loop: `world.Driving` for each door and scientist, `neighbors` for each npc                                       | give a caller that changes nothing a way to iterate without the copy                                                                                                     |
  | 5   | One plan allocates for every node it looks at                        | `search` and `reconstructPath` in `internal/game/maps/navmesh/search.go`, `smoother.smooth` in `internal/game/maps/navmesh/smooth.go`, `Mesh.PlanWhere` in `internal/game/maps/navmesh/mesh.go`  | D: `BenchmarkPlanDefaultMapLongRoute` 16.6 to 18.5 µs, 13.2 KB, 168 allocations; the short route 3.2 µs, 852 B, 31. Test map: 11 to 14 µs, 7.7 KB, 111 (long); 1.5 to 2.1 µs, 153 B, 8 (short); 1.1 to 1.5 µs and none (unreachable). A: `search` is 174 MB of the 223 MB of `PlanWhere`                                                                   | Three maps, and a `nodeInfo` on the heap for each node, in each search. The open set is a map scanned whole for its cheapest node, which is quadratic in the nodes opened. `reconstructPath` copies the path once for each node in it. `PlanWhere` measures the distance to every triangle twice to find its ends     | hold the state of a search in slices by node id, kept on the mesh; take the cheapest from a heap ordered by cost and then id; find the end triangles through a grid      |
  | 6   | Asking where the mesh is looks at every triangle                     | `Mesh.Within`, `Mesh.ClosestPoint`, and `OnMesh` in `internal/game/maps/navmesh/mesh.go`; `NewLaneMap` in `internal/game/maps/navmesh/lanes.go`                                             | C: `npcUpdate.avoidBodies` is 2.20 s of 12.89 s (17%), and `Bound.DistanceTo` 1.78 s from all its callers. D: `BenchmarkNewLaneMapDefaultMap` 1.21 to 1.25 ms in ten runs of eleven, 5 KB                                                                                                                                                                  | `Within` runs over the whole mesh for each npc that avoids, on each update, and `avoid` then tests the velocities it tries against what came back. `NewLaneMap` probes around every triangle with `OnMesh` over every triangle, which is quadratic in the mesh                                                       | bucket the triangles in a grid when the mesh is built (`datastructures.SpatialGrid`, which the body index uses) and ask it                                               |
  | 7   | Every component lookup is two map lookups                            | `Manager.GetComponent` in `internal/engine/core/ecs/component/manager.go`                                                                                                                   | C: 1.57 s of 12.89 s (12%). A: 0.09 s of 0.82 s                                                                                                                                                                                                                                                                                                            | A map by entity id of maps by component type, then a type assertion, for each lookup of each entity by each system. The quadratic loops of rows 2 and 8 multiply it                                                                                                                                                  | fall with rows 2 and 8. Past that, a store for each type of component, indexed by entity                                                                                 |
  | 8   | Every door looks at every scientist                                  | `doorOpenerSystem.Process` in `internal/game/world/door_opener_system.go`                                                                                                                   | 0.005, 0.011, and 0.022 ms an update in A, B, and C: the second costliest system in each                                                                                                                                                                                                                                                                   | Doors times scientists, with a copy of the scientists for each door and of the rovers for each pair (`world.Driving`). Both counts grow with the base                                                                                                                                                                | ask the body index for the bodies near each door                                                                                                                         |
  | 9   | The simulator spends more measuring than the game spends updating    | `Simulation.snapshot` and `Simulation.offMeshDistance` in `internal/game/world/simulation/simulation.go`                                                                                    | A: 3.10 s of 5.81 s of CPU samples (53%), against 0.82 s for the systems. C: the profiled run took 75 s, 12.89 s of it in the systems                                                                                                                                                                                                                      | After each update it tests each actor against every obstacle with `physics.NewContact`, and against every node of the graph. It is not a cost of the game. It is why a large crowd is slow to simulate, and `physics.getSupportPoint` at the top of a simulator's profile is this and not the collision system       | ask the world's body index for the obstacles near each actor                                                                                                             |

- The parts of a breach, from D. The allocations are the same on every run, but for a few of the lane map's.

  | Benchmark                                  | Time an op                                              | Allocated an op         |
  | ------------------------------------------ | ------------------------------------------------------- | ----------------------- |
  | `BenchmarkBreachDefaultMap`                | 6.9 to 13.7 ms over 18 runs                             | 5.17 MB, 105,457 allocs |
  | `BenchmarkConstructDefaultMap`             | 4.0 to 14.7 ms over 18 runs; 1.5 ms of CPU samples      | 4.25 MB, 90,902 allocs  |
  | `BenchmarkNewLaneMapDefaultMap`            | 1.21 to 1.25 ms in ten runs of eleven, 2.72 in the last | 5 KB, about 99 allocs   |
  | `BenchmarkNewWorldWithMapBodiesDefaultMap` | 1.44 to 1.46 ms                                         | 290 KB, 2,825 allocs    |
  | `BenchmarkBuildRoomsDefaultMap`            | 35 to 40 µs                                             | 21 KB, 21 allocs        |
  | `BenchmarkNewMeshDefaultMap`               | 17 to 29 µs                                             | 15 KB, 168 allocs       |
  | `BenchmarkConstructTestMap`                | 1.25 to 1.31 ms                                         | 1.26 MB, 30,450 allocs  |
  | `BenchmarkNewLaneMapTestMap`               | 0.54 to 0.60 ms                                         | 1 KB, 15 allocs         |

- **The "about 5 ms" that [rooms.md](./rooms.md) gives a breach was not reproduced.** On a busy machine the benchmark never came under 6.9 ms, and 2.5 ms of that was work inside `Breach`. Which of the two a quiet machine is nearer is not known. What does hold: the mesh is over half of the work and the lanes most of the rest, the rooms are about 1% of it, and 5 MB of garbage made in one update is a cost of its own.
- The collision system is not in the table. It asks `physics.BodyIndex` for the bodies near each one that can be pushed, and it was the cheapest of the four systems that cost anything at every size of crowd.

### Done since the audit

The table above is what the audit found and is left as it was found. What has been done
about a row is here, with what it measured.

- **Row 5, the search.** A search keeps its state in slices by node id on a
  `navmesh.searcher` that the mesh holds, and takes the cheapest open node from a heap
  ordered by cost and then id. `BenchmarkPlanDefaultMapLongRoute` went from 16.8 µs,
  13.2 KB, and 168 allocations to 8.1 µs, 2.6 KB, and 43, and the short route from 31
  allocations to 13. What is left allocates in `smoother.smooth`. The simulator prints what it
  printed.

- **Row 6, where the mesh is.** The triangles of a mesh are filed in a grid of cells a tile
  wide (`navmesh/triangle_grid.go`). `PlanWhere` finds the triangles at its two ends
  through it, and `Mesh.ClosestPoint` and `Mesh.Within` ask it too. It gives the answer
  that looking at every triangle in order gives, to the bit, which its tests hold against
  doing just that. `BenchmarkPlanDefaultMapShortRoute` went from 2.7 µs to 1.4 µs, and a
  plan to somewhere that cannot be reached on the test map from 1.0 µs to 0.14 µs. Making
  a mesh allocates 38 KB where it allocated 15 KB, in the same 18 µs. `OnMesh`, which is
  handed its triangles, and `NewLaneMap`, which calls it for every triangle, still look
  at every one. The simulator prints what it printed.

- **Row 1, planning every update.** An npc that stands where it stood, with the goal and
  blocked spots it had, in a world whose mesh and locks are as they were, is given the way
  it planned last ([navigation.md](./navigation.md)). With the two above, the mean of
  `npcMovementSystem` on the default map with forty npcs went from 0.28 ms an update to
  0.17 ms (`cmd/simulate -fixed=false -map default -random 2 -crowd 39 -telemetry`, the
  least of three runs of each, on a busy machine). The simulator prints what it printed,
  on the fixed scenarios, `-random` with `-crowd`, `-mixed`, `-breach`, and the default
  map with ten and forty npcs.
- **Row 1, the rest of it.** An npc that is walking follows the nodes it last searched
  for, and searches again about twice a second and when what they were searched for with
  changes ([navigation.md](./navigation.md#decisions)). Searches went from 84% to 95% of
  plans to under 2%. The mean of `npcMovementSystem` on the default map went from 0.15 ms
  to 0.12 to 0.14 ms with forty npcs and from 0.021 ms to 0.012 to 0.014 ms with ten (the
  least of three runs over three seeds, where two runs of one simulation differ by
  0.02 ms). **This one changes what the simulator prints**, and not its totals: over
  seeds 1 to 20 of four workloads as many npcs arrive, and contact and time stuck are
  within the spread between seeds. What a plan costs now is finding the node the npc
  stands in and working out the points through the nodes, on nine plans in ten.

- **Row 2, the neighbors, in part.** The scientists that can be run into are gathered with
  their bodies once an update, and each npc's neighbors are read from those bodies into
  scratch space the system keeps (`npcMovementSystem.neighbors` in
  `internal/game/world/npc/movement_system.go`). They are read for each npc and not once,
  because an npc moved earlier in the update is seen at the velocity it was steered to. On
  the default map with forty npcs (`cmd/simulate -fixed=false -map default -random 2
  -crowd 39`), what the systems allocate went from 940 MB to 117 MB over the 6,513 updates
  of the run, which is 144 KB an update to 18 KB, and the mean of `npcMovementSystem` from
  0.13 ms to 0.09 ms (three runs of each, within 0.006 ms of each other, on a busy
  machine). The simulator prints what it printed. What is left of the row is that every
  npc still reads, and every step after still weighs, every other scientist however far
  away. Asking `physics.BodyIndex` for the ones within reach would end that, and would
  change who an npc sees: the one it waits on for a lane is found among its neighbors
  wherever it is (`npcUpdate.laneBlocker`).

- **Row 1 and row 5, straightening a path.** What straightening writes down as it goes,
  its portals and its points, is kept on the mesh (`navmesh.smoother` in
  `internal/game/maps/navmesh/smooth.go`), and an npc that follows its nodes has the
  waypoints written over the ones it had (`Mesh.FollowInto`). `findSharedEdge` returns two
  points and not a slice of them. `BenchmarkPlanDefaultMapLongRoute` went from 5.9 µs,
  2.6 KB, and 43 allocations to 5.5 µs, 437 B, and 3, the short route from 13 allocations
  to 2, and the long route of the test map from 32 to 2: what is left is the route and
  the waypoints a plan returns. On the default map with forty npcs, as for row 2 above,
  what the systems allocate went from 117 MB to 59 MB over the run, which is 18 KB an
  update to 9 KB, and the mean of `npcMovementSystem` from 0.09 ms to 0.08 ms. Most of
  the 59 MB is row 4. The simulator prints what it printed. An npc that follows its nodes
  still finds the node it stands in on every update (`Mesh.Locate`), which was 2 of the
  36 CPU samples in `npcMovementSystem` of that run and was left alone: the node the
  nearest triangle gives is not the one a cheaper test of the node it last stood in would
  give at an edge that two share.

- **Row 3, the breach, and what was left of row 6.** Three changes, each of which leaves
  the mesh what it was: the hashes of every mesh held in `maps/navmesh/golden_test.go`
  and `world/level/mesh_golden_test.go` did not move, and the simulator prints what it
  printed (`cmd/simulate -random 20 -crowd 6 -breach`, 265 lines). Measured on
  2026-12-01, on a machine other sessions kept busy.
  - A breach and a seal build the base again with `Base.Rebuild`, which triangulates
    only the rooms of the mesh beside the edge ([rooms.md](./rooms.md#breaching-a-wall)).
    Over the 179 walls and doors of the default map it takes 0.15 to 2.5 ms and 1.1 ms
    in the mean, where building the whole map takes 1.9 ms. The default map is four
    rooms of the mesh and one of them is most of it, so most edges cost that room.
  - `subtract` takes every wall and door near a polygon out of it at once, where it took
    them out one at a time, each a pass over the polygon. `BenchmarkConstructDefaultMap`
    went from 3.8 ms, 4.25 MB, and 90,902 allocations to 1.9 ms, 1.43 MB, and 25,033,
    and the test map from 1.26 MB to 0.68 MB. Every build pays less, the first of a game
    included.
  - `NewLaneMap` asks the grid of the mesh whether a point is on it
    (`triangleGrid.any`), where it handed `OnMesh` every triangle for each point.
    `BenchmarkNewLaneMapDefaultMap` went from 1.19 ms to 0.12 ms.

  `BenchmarkBreachDefaultMap`, which opens the wall between the two largest rooms, went
  from 6.7 ms, 5.19 MB, and 106,101 allocations to 2.7 ms, 1.57 MB, and 24,523. What is
  left is one room built whole: `diffAll` is 60% of the bytes and `mergeBounds` 28%.
  `OnMesh` itself still looks at every triangle it is handed, which the npcs hand it
  from `Mesh.Within`.

- **Rows 4, 7, and 8, and what was left of row 2.** Measured on 2026-12-01 with runs A
  and C (`collect-headless.sh`, and with `CROWD=39`), at a load average of 7 to 9. The
  simulator prints what it printed on both, on `-random 20 -crowd 6 -breach`, and on the
  default map with another seed.
  - Row 4: `Collection.Entities` hands out the collection's own slice, and a change to a
    collection that has been handed out writes another ([engine.md](./engine.md)). It was
    310 MB of the systems' 402 MB in C, and is none.
  - Row 7: the components of a type are a slice by entity id, which a `TypedManager`
    keeps. `GetComponent` was 0.78 s of the systems' 3.31 s in C, and is in no line of
    the profile's first sixty.
  - Row 8: the door opener reads what it asks of the scientists once an update, into space
    it keeps, where each door looked up the body, the health, and the rover of each
    scientist. Its mean went from 0.018 ms to 0.002 ms in C. It still holds every door
    against every scientist, which is now a few comparisons of numbers.
  - Row 2: an npc weighs the neighbors it could meet inside the avoidance horizon
    (`withinReach` in `world/npc/avoidance.go`), where it worked out for each velocity it
    tried when it would meet every scientist on the base. `avoid` went from 0.96 s to
    0.44 s in C. A collision past the horizon weighed nothing, so no answer changes.

  | Run            | `systems` mean      | CPU samples in the systems | Allocated by the systems           |
  | -------------- | ------------------- | -------------------------- | ---------------------------------- |
  | A, ten npcs    | 0.018 to 0.009 ms   | 0.35 s to 0.11 s           | 72.6 MB to 11.3 MB (3.6 to 0.6 KB an update) |
  | C, forty npcs  | 0.091 to 0.043 ms   | 3.31 s to 1.60 s           | 402 MB to 93 MB (8.9 to 2.1 KB an update)    |

  What is left in C is the npcs: `npcMovementSystem` is 0.032 ms of the 0.043 ms.

- **Row 9, the simulator's measuring.** `Simulation.snapshot` asks for a contact with an
  obstacle only where the bounds of the two overlap, and keeps the bounds of an obstacle
  until it moves (`staticBody.coverBound`). In A, `snapshot` was 3.66 s of 4.77 s of CPU
  samples; the profiled run went from 5.45 s to 1.31 s, and the tests of
  `world/simulation` from 2.7 s to 0.7 s as the least of three, under a load of 11. The
  text of the run is the same to the byte. It is not the body index the row proposed, and
  `offMeshDistance` still looks at every node of the graph (0.14 s of the 4.77 s).

- **Drawing, measured, and rows 1 and 4 of the table below.** The unattended run of the
  game on the default map (30 s, a load of 12) had a frame of 1.15 ms in the mean and
  3.8 ms at p99: 0.52 ms in the swap, 0.55 ms asleep, 0.16 ms in the render systems, and
  0.03 ms in the update. Nothing drawn is near a frame of the display. What it found was
  garbage, 8.4 MB a second and 79 collections in the run:
  - `maps.WithAestheticBits` was 152.8 MB of the 240.9 MB allocated (63%). The base
    renderer keeps what it derived for as long as the tiles are what they were
    (`BaseRenderer.decoratedTileMap`), which it finds by comparing them on every frame,
    since neither an edit nor a breach tells it.
  - `SpriteBatch.render` moved the slice of vertices to the heap on every flush, to hand
    it to `gl.Ptr` (985,000 objects, 38 a frame, which is also the number of draw calls a
    frame). It hands over a pointer to the first value.
  - `ShaderProgram.SetProjectionMatrix` looked its uniform up through GL and made a
    buffer on every `Begin` (314,000 objects, 12 a frame). The program looks its uniforms
    up once when it is linked and keeps the buffer.
  - The door render system built a slice of option functions for each door (352,000
    objects). It fills in a `DrawOptions` and calls `DrawWithOptions`.

  After, the same run allocated 1.35 MB a second with 14 collections, and
  `baseRenderSystem` went from 0.060 ms to 0.038 ms, under a load of 19 where the first
  run had 12. None of the four is in the allocation profile any longer: what allocates
  now is the npcs.

### Drawing: read, not measured

Not measured by the audit: a window cannot be opened in the sandbox it ran in, and nothing headless draws. The run that came after, and what it changed in rows 1 and 4, is under [Done since the audit](#done-since-the-audit). These come from reading `internal/game/client/render`, `internal/game/client/maprender`, and `internal/engine/window/rendering`, and no number stands behind any of them. The run that would measure them is the unattended one of the `profile-game` skill, read from the spans of the render systems.

| What                                                                     | Where                                                                                                  | Why it looks costly                                                                                                                                                                                                                                                  | A fix would probably                                                                                              |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| The drawing-only tile bits are derived from the whole map on every frame | `BaseRenderer.Render` in `internal/game/client/maprender/base_renderer.go` (`TODO - cache`)            | `maps.WithAestheticBits` clones the tile map and passes over every tile of it twice, in view or not, and the clone is garbage by the end of the frame. The cost follows the size of the map and not of the view                                                      | keep the result, and derive it again when the map is edited or breached                                           |
| Each tile in view is asked for every kind of bit, twice                  | `BaseRenderer.drawTiles` in the same file                                                              | For each tile in view it walks all of `maps.TileBitIndexes`, looks each up in a map of textures, and tests the bit, once for the floor and once for the rest. Only the tiles in view are walked (`maps.TilesIn`)                                                     | read the bits of a tile once and walk the ones set, with the textures in a slice by bit                           |
| Every render system flushes a batch of its own                           | `SpriteBatch.Begin`, `End`, and `render` in `internal/engine/window/rendering/spritebatch.go`          | Gameplay adds about twenty render systems (`internal/game/client/gameplay/gameplay.go`), and each of the ones read has a `Begin` and an `End` of its own. `Begin` sets the program and its uniforms, and each flush uploads the buffer and draws. A change of texture flushes too | begin and end once around all of them, so that a flush happens only when the texture changes or the batch is full |
| Render systems copy their collections and allocate options               | `doorRenderSystem.Process`, `scientistRenderSystem.Process`, and others of `internal/game/client/render` | Row 4 above, on every frame. The door system also builds a slice of options for each door, and `world.Driving` copies the rovers for each scientist drawn                                                                                                            | fall with row 4; hand the door's options over directly                                                            |
| The prompt beside the player searches every door on every frame          | `interactionRenderSystem.Process` in `internal/game/client/render/interaction_render_system.go`        | `world.InteractableFor` measures the distance to every door and rover, and `world.Choices` builds a slice, each frame, to decide whether one key is drawn                                                                                                            | ask the body index for what is in reach, or keep what the update worked out                                       |
