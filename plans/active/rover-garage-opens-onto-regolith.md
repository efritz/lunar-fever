# A rover garage: bays to park a rover in, with a way out onto the regolith

For: the feature "A rover garage" in [goals.md](../goals.md). The owner asked for it,
2026-12-06, and answered what its bay doors are on 2026-12-07. Milestone 1 is done; the
rest is a draft, to be filled in when each starts and read against the code again then.

Nothing blocks it: a scenario places a switch as a level does (`Scenario.Base`), and a run of
the default map has its rovers and doors in it ([navigation.md](../../docs/explanation/navigation.md)).

Milestones 1, 3, and 4 wait for nothing. How long a rover door takes from state to state is a
number of `world.Tuning` from its first commit ([conventions.md](../../docs/reference/conventions.md#code)).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

The default map has a garage: the room the rovers are parked in today, made into bays that
each hold a rover with room to spare, so that a rover parked in one is not boxed in by a wall,
a fixture, or another rover, and a door wide enough for a rover in each bay, opened and closed
from a switch on the wall, leads out onto the regolith. The player can drive a rover out of its bay and away over the regolith. It is
seen in the game, in a test that drives a rover out of every bay, and in the simulator's digest of
the default map, which changes.

## Context

- The rovers are on the surface (`surface()` in `internal/game/world/level/default_map.go`):
  floor in rows 39 to 47 and cols 6 to 58, walled round, with a hole in the hull at the west end,
  a room that starts with no air. `defaultRoverSpawns` has four, in row 43 at cols 19, 31, 45,
  and 55, each in the clear between the doors of two air locks. The regolith is the ground the
  render draws under everything (`internal/game/client/render/regolith_render_system.go`), not
  a tile of the map.
- **The size of a rover** (`internal/game/world/rover.go`): its hull is 136 units wide and 242
  long, and its tires reach 219 units across (`roverHalfTrack`), so it is 3.4 tiles wide and 3.8
  long, where the comment of `defaultRoverSpawns` says about four by four. A doorway of four
  doors (256 units) leaves it 18 units a side, and one of five (320) leaves 50.
- **A scientist who is driving does not open doors by being near them**: `door_opener_system.go`
  skips one that is `Driving`. Since milestone 1's world side, a doorway with a switch is opened
  from the seat, and a rover in an open door holds it open (`internal/game/world/switch.go`,
  `switch_test.go`). The four air locks of the default map are a chamber one door wide, between
  rooms and the surface, for a scientist on foot.
- A doorway is doors side by side, and an air lock is a room with two doorways at least two
  door-opening distances apart ([rooms.md](../../docs/explanation/rooms.md#air-locks)); the
  hangar already has a passage of three doors. So a doorway four or five doors wide is
  a map change. An air lock for a rover is a chamber that holds the whole rover with both
  doorways shut: longer than 242 units, and as no door shuts on a body in it, five tiles deep at
  the least. The owner chose a door and not an air lock for a bay (Decisions).
- **A switch pairs with the doorway whose middle is nearest it**, within six tiles
  (`SwitchPairingDistance`, `AddSwitch` in `internal/game/world/switch.go`). Bays side by side are
  about five and a half tiles apart, so a switch placed by the wall between two bays can pair with
  the neighbor's doorway: each goes nearer the middle of its own.
- **An operated doorway strands an npc whose way goes through it**: npc movement plans around a
  locked doorway (`NodeLocked`, kept up to date by `SetDoorLocked`) and through every other, so
  it walks up to a shut doorway with a switch and waits there ([debt.md](../debt.md#mechanics)).
  An npc opens the door of an air lock on its way
  ([navigation.md](../../docs/explanation/navigation.md)), but a door with a switch is
  worked from the switch and not from the door, so this plan has npcs plan around one that is
  shut. `cmd/simulate` builds its world from a tile map alone and places no switch, so in its
  runs a bay door opens by being near, as any door.
- `rover_test.go` holds that the rover turns in less than five tiles and more than three.
- Read [world.md](../../docs/explanation/world.md#the-rover),
  [rooms.md](../../docs/explanation/rooms.md#air-locks), and
  [client.md](../../docs/explanation/client.md) for the regolith.

## Plan of work

Milestone 6 is to be written in full when it starts.

1. **A door can be operated from a switch that is paired with it, and a rover goes through
   an open door.** The world side and the editor are done (Progress). What is left: a sprite for
   the switch, in place of its square; how an operated door is told from the others, which the
   air lock doors use too (`airLockDoorColor`, [client.md](../../docs/explanation/client.md)), so
   it is drawn once, here; and a test of the world, on a small test map, of the
   whole trip the switch tests cover only part of (`switch_test.go` holds a doorway open with a
   rover standing in it): a driven rover comes up to a doorway of five doors, opens it from the
   seat, drives through, and closes it once clear. The switch opens and closes its doorway
   whenever it is asked, unless the doorway has been destroyed: no rule of an air lock holds it,
   and a `Close` taken while something is in the doorway shuts it once the doorway is clear, as
   now.
2. **An npc plans around a doorway with a switch that is shut.** Npc movement treats a doorway
   with a switch that is not held as it treats a locked one (`NodeLocked`), and one that is held
   as any open doorway, with the list made again when a doorway is held or let go, as
   `SetDoorLocked` makes it again for a lock. An npc never walks up to a bay door to wait at it.
   Checked by a test of the world: an npc sent across a doorway with a switch goes round by
   another way while it is shut, or stays where it is if there is none, and goes through once the
   switch has opened it; and by a scenario of the simulator that places a switch as a level
   does (`Scenario.Base`, [world.md](../../docs/explanation/world.md#placing-a-level)).
3. **A bay door is a rover door, a kind of door of its own.** *Stated* by the owner on
   2026-12-07, as what a bay door may well be: an entity type for a rover door, with its own
   behavior and several states for its tiles, worked from its switch. It is built on what a
   doorway is today, the doors side by side on the edges of the map that the rooms, the air, and
   the mesh see as one doorway (`World.doorway`), so that they see it as they do now; what is its
   own is a component that holds its state, its behavior from one state to the next, a sprite
   for each state of each of its tiles, and a way to place it in the editor across the width of
   a bay. It has no safety for the air, as a bay is always in a zone with no air, and it opens
   and closes whenever its switch asks, unless a breach has destroyed it, after which its switch
   does nothing. Which states it has (shut, opening, open, closing, destroyed are the first
   guess) and what each does, such as whether a rover passes a door partway open, are settled when
   the milestone starts. Checked by tests of the world: its switch takes it through its states,
   the mesh and the rooms see one doorway, and a breach of it leaves its switch working nothing.
4. **What lies outside the garage.** Drive onto the regolith and turn back, and see what a body
   does past the floor's edge today (a body outside every room has no wall to stop it, and
   nothing marks an edge) before choosing whether the map needs a boundary at its own edge.
   Checked by a test of what was chosen: a rover stopped at the edge, or a decision that it does
   not matter (open question).
5. **The bays and the doors, on the default map.** Walls between bays, a rover door five tiles
   wide for each, a switch for each on the wall that pairs with its own bay's
   doorway, and rover spawns in the bays with room to turn: a bay is the rover's 3.4 tiles and a
   tile a side, and the apron in front of its door is deep enough for the rover to turn out of
   it, three to five tiles. The clearance is checked by driving each rover out and parking it
   again with the other three in place, and the way on foot between the base and the surface
   through the air locks is walked again. The editor refuses a rover where its body would not be
   clear of walls and fixtures: 3.4 tiles across and 3.8 long around the tile it is placed on, as
   it faces up ([debt.md](../debt.md#objects)), and says so in its status bar. The golden hashes
   of the mesh and the digests of the simulator change, and are updated with it, each change
   explained by the new layout.
6. **Bring the documentation up to date.** Read every page named under *Where it went in
   docs*, and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this
   work touched (a name, a path, a command, a number), and make each say what is now true and
   nothing of what was or will be.

## Validation

- `./scripts/check.sh` passes.
- For each bay of the default map, a test without a window: the rover starts parked, its
  driver opens the bay's doorway from the seat, clears the threshold, closes it, turns on the
  surface, and drives back in and parks. The other three rovers stay where they were parked,
  and the switch the driver works is the one of that bay's doorway, not a neighbor's.
- An npc sent through a shut bay door goes round, or stays, and never waits at the door; and
  through it once it is open.
- The mesh hashes and the simulator's digests of the default map are compared before and after,
  and replaced by the commit that changes the map, which says why each changed.
- In the game, once: the player walks to a rover, gets in, opens the bay door from the seat,
  drives out, turns, drives back in, and closes it again, which judges the room to steer and
  whether the switch can be seen.
- Set up with the console where it can be:
  [the console's commands](../../docs/explanation/client.md#the-debug-overlay) set it up. Here
  that is an npc put down by a bay door (`npc`).

## Progress

- [x] 2026-12-07: A rover can go through a door.
  - 2026-12-06, done: the world side (`internal/game/world/switch.go`). A switch is paired with
    the nearest doorway, operated doors open from `SetDoorHeld` and not by being near, a rover
    in a door holds it open, and the menu of the rover and of the switch offers `Open` and
    `Close`. Tested in `switch_test.go`; the rover's ring is now four choices, `Exit` at its right.
  - 2026-12-07, done: `maps.ItemSwitch`, with a tool in the editor and a row of
    `maprender.ItemColor`, and `level.Edited` puts it in `Level.Switches`, so a switch is placed,
    saved, and played.
  - 2026-12-07, done: the switch is drawn on its tile in the game as the sprite of its item
    (`render/switch_render_system.go`, layer 2), a shut operated door is drawn in pale blue
    (`operatedDoorColor`, after a lock and a refusal), and `systems/rover_door_test.go` drives a
    rover through a doorway of five doors on a small map: opened from the seat, through without
    touching a jamb, and shut from the switch beyond; a shut doorway stops the rover; a `Close`
    with the rover in the doorway shuts it once clear. No new number was needed, so none is in
    `Tuning.Rover`. The same in the simulator waits for milestone 5, when its default map has the
    bays: nothing on the default map has a switch yet.
- [x] 2026-12-07: An npc plans around a doorway with a switch that is shut.
  - Done: `World.findLockedNodes` marks a doorway that has a switch, is no air lock's, and is not
    held (`shutBySwitch`, `door.go`), so `NodeLocked` is true of it and npc planning goes round or
    gives its target up. `SetDoorHeld`, `AddSwitch`, and `refreshOperated` work the list out
    again through `refreshLockedNodes`, which counts `World.Locks` when it changed, so held ways
    are planned again. No new number. Tested in `systems/switch_route_test.go` (round, stays,
    goes through once opened, and plans through as soon as it is held) and in the simulator
    (`simulation/switch_route_test.go`, a scenario that places a switch with `Scenario.Base`).
- [x] 2026-12-07: A bay door is a rover door, a kind of door of its own.
  - Done: `world.RoverDoor` (`rover_door.go`) holds the state of a doorway that `World.AddRoverDoor`
    made a rover door: shut, opening, open, closing, destroyed. The door opener steps it
    (`stepRoverDoors`) and opens or shuts the bodies of its doors by it; the times are
    `Tuning.RoverDoor` (`OpeningMs`, `ClosingMs`). A breach of a door of it destroys it
    (`destroyRoverDoor`), after which the rest of the doorway is not operated. `maps.ItemRoverDoor`
    marks a doorway on a map (`Level.RoverDoors`, listed in `Scenario.Base` too), the editor has a tool
    for it with a placeholder sprite, the door is tinted by its state (`roverDoorColor`), and the
    console's `bay` opens and shuts the one at the mouse. Tested in `systems/bay_door_test.go`
    (the switch takes it through its states, a rover waits at a door that is opening, no door shuts
    on the rover in it, the mesh and the rooms see one doorway, npcs plan through it once open, a
    breach leaves its switch working nothing) and `level_test.go`.
- [x] 2026-12-07: The regolith outside the garage is somewhere a rover can drive.
  - Done: the map has a boundary (`world/boundary.go`, `constants.KindBoundary`): four static
    bodies outside its edges, made last by `CreateMapBodies`, at `Tuning.Boundary.MarginUnits`
    (0) past them. A rover driven at each edge of a small map stops against it and a walking body
    does too (`systems/map_edge_test.go`); the margin is tuned by a file and `set`
    (`tuning_test.go`). Three older tests changed with it (Decisions, Discoveries). The default map's
    digests did not change: nothing in a run of the simulator reaches an edge.
- [x] 2026-12-07: The garage of the default map, with its bays and doors.
  - Done: the default map has four bays (`level/default_map.go`, `defaultBayCols`), each 13 tiles
    wide and 5 deep (rows 40 to 44), divided by walls and open on the north to a walk along the foot
    of the air locks (row 39). A rover door of five doors is in the south wall of each bay, with a
    switch each side of it, and a rover is parked in the middle of each bay. Beyond is an apron of
    three rows of floor whose south edge is open, and the map is 56 rows deep (was 50). The editor
    refuses a rover where its body is not clear (`TileMap.RoverClearance`, `edits.RoverRefusal`,
    the status bar), and `level.Problems` lists one that is in a map anyway. Both debt lines
    (the rover placed on one tile) are deleted. Tested: `systems/garage_test.go` drives each rover out of its bay,
    turns it round on the apron, backs it in, and shuts the doors, with the other three in place;
    `TestAScientistWalksBackInThroughAnAirLockPastTheRovers` and the walk out; `level` tests of the
    switches and of the portals of the garage; `maps` and `editor` tests of the clearance.
  - Not done: the simulator's rover-door scenario. A scenario places a base and a walking npc or
    scripted body and has no way to drive a rover, so one would be a test of `Each` writing
    `Throttle`, the same as `garage_test.go` over the default map; `garage_test.go` stands for it.
  - The hashes of the mesh of the default map changed in all 25 cases, and nothing else of them:
    each is taken over the whole mesh, whose surface part is now four bays, their walls, doors, crates
    moved into the bays, and the apron's open edge, in place of one walled room (the map's height,
    which changed from 50 to 56 rows, is no part of the mesh). The simulator's fixed scenarios and
    `cmd/scale` do not use the default map (the simulator's fixed scenarios have their own test map,
    and `cmd/scale` builds its own bases), so no digest of theirs is held anywhere or changed; what
    changes is `cmd/simulate -map default`, whose random scenarios choose their points from the
    new mesh, so each is another run (12 scenarios of seed 1: 2 of the npcs arrived after 17,940 ms
    on average, where 3 did before after 16,512 ms, and most never arrive in either run, which
    this milestone did not look into).
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-06: the garage is the room the rovers are in today, and a new one is fine if that is
  easier. A door wide enough for a rover is on each bay (an air lock was allowed, and is not
  what the owner chose on 2026-12-07, below). Chosen by the owner.
- 2026-12-06: a rover does not open a door by driving up to it. The driver opens it from a switch
  paired with the doorway, which has an entry on the radial menu, in the way air lock controls
  might be done later. Chosen by the owner.
- 2026-12-07, the owner: a bay has a door, not an air lock, opened and closed from a switch
  paired with it on the wall. It is like an air lock in that a rover door may be a kind of
  entity of its own, with its own behavior and several states for its tiles (milestone 3), and
  it has less safety only in that nothing guards its air, since a bay is always in a zone with no
  air: it opens and closes whenever it is asked, unless it has been destroyed, no rule of an air
  lock holds it, and a `Close` taken with something in the doorway shuts it once the doorway is
  clear, as for any door. The
  door's own menu offers `Lock` and `Unlock`, as every door that is no air lock's does. The
  garage is the surface today, which has no air, so opening a bay door loses none.
- 2026-12-07: npcs plan around a doorway with a switch that is shut, and do not open one on
  their way. A door with a switch is worked from its switch, which can be six tiles off and on
  one side of the door only, so an npc opening one on its way would walk to the switch and back.
  An npc opens the door of an air lock on its way, which is worked at the door
  ([navigation.md](../../docs/explanation/navigation.md)). Taken as the simplest, by
  the owner's word of the same day.

- 2026-12-07: a doorway a rover is to be shut behind has a switch on each side. One switch is
  reached from 72 units of the rover's body, and the rover is 242 long, so with the rover clear
  of the doorway the one on the near side is out of reach. Chosen conservatively, as the plan
  allows any number of switches for a doorway; milestone 5 places one each side of a bay door.
- 2026-12-07: a doorway of an air lock that has a switch paired with it too is left to the air
  lock's rules and is planned through as before: `shutBySwitch` skips it. Chosen conservatively,
  as no map has one and the npc opens an air lock's door on its way.
- 2026-12-07: an operated door is told from the others by a pale blue tint when shut, and
  nothing else, until milestone 3 gives the rover door its own sprites for its states; the air lock
  plan uses this tint.
- 2026-12-07: a rover door is solid while it opens and shuts at once if asked to shut while it
  opens, and is passable while it closes, so that no state of it catches a rover: a door that is
  closing stays where it is, with the time started again, while a body is in it, and opens at once
  if asked. Its times are one second each. Chosen conservatively, as the plan left what a door
  partway open does to be settled at this milestone.
- 2026-12-07: a rover door is marked by an item on a floor tile beside any of its doors, and the
  whole doorway is the rover door, so one click in the editor covers the width of a bay. A doorway
  that is an air lock's, or is a rover door already, is a problem of the level.
- 2026-12-07: the states of its tiles are told by tints (shut pale blue, opening yellow, open and
  closing not drawn, as any open door), a placeholder; sprites of their own are for when the art
  is made. The door rendering of the air lock plan's milestone 6 is untouched but for one added
  line of color.
- 2026-12-07: the rover door has no new kind of interactable and no new choice, so the ring of a
  door is still five places, and a door of a rover door offers `Lock` and `Unlock` like any door
  that is no air lock's.

- 2026-12-07: the map has a boundary at its own edge, and it is not a decision that it does not
  matter. Of the two choices the plan allowed, the boundary is the conservative one: it changes
  nothing a body does inside the map, and it costs four bodies, where leaving it means a player
  who drives off the map has no way to find it again. Its margin is `Tuning.Boundary.MarginUnits`,
  0 by default: milestone 5's apron is the regolith that the map holds, so a bay door goes on a
  side with the room to turn, and a margin is a number to turn up if it does not.
- 2026-12-07: the boundary is bodies, as the walls are, and not a clamp of the rover system, so
  that it holds for every body (a scientist who walks out of the hole in the hull as well) and
  the physics does what it does with a wall. Its margin is read when the map's bodies are made
  and not live, as the rest of `Tuning` is, because the bodies stand where they were put.

- 2026-12-07: a bay is 13 tiles wide and 5 deep, with a rover door of five doors in the middle of
  its south wall, each side of which is a wall tile of 4. The width is more than the plan's "3.4
  tiles and a tile a side" because the rover is placed on the middle of a tile and the bays are
  sized so that each fills the 52 tiles of the surface between the walls that were there; a bay
  of 7 would have left 24 tiles of surface to wall off or leave open. The depth is the rover's 3.8
  tiles and 0.6 of a tile to the wall at its tail. Chosen conservatively.
- 2026-12-07: the bays are open on the north to a walk of one tile (row 39) that the air locks
  come out on, and not doors of their own, so that the garage is one room with the hole in its
  hull and walking in from an air lock needs no more doors. A rover is therefore parked in a room
  that is open to the walk, and a bay's wall between bays runs the rows of the bay only.
- 2026-12-07: a bay door is a doorway in the south wall of the bay, between floor and floor, so
  the apron beyond it is floor (three rows, 45 to 47), whose south edge is open to the
  void, where the regolith is drawn: a door has to have floor on both sides and the regolith is
  not a tile. The apron is a room of its own, evacuated by its own tile (`defaultOutdoors`).
- 2026-12-07: the map is 56 rows deep, six more than it was. A rover turns round on the apron
  with its tail at most 3463 units down (a driver script in `garage_test.go` that turns it
  with two arcs), nine tiles from the doors, and the boundary at a margin of 0 stops it at 50
  rows, so the height is the room to turn, not a margin of the boundary: `Tuning.Boundary.MarginUnits`
  stays 0. No row of the void is in the mesh, and the hashes are the same at 50 and 56 rows.
- 2026-12-07: one switch each side of a bay door, as milestone 1 found: the one inside is on the
  tile at the west end of the doors in the bay's last row, and the one outside on the apron's
  first row, each in reach of the parked rover and of the rover once it is clear of the doors,
  and each 13 tiles from the next bay's. The doors have no switch for npcs: they plan around a
  shut one, and the apron is only for rovers.
- 2026-12-07: the editor refuses a rover that does not fit by doing nothing on the click, and says
  why in the status bar over the tile (`refusalNotice`), and the check of the map lists a rover that
  is in a map anyway (`the rover at row .. is cramped`), in place of one or the other: the editor
  must warn and never block saving, and a map saved before this milestone may have one. A rover
  that overlaps another rover is refused too, which the plan did not ask.
- 2026-12-07: the room a rover needs is `constants.RoverHalfWidth` (109.5, the tires) and
  `RoverHalfLength` (121), defined once in `internal/constants` because the maps package, which the
  editor and the level check ask, cannot read the world's collider; a test holds that they are its size
  (`TestTheRoomAskedForARoverIsTheSizeOfItsBody`).

## Open questions

- None open. "How wide is wide enough, and not so wide it captures?" was settled by milestone 5:
  five doors, which leaves the rover 50 units a side and which a scripted driver steers through
  (Decisions).

## Discoveries

- 2026-12-06: the radial menu is generic over a ring of any number of choices, and the client
  names no kind of interactable: a new one needs no client code, only a way to be seen. The ring
  places choice i clockwise from the top, so the four choices of the rover put `Exit` at its right
  where two put it at the bottom (`controls/systems_test.go`).
- 2026-12-07: the rover is 3.4 tiles across its tires and 3.8 long, not four by four
  (`roverHalfTrack` and `roverHalfLength` in `internal/game/world/rover.go`), which sets the
  width of a bay door.

- 2026-12-07: a rover that drives into a shut doorway comes to rest against it, a little off
  true (a unit or two of drift across five tiles), so tests of a rover through a doorway start it
  clear of the doors and well inside a doorway of five.

- 2026-12-07: an npc that is sent to a target behind a shut doorway of a switch, with no way round,
  gives the target up in `planRoute` as for a lock, which `work` reads as having stopped, so an
  order given to it at a switch earlier is answered `WorkRefused` and not forgotten
  (`TestAnNpcSentElsewhereForgetsItsOrder` now sends the npc to a reachable place).
- 2026-12-07: the editor's toolbar was full at two columns of thirteen buttons, so the tool for
  the rover door made a third and put the left edge of the map under it, which fails the editor
  test of a map that grows up and left. Buttons are 32 pixels now, fifteen to a column.

- 2026-12-07: a rover cannot turn round on an apron of 3 floor rows and 2 rows of regolith, the
  five rows the plan proposed: it is 3.8 tiles long, its turning circle (about 142 units) is
  wider than that, and after it has backed out its tail has 78 units to give before the boundary
  of a 50-row map, which a driver's own test found by stopping against it. It turns in about nine
  tiles, so the map has six more rows. A rover backs out of a bay and in again with its nose to
  the doors (it is parked facing up, away from them), so a drive out is always a drive in reverse
  and a turn on the apron is for driving away. The map being taller changes none of the hashes.
- 2026-12-07: a rover that is not driven is braked, and `Brake` stays set when a scientist gets
  in, so a driver written as a test has to let it go (the game's controls write it every frame).
- 2026-12-07: what a body does past the floor's edge, found by driving a rover at each edge of
  a small map from the regolith: nothing. It drove on at its top speed (about 336 units a second)
  through the edge and beyond, 27000 units in 80 seconds, with no error and no change in the world,
  because bodies, rooms (`Rooms.AtPoint` is `Outside`), and the index (a body outside its area is
  found, only less quickly) all take a point anywhere. The ground is drawn to wherever the camera
  looks (`regolith_render_system.go`), so nothing marks an edge or a way back. The rover cannot
  leave the default map today, since the hole in the hull is a tile wide and the rover is 3.4, but
  a scientist can, and a rover can from milestone 5.
- 2026-12-07: three tests had a body reach an edge of the map, which the boundary now stops:
  `TestRoverIsFasterThanWalkingAndRollsToAStop` drove a rover 1400 units from the middle of a
  40-tile map (it starts further down now), `TestABodyIsPushedClearOfAHoleAtTheEdgeOfTheMap` is
  of a hole in the hull at the edge of the map and gives the boundary a margin of four tiles for
  the air to carry the body into, and `TestPopulate` lists the boundary among the bodies of the map.
  The air carries a body out of a hole at the edge of a map as far as the boundary and no
  further, which with a margin of 0 is nothing.

## Where it went in docs

- [x] `docs/explanation/world.md`: the default level, and the rover. (the default level is in)
- [x] `docs/explanation/rooms.md`: the surface, and the doorways of the garage. (the two rooms of the surface are in)
- [x] `docs/explanation/navigation.md`: an npc plans around a shut doorway with a switch. (also `rooms.md`, `world.md`)
- [x] `docs/explanation/world.md`: doors, the rover door and its states. (a rover through a wide doorway, the two switches, and the rover door are in)
- [x] `docs/explanation/client.md`: how a rover door and its switch are drawn. (the switch, the tint of an operated door, the rover door's tints, and `bay`)
- [x] `docs/explanation/editor.md`: placing a rover door, and where a rover can be placed. (the rover door and where a rover can be placed are in)
