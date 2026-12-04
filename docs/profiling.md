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

  `/debug/telemetry?format=json` is the report as JSON, and `reset=1` starts a new window after answering. `LUNAR_FEVER_START=gameplay`, which skips the menu for such a run, is read by `cmd/lunar-fever/main.go` and not here. A run nobody is listening to sets `LUNAR_FEVER_VOLUME=0`, which opens no sound device ([audio.md](./audio.md)).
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
- **The rate the game is going at is printed on the terminal it was started in**, as the last line of the debug panel, once a second and without drawing anything in the window ([client.md](./client.md#the-debug-overlay)): updates and frames a second, the time of a frame, and draws a frame. Read it there when a change should make the game faster, since a rate drawn into the window is slower for it. It is the engine's count (`window.Config.OnRates`). A run whose terminal is not one, such as a pipe, prints nothing.
- There is no frame budget to sleep out: the game updates and renders as fast as it can ([engine.md](./engine.md#the-loop)), and `sleep` is only the wait for a whole millisecond to tell an update of. Read the cost of a frame from the means of `update` and `render` and the rate at the top of the report, which rises as they fall. In the real game most CPU samples are `runtime.cgocall` into GL, so read render cost from telemetry and not from a CPU profile.
- The `profile-game` skill (`.agents/skills/profile-game`) covers collecting, reading, validating a fix, and building a PGO profile. The profile goes beside the game's `main.go` as `default.pgo`, where `go build` finds it. None is checked in today.

## What is expensive today

Measured on 2026-12-01. **This section says what is costly now and nothing of how it came
to be.** A fix takes its row out, a new measurement replaces the numbers and the date, and
what was found and fixed before is in the history of this file. Each row has a line in
[plans/debt.md](./plans/debt.md).

- **Nothing in the update is felt today.** Ten npcs on the default map cost 0.007 ms an
  update and forty cost 0.033 ms, where a frame of the game is about a millisecond. That is
  the size of this base: what a larger one costs is in [Scale](#scale). What grows with the
  crowd is the movement of the npcs, which is three quarters of the update with forty. The one thing that takes milliseconds is a breach beside a large room.
- **The times here are high, by an amount that is not known.** Other sessions kept the
  machine (Apple M4 Pro, 14 cores, Go 1.26.10) at a load average of 12 to 31 through every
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
  | `systems`                                       | 0.007      | 0.033      |
  | `game/world/npc.npcMovementSystem`              | 0.004      | 0.025      |
  | `engine/core/physics.collisionResolutionSystem` | 0.001      | 0.004      |
  | `game/world.doorOpenerSystem`                   | 0.000      | 0.002      |
  | `engine/core/physics.movementSystem`            | 0.001      | 0.001      |

- The systems allocate 21 bytes on each update of A (0.42 MB over the run, by the
  allocation profile) and 0.1 KB on each of C (4.5 MB), most of it where an npc plans a
  way or looks for a place to step aside to. The contacts of a step, the lanes a route
  goes through, the npcs asking others to move, and the steering are held in place or on
  their system and allocate nothing. The `allocs/s` the simulator's report gives counts
  its own tracks and images too, and is not the game's.
- Ranked by what a larger base or crowd will pay. "The systems" is everything under
  `system.(*Manager).Process`: 0.07 s of the 0.59 s of CPU samples in A, and 0.83 s of the
  2.93 s in C. The simulator's own measuring of each actor (`Simulation.snapshot`) is
  0.44 s of C, and is not a cost of the game.

  | #   | What                                                           | Where                                                                                                                                     | Measured                                                                                                                                                                                                                       | Why                                                                                                                                                                                                                                              | A fix would probably                                                                                                                                             |
  | --- | -------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | 1   | Keeping clear of the others is a quarter of the update         | `npcUpdate.avoidBodies` and `avoid` in `internal/game/world/npc/avoidance.go`, `navmesh.OnMesh`                                          | C: `avoidBodies` is 0.23 s of the systems' 0.83 s (28%), 0.20 s of it in `avoid` and 0.03 s in `OnMesh`                                                                                                                        | `avoid` weighs up to 51 velocities, each against every body that could be met inside the avoidance horizon. Those bodies are found through a grid of the crowd (`crowd.around`) and no longer by reading every scientist, but on a base as small as this one most of a crowd of forty is in reach of each npc, so there are as many to weigh as there were. `OnMesh` looks at every triangle that `Mesh.Within` hands it, which are the ones within 24 units: the grid of the mesh files triangles by the tile and would hand it no fewer | weigh each velocity against fewer bodies: most of those in reach are not in the direction being weighed                                                                                                                          |
  | 2   | An npc that follows its nodes still works out its way          | `npcUpdate.planRoute` in `internal/game/world/npc/npc_update.go`, into `Mesh.FollowInto` and `Mesh.Locate`                                | C: 0.26 s of the systems' 0.83 s (31%), of which 0.04 s is the searches (`Mesh.PlanWhere`) and 0.12 s the lanes (`negotiateLane`)                                                                                              | It finds the node it stands in and the points through its nodes on every update. The node the nearest triangle gives is not the one a cheaper test of the node it last stood in would give, at an edge that two share ([navigation.md](./navigation.md#decisions)) | be left alone until it is more than this                                                                                                                         |
  | 3   | A breach beside a large room builds all of that room again     | `world.Breach` in `internal/game/world/breach.go`, into `navmesh.Base.Rebuild`                                                            | D: `BenchmarkBreachDefaultMap`, the wall between the two largest rooms, 2.8 ms, 1.57 MB, 24,521 allocations. Over the 179 walls and doors of the default map, 0.15 to 2.5 ms and 1.1 ms in the mean                            | The triangles of a room are cut from its whole outline, so less than a room cannot be built, and the default map is four rooms of the mesh with one most of the base ([rooms.md](./rooms.md#breaching-a-wall)). `diffAll` is 60% of the bytes and `mergeBounds` 28% | allocate less in those two. A base of many rooms behind doors already pays only for the rooms at the hole                                                        |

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
  each one that can be pushed, and is an eighth of the update with forty npcs.

### Drawing

Run W. **Nothing drawn is near a frame of the display**: a frame of the game was 1.15 ms
in the mean and 3.8 ms at p99, of which 0.52 ms was the swap, 0.55 ms the wait for a whole
millisecond, 0.16 ms the render systems, and 0.03 ms the update. `baseRenderSystem`, the
costliest of the render systems, is 0.038 ms. The game allocates 1.35 MB a second, nearly all
of it the npcs, with 14 collections in the run.

**What drawing was and is.** [The plan that changed it](./plans/completed/sprites-draw-from-packed-atlases.md)
has the steps; these are the measurements, on the default map at about 930 frames a second, which
is what the loop allows (the wait for a whole millisecond holds it under 1000, so the rate
does not show a gain here, and the means of the spans do):

| | Before | After |
| --- | --- | --- |
| Draws of the buffer to the card, for a frame | 38 (14 `Begin`s, 645 sprites) | 3 |
| `render`, mean | 0.487 ms | 0.422 ms |
| `scene`, mean | 0.074 ms | 0.035 ms |
| The render systems of the scene, mean | 0.065 ms | 0.017 ms |
| `scientistRenderSystem`, mean | 0.023 ms | 0.001 ms |
| `BaseRenderer.Render`, 32 by 18 tiles, hidden window | 131 µs | 24 µs |
| A 20 character line of text | 302 ns | 24 ns (prepared) |

Most of the 38 draws were changes of texture and not systems: the scientists were 22 of
them, a body and then a head from files of their own for each of eleven, and the rover 3.
Now the art is one atlas and the batch holds a frame's draws until something about them
changes ([engine.md](./engine.md#drawing)): the scene, the composite, and the interface.
Each tile in view was looked up in a map of textures for every kind of bit and drawn through
option functions, and is now read once and tested against the textures that exist
(`tileLayer`). A rectangle is four vertices and six indices, with a corner of 24 bytes, so a
sprite is 96 bytes sent where it was 216; that is no faster on this machine and is a third of
the data. What the player could work at is looked for once an update (`client.Reach.Update`, 52
ns, no allocations), and the interface lays out no text that does not change.

What is left comes from reading `internal/game/client/effects`, `internal/game/client/maprender`,
and the render systems. None has a number behind it but the dust step (`BenchmarkDustStep`,
10 µs for 1,311 motes, no allocations).

| What                                                            | Where                                                                                           | Why it looks costly                                                                                                                                                                                                                                                              | A fix would probably                                                                                              |
| --------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| The tiles are compared on every frame                           | `BaseRenderer.decoratedTileMap` in `internal/game/client/maprender/base_renderer.go`            | The bits that exist only for drawing are kept for as long as the tiles are what they were, which the renderer finds by comparing them, since neither an edit nor a breach tells it. The cost follows the size of the map and not of the view                                     | have the tile map count its changes, and compare the count                                                        |
| Every moving body is measured against every mote of dust        | `dustModel.disturb` in `internal/game/client/effects/dust.go`                                   | A square root for each body and each mote, up to 3,072 motes, with no rejection by squared distance and no grid: with thirty bodies moving that is about 92,000 roots a frame                                                                                                   | reject on the squared distance first, or find the motes near a body by tile                                       |
| Every mote asks the world for the air at its point              | `dustModel.move`, through `dustAir`                                                             | Per mote, per frame: the room at its point, that room's pressure, and the force of every burst, though a mote is mostly in the tile it was in                                                                                                                                  | keep the pressure of a tile for a frame                                                                           |
| The composite is a full pass when nothing moves the picture     | `Composite.Render` in `internal/game/client/effects/composite.go`                               | The scene is drawn into a target of the size of the window and copied over the window by a shader on every frame, with no distortion and no wind                                                                                                                                 | draw the scene to the window while there is nothing in the distortion buffer and no burst                         |
| The flow field is worked out and sent whole while a burst goes  | `flowGrid.fill` and `FloatTexture.Update` in `internal/game/client/effects/flow.go`             | Every tile of the map, on every frame that a burst is under way: nothing on the default map (33 by 23), and linear in the size of a map                                                                                                                                         | only the rows near a burst                                                                                        |

## Scale

`cmd/scale` measures what the update costs as the base and the crowd grow, which the default
map (four rooms, ten npcs) cannot show. The `engine-scale` skill (`.agents/skills/engine-scale`)
is the procedure; this is the reference for what exists and the last measurement.

- `internal/game/world/simulation/scale` builds the workload. `NewLayout(rooms)` is a grid of
  rooms of 8 by 6 tiles as square as the number allows, each joined to its neighbors by a wall
  with a door of one tile in it, and each with a short wall in it. `NewWorkload` puts npcs on
  tiles of their own on a world over it (`systems.NewWorld`, so the systems are the game's and
  the simulator's), with the behaviors of `-mixed`, and `Step` sends each npc that has nowhere
  to go to a random tile before it runs the systems. A run of any length is the same work
  throughout. It reads no clock; the same rooms, npcs, and seed give the same map, the same
  walks, and the same `Digest` on one kind of processor (some fuse a multiply and an add, and
  some do not).
- **What is the same for the same flags** is printed under `workload`: the tiles, static
  bodies, navigation nodes, npcs, how many walks were started, and the digest of where every
  npc ended. `cmd/scale/main_test.go` runs the command twice to hold it to that. A change to
  the room size, the behaviors, or how an npc is sent somewhere makes every earlier number
  mean something else.
- **What is not** is printed under `measured`: the build of the base (`world ms` is the
  navigation mesh, the rooms, and the bodies of the walls, and the one cost of a large base
  before anything moves), the mean, p50, p99, and max of a step, the mean per npc, how the step
  grew from the size before as an exponent of the npcs (`n^1` is linear, and it is called
  `superlinear` past `n^1.25`), allocations and bytes a step, collections, and the live heap.
  Each size is run `-repeat` times (3) and the run with the least mean step is reported,
  because other work on the machine only adds to a time. A step is the systems and sending an
  idle npc somewhere, over `-steps` (1500) after `-warmup` (500) that are not measured.
- The flags:

  | Flag                          | Does                                                                                                      |
  | ----------------------------- | --------------------------------------------------------------------------------------------------------- |
  | `-rooms n`, `-npcs n`         | one size: `n` rooms and `n` npcs (3 for each room when not given)                                         |
  | `-ladder rooms\|crowd`        | a series of sizes: `rooms` grows the base and the crowd together from 4 rooms, `crowd` grows the crowd on 64 rooms |
  | `-rungs n`                    | the first `n` sizes of a ladder; its standard four when zero, up to five (1,024 rooms, 1,280 npcs)         |
  | `-seed n`, `-steps n`, `-warmup n`, `-repeat n` | the workload and how it is measured                                                     |
  | `-json file`                  | writes the report as json                                                                                 |
  | `-baseline file`, `-tolerance pct`, `-strict` | compares with an earlier `-json` report: a size is `slower` past the tolerance (25) and `allocates more` past 10% and two a step, and either is exit status 1 with `-strict`. A time is judged only against a machine of the same OS, architecture, and cores, and a digest only against the same seed and steps |
  | `-cpuprofile`, `-memprofile`  | write profiles of the last run of the last size. `-profile-phase steps` (the default), `build`, or `all` says what the cpu profile covers; the allocation profile holds the build as well |
  | `-telemetry`                  | prints the time of each system for the last size                                                          |

- `.agents/skills/engine-scale/scripts/run-ladder.sh <out-dir>` runs both ladders, writes their
  reports, and profiles 256 rooms with 768 npcs. `BASELINE=<an earlier out-dir>` compares each
  with its report.
- It does not run the player, a breach, a burst of air, the dust, or any drawing.

### What scales badly today

Measured on 2026-12-04 on an Apple M4 Pro with 14 cores and Go 1.26.11, at a load average of
about 6 to 7 (so the times are upper bounds), as `run-ladder.sh` runs it. **This section says
what is costly now and nothing of how it came to be**: a fix takes its row out, and a new run
replaces the numbers and the date.

- **The cost of an npc grows with the size of the base and with the crowd.** Where it would be
  flat, a step costs each npc more at each size, and a step at 256 rooms spikes to 40 ms at
  p99, which is five frames of a 120 Hz display.

  | Size       | Rooms | Npcs | Step ms | µs/npc | Growth   | p99 ms | Allocs a step | Build ms |
  | ---------- | ----- | ---- | ------- | ------ | -------- | ------ | ------------- | -------- |
  | rooms-0004 | 4     | 12   | 0.017   | 1.44   |          | 0.05   | 2             | 1.5      |
  | rooms-0016 | 16    | 48   | 0.101   | 2.11   | n^1.28   | 0.22   | 7             | 8        |
  | rooms-0064 | 64    | 192  | 0.738   | 3.84   | n^1.43   | 3.4    | 30            | 67       |
  | rooms-0256 | 256   | 768  | 5.80    | 7.55   | n^1.49   | 40     | 129           | 756      |
  | crowd-0010 | 64    | 10   | 0.025   | 2.53   |          | 0.15   | 1             | 66       |
  | crowd-0040 | 64    | 40   | 0.108   | 2.69   | n^1.05   | 0.78   | 3.5           | 67       |
  | crowd-0160 | 64    | 160  | 0.533   | 3.33   | n^1.15   | 2.7    | 25            | 66       |
  | crowd-0640 | 64    | 640  | 4.40    | 6.87   | n^1.52   | 7.7    | 161           | 65       |

- **Planning and following a route is most of it at scale.** The npc system is 95% of a step at
  every size. In a profile of 256 rooms, `planRoute` is 66% of the CPU samples of the steps
  (`plan` 62%, of which `Mesh.PlanWhere` is 25% and following the nodes with `Mesh.FollowInto`
  and `Mesh.Locate` 38%) and `avoidBodies` is 19%. Inside the mesh, `smoother.smooth` is 17%, most of it
  `crossingPoint` (16%), `math.BoundsOf` is 10% flat, `findSharedEdge` 8%, and `Mesh.Locate`
  21%. The flat share of `BoundsOf` and of `findSharedEdge` says that each is called far more
  often than it is expensive: the source of the calls was not read. At four rooms the same functions are small, which is why
  [the table above](#what-is-expensive-today) ranks `planRoute` second and leaves it alone.
- **Allocations a step grow faster than the crowd**: 2 at 12 npcs, 129 at 768, and 161 at 640
  npcs on 64 rooms, with collections in the measured steps from 64 rooms up. Most are
  likely the path an npc plans: `alloc_objects` of `allocs.pprof` says which.
- **Making a base grows faster than its rooms**: 1.5 ms for 4 rooms, 67 for 64, 756 for 256,
  where the rooms are 64 times as many and the time 500. It is the one cost of a large map that
  is paid on loading, and a breach beside a large room pays part of it
  ([What is expensive today](#what-is-expensive-today), row 3). `-profile-phase build`
  profiles it.
