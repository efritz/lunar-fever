# Robots clean the rooms: a robot vacuum sweeps the base and flees the fever

For: the feature "A robot vacuum cleans the rooms" in [goals.md](../goals.md), stated by the owner
on 2026-12-11.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A round robot vacuum goes about the base by itself: in each room it plans a back-and-forth sweep
of the floor and follows it, then goes on to the next room, and when a body blocks it, it finds
another way. It is not a scientist (it cannot be infected or entered, and the objective does not
count it), it is always suspicious of the player, and it flees any infected body it sees near it.
A player sees it in the game and places it in the editor; a tester sees it in a simulator scenario
on the test map and in tests of `world/systems`.

## Context

- Entities and kinds: [world.md](../../docs/explanation/world.md#what-is-in-it),
  [components and entities](../../docs/reference/components-and-entities.md),
  `internal/constants/constants.go` (`KindScientist`, `GroupNpc`).
- Npcs are walked by `npc.NewMovementSystem` over `World.NpcCollection` (group `GroupNpc`), and a
  routine is kept by `npc.NewRoutineSystem` ([world.md](../../docs/explanation/world.md#routines)):
  a body with `RoutineComponent.Own` keeps that routine, as the auto-pilot does
  (`world.Autopilot`). A stop that cannot be reached is retried and given up; a blocked npc
  re-routes (`BehaviorReroute`, [navigation.md](../../docs/explanation/navigation.md)).
- A watcher backs away from a body by `backAwayDirection` (`npc/watch.go`).
- Doors open for scientists (`door_opener_system.go`), and the crowd that npcs keep clear of is
  the scientists (`npcMovementSystem.gatherScientists`).
- *Sweep*: the routine of a robot for one room, a stop at each end of each run of floor of each
  row of the room, rows alternating direction.

## Plan of work

1. **A robot is an entity that walks.** `constants.KindRobot`; `npc.CreateRobot` makes an entity
   in the robot group and the npc group (so the movement and routine systems walk it), with a
   smaller round body, a pathfinding component (`BehaviorReroute`), and a `world.RobotComponent`.
   It has no health, inventory, badge, or interaction, and is in no scientist group, so infection,
   possession, poison, suffocation, suspicion, and the objective pass it by. Doors open for it,
   and npcs keep clear of it as of a scientist. Tested: not counted, not infectable, walks through
   a door when sent.
2. **A robot sweeps room to room.** `npc.NewRobotSystem`, before the routine system: a robot with
   no sweep, or whose sweep is done, picks the next room (the nearest by straight line, of those
   it has not cleaned this round, that a route of rooms reaches without an air lock; then it begins
   a new round) and is given a one-stop routine into it; on entering, the sweep of that room is
   planned from the corner nearest it and given as its `Own` routine. Tested: a robot sweeps room
   A of the test map, goes on to another room, and goes round a body that blocks its row.
3. **A robot suspects the player and flees the infected.** Its suspicion of the controlled body is
   pinned at `SuspicionMax`. An infected scientist, or the controlled body, within
   `Tuning.Robot.FleeReach` that it sees (a full turn, `World.Sees`) makes it flee at
   `FleeFactor` of a walk, by `backAwayDirection`, with its routine held; once clear it goes on.
   Console get/set for the numbers. Tested.
4. **It is drawn, placed, and in the default level.** A placeholder sprite
   (a `robot.png` beside the item sprites), a render system, `maps.ItemRobot` for the editor,
   `level.Level.Robots` placed after the npcs by `PlaceOccupants`, and two in the default level.
5. **The simulator scenarios.** `simulation.RobotScenarios`, run by `cmd/simulate -robot`: a robot
   on the test map sweeps room A, goes to room B past a body in its row, and flees a carrier; and one
   blocked in a doorway that goes round by room C.
6. **Documentation**: every page of docs that the work touches says what is now true.

## Validation

`./scripts/check.sh` passes. The fixed scenarios and their hashes do not change (a robot is
placed by `PlaceOccupants`, which the simulator does not call). Tests of `world/systems` hold the
sweep, the re-route, and the flight; the robot scenario shows them in `cmd/simulate`.

## Progress

- [x] 2026-12-11: A robot is an entity that walks.
- [x] 2026-12-11: A robot sweeps room to room.
- [x] 2026-12-11: A robot suspects the player and flees the infected.
- [x] 2026-12-11: It is drawn, placed, and in the default level.
- [x] 2026-12-11: A simulator scenario.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-11: A robot is in the npc group and not the scientist group. The npc group is what the
  movement and routine systems walk, so it is walked, steered, and re-routed as an npc is; the
  scientist group is what is infected, counted, and suspicious, which a robot is not. Considered a
  system of its own that walks it, which would copy the pathfinding.
- 2026-12-11: Cleaning is a routine of the robot's own (`RoutineComponent.Own`), as the
  auto-pilot is: the routine system already sends, retries, and gives up a stop, and the
  movement system already re-routes. What is new is only the planning of the sweep and the choice
  of the next room.
- 2026-12-11: Suspicion of the player is pinned at the maximum and the robot does not watch: what
  it does with it is flee, since the body the player holds is always infected in a game. It shows
  the ring of a watcher (it is at the maximum), and raises no alarm and spreads nothing.
- 2026-12-11: The robots of a level are made by `PlaceOccupants`, after the npcs, and not with the
  objects at the end of `PlaceBase`. The simulator places the base alone, so its scenarios and hashes do
  not move; in the game every entity after them has a higher id, which nothing compares. Two are in the
  default level, in the hub and the mess hall.
- 2026-12-11: The sprite is the sprite of the item (`world/item/robot`), as the switch is drawn with
  its item's, so that the editor and the game draw it alike and no field of the sprite set is added.
- 2026-12-11: A sweep takes the runs nearest-first from a corner, and not strictly row by row: row by
  row took the single tiles of the two corridors of room C of the test map in turn, crossing rooms A and
  B between them on every row. Nearest-first by a straight line finishes a part of a room before the
  next, and is the same as row by row in an open room.
- 2026-12-11: There are two robot scenarios, not one: in the first the robot steps round the scientist in
  its row without ever being blocked (it sidesteps), so a second has a body fill a doorway, where the
  robot is blocked and re-routes through another room.

## Discoveries

- 2026-12-11: A robot turns at the end of a run once it is within `Tuning.Routines.AtStopRadius` (48) of
  the stop, so it does not reach the wall at the end of a row; its middle still passes through every
  tile of room A of the test map (`TestARobotSweepsTheRoomItIsInAndGoesOn`). A tighter arrival for a
  robot is a question of how it looks, left for play.
- 2026-12-11: A corridor that opens into a room with no door is part of that room, so the sweep of room
  C of the test map takes in both corridors (`TestTheSweepOfARoomBreaksARowAtAWall`).

## Where it went in docs

- [ ] `docs/explanation/world.md`: the robot, its sweep, its flight, and why it is an npc and not a
  scientist.
- [ ] `docs/reference/components-and-entities.md`: the robot and its component.
- [ ] `docs/explanation/navigation.md`: a robot that flees.
- [ ] `docs/explanation/editor.md` and `docs/explanation/client.md`: placing and drawing it.
