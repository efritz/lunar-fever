# Rooms, breaches, and decompression

**Kind:** explanation

How the base is divided into rooms, what happens when a wall goes, and how the air that
leaves a room moves what is in it. Read this before changing `internal/game/maps/rooms`,
`world.Breach`, the decompression system, or anything that remembers a part of the
navigation mesh from one update to the next.

A change here is checked with the simulator's breach scenarios
(`cmd/simulate -fixed=false -breach`, [profiling.md](./profiling.md)) as well as the usual
`-random` and `-crowd` runs, which no change here should move: with no wall breached, none
of this does anything.

## Rooms

- `rooms.Build` (`internal/game/maps/rooms/partition.go`) floods the floor of a tile map
  into rooms: tiles that can be reached from each other without passing a wall or a door.
  A corridor is a room. A fixture stops a body and not the air, so the floor under a bench
  belongs to the room around it. Every tile that is not floor is `rooms.Outside`.
- The `World` keeps the partition as `World.Rooms`. `Rooms.AtPoint` is a lookup by tile, so
  asking which room a body is in costs nothing worth saving.
- These are not the rooms of the navigation mesh (`navmesh.Base.Rooms`), which are the
  places a body can walk between and so are split by fixtures as well. `World.nodeRooms`
  says which room of the partition each triangle of the mesh is in.
- A room keeps its id for as long as it has a tile. `Partition.Update` finds the rooms again
  after the map has changed: rooms that have become one have the lowest of their ids, an id
  is never used again, and the `rooms.Merge`s it returns say which rooms went into which.
- A `rooms.Portal` is a door between two floor tiles, and the only way for a body to go from one
  room to another (a [vent](#vents) joins rooms for air and motes only). A `rooms.Opening` is a side of a floor tile that faces the outside with no wall:
  a hole in the hull.
- `Partition.Route` is the graph over the rooms: the rooms to go through from one point to
  another, measured from door to door in straight lines, through only the rooms that a
  function lets it enter. It says how the rooms are joined and which a journey is likely to
  cross. Where to walk is still the navigation mesh's to say.

## What is recorded of a room

`air.RoomState` (`internal/game/world/air/room_state.go`) is what the world knows of a room
beyond where it is, kept under the room's id and asked for with `World.RoomState`. Today
that is its pressure, how much it changed over the last update (`Drift`, which says whether it is
steady), and the pressure a chamber is held at ([below](#the-air-of-the-chamber)). A new field needs a line in `Air.MergeRooms`, which says what becomes
of it when two rooms become one. A room that a seal cuts in two has the whole state copied
to the new one (`Air.SplitRoom`). A
rule about who may enter a room that holds for everyone would be a field here. Today the
only such rule is one npc's own, on its pathfinding component.

## Keeping an npc out of a room

- `PathfindingComponent.CanEnter` says which rooms an npc may go into, and is nil for one
  that may go anywhere. Its way keeps out of the others, and it gives up a target it cannot
  reach without them. The room it is standing in is always open to it, so that it can leave.
- This is `navmesh.Mesh.PlanWhere`, which plans through only the nodes of the graph that a
  function lets it enter. The mesh knows nothing of rooms: the movement system turns rooms
  into nodes with `World.NodeRoom`. A doorway is in no room and may always be entered. An
  npc that has been carried outside counts as standing in the room nearest it.
- A `Mesh` knows which of its nodes have a way between them (`islands`), so a plan to
  somewhere that cannot be reached fails at once, without a search of every node that can be
  reached.
- Only the way to the goal is held to `CanEnter`. Choosing a place to stand near a target
  and stepping aside are not.

## Locking a door

- `world.SetDoorLocked(ctx, edge, locked)` (`internal/game/world/door.go`) locks or unlocks
  the door on an edge of the map. Doors side by side are one doorway and one node of the
  mesh, so they lock and unlock together. The lock is kept on the `DoorComponent` of each
  body of the door.
- A locked door opens for nobody (`doorOpenerSystem`). One that is locked while someone
  stands in it stays open until they are out of it, so that it does not shut on them.
- No npc plans its way through a locked door: `World.NodeLocked` says which doorways of the
  navigation graph are locked, and the movement system keeps them out of `PlanWhere`
  alongside the rooms an npc may not enter. An npc already in the doorway can walk out of
  it, and one whose target is behind locked doors gives the target up. `World.Locks`
  counts every change of them, for whatever holds a way that was planned through the
  doors. `World.lockedNodes`
  is nil while no door is locked, so a base with none plans exactly as it did, and it is
  worked out again when a breach builds the mesh.
- A doorway that a switch operates, and that is no air lock's, is as good as locked to an
  npc while it is not held open (`World.shutBySwitch`): its door is worked at the switch,
  which an npc does not walk to on its way, so it plans round, or gives its target up, and
  never waits at the doorway. It plans through once someone has opened it (`SetDoorHeld`), and
  round again when it is shut; each, and placing a switch, changes `World.Locks`.
- `Partition.Route`, which the debug overlay draws, knows nothing of locks.
- The player locks and unlocks doors from the interaction menu
  ([interaction.md](./interaction.md)).

## Air locks

`internal/game/world/air_lock.go`. An air lock is a room with exactly two doorways, the
chamber, that the world keeps. A doorway is one door or doors side by side, which are one
way through.

- **It is placed as an item** (`maps.ItemAirLock`, [world.md](./world.md#items-on-a-map)) on a
  floor tile of the chamber, and `World.AddAirLock(tile)` makes the room of the tile an
  air lock. It is a problem (`AirLockProblem`), and the room is no air lock, where the tile is not
  floor, the room is one already, it does not have two doorways, or its doorways are no more than
  two door-opening distances (100 units) apart, a check made when doors opened for whoever
  was near and kept since. A door that leads from a room
  into itself is not a way out of it. The bodies of the doors are made first, which is how
  doors side by side are told from two doorways.
- **The world keeps an air lock by its room**: `World.AirLocks`, and `World.AirLockOf(edge)`
  for the air lock a door is a door of and which of its two doorways (0 or 1) it is in.
- **A breach that changes the chamber tells the air locks** (`refreshAirLocks`, after the rooms are
  updated): one whose tile is in another room, or whose room has not two doorways now, is no
  air lock. A chamber that has taken in a closet with no door of its own is the same room with
  the same doors, and is still one.

- **When a door of an air lock may open is a list of rules in one place**
  (`airLockRules`, `internal/game/world/air_lock_rule.go`). `World.MayOpen(edge, scientist)`
  asks each `AirLockRule` in turn with a `DoorRequest` (the lock, the doorway, the door, and
  the scientist at it), and the first that does not `Pass` decides by `Allow` or `Refuse`;
  a door that every rule passes opens. The one rule, `otherDoorwayShut`, refuses a door while
  a door of the other doorway is open or has been asked to open by hand (`DoorComponent.Held`,
  not locked), so the chamber is never open to both rooms, however two requests for the two
  sides come: `SetDoorHeld` and the `Open` of a switch ask the rules (`World.mayHold`), so the
  second side is refused and grey, not taken and made to wait. A door of an air lock that has
  a scientist or a rover in its doorway cannot be asked to shut, so `Close` is grey and
  `SetDoorHeld(false)` refuses while they are there; a doorway with a switch that is no air
  lock's opens and shuts whenever it is asked. The second rule, `chamberMatchesSide`, refuses a
  door whose first place is not `Open` or whose air cannot be read ([below](#the-air-of-the-chamber)).
  **A keycard is no rule**: a door of an air lock offers `Override` as a last choice, enabled for a scientist who carries a keycard while the door is shut and not locked, and `world.OverrideDoor` holds the doorway open with `DoorComponent.Overridden`, which the opener opens without asking the rules. Nothing then keeps the chamber from being open to both rooms, so the rooms even out through it; `Close` (`SetDoorHeld(false)`) clears it, and keeps its refusal while someone is in the doorway. A keycard names no place until roles exist, so it overrides any air lock door. An npc does not override on its way.
  A door that is held and refused waits, and opens once the rules allow it.
- **A door that the rules keep shut is `DoorComponent.Refused`**, set by the opener while a
  scientist is at it and the rules say no, and clear when the door opens or nobody is there.
  It is no lock: `Locked` is the player's and `Refused` is the rules', and neither sets or
  clears the other. A refused door is drawn in amber and a locked one in red, the lock first.
- **A door made a door of an air lock is an air lock door for good** (`World.IsAirLockDoor`):
  `AddAirLock` puts every body of its doors in the group `constants.GroupAirLockDoor`
  (`World.AirLockDoorCollection`), and a chamber that `refreshAirLocks` keeps with other doors
  puts those in too. Nothing takes a body out of the group; a door that a breach takes away
  goes with its bodies. It is drawn thicker, with a sprite of its own ([client.md](./client.md#drawing)).
- **An air lock door is operated** (`DoorComponent.Operated`, set by `refreshOperated`): nobody
  opens one by being near it, and it opens when it is asked to (`Open` at the door,
  `SetDoorHeld`), as the rules allow while its air lock is one. One whose air lock a breach has
  ended stays operated and keeps whether it was asked to be open, and from then on no rule is
  asked of it (`AirLockOf` is false, so `MayOpen` and `mayHold` let it be): it opens and shuts
  whenever it is asked, can be locked, offers `Override` grey, as there is no chamber to open
  past, and loses `Overridden`.
- **An npc opens an air lock door on its way** as the player does, by choosing `Open` and
  `Close` (`npc/doors.go`, [navigation.md](./navigation.md)), whether or not its air lock is one
  still: `World.AirLockDoorwayAt` finds the doorways of air lock doors by their node, so a lone
  one is no door that an npc stops at for good. It waits at a door that the
  rules refuse, and asks again. Two npcs who come from both sides at once do not wait for each
  other for good, because the one that came second waits only until the first has shut the door
  behind it (`simulation.AirLockScenarios`, "air-lock-both-ways").
- **The default map has four**, each a chamber of three tiles between a room of the base and the
  surface ([world.md](./world.md#the-default-level)): the doorways are 192 units apart, where two
  tiles would be 128 and the least is 100.

### The air of the chamber

`internal/game/world/air_lock_air.go`. Each door of an air lock is in a state that the pressure of
the chamber against that of the room on its side decides (`doorAir`, `AirLockFirstAction`), and
the third place of its ring ([interaction.md](./interaction.md)), the one that follows the state,
says what it will do:

- **`Open` while the two are the same within `air.match_margin` (0.05), `Pressurize` while the
  chamber is below the room, and `Depressurize` while it is above it.** `Open` is offered as the
  rules allow, and `chamberMatchesSide` refuses a door whose place reads anything else, so no
  order of choices lets the air of a room with air out to the surface, or the vacuum of a chamber
  into a room with air, short of an override (a keycard's `Override`, [above](#air-locks)).
- **`Pressurize` and `Depressurize` are enabled while both doorways are shut** (and the door is not
  locked), and bring the chamber to the pressure that room had when they were chosen, over
  `air.cycle_ms` (4000) for the whole of the range, less for less (`Air.Hold`, `Air.Cycle`).
  `Refill` leaves a chamber that is held alone, and it stays held at its target after it is
  there, so that a chamber depressurized to the surface does not fill again before its door is
  opened. A door of the chamber that opens releases it (`Air.Release`, `releaseOpenChambers`), as
  does the chamber's ceasing to be an air lock. A chamber that is only refilling by itself, with
  no hold, can be pressurized without waiting for it to fill.
- **A pressure that is not steady cannot be read.** `RoomState.Drift` is how much a room's
  pressure changed each second over the last update (`Air.Track`, at the end of
  `decompressionSystem.Process`), and a room whose drift is over `air.steady_per_second` (0.005)
  is not steady, nor is a chamber that is being brought to a pressure. While the room on a door's
  side is not steady, that door stays shut and its first place is grey whatever it reads, so a
  door on a room that is emptying through a breach offers nothing until the room is empty. A
  pressure that was set (the console's `empty`) is a pressure, not a change. The outside is
  always steady.
- **Going out is** close the inner door, `Depressurize` at the outer, `Open` it. Coming in keeps
  the air of the base: the chamber is brought up to the air of the base before the inner door
  opens. An npc does the same on its way, and waits while the room beyond is not steady
  (`npc/doors.go`, [navigation.md](./navigation.md)).

## Breaching a wall

`world.Breach(ctx, row, col, edge)` (`internal/game/world/breach.go`) takes away the wall or
door on an edge of the map, and does nothing where neither stands. An edge is named as
`TileMap.SetEdge` names it, by the south or east edge of a tile
([world.md](./world.md#the-tile-map)), so the hull wall on the north of a floor tile is the
south edge of the tile above, which may not be floor or even on the map. In order, a
breach:

1. notes the room and the pressure on each side, as they are before anything changes,
2. opens the edge on the tile map,
3. removes the bodies of the wall or door, which `createWalls` listed by edge
   (`World.edgeBodies`),
4. updates the rooms, merges the states of rooms that became one, and drops the air locks
   that are no longer one,
5. builds the navigation mesh again beside the edge (`navmesh.Base.Rebuild`), and from it
   the lane map, `nodeRooms`, and the locked doorways, and counts the build
   (`World.navigation`),
6. announces a `WallBreachedEvent`: the edge, the two sides as they were (the tile the edge
   is named by first), and the rooms that merged.

Two things breach a wall in the game: a charge that goes off beside it, whose blast hurts
and throws what is about it besides ([world.md](./world.md#charges)), and `x` in the debug overlay ([below](#seeing-it)).

The announcement is heard before `Breach` returns, so the burst a breach starts exists by
the time the caller goes on.

Building the mesh is the cost, inside a `breach` telemetry span, where an update otherwise
takes well under a millisecond.

- **Only the rooms of the mesh beside the edge are built again.** `Base.Rebuild` is handed
  the edge, and a room of the mesh with none of the six tiles that touch the edge keeps
  the triangles it had ([navigation.md](./navigation.md)). What it returns is the base
  that `navmesh.Construct` builds from the whole map, to the last number, which
  `navmeshtest.AssertRebuilds` holds for every wall and door of the maps of the navmesh
  package and of the operations sector of the default map, and `AssertRebuildsEvery` for
  every 23rd of the whole default map, whose thousand walls cost a build of the whole mesh each. So a breach leaves the mesh a new game on that map
  would have, and the simulator prints what it printed when every room was built.
- **The walls that lie along an edge are found by the line they lie on** (`edgeIndex`, `edge_index.go`), when two tiles are merged into a polygon (`mergeBoundsAround`) and when two triangles of a room are joined in the graph (`sharedFreeEdgeAround`), and the triangles of a room are paired only if the boxes around them touch, so neither asks every wall of the map for every pair. The mesh is the same to the last number.
- **Every triangle is still numbered again**, as its number is its place among all of
  them, and the graph, the `Mesh`, and the lane map are made whole from the triangles.
  Those are the smaller part: 1.5 ms of a breach on the default map.
- **A room of the mesh is as large as the floor a body can walk over without a door**, so
  the default map is twenty-nine of them, and the largest is the hub, the lab, and the hangar,
  which are open to each other. A breach beside that one
  builds it again: 6 ms for the wall between the gallery and the hub of the default map
  ([profiling.md](./profiling.md#what-is-expensive-today)). A base of many rooms behind
  doors pays for the rooms at the hole. Building less than a room is not done: the
  triangles of a room are cut from the whole of its outline.
- `BenchmarkBreachDefaultMap` (`internal/game/world/level`) measures the whole of a
  breach, and `BenchmarkConstructDefaultMap` beside it the building of the whole mesh.

**Nothing may keep a triangle, node, or lane of the mesh by its number across an update**
without watching `World.navigation`: a breach numbers them afresh. The npc movement system
drops its lane reservations when the count changes. An npc holds the nodes of its way
from one update to the next, and searches for them again when the count has changed
([navigation.md](./navigation.md#decisions)). In the client, anything drawn from the mesh
reads `World.Base` each frame.

## Sealing a breach

`world.Seal(ctx, edge)` (`internal/game/world/seal.go`) puts back what a breach took, and
is the breach run backward: the edge on the tile map, the bodies, the rooms, the air, and
then the navigation mesh beside the edge again, at the same cost and under the same rule
about keeping none of its numbers. It is counted in a `seal` telemetry span.

- **The world remembers each hole that a breach left** (`World.Breaches`), with whether a
  wall or a door stood there, and only those can be sealed. A hole that the map came with
  is not one. A seal puts back what stood: a door comes back as a door, locked if the
  doors it stands side by side with are.
- **A wall is not put back through a body.** `CanSeal` is false while the bounds of a
  scientist, standing or fallen, or of the rover reach where the bodies of the wall will
  stand, and `Seal` then does nothing.
- **The air that is left stays, and the seal itself puts none back.** The burst through
  the hole ends at once, and the others go on through the base as it now is
  (`Air.EdgeClosed`). A room sealed while it empties starts from the pressure it had got
  down to, and fills from there ([below](#decompression)). A room that the seal cuts in two is two rooms at the pressure of the one
  (`Air.SplitRoom`): one keeps the id and the other is new, and it does not start at a
  pressure of one as other new rooms do.
- The player seals a hole from the interaction menu
  ([interaction.md](./interaction.md)). Nothing else does, and no npc can.

## Decompression

The air is `internal/game/world/air`: an `air.Air` holds the state of every room and the
bursts under way, and knows the tile map and its rooms and nothing of entities. The `World`
embeds it, so `RoomState`, `Bursts`, `PressureForce`, and `Swept` are asked of the world.
The decompression system (`internal/game/world/decompression_system.go`) is what joins the
two: it tells the air of each breach (`Air.EdgeOpened`), lets it out on each update
(`Air.Vent`), puts it back into rooms that are sealed (`Air.Refill`), and applies the force
of the bursts to the bodies of the world.

- `RoomState.Pressure` is one in a sealed base and zero outside. Rooms that become one
  share their air: the pressure of the room that is left is theirs weighted by their sizes.
- A hole with more pressure on one side than the other starts an `air.Burst`
  (`internal/game/world/air/burst.go`), which pushes every body on the tiles of
  the side with more toward the hole. A hole between two rooms at the same pressure, or
  within `MinBurstStrength` (`air.min_burst_strength`, 0.02) of it, moves nothing.
- **Between two rooms the air is shared at once and the burst is only its force.** The
  merge sets the pressure of the room that is left on the update of the breach. The burst
  begins with the difference there was as its strength, and that falls away by itself until
  it is under `MinBurstStrength`.
- A hole in the hull empties its room, and there the strength of the burst is the pressure
  of the room. Pressure under `MinBurstStrength` is set to nothing, so no room open to the
  outside keeps a trace of air. Two holes empty a room twice as fast. A room that is joined
  to one with a hole in its hull goes on out through it.
- Both fall to about a third (1/e) in `VentMsPerTile` (`air.vent_ms_per_tile`, 60 ms) for each tile the burst
  empties. Those are the tiles a body can walk to from the hole, so the floor under a
  fixture does not count, though it counts toward the size of a room when two rooms share
  their air.
- **A room that is short of air and has no hole in its hull fills again**, by a twentieth
  of a room each second (`RefillPerSecond`, `air.refill_per_second`, `Air.Refill`), until it is full. So a room
  that was emptied can be breathed in ten seconds after it is sealed, and is full in
  twenty, and two rooms that came to share the air of one fill the same way. A room that
  is open to the outside gains nothing, and nor does a chamber of an air lock that is held at a
  pressure ([above](#the-air-of-the-chamber)). Filling moves no body: there is no burst for it.
  Where the air comes from is not said.
- A map that comes with a hole in its hull starts to empty on the first update. A room
  that new floor or a new wall makes later starts sealed, at a pressure of one.
- **The air goes straight to a hole it can see, and to the corner of a wall it cannot.** A
  burst knows, for every tile it empties, the point on its way to the hole that a body there
  makes for, and how far it is from there on (`Burst.flow`). The tiles are found a ring at a
  time from the hole, which says which are reached and that nothing is through a wall or a
  fixture, but a path of steps from tile to tile is a right angle at every bend and in an
  empty room, so each tile is then given the farthest point on its way that it can see (any
  angle, after Theta\*): the point of the tile before it if that is in sight, and the middle
  of that tile if not. A body in sight of the hole goes straight to the middle of it, one
  round a corner goes straight to the corner, and none is aimed along the edge of a wall.
- **In sight is a line with room at its sides** (`flowTrace.sees`): the line and a line
  `flowClearance` (a little under half a scientist's radius, 11.7 units) to each side of it,
  walked every eight units, may cross only edges that a body can walk, and the tiles at the
  sides must be ones that a body at the line can walk to, so a wall that runs between the
  line and its side stops it though the line never crosses it. The room narrows to nothing
  over the last tile, since the hole is in a wall and a line to it at a slant has a side on
  the far side of the wall. A line along the hull at under about ten degrees to it is not in
  sight of a hole in it from far along, and the air bends a few degrees at the tile before.
- **The force is a blast: a spike when a burst begins, and gone in a moment.** The force on
  a body is the force below times `Burst.Blast`, which is `BurstSpike` (`air.burst_spike`, 4)
  when the burst begins and falls exponentially with the age of the burst (`Burst.AgeMs`,
  which `Air.Vent` counts), to a third in `BurstDecayMs` (`air.burst_decay_ms`, 400) and
  under a twentieth in three times that. So bodies are flung in the first second and then
  settle, and nothing is dragged across a room for as long as the air takes to leave. **The
  pressure is not changed by it**: the air still leaves at `VentMsPerTile`, the strength of
  the burst still follows the pressure, and the burst lasts until that is under
  `MinBurstStrength`; only the force that it puts on a body is shaped by its age. It is on
  every burst, a door's as well as a hole's, and one that is started again (a door burst
  after a breach elsewhere) has its spike again. For a hole at the hull of a full room the
  force at the hole is 8 at the start, 3.6 after 250 ms, 0.33 after a second, and 0.001
  after three, where it was 2, 1.7, 1.0, and 0.27 and fell with the pressure of the room.
- The force is strongest at the hole and is down to a half `BurstFalloffTiles` (`air.burst_falloff_tiles`, 4) tiles of
  the way from it, a third at twice that, and so on: `1 / (1 + tiles / BurstFalloffTiles)`,
  where the tiles are the length of the way and not the number of steps, so it is stronger
  across a room on the diagonal than the steps along the sides were.
- Working out the way costs 130 microseconds for a hole in the hull of the hub of the default
  map, from 35 for steps alone (`BenchmarkVentHullOfDefaultMap`), and a breach builds the
  mesh in a millisecond or more besides. It is done when a burst begins and when a breach or
  a seal changes the rooms, and not on the updates that an open door passes air on: the
  bursts that are under way keep the way that they have.
  At the hole of a sealed room, once the spike is over, it is `BurstForce` (`air.burst_force`, 2) times the
  pressure, which gives a scientist that is braking about its walking speed, and at the start
  `BurstSpike` times that. A body on the tile at the hole is drawn to the middle of it, and
  one that is through the hull is pushed on half a tile (`burstClearance`), more than a
  scientist's radius so that it is out of the way of the next. The push stops there and the
  body coasts on, so what is left of the outside tile is the margin it stops in: no body of
  the breach scenarios on the test map gets within 15 units of the edge of the map, and a body
  that is carried through the hull of a map that ends at the hull goes on over the regolith, which has no
  edge ([world.md](./world.md#what-is-in-it)).
- The force is applied with `Body.ApplyForce`, so a heavy body barely moves, and a static
  one is passed over. An object is given a quarter of it and is light, so it is carried
  out faster than anyone ([world.md](./world.md#objects)). The system
  runs last, and the next update turns the force into velocity before anything walks the
  body. A scientist near the hole is carried to it. One across the room can walk against it.
- Whatever stops a body dead has to ask `World.Swept` first and brake it if so: an npc with
  nowhere to go, an npc that has fallen, and the dead player all do. A new controller that
  sets a velocity outright will pin its body against a burst.
- **An open door lets the air of its two rooms even out** (`Air.Equalize`). A shut door holds air. A door is open when a body of it has its
  collisions off ([world.md](./world.md#doors)), which the door opener decided earlier in
  the same update. While it is open the two rooms trade air, conserved and weighted by their
  sizes, and the difference between them falls to about a third in `DoorMsPerTile` (`air.door_ms_per_tile`, 60 ms)
  for each tile of the pair's reduced size (`a*b/(a+b)`), so two small rooms even out fast
  and a closet next to a large room soon takes its air. A pair within `DoorEven` (`air.door_even`, 0.001) of
  one pressure are given the same.
- **A burst through a door is Equalize's, not the vent's.** While the difference is at least
  `MinBurstStrength` there is a burst (`Burst.door`) from the room with more air, with the
  difference as its strength, and it is set again on each update, so it ends when the door
  shuts or the rooms are even. It pushes only the bodies on the tiles of its own room that
  can be walked to the door, and not those of the room it fills, or of another that the
  flow would otherwise reach through a second door. A breach or a seal ends them all, and
  the next update starts them again on the rooms as they are.
- **A vent lets two rooms trade air whatever stands between them** ([below](#vents)).
- A room with a hole in its hull that an open door gives air to loses it out of the hole
  (`Air.VentOpenings` is run after any exchange), so a sealed room beside a room open to the
  outside empties through the door. It also means a scientist standing in a door of a room
  that is emptying keeps it topped up from the room beyond, and is carried for longer.
- A scientist who ends up outside, or in a room whose air is too thin, loses health until
  they are back in air ([world.md](./world.md#health-and-death)). Nothing else happens to
  a body there.

## Vents

`internal/game/world/vent.go` and `internal/game/world/air/duct.go`. A vent is two floor tiles, its
ends, that join their rooms with no door or hole between. It is a second graph over the rooms
that bodies do not use: `Partition.Route` and the navigation mesh know nothing of it, and no
npc plans through one.

- **It is placed as a pair of items** (`maps.ItemVent`, [world.md](./world.md#items-on-a-map)),
  joined to each other by the link each holds, and `World.AddVent(first, second)` makes it. It is a problem
  (`VentProblem`) where an end is not floor or the ends are one tile. Both ends in one room is no
  problem: the vent does nothing until a wall comes between them.
- **The air knows it as a `air.Duct` of two tiles, not of two room ids.** The rooms of the
  ends are asked of the partition on every update (`Air.Ventilate`), so a breach that merges
  the rooms makes it a vent inside one room, and a seal that splits them makes it join two
  again, and nothing has to be kept up to date.
- **Air goes through a vent as through an open door, four times slower and with no burst**
  (`ductSlowdown` times `DoorMsPerTile`, 240 ms for each tile of the pair's reduced size, `Air.mix`): conserved,
  weighted by sizes, and given the one pressure once within `DoorEven`. It moves no body. The
  decompression system runs it after the doors, whether or not any is open. A room with a hole
  in its hull that a vent gives air to loses it out of the hole (`Air.VentOpenings`), so a sealed
  room that a vent leads to a room open to the outside empties through it.
- **The default map has six**, each between rooms of two sectors
  ([world.md](./world.md#the-default-level)).
- **Motes go through it too** ([world.md](./world.md#motes)): the ends are points of the world
  (`World.ventPoints`), and the motes system carries the motes near one to the other.

## What carries a mote

The specks in the air of the world ([world.md](./world.md#motes)) ask the rooms three things.

- **How much air is at a point**: the pressure of the room the point is in, none outside and
  none where there is no floor. It sets how much dust a room is to have and how fast a mote
  in thin air goes.
- **Where the air is going**: the force of the bursts at the point (`PressureForce`), the
  same that pushes a body. A mote in a burst is brought toward 130 units a second for each
  unit of force, up to 320, and one in air that is going nowhere wanders and comes to rest.
- **Where a mote may go**: a wall holds it, and so does a door unless the air is going
  through it. An edge with nothing on it, such as a hole in the hull, lets it out, and once
  outside it is in no air and is gone in a moment.

## The surface

`internal/game/world/outdoors.go`. Outside the hull, to the world, is `rooms.Outside`: a tile
that is not floor, which has no air and which the navigation mesh does not cover, so nothing
can be parked or planned there. The surface is the outdoors that a body can stand on: **floor
with a hole in its hull**, which is a room that cannot hold air (a room with a hole in its hull
is never filled again, [above](#decompression)). **A body in a space suit with the helmet shut crosses it unhurt** while the air of its canister lasts ([world.md](./world.md#health-and-death)), and the helmet shuts only where the room under the body has air (`CanSealHelmet`), so a body that opens it on the surface cannot shut it again there.

- `World.Evacuate(tile)` starts the room of the tile with no air. A room with a hole that is not
  evacuated starts full and empties through the hole, as a breach makes it, and for a room of
  hundreds of tiles that takes minutes and pushes whatever stands in it, the rovers too, the
  whole time. Evacuating is for a world that has not been updated, and it is an
  `OutdoorsProblem`, with nothing changed, for a tile that is not floor or whose room has no hole.
- `Level.Outdoors` lists the tiles that `level.Populate` evacuates. A level from the editor has
  the tiles of its surface items (`ItemSurface`, placed with the surface tool on a floor tile
  of the room), so a map drawn in the editor can have vacuum on one side. A surface item in a
  room with no hole in its hull is an `OutdoorsProblem`, which the game prints as it starts and the editor lists
  ([editor.md](./editor.md)).
  A room with a hole and no surface item starts full and empties through the hole.
- **The default map has two rooms of surface**: the garage, the walk and four bays that the rovers
  are parked in, which has a hole in its hull at the west end, and the apron in front of the rover
  doors of the bays, whose south edge is open to the regolith. Each is evacuated by a tile of
  `defaultOutdoors`, and a rover door between them is shut, so the garage does not empty into the
  apron: both have no air ([world.md](./world.md#the-default-level)).
- Everyone on the surface is out of air: a scientist loses health there
  ([world.md](./world.md#health-and-death)) and the driver of a rover breathes the rover's.

## Seeing it

With or without the overlay, the air is seen going: a breach sends a ring through the picture
of the base, and while a burst is under way gusts of white flecks are carried along the way the air goes
toward the hole or the open door ([client.md](./client.md#effects)), thick and fast in the
blast at the start and thinning out with it. The overlay below shows
what the wind is made from, and the scenario for it is a breach in the game. Dust is what a charge or a
destroyed wall leaves, and hangs thinner as the room's pressure falls, and is gone when it is empty.

With the debug overlay on (`p` in gameplay):

- every room is tinted by its id, darkening to blue as it loses pressure, and labeled with
  its id, its size in tiles, and its pressure,
- portals are white bars, and the wall or door that `x` would breach is a red bar under
  the mouse (`x` breaches it); the doors of an air lock are cyan bars, and its chamber has
  a cyan square on the tile it was placed on,
- the graph over the rooms is drawn in khaki, from each room to its doors, and the rooms
  that each npc with a target would go through as a violet line, with a cross on the rooms
  it may not enter, and each vent a grey line from one end to the other with a square on each end
  (the grates themselves are drawn on the floor with or without the overlay, `render.NewVentRenderSystem`),
- while a burst is under way, each tile it empties has an arrow the way the air goes, each
  body it pushes a line for the force on it, and its hole an amber bar with the strength
  that is left.

The simulator's `-breach` scenarios print, for each breach, the rooms on each side and what
merged, and for each run the pressure rooms ended at, how far each body was carried, and
how many ended outside.

## Decisions

Choices that were made between alternatives, with what each was chosen over and what it
costs. [README.md](../how-to/write-a-document.md#where-a-fact-goes) says what belongs here.

- **A breach builds the mesh again where it happens, and numbers all of it again.** The
  rooms of the mesh beside the edge are built and the rest are kept, but the base that
  comes of it is the one a build of the whole map gives, numbers and all. Chosen over
  keeping the numbers of what did not change, so that a mesh after a breach is the mesh
  of that map and nothing has to be shown to work on a mesh that only a breach can make.
  The cost is that every number of the mesh changes, which is the rule above about
  keeping none, and that the graph and the lanes are made whole each time.
- **An air lock is an item on a tile of its chamber, and its doors are the doorways of that
  room.** Chosen over a bit on the door edge, which changes the format of every tile (a tile
  word has few bits left) and needs a tool that marks two edges as one lock. The cost is that
  the air lock is not in the tile map: it is found from the room, and a breach that changes the
  room has to tell it (`refreshAirLocks`).
- **When a door may open is a list of rules, and two rules are built.** Chosen over a flag on the
  door, so that a rule is a function put in the
  list and not a branch in the opener. The cost is that the rules are asked of each shut door
  that would open, in the order of the doors, which is also what decides between two doors that
  would open in one update.
- **The air of a chamber decides its doors, by a first place whose label follows it.** Chosen
  over one `Cycle` choice beside `Open`, and a chamber that cycles by itself, so that the player
  does each step. The cost is the one choice whose label is not fixed. A chamber that is held at a
  pressure is held until a door opens, chosen over `Refill` acting on it as soon as the cycle
  ends, which fills a chamber depressurized to the surface before the player can open its door.
  The place is the third of the ring: the ring keeps its order (`Lock`, `Unlock`, then it, then
  `Close`), chosen over moving it to the front, which changes where every door's `Lock` is.
- **The doors of an air lock are operated by hand, and the rules are asked when one is opened,
  not when someone is near.** Chosen over keeping proximity opening for npcs, or a request that
  waits until the rules allow it, so that getting through a chamber is a sequence the player
  does and an npc does the same by choosing. Whether a door is an air lock's now is `AirLockOf`,
  not a flag of the door, so `Operated` is set again whenever the air locks are refreshed.
- **An air lock door is a kind of door that it stays, a group of its bodies
  (`constants.GroupAirLockDoor`), and is operated for good.** Chosen over a door that is operated
  only while `AirLockOf` finds it, which leaves the door of a chamber whose other door was
  breached opening for whoever is near it. A group was chosen over a field of `DoorComponent`, because it is how
  the repository already says what else an entity is beside its kind (`GroupNpc` on a
  scientist), it gives a collection (`AirLockDoorCollection`) for "is there any", and whoever
  holds a body asks it as they ask its kind. A rover door was not the model: it is a record of
  the world over a doorway with states of its own, and an air lock door has none. The body stays
  named `door`, so collisions, sight, and the rooms see a door. The cost is that the air lock
  rules are not asked of a lone air lock door, so nothing keeps it from letting air out but
  whoever opens it, as for any door with no chamber.
- **A keycard is a choice of its own, `Override`, and no rule.** Chosen over a rule that
  Allows, which would turn the first place to `Open` for one asker and `Depressurize` for
  another, where a menu offers the same to everyone and only whether it can be done depends on
  who asks. The cost is that an override lets the air of the base out.
- **A room keeps its id, and an id is never used again.** Chosen over numbering the rooms
  afresh each time they are found, so that what is recorded of a room, and what is drawn
  of it, stays with it through a breach. The cost is `Partition.Update` having to match the
  rooms it finds to the ones there were.
- **The rooms of the partition are not the rooms of the mesh.** Air goes where a wall or a
  door does not stop it and a body goes where a fixture does not either, so the two are
  found apart (`HasBarrier`, `CanStep`) and `nodeRooms` joins them.
- **The air of a room is taken to be even.** Pressure is one number for a room, and a
  burst is a force worked out from the way to the hole, not from pressure that differs
  from tile to tile.
- **A burst pushes with a force and does not set a velocity**, so that mass and whatever
  else acts on the body still count: the rover barely moves, and a scientist can walk
  against it. The cost is the rule above for whatever stops a body dead.
- **A vent carries air and motes and not bodies.** Chosen over a way for a scientist to crawl
  through, which nothing wanted and which would put vents into `Partition.Route` and the
  navigation mesh. So the vents are a graph of their own that only the air and the motes read.
- **A vent is two tiles to the air, and the rooms are asked of the partition on every update.**
  Chosen over a list of room ids kept up to date by `MergeRooms` and `SplitRoom`, which a split
  cannot do: the air does not know which tiles went to the new room. The cost is two lookups of
  a tile for each vent on every update.
- **A vent passes motes with no difference in pressure, slowly, and faster with one.** Chosen over
  passing them only with a difference, which would leave poison where it was in a base at one
  pressure, and that is the usual one.
