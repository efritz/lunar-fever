# Rooms, breaches, and decompression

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
- A `rooms.Portal` is a door between two floor tiles, and the only way from one room to
  another. A `rooms.Opening` is a side of a floor tile that faces the outside with no wall:
  a hole in the hull.
- `Partition.Route` is the graph over the rooms: the rooms to go through from one point to
  another, measured from door to door in straight lines, through only the rooms that a
  function lets it enter. It says how the rooms are joined and which a journey is likely to
  cross. Where to walk is still the navigation mesh's to say.

## What is recorded of a room

`world.RoomState` (`internal/game/world/room_state.go`) is what the world knows of a room
beyond where it is, kept under the room's id. Today that is its pressure. Who may enter a
room belongs there too. A new field needs a line in `mergeRoomStates`, which says what
becomes of it when two rooms become one.

## Keeping an npc out of a room

- `PathfindingComponent.CanEnter` says which rooms an npc may go into, and is nil for one
  that may go anywhere. Its way keeps out of the others, and it gives up a target it cannot
  reach without them. The room it is standing in is always open to it, so that it can leave.
- This is `navmesh.Mesh.PlanWhere`, which plans through only the nodes of the graph that a
  function lets it enter. The mesh knows nothing of rooms: the movement system turns rooms
  into nodes with `World.nodeRooms`.
- A `Mesh` knows which of its nodes have a way between them (`islands`), so a plan to
  somewhere that cannot be reached fails at once, where the search used to look at every
  node it could reach first.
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
  it, and one whose target is behind locked doors gives the target up. `World.lockedNodes`
  is nil while no door is locked, so a base with none plans exactly as it did, and it is
  worked out again when a breach builds the mesh.
- `Partition.Route`, which the debug overlay draws, knows nothing of locks.
- The player locks and unlocks doors from the interaction menu
  ([interaction.md](./interaction.md)).

## Breaching a wall

`world.Breach(ctx, row, col, edge)` (`internal/game/world/breach.go`) takes away the wall or
door on an edge of the map. An edge is named as `TileMap.SetEdge` names it (`maps.EdgeRef`), by the
south or east edge of a tile, so the hull wall on the north of a floor tile is the south edge of the
tile above, which may not be floor or even on the map. In order, a breach:

1. opens the edge on the tile map,
2. removes the bodies of the wall, which `createWalls` listed by edge (`World.edgeBodies`),
3. updates the rooms and merges the states of rooms that became one,
4. builds the navigation mesh, the lane map, and `nodeRooms` again, and counts the build
   (`World.navigation`),
5. announces a `WallBreachedEvent`, with the room and pressure on each side as they were.

Building the mesh is the cost: about 5 ms on the default map, inside a `breach` telemetry
span, against an update of 8 ms. `BenchmarkConstructDefaultMap` (`internal/game/world/level`)
measures it. A larger base will want only the rooms beside the edge built again.

**Nothing may keep a triangle, node, or lane of the mesh by its number across an update**
without watching `World.navigation`: a breach numbers them afresh. The npc movement system
drops its lane reservations when the count changes. Paths are planned again every update
and are kept as points, so they need nothing. In the client, anything drawn from the mesh
reads `World.Base` each frame.

## Decompression

- `RoomState.Pressure` is one in a sealed base and zero outside. Rooms that become one
  share their air: the pressure of the room that is left is theirs weighted by their sizes.
- A hole with more pressure on one side than the other starts a `world.Burst`
  (`internal/game/world/decompression_system.go`), which pushes every body on the tiles of
  the side with more toward the hole, and ends when the two sides are even. A hole between
  two rooms at the same pressure moves nothing.
- A hole in the hull empties its room to nothing, at a rate set by the size of the room
  (`ventMsPerTile`). Two holes empty it twice as fast. A room that is joined to one with a
  hole in its hull goes on out through it.
- A burst knows, for every tile it empties, how many tiles a body walks to reach the hole
  and which way (`Burst.flow`), so the force goes round corners and fixtures and not into
  them. The force is strongest at the hole and halves every `burstFalloffTiles`. A body on
  the tile at the hole is drawn to the middle of it, and one that is through the hull is
  pushed on until it is clear.
- The force is applied with `Body.ApplyForce`, so a heavy body barely moves. The system
  runs last, and the next update turns the force into velocity before anything walks the
  body. A scientist near the hole is carried to it. One across the room can walk against it.
- Whatever stops a body dead has to ask `World.Swept` first and brake it if so: an npc with
  nowhere to go, an npc that has fallen, and the dead player all do. A new controller that
  sets a velocity outright will pin its body against a burst.
- **A door holds air whether it is open or shut.** Letting a room empty through an open
  door is still to be done, as a burst through the portal for as long as the door is open.
- Nothing happens yet to a body that ends up outside, or in a room with no air.

## Seeing it

With the debug overlay on (`p` in gameplay):

- every room is tinted by its id, darkening to blue as it loses pressure, and labeled with
  its id, its size in tiles, and its pressure,
- portals are white bars, and the wall or door that `x` would breach is a red bar under
  the mouse (`x` breaches it),
- the graph over the rooms is drawn in khaki, from each room to its doors, and the rooms
  that each npc with a target would go through as a violet line, with a cross on the rooms
  it may not enter,
- while a burst is under way, each tile it empties has an arrow the way the air goes, each
  body it pushes a line for the force on it, and its hole an amber bar with the strength
  that is left.

The simulator's `-breach` scenarios print, for each breach, the rooms on each side and what
merged, and for each run the pressure rooms ended at, how far each body was carried, and
how many ended outside.
