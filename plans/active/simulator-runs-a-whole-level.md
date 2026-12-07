# The simulator runs a whole level: its tiles and everything placed on them

For: the item of [debt.md](../debt.md#mechanics) on what `cmd/simulate` cannot run.

**This plan blocks**, each until the milestone named here is done:
[air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md) milestone 3 (milestone 2
here), since npcs that open the four air locks of the default map on their way are what a run on
it has to show; [rover-garage-opens-onto-regolith.md](./rover-garage-opens-onto-regolith.md)
milestone 2 (milestone 3 here), whose scenario places a switch, and milestone 5 (milestone 2
here), whose bays change the default map; and Npcs have routines of
[goals.md](../goals.md#the-humans-answer) (milestone 2 here), whose MVP the simulator runs on a
level with its stops. This plan waits for nothing.

This plan is a draft, and not started. It is read against the code again before milestone 1.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

`cmd/simulate` runs on a level as the game builds it: the tiles, and the air locks, switches,
vents, surface, rovers, and objects placed on them, for the default level (`-map default`) and for
a map saved from the editor (`-map <file>`). A scenario places items by the same code as the game,
so a new kind of item needs no field of its own on `Scenario`, and the air lock scenarios can be
run from the command. A change to npc movement at an air lock, a doorway with a switch, or a vent
then shows in a run of the default map, where today the simulator does not see one.

## Context

Read against the code on 2026-12-07.

- `cmd/simulate/main.go` builds its world from a tile map alone: `maps.NewTestMap()`, or
  `level.NewDefaultTileMap()` for `-map default`, or `maps.ReadTileMap` of a file, which reads the
  tiles and not the items. It hands that to `simulation.New`, which calls `systems.NewWorld`. So
  no air lock, switch, vent, surface, rover, or object of a level is in any run of the command.
- `internal/game/world/level/level.go`: a `Level` is the tile map and what is placed on it, and
  `Populate` places all of it on a world, the player and the npcs with the rest, and returns the
  problems it finds. The game calls it (`internal/game/client/gameplay/gameplay.go`) on
  `level.Default()` or on `level.Edited` of a saved map. `maps.ReadMap`
  (`internal/game/maps/saved_map.go`) reads a saved map with its items and needs no window, so
  the command can read one.
- `internal/game/world/simulation/scenario.go`: a `Scenario` places air locks (`AirLocks`) and
  vents (`Vents`) before its run, each on a world of its own, by code of its own in
  `simulation.go` that calls `AddAirLock` and `AddVent` as `Populate` does. The simulator's
  actors are its own (`addActor`), not the npcs of a level.
- `simulation.AirLockScenarios` are of `maps.NewAirLockTestMap` and are run by the tests of the
  package and not by the command, which runs every scenario on one map.
- The command's flags are each in the reference page ([scripts-and-commands.md](../../docs/reference/scripts-and-commands.md)),
  which `harness-lint --check references` holds.
- Read [navigation.md](../../docs/explanation/navigation.md) (how a change is checked with the
  simulator), [world.md](../../docs/explanation/world.md#placing-a-level), and
  [layering.md](../../docs/reference/layering.md) (`cmd/simulate` is built without cgo).

## Plan of work

1. **What a level places, but for who is in it, is one function.** `level.Populate` is split in
   two: the base (the bodies of the map, the rovers, the objects, the air locks, the switches,
   the surface, and the vents, with their problems) and who is in it (the player and the npcs).
   The game calls both, in the order `Populate` has now. Checked by the tests of `level` and of
   the client (`clienttest`), unchanged.
2. **The simulator runs on a level.** `simulation.New` is given a level and places its base;
   its actors are its own, as now. `cmd/simulate` makes `level.Default()` for `-map default`,
   and `level.Edited` of `maps.ReadMap` for a file, and prints the problems of the level before
   its runs. The test map has no items, so the fixed scenarios print what they printed. The runs
   of `-map default` change once, since its air locks, rovers, and charges are there now, and
   the commit says so and why.
3. **A scenario places items as a level does.** A `Scenario` carries the base of a level to lay
   over its map (air locks, switches, surface, vents, objects), placed by milestone 1's function
   on a world of its own, in place of the `AirLocks` and `Vents` fields and their code. A switch
   is then placed in a scenario with no field of its own, which the garage plan's scenario uses.
   `simulation.AirLockScenarios` and the poison scenarios print what they printed.
4. **The command runs the scenarios that need a map of their own.** A flag runs
   `simulation.AirLockScenarios` on `maps.NewAirLockTestMap`, and the vent scenario of `-poison`
   is run on a map file that has vents. The reference page lists the flag.
5. **Bring the documentation up to date.** `navigation.md` (what a run of the default map has in
   it), `world.md#placing-a-level` (the base and who is in it), `scripts-and-commands.md` (the
   flags of `cmd/simulate`), and `profiling.md` where it cites a run of the default map. Search
   `docs`, the skills, `AGENTS.md`, and the comments of the code for `ReadTileMap`,
   `NewDefaultTileMap`, `Populate`, and the fields of `Scenario`. The lines of
   [debt.md](../debt.md#mechanics) that links this plan is deleted.

## Validation

- `./scripts/check.sh` passes, `harness-lint --check references` among it.
- `cmd/simulate` with the fixed scenarios, `-random`, `-crowd`, `-breach`, `-infect`, and
  `-poison` on the test map print what they printed before.
- `cmd/simulate -map default -fixed=false -random 20` prints no problem of the level, has the air
  locks and the surface in its runs, and its output, which changes once, is read before it is
  taken as the new one.
- A map saved from the editor with an air lock, a switch, and a vent on it runs with all three.
- The air lock scenarios run from the command print what their tests hold.

## Progress

- [x] 2026-12-07: What a level places, but for who is in it, is one function.
- [x] 2026-12-07: The simulator runs on a level.
- [x] 2026-12-07: A scenario places items as a level does.
- [x] 2026-12-07: The command runs the scenarios that need a map of their own.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07, the owner: this is a plan, and comes before the work whose npcs it measures.
- 2026-12-07: the simulator places the base of a level and keeps its own actors, and does not
  place the level's npcs or player. Its scenarios say who walks where, which is what a run
  compares; the npcs of a level are where a game starts, and a scenario that wants them names
  them.
- 2026-12-07, milestone 1: the split is `PlaceOccupants` (player, npcs) and `PlaceBase`
  (everything else, returning the problems); `Populate` stays and calls the first and then the
  second, so the game and its tests are unchanged and every entity keeps its id.
- 2026-12-07, milestone 2: `simulation.New` is given a `level.Level`, and `simulation.OnMap` is
  `New` of a level of its tiles alone, which the tests use so that none had to build a `Level`.
  `systems.NewWorldWith` is `NewWorld` with the placing of the bodies of the map given to it,
  because `PlaceBase` makes them itself and must do so before the systems are initialized. A run
  that forks for a breach forks the level, with a clone of its tile map. The problems of the level
  are `Simulation.Problems`, which the command prints to stdout as `level: <problem>`, so that
  they are part of the text two runs are compared by.

- 2026-12-07, milestone 3: `Scenario.Base` is a `level.Level` of which only the items are used
  (rovers, objects, air locks, switches, surface, vents), and a scenario that places any is
  forked as before, its items appended to those of the simulation's level before `New` places
  them (`Scenario.laidOver`), so there is one code path. `AirLockProblems` and `VentProblems`
  of `Result` are one `Result.Problems`, which holds the level's problems as well as the
  scenario's. The command's output with `-poison -breach -infect -random 5 -crowd 4` is
  byte for byte what it was; the air lock scenarios are held by their tests, which pass.
- 2026-12-07, milestone 4: the flag is `-air-lock`. It makes the simulation of a level that is
  `maps.NewAirLockTestMap` alone and runs `simulation.AirLockScenarios` in place of the fixed
  scenarios (random scenarios still add to them); it is an error with `-map`, `-breach`,
  `-infect`, or `-poison`, as those are with `-map`. The vent scenario of `-poison` needed no
  change: since milestone 3 it carries its vent in `Scenario.Base` and runs on the test map, and a
  map file that has vents already runs with them through `-map`, which a test of the command holds
  with an air lock, a switch, and a linked pair of vents.

## Discoveries

- 2026-12-07, milestone 2: the runs of `-map default` change because of the charges, and only
  them: with the rovers, air locks, vents, and surface left out the runs are as before, and
  leaving out the charges gives the old picks. A charge is a small body that an npc shoves, and
  it is among the obstacles of the simulator, so a random point near one is not taken and every
  random scenario of a seed walks somewhere else. `-random 6 -crowd 9 -mixed` (run A of
  `profiling.md`) is now 27,222 updates and not 36,013; run C is 45,000 as before.
- 2026-12-07, milestone 2: a scenario that does not fork leaves the charges and rovers where the
  npcs shoved them, so a later scenario starts on a changed base. And on the default map a
  scenario in which the npc replanned (planned much more than it traveled) is followed by
  scenarios that never move (`traveled 0, planned 0`) and that arrive when run alone with
  `-scenario`. The old build does the same (`random-20` of `-map default -fixed=false -random 20`,
  after `random-19` replanned), so something that `PathfindingComponent.Reset` does not clear
  carries over. The charges make it show in 17 of 20 scenarios of that run. Not fixed here.

- 2026-12-07: the occupants have to be placed first for the ids to stay, since the rovers come
  after the npcs and the bodies of the map after the rovers; a base placed alone, as the
  simulator will, gives its rovers and bodies lower ids than the game does.

## Where it went in docs

- [ ] `docs/explanation/navigation.md`: what a run of the simulator has in it.
- [ ] `docs/explanation/world.md`: placing a level, its base and who is in it.
- [ ] `docs/reference/scripts-and-commands.md`: the flags of `cmd/simulate`.
- [ ] `docs/explanation/profiling.md`: any run of the default map it cites.
