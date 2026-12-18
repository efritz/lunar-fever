# Telemetry and profiling

**Kind:** explanation

What measures the game, how it behaves, and what it costs today. The `profile-game` skill
(`.agents/skills/profile-game`) is the procedure for finding and fixing a hot spot, and
[how to profile a slow frame](../how-to/profile-a-slow-frame.md) is the way in to it. The
variables and flags are looked up in [environment variables](../reference/environment-variables.md)
and [scripts and commands](../reference/scripts-and-commands.md).

Two linters in `dev/linters` hold the rules for spans: `telemetry_span_end` (a span that is
started is ended on every path) and `telemetry_span_name` (a name is a lower_snake_case
constant).

- Telemetry (`internal/engine/core/telemetry`) times spans that nest. `frame` holds `sleep`, `update`, and `render`. Under `update` the window adds `input`, and under `render` it adds `clear`, `swap`, and `poll`. A system manager adds `systems` with one span for each system under it, and the view manager one for each view, named for the type (`telemetry.StartFor`). `init` is the one span outside a frame. It records only when asked to and a span costs about 2 ns when it is not. Bracket new work with `telemetry.Start(name)` and `span.End()`.
- **Spans are started and ended on the game loop's goroutine, and end in the opposite order to the one they began in.** Taking a report (`telemetry.Take`) and starting a new window (`Reset`) are safe from any goroutine.
- The report is a table with a row for each span, indented under the span that holds it, costliest first: calls, share of the time, share not spent in spans under it, mean, percentiles over its last 1024 calls, and the longest. Above it are the rates of updates and frames, which are zero without a window, and what the garbage collector did.
- `internal/engine/core/profiling` reads environment variables so the game needs no flags. The variables, with what each does, are listed in [environment variables](../reference/environment-variables.md#profiling); `/debug/telemetry?format=json` is the report as JSON, and `reset=1` starts a new window after answering. `LUNAR_FEVER_START=gameplay`, which skips the menu for such a run, is read by `cmd/lunar-fever/main.go` and not here. A run nobody is listening to sets `LUNAR_FEVER_VOLUME=0`, which opens no sound device ([audio.md](./audio.md)).
- A profile asked for by itself does not turn telemetry on, so that a profile used to guide optimization does not include the cost of measuring. Anything that writes an allocation profile samples one allocation in every 4 KB, where the default of one in 512 KB leaves the profile of a game almost empty.
- An interrupt (control-C) stops a profiled run the way closing the window does, so that the profiles are still written.
- `cmd/simulate` takes `-cpuprofile`, `-memprofile`, and `-telemetry`, and the rest of the flags listed in [scripts and commands](../reference/scripts-and-commands.md#the-flags-of-cmdsimulate). Its workload is deterministic for a seed, so it is how a change to the update systems is measured before and after. Its output is also the check that a refactor of npc movement changed nothing: run it with `-random` and `-crowd`, each with a count, before and after and compare the text. Everything it prints but the last line, which names the directory the images went to, is the same for the same flags; `cmd/simulate/main_test.go` runs the command (`run`) to hold it to that.
- Measuring and presenting are two packages. `internal/game/world/simulation` runs a scenario and measures it (`Track.Metrics`, `Summary`), and `simulation/report` turns what was measured into the lines `cmd/simulate` prints and the images it writes (`report.Metrics`, `report.Summary`, `report.Render`). A new number is added to the first and printed by the second, and the simulator does not import the report.
- It prints a line for each npc of each scenario, and then totals: how many arrived and how long they took, frames in contact with an obstacle and with a body, time stuck (slower than `constants.RestingSpeed` for a quarter of a second with somewhere to go), how many ended blocked and behind what, and the number of updates. It writes a picture of each scenario: the mesh, the walls, the path first planned, the trail each body left (orange where it was off the mesh), and its collider wherever it touched something.
- The fixed scenarios (`simulation.FixedScenarios` in `internal/game/world/simulation`) only mean something on the map built by `maps.NewTestMap`. `TestFixedScenarios` runs them all and lists the ones whose npc is not expected to arrive.
- `cmd/simulate -breach` adds the scenarios in which a wall or door goes during the run (`simulation.BreachScenarios`): a hole in the hull of a room of npcs that are standing and of ones that are walking, a wall between two rooms, a door with an npc under it, a hull and then a wall, an edge with nothing on it, and a breach before the first update. They are of the test map too, so `-breach` with `-map` is an error. They are not part of the fixed scenarios, and a run without a breach prints nothing of breaches, so the text that a change to npc movement is compared by is as it was.
- A scenario lists its breaches (`Scenario.Breaches`: a time and an edge, named as `maps.TileMap.SetEdge` is told). Each is made by `world.Breach` between two updates, before the first that begins at or after its time. A breach cannot be undone, so `Simulation.Run` gives a scenario with any a world of its own on a copy of the map, and the simulation it was asked of is never breached. The image of such a run is drawn over that world as the run left it: the mesh and walls of the end, with each edge that went in pink.
- A run with a breach prints, after its bodies, a `breach` line for each (when, which edge, the room on each side and its pressure before, the rooms merged, how many rooms are left), an `air` line (rooms left with less air than a sealed room, bodies that ended outside, the fastest a burst carried one), and a `swept` line for each body a burst pushed on (for how long, how far in a straight line, its peak speed, where it ended). The totals gain a line counting breaches and bodies outside. The other numbers are measured against the world as it is at each update: off-mesh distance is to the mesh of that moment, so a body carried outside is off the mesh for the rest of the run, and a wall that has gone is not an obstacle to be in contact with. An npc that was sent nowhere prints as `never arrived`, with how far it ended from where it started.
- `simulation.AirLockScenarios` are scenarios on `maps.NewAirLockTestMap`, a row of two rooms with an air lock between them, and `cmd/simulate -air-lock` runs them (not with `-map`, `-breach`, `-poison`, `-infect`, or `-suspicion`, which are of other maps): a scenario carries what it places over its map as a `level.Level` (`Scenario.Base`: air locks, switches, surface, vents, objects, rovers), made by `level.PlaceBase` as a level's is, and runs on a world of its own, as one with a breach does, and what the world would not make is `Result.Problems`; `simulation`'s tests run them too. `Result.OpenTogetherMs` is how long both doorways of an air lock were open, which is zero, and `Scenario.Each` is called with the world after every update for a test to measure what a run does not. `air-lock-out-sealed` and `air-lock-out-open` are the same crossing of the surface in a suit (`Scenario.Wears`), and their lines end with the health the npc ended with: 100 with the helmet shut, and as much lost as with no suit when it is open.
- `cmd/simulate -poison` adds the scenarios in which poison is released (`simulation.PoisonScenarios`, on the test map, so `-poison` with `-map` is an error): a puff in room A with scientists near it and out of its reach, the same puff with a hole in the hull from the first update, a scientist who walks through a puff, a puff in room A with a vent to room B, and a release of nothing. A scenario lists its vents in its base (`Scenario.Base.Vents`, pairs of floor tiles, which give it a world of its own), and a run with some that poison reached prints a `vent` line for each (when poison was first in the room of its second end at the end of an update). A scenario lists its releases (`Scenario.Releases`: a time, a point, a count) and a seed (`Scenario.Seed`) for the motes of its world. A release is made by `world.Emit` between two updates, before the first that begins at or after its time. Poison is left in the air and infects whoever is in it later, so `Simulation.Run` gives a scenario with any release a world of its own on a copy of the map, as it does one with a breach, and the world that was asked is never poisoned. A run that made some poison prints, after its bodies, a `poison` line (how many motes at when, how many of the bodies were infected) and an `infected` line for each (who, and by the end of which update), and the totals gain a line counting releases and bodies infected. The same scenario run twice prints the same, since the motes draw on the seed of the world and nothing else does; a run with no poison prints what it always has. The run ends when the bodies have settled and no poison is left in the air, which is some thirty seconds at most.
- `cmd/simulate -routine` adds the scenarios in which npcs keep the routine of a freight handler, on the test map (`simulation.RoutineScenarios`, so `-routine` with `-map` is an error): a loop between a stop in room A and one in room B, two begun at different steps, and one with a stop in the sealed closet that no walk reaches, given up after the six seconds the scenario sets. `simulation.DeliveryScenarios` run with them: a handler takes a sample case out of a receiving locker, stands at a bay, and puts it back, and one begun at the step that puts it in with none to put, which the locker refuses. A body that keeps a routine is never idle, so the run lasts the whole scenario; each prints a `routine` line of the stops it took and when it began each.
- `cmd/simulate -robot` adds the scenarios of a robot vacuum on the test map (`simulation.RobotScenarios`, an `Actor` with `Robot` set, which is never idle, so the run lasts the whole scenario): `robot-sweeps`, in which it sweeps room A, goes to room B and sweeps it past a scientist standing at the head of one of its columns, and flees a carrier that comes up the corridor from room C, once or twice and not back and forth, and is calm again, and `robot-reroutes`, in which a scripted body stands in the doorway from room A to room B and the robot, blocked there, gets into room B by the corridors and room C. Each prints a `robot` line (`Result.Robots`): the rooms it went to, swept, and cleaned, when it fled whom and was calm, each with the update it happened in, and the longest it was blocked.
- `cmd/simulate -infect` adds the scenarios in which an infected scripted body, an `Actor` with `Carrier` set, stands in for the player (`simulation.InfectionScenarios`, on the test map, so `-infect` with `-map` is an error): a carrier that stands beside an npc, which is infected after `Tuning.Body.InfectionMs`, with one behind a wall and one out of reach that are not, a carrier that infects the only npc there is, which is the last host (the fever wins at `Tuning.Body.InfectionMs`), a carrier in room A whose hull is breached from the first update with an npc far from it that is not infected, so that it dies of the lost air with nobody infected (the fever loses; a later breach keeps the run open until it does), and a carrier that walks past an npc and infects nobody. The carrier takes the `player` tag and is infected when it is made, so the infection system sees it as the controlled body. **Nobody is infected by being near**: a carrier has `Actor.Infects`, the name of the actor it is to infect, and on every update that nobody is being infected the run has it begin on that actor if it can (`world.StartInfection`, as a player chooses *Infect* from the menu), so one that walks past leaves the infection as it goes out of reach, and one that stands beside the actor completes it. An infection that is under way keeps a run from settling. What a carrier infects stays infected, so `Simulation.Run` gives a scenario with a carrier a world of its own, as it does one with a breach. The `infected` lines print for any run that infected someone. **A run that had a carrier prints an `outcome` line** saying how the game stood: the fever won or lost and at which update (`Result.Outcome`, `Result.OutcomeAtMs`, from `GameWon` and `GameLost`), or that it was still being played, with the hosts that the run ended with (`Result.Hosts`). A run with a player also notes the suspicion of each of its npcs (`Result.Suspicions`: the peak in points and the update it began to watch in, or -1), which an npc that is still suspicious keeps from settling. `cmd/simulate -suspicion` adds `simulation.SuspicionScenarios` (on the test map, so not with `-map`), in which a carrier goes back and forth in room A in front of an npc that faces up, and prints a `suspect` line for each npc: *walks* (peak 0), *runs* (the npc watches after the time of running it takes, and the carrier slows to turn, so later), *charge* (a charge carried at a walk, which is watched from the quicker rate), *hidden* (a run behind a wall stub, seen by nobody), *looks-away* (two npcs: the one turned away sees nothing of the run while it is calm, is made wary by its neighbor, which it sees watching, and then catches a little of the run from the side with its wider cone, which takes it a little above the spread cap and not to the watch), *infects* (a carrier that infects the npc beside it, with a witness three tiles off turned toward it, which watches from the quicker rate of infecting, before the infection is done at 3000 ms, while the one infected is not alarmed by the act, and is made a little wary by the witness it sees watching), and *infects-hidden* (the same with the witness behind the wall stub, which sees nothing). The `alarm-answer-*` scenarios are of the answer to an alarm ([world.md](./world.md#suspicion)), and print an `answer` line for each answer (`Result.Answers`, an `AnswerRecord` of the alarm's tile, the answerer, the updates it was sent, began to look, and ended in, -1 for one that did not, and whether it cleared the alarm, which an answer still going on keeps from settling): *clear* (as `suspicion-alarm`, with a second npc in room C that sees nothing of the carrier, which is sent in the update the alarm is raised, arrives, and clears it `LookMs` later), *caught* (the carrier runs round in front of the alarm in room B, with a badge whose routine keeps to room A, once it is raised: the answerer watches before its look ends and leaves it raised, and the npc that raised it, wary again, walks to the other alarm, since a raised one is passed over), *far* (an answer that reaches five tiles, and nobody that near: no answer, and the alarm rings to the end), and *decoy* (the carrier raises the alarm itself, `Actor.Raises`, as the menu does, and walks off: the npc in room A answers and clears it). `suspicion-alarm` has one npc, which raised the alarm, and no answer. An `Actor` gains `Run` (the direction scaled by 1.5, as the shift key does), `Carries` (objects in its inventory), and `Facing`. `BenchmarkSuspicionSystemWithWatchers` (`world/suspicion_spread_test.go`: 200 npcs in room A, ten of them watching) is 43 µs an update and allocates nothing, at a load average of 4 to 5 (2026-12-09). A poison run with no player prints a `hosts` line instead, since without a controlled body it cannot be won. The world announces the end once, so only a run on a world of its own can say; the totals gain a line counting the games with a player that were won, lost, or still being played.
- What a breach costs is the `breach` span, which is mostly `navmesh.Base.Rebuild` of the rooms beside the edge. `BenchmarkBreachDefaultMap` (`internal/game/world/level`) measures one on the default map. It builds a world for each breach with the timer stopped, so its time per op is the breach alone, and its CPU profile is mostly the building of worlds. In the simulator a breach is made between updates, so with `-telemetry` it is at the top of the report and not under a system: `./scripts/go.sh run ./cmd/simulate -fixed=false -breach -telemetry`.
- **The rate the game is going at is printed on the terminal it was started in**, as one line written over itself, once a second and without drawing anything in the window ([client.md](./client.md#the-debug-overlay)): updates and frames a second, the time of a frame, draws a frame, and how that time is spread: the median, 99th percentile, and longest time between frames, the median and 99th percentile of the cost of an update, the CPU and GPU time of a frame, and the collections of the garbage collector in the second with the longest time one stopped the game (`gc 2, pause 0.05 ms`), so that a hitch that is a collection is told from one that is not. **A hitch is a long maximum or 99th percentile beside a median that has not moved**, as a frame of 40 ms beside a median of 1.4 ms in the default level, which an average hides. Read it there when a change should make the game faster, since a rate drawn into the window is slower for it. It is the engine's count (`window.Config.OnRates`). A run whose terminal is not one, such as a pipe, prints nothing.
- There is no frame budget to sleep out: the game updates and renders as fast as it can ([engine.md](./engine.md#the-loop)), and `sleep` is only the wait for a whole millisecond to tell an update of. Read the cost of a frame from the means of `update` and `render` and the rate at the top of the report, which rises as they fall. In the real game most CPU samples are `runtime.cgocall` into GL, so read render cost from telemetry and not from a CPU profile.
- The `profile-game` skill (`.agents/skills/profile-game`) covers collecting, reading, validating a fix, and building a PGO profile. The profile goes beside the game's `main.go` as `default.pgo`, where `go build` finds it. None is checked in today.

## What is expensive today

Measured on 2026-12-08. **This section says what is costly now and nothing of how it came
to be.** A fix takes its row out, a new measurement replaces the numbers and the date, and
what was found and fixed before is in the history of this file.

- **Nothing in the update is felt today.** Ten npcs on the default map cost 0.090 ms an
  update and forty cost 0.138 ms, where a frame of the game is about a millisecond. The map
  is 62 by 56 tiles with twenty-nine rooms: what a larger one costs is in [Scale](#scale).
  The motes are 0.069 ms of the 0.090 and 0.067 of the 0.138, so they are the costliest system
  of the update by far (the rest is 0.021 ms with ten npcs, and 0.071 with forty): they
  are stepped over every floor tile of the map.
  What grows with the crowd is the movement of the npcs, which is 0.053 ms of the 0.138 with
  forty. The one thing that takes milliseconds is a breach beside a large room, 6 ms.
- **The times here are high, by an amount that is not known.** The machine (Apple
  M4 Pro, 14 cores, Go 1.26.11) was at a load average of 23 to 50 through every run, from the
  background services of the machine and other work on it. A time is the mean of a span, or the least of three runs of a benchmark.
  The `max` of a span was the machine and not the game, and none is quoted. A share of CPU
  samples and a count of bytes or allocations do not move with load, so the ranking rests
  on those, which are those of the same day.
- The runs, by the letter the tables name them with. `./scripts/go.sh` is the `go` command with
  the cache and external linking.

  | Run | Command                                                                                                             | Workload                                                                  |
  | --- | ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
  | A   | `bash .agents/skills/profile-game/scripts/collect-headless.sh <out-dir>`                                            | default map, 6 random scenarios of 10 npcs, mixed, seed 1: 32,158 updates |
  | C   | A with `CROWD=39` in the environment                                                                                | 40 npcs: 45,000 updates                                                   |
  | D   | `./scripts/go.sh test -run NONE -bench . -benchmem -count 3 ./internal/game/maps/navmesh ./internal/game/world/level` | the benchmarks of the mesh, the lanes, planning, and a breach             |
  | W   | `LUNAR_FEVER_START=gameplay LUNAR_FEVER_PROFILE_DIR=<out-dir> LUNAR_FEVER_PROFILE_SECONDS=30 ./scripts/run.sh`      | the default map with its thirty-four npcs, in a window, for 30 seconds            |

- Time in each system, as the mean of its span in ms an update. The other seven systems
  round to 0.000 in both runs.

  | Span                                            | A, 10 npcs | C, 40 npcs |
  | ----------------------------------------------- | ---------- | ---------- |
  | `systems`                                       | 0.090      | 0.138      |
  | `game/world.motesSystem`                        | 0.069      | 0.067      |
  | `game/world/npc.npcMovementSystem`              | 0.011      | 0.053      |
  | `engine/core/physics.collisionResolutionSystem` | 0.003      | 0.008      |
  | `game/world.doorOpenerSystem`                   | 0.003      | 0.005      |
  | `game/world.decompressionSystem`                | 0.001      | 0.001      |
  | `engine/core/physics.movementSystem`            | 0.000      | 0.001      |
  | `game/world.suffocationSystem`                  | 0.000      | 0.001      |

- The systems allocate 0.09 KB on each update of A (2.9 MB over the run, by the
  allocation profile) and 0.43 KB on each of C (18.8 MB), most of it where an npc plans a
  way or looks for a place to step aside to. The contacts of a step, the lanes a route
  goes through, the npcs asking others to move, and the steering are held in place or on
  their system and allocate nothing. The `allocs/s` the simulator's report gives counts
  its own tracks and images too, and is not the game's.
- Ranked by what a larger base or crowd will pay. "The systems" is everything under
  `system.(*Manager).Process`: 3.92 s of the 9.02 s of CPU samples in C. The simulator's own
  measuring of each actor (`Simulation.snapshot`) is 0.71 s of C, and is not a cost of the
  game.

  | #   | What                                                           | Where                                                                                                                                     | Measured                                                                                                                                                                                                                       | Why                                                                                                                                                                                                                                              | A fix would probably                                                                                                                                             |
  | --- | -------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | 1   | The motes of the whole map are stepped whether or not anyone is there | `motes.Motes.Step` and `motesSystem.Process` in `internal/game/world` | A: `motesSystem` is 0.069 ms of the update's 0.090 (47% of the wall time of the run); C: 2.12 s of the systems' 3.92 s (54%). `cmd/scale`: 0.13 ms a step on 64 rooms (6,800 motes of dust) and 0.27 ms on 256 rooms, where the 8,192 motes of the cap are 8% of a step; they do not grow with the npcs | Dust is made and stepped over every floor tile of the map, 2.2 a tile up to the cap, each mote asking which room it is in, the force of the bursts, and whether it may cross the edge of its tile: 20 to 40 ns a mote. The world cannot know what the camera shows, and the dust that nobody sees costs as much as what they do. Past some 3,700 floor tiles the cap holds the dust to fewer motes a tile | step only the motes near a body or in a region the client says is in view, or step the rest less often and in longer steps; or draw the dust of a room in place of moving each mote |
  | 2   | Keeping clear of the others is a twelfth of the update        | `npcUpdate.avoidBodies` and `avoid` in `internal/game/world/npc/avoidance.go`, `navmesh.OnMesh`                                          | C: `avoidBodies` is 0.32 s of the systems' 3.92 s (8%), 0.17 s of it in `avoid`                                                                                                                        | `avoid` weighs up to 51 velocities, each against every body that could be met inside the avoidance horizon, except that a velocity whose cost without a collision is already no better than the best so far is not asked about collisions (`BenchmarkAvoid` is 0.3 µs with 2 bodies in reach, 0.7 with 6, and 1.1 with 12), and what does not depend on the velocity (`approachesTo`) is worked out once for the npc. Those bodies are found through a grid of the crowd (`crowd.around`) and no longer by reading every scientist, but on a base as small as this one most of a crowd of forty is in reach of each npc, so there are as many to weigh as there were. `OnMesh` looks at every triangle that `Mesh.Within` hands it, which are the ones within 24 units: the grid of the mesh files triangles by the tile and would hand it no fewer | weigh each velocity against fewer bodies: most of those in reach are not in the direction being weighed                                                                                                                          |
  | 3   | An npc that follows its nodes still works out its way          | `npcUpdate.planRoute` in `internal/game/world/npc/npc_update.go`, into `Mesh.FollowInto` and `Mesh.Locate`                                | C: `planRoute` is 0.49 s of the systems' 3.92 s (12%)                                                                                              | It finds the node it stands in and the points through its nodes on every update. The node the nearest triangle gives is not the one a cheaper test of the node it last stood in would give, at an edge that two share ([navigation.md](./navigation.md#decisions)) | be left alone until it is more than this                                                                                                                         |
  | 4   | A breach beside a large room builds all of that room again     | `world.Breach` in `internal/game/world/breach.go`, into `navmesh.Base.Rebuild`                                                            | D: `BenchmarkBreachDefaultMap`, the wall between the gallery and the hub, 6.1 ms, 3.39 MB, 51,492 allocations                            | The triangles of a room are cut from its whole outline, so less than a room cannot be built, and the default map is twenty-nine rooms of the mesh, the largest the hub, the lab, and the hangar, which are open to each other ([rooms.md](./rooms.md#breaching-a-wall)). `diffAll`, which is polygol's `Difference`, is 56% of the bytes, and the collections and the heap growing that they cause are about half of the time | find what is left of a room with exact rectilinear geometry in place of polygol, which is a rewrite of `subtract`. A base of many rooms behind doors already pays only for the rooms at the hole                                                        |

- The benchmarks of D, as the least of three. The allocations are those of that run, and move by a percent or less between runs.

  | Benchmark                                  | Time an op | Allocated an op         |
  | ------------------------------------------ | ---------- | ----------------------- |
  | `BenchmarkBreachDefaultMap`                | 19.7 ms    | 3.17 MB, 50,407 allocs  |
  | `BenchmarkConstructDefaultMap`             | 49.8 ms    | 17.2 MB, 333,373 allocs |
  | `BenchmarkNewWorldWithMapBodiesDefaultMap` | 4.88 ms    | 1.59 MB, 18,795 allocs  |
  | `BenchmarkNewLaneMapDefaultMap`            | 1.63 ms    | 30.9 KB, 480 allocs     |
  | `BenchmarkVentHullOfDefaultMap`            | 200 µs     | 82.4 KB, 22 allocs      |
  | `BenchmarkBuildRoomsDefaultMap`            | 229 µs     | 94.2 KB, 42 allocs      |
  | `BenchmarkNewMeshDefaultMap`               | 152 µs     | 319 KB, 5,319 allocs    |
  | `BenchmarkPlanDefaultMapLongRoute`         | 2.35 µs    | 484 B, 3 allocs         |
  | `BenchmarkPlanDefaultMapShortRoute`        | 0.58 µs    | 65 B, 2 allocs          |
  | `BenchmarkConstructTestMap`                | 0.94 ms    | 653 KB, 15,170 allocs   |
  | `BenchmarkNewLaneMapTestMap`               | 95 µs      | 0.5 KB, 3 allocs        |
  | `BenchmarkNewMeshTestMap`                  | 13.0 µs    | 18 KB, 314 allocs       |
  | `BenchmarkPlanTestMapLongRoute`            | 1.17 µs    | 224 B, 2 allocs         |
  | `BenchmarkPlanTestMapShortRoute`           | 0.27 µs    | 16 B, 2 allocs          |
  | `BenchmarkPlanTestMapUnreachable`          | 0.12 µs    | none                    |

- The collision system is not in the table. It asks `physics.BodyIndex` for the bodies near
  each one that can be pushed, and is an eighth of the update with forty npcs.

### Drawing

Run W, measured on 2026-12-05. **Nothing drawn is near a frame of the display**: a frame of
the game is 1.05 ms in the mean (938 frames a second), of which 0.31 ms is the swap, 0.78 ms
the wait for a whole millisecond (taken in the frames that waited), 0.049 ms the scene, and
0.087 ms the update, of which the motes are 0.063. `effects.Dust`, the costliest of the render
systems, is 0.011 ms, and `baseRenderSystem` 0.008 ms. The game
allocates 1.35 MB a second, with 11 collections in the run. The swap is the time the window
system takes and varies with what else is on the display.

**What drawing costs.** These are the measurements on the default map at about 930 frames a
second, which is what the loop allows (the wait for a whole millisecond holds it under 1000,
so the rate does not show what drawing costs, and the means of the spans do). The first
column is a game that gives each image a texture of its own and sends the batch at every
`End`, which the atlas and the deferred batch are chosen over ([engine.md](./engine.md#atlases)):

| | One texture per image, a send per `End` | The atlas and the deferred batch |
| --- | --- | --- |
| Draws of the buffer to the card, for a frame | 38 (14 `Begin`s, 645 sprites) | 3 |
| `render`, mean | 0.487 ms | 0.422 ms |
| `scene`, mean | 0.074 ms | 0.035 ms |
| The render systems of the scene, mean | 0.065 ms | 0.017 ms |
| `scientistRenderSystem`, mean | 0.023 ms | 0.001 ms |
| `BaseRenderer.Render`, 32 by 18 tiles, hidden window | 131 µs | 24 µs |
| A 20 character line of text | 302 ns | 24 ns (prepared) |

Most of the 38 draws are changes of texture and not systems: the scientists are 22 of
them, a body and then a head from files of their own for each of eleven, and the rover 3.
With one atlas and a batch that holds a frame's draws until something about them changes
([engine.md](./engine.md#drawing)), a frame is the scene, the overlay, and the interface, and the composite as well while an effect moves the picture.
Each tile in view is read once and tested against the textures that exist (`tileLayer`),
where a lookup in a map of textures for every kind of bit, drawn through option functions,
is the cost in the first column. A rectangle is four vertices and six indices, with a corner
of 24 bytes, so a sprite is 96 bytes sent where 216 are with six vertices of 36; that is no
faster on this machine and is a third of the data. What the player could work at is looked
for once an update (`client.Reach.Update`, 52 ns, no allocations), and the interface lays
out no text that does not change.

What is left comes from reading `internal/game/client/effects`, `internal/game/client/maprender`,
and the render systems. None has a number behind it but the step of the motes (`motes.BenchmarkStep`, 22 µs for
1,666 motes and a body moving among them, no allocations, on 2026-12-07) and the comparison of the tiles.

| What                                                            | Where                                                                                           | Why it looks costly                                                                                                                                                                                                                                                              | A fix would probably                                                                                              |
| --------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| The tiles are compared on every frame                           | `BaseRenderer.decoratedTileMap` in `internal/game/client/maprender/base_renderer.go`            | The bits that exist only for drawing are kept for as long as the tiles are what they were, which the renderer finds by comparing them, since neither an edit nor a breach tells it. The cost follows the size of the map and not of the view: `BenchmarkDecoratedTileMap` measures 0.17 µs for 25 by 25 tiles, 0.63 µs for 50 by 50, 16 µs for 256 by 256, and 0.28 ms for the largest map, 1024 by 1024 | have the tile map count its changes, and compare the count. It is not worth the change at the size of the default map, and every test that compares tile maps with `assert.Equal` would have to compare their tiles instead of the whole value |
| The flow field is worked out and sent whole while a burst goes  | `flowGrid.fill` and `FloatTexture.Update` in `internal/game/client/effects/flow.go`             | Every tile of the map, on every frame that a burst is under way: a little on the default map (62 by 56), and linear in the size of a map                                                                                                                                         | only the rows near a burst                                                                                        |

## Scale

`cmd/scale` measures what the update costs as the base and the crowd grow, which the default
map (twenty-nine rooms, thirty-four npcs) hardly shows. The `engine-scale` skill (`.agents/skills/engine-scale`)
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
  | `-player`                     | adds a body the player controls, infected, which runs from tile to tile; the digest is of the npcs and does not change |
  | `-routines`                   | makes the npcs freight handlers that keep a routine of four stops spread over the base, begun at a step each, in place of walking to random places; `retargets` is then the steps taken, and the digest is of another workload |
  | `-telemetry`                  | prints the time of each system for the last size                                                          |

- `.agents/skills/engine-scale/scripts/run-ladder.sh <out-dir>` runs both ladders, writes their
  reports, and profiles 256 rooms with 768 npcs. `BASELINE=<an earlier out-dir>` compares each
  with its report.
- It does not run a breach, a burst of air, poison, or any drawing, and it runs no player unless
  `-player` is given (`Workload.AddPlayer`): with none, `suspicionSystem` has no body to watch
  and returns at once. It does run the
  motes of the world, which are the dust over every floor tile ([below](#what-scales-badly-today)).

- **Routines cost the routine system nothing, and a crowd that shares four stops costs the
  movement system a quarter more.** With `-routines` at 256 rooms and 768 npcs (load average 2 to
  3) `game/world/npc.routineSystem` is 0.025 ms of a step of 3.9 ms (0.6%) and allocates nothing
  (`TestTheRoutineSystemAllocatesNothingInAStep`), against a step of 3.2 ms with the npcs walking to
  random places and the same median (2.9 ms each): the mean is the handlers' walks across the base,
  which they set out on together, so a step that plans many of them takes 27 ms at the 99th
  percentile against 14 ms (`PlanWhere`, `Locate`, [navigation.md](./navigation.md)). A step
  allocates 31 KB, against 22 KB with random walks. `destination`, which spreads the npcs sent to
  one stop over places around it, keeps only the places within its rings of the stop (a crowd at one
  stop made it weigh every npc's destination for each candidate place) in scratch space of the
  system. `-ladder crowd -routines` grows as npcs^1.55 from 160 to 640 npcs, as the walks to random
  places do.
- **The suspicion system costs 0.2% to 0.5% of a step.** With `-player` (a running player, which
  the npcs in reach see, so that the look through the walls is made) `game/world.suspicionSystem` is
  under 0.001 ms at 16 rooms with 48 npcs, 0.002 ms at 64 with 192, 0.006 ms at 64 with 768, and 0.006
  ms at 256 with 768, against steps of 0.085, 0.46, 3.9, and 2.9 ms; without the player it is the same
  to a thousandth of a millisecond, and the allocations of a step differ by under three. It is a pass over the
  scientists, linear in them, and the sight query is made only for an npc within `SightReach` of a body
  that is showing a signal. Measured on 2026-12-09 at a load average of 7 to 15 (the times are upper bounds).

### What scales badly today

Measured on 2026-12-05 on an Apple M4 Pro with 14 cores and Go 1.26.11, at a load average of
about 12 (so the times are upper bounds), with the motes in the update. **This section says
what is costly now and nothing of how it came to be**: a fix takes its row out, and a new run
replaces the numbers and the date.

- **The cost of an npc grows with the size of the base and with the crowd.** Where it would be
  flat, a step costs each npc more at each size, and a step at 256 rooms spikes to 15 ms at
  p99, which is under two frames of a 120 Hz display. The step includes the motes, which
  are not the npcs' ([below](#what-scales-badly-today)).

  | Size       | Rooms | Npcs | Step ms | µs/npc | Growth   | p99 ms | Allocs a step | Build ms |
  | ---------- | ----- | ---- | ------- | ------ | -------- | ------ | ------------- | -------- |
  | rooms-0004 | 4     | 12   | 0.024   | 1.99   |          | 0.03   | 2             | 1.4      |
  | rooms-0016 | 16    | 48   | 0.117   | 2.43   | n^1.14   | 0.17   | 7             | 5.7      |
  | rooms-0064 | 64    | 192  | 0.708   | 3.69   | n^1.30   | 1.8    | 30            | 30       |
  | rooms-0256 | 256   | 768  | 3.39    | 4.41   | n^1.13   | 15     | 128           | 248      |
  | crowd-0010 | 64    | 10   | 0.148   | 14.8   |          | 0.19   | 1             | 30       |
  | crowd-0040 | 64    | 40   | 0.201   | 5.03   | n^0.22   | 0.43   | 3.5           | 30       |
  | crowd-0160 | 64    | 160  | 0.518   | 3.24   | n^0.68   | 1.5    | 26            | 30       |
  | crowd-0640 | 64    | 640  | 3.78    | 5.90   | n^1.43   | 5.2    | 159           | 30       |

  The same sizes without the motes, in a run of the code before they were in the world, with
  the same digests: a step of 0.016, 0.090, 0.557, and 3.08 ms for the four room sizes, and
  0.016, 0.067, 0.364, and 3.42 ms for the four crowd sizes. The difference is the motes.

- **The motes cost the same whatever the crowd and grow with the map.** The dust is over every
  floor tile of the map, 2.2 motes a tile, so a base of more rooms has more of it, up to the
  8,192 of the cap. The step grew by 0.008 ms at 4 rooms, 0.027 at 16, 0.15 at 64, and 0.31 at
  256 (the cap), the same 0.13 to 0.15 ms at 64 rooms with ten npcs as with 160. There are 440, 1,700, 6,800,
  and 8,200 motes at those sizes, so a mote costs 20 to 40 ns. They are 37% of a step at 4 rooms with 12 npcs and 8% at 256 rooms with 768,
  and 89% of a step of 64 rooms with ten npcs. `motes.BenchmarkStep` (1,666 motes, a body
  moving among them) is 20 µs and allocates nothing, and the live heap grows by 0.4 MB at 256
  rooms. In a profile of 256 rooms they are 7% of the samples of the steps: `Motes.move` 4%
  and `Motes.Disturb` 3%, of which finding the motes of each moving body through the grid
  (`Motes.Within`) is most. Row 1 of [the table above](#what-is-expensive-today) is the fix.

- **Planning and following a route, and keeping clear of the others, are most of it at scale.**
  The npc system is 60% to 92% of a step at every size from 16 rooms up, the motes being most
  of the rest at the sizes where it is less. In a profile of 256 rooms,
  `planRoute` is 41% of the CPU samples of the steps (`Mesh.PlanWhere` is 17%, and following
  the nodes with `Mesh.FollowInto` 12% and `Mesh.Locate` 8%, most of that
  the distance to the triangles the grid hands it) and `avoidBodies` is 33%. Inside the mesh,
  `smoother.smooth` is 11%. At four rooms the same functions are small, which is why
  [the table above](#what-is-expensive-today) ranks `planRoute` third.
- **Allocations a step grow faster than the crowd**: 2 at 12 npcs, 128 at 768, and 159 at 640
  npcs on 64 rooms, with collections in the measured steps from 64 rooms up. Most are
  likely the path an npc plans: `alloc_objects` of `allocs.pprof` says which.
- **Making a base grows faster than its rooms**: 1.4 ms for 4 rooms, 30 for 64, 248 for 256,
  where the rooms are 64 times as many and the time 180. It is the one cost of a large map that
  is paid on loading, and a breach beside a large room pays part of it
  ([What is expensive today](#what-is-expensive-today), row 4). `-profile-phase build`
  profiles it.
