# Debt and follow-ups

What is known to be unfinished, untried, or wrong in what is already built: the work a plan
left over, a limit a document admits to, a `TODO` in the code. A feature the game does not
have yet is in [goals.md](./goals.md). Friction with the harness is in the struggle log
(`.agents/struggle-log/README.md`). Read this before working in an area, to see what is
already known about it, and add to it when a plan finishes with something left.

- **An item is one line that says what is wrong and where it is written down.** The topic
  document or the code stays the place that describes it. This page is the list.
- An item is removed from the code or the document by the change that fixes it, and its
  line here moves to the done list in the same commit.
- An item large enough to need a plan links to it ([README.md](./README.md)).

## Releases and updates

All from the "Not done" list of [../releases.md](../releases.md), unless marked.

- Nothing is signed or notarized, on either platform. A browser saves the macOS binary
  quarantined.
- The Windows binary and its update have been built and never run on Windows.
- There is no build for Intel Macs or for Linux.
- The binary an update replaces is left beside the new one until the next update.
  `TODO - remove old binary` in `internal/updates/update.go`.
- Nothing limits how often one sender writes feedback. One sender can fill the 1000
  entries the server keeps, and feedback is then refused until some are cleared.
  [../releases.md](../releases.md#feedback).
- Nothing removes an old release from the server, whose disk is 1 GB against about 35 MB a
  release. [../releases.md](../releases.md), under the server.

## Rooms and the mesh

- A breach beside a large room of the mesh builds all of that room again: 1.3 ms for most
  edges of the default map, whose mesh is four rooms with one most of the base, and
  1.5 MB of garbage. Less than a room cannot be built as the mesh is made, since the
  triangles of a room are cut from its whole outline. The graph and the lanes are made
  whole each time as well. [../rooms.md](../rooms.md#breaching-a-wall), and
  [../profiling.md](../profiling.md#done-since-the-audit).

## The map and the editor

- Saving from the editor by key panics when the save fails, where a view can now end the
  game with an error (`Context.Fail`). Either way loses the edits, so what it should do is
  the owner's to say. `internal/game/client/editor/editor.go`

## Objects

- A map from the editor with no player placed on it starts the player where the default
  map does, floor or not. `internal/game/world/level/level.go`
- The rover is placed on one tile, and nothing asks that there is room around it for a
  body wider than a tile, or that an npc placed in the editor has any way of dealing with
  the bodies in its way but the first. `internal/game/client/editor/tools.go`
- The editor draws what is placed on a tile as a square of a color of its own: a charge
  has the color of a charge in the game only because both say so, and nobody has art. `itemColor` in
  `internal/game/client/editor/tools.go`, `objectColor` in
  `internal/game/client/render/object_render_system.go`

## Performance

From the audit of 2026-11-30. Each is a row of the table in
[../profiling.md](../profiling.md#what-is-expensive-today), which has the numbers, the
command behind each, and what a fix would probably be. None is felt on the default map with
ten npcs, where an update is 0.05 ms. They are what a larger base or crowd pays. The breach
and the base renderer are under their own headings above.

- An npc that is following the nodes it holds still finds the node it stands in on every
  update, and works out the points through them, though that no longer allocates. Small
  when measured: what is left of row 1.
  [../profiling.md](../profiling.md#done-since-the-audit)
- Each npc reads every other scientist on every update to find the few it could meet,
  which is still quadratic, though it is one comparison for each. What is left of row 2.
  [../profiling.md](../profiling.md#done-since-the-audit)
- `OnMesh` looks at every triangle it is handed, which the npcs hand it from
  `Mesh.Within`. What is left of row 6.
  [../profiling.md](../profiling.md#done-since-the-audit)
- The door opener still holds every door against every scientist, from what it read of
  them once an update. What is left of row 8.
  [../profiling.md](../profiling.md#done-since-the-audit)
- Each tile in view is asked for every kind of bit through a map of textures, twice a frame.
  Read and not measured.
  [../profiling.md](../profiling.md#drawing-read-not-measured)
- Every render system begins and ends a sprite batch of its own, so a frame makes a draw
  call for each of about twenty systems and not for each texture. Read and not measured.
  [../profiling.md](../profiling.md#drawing-read-not-measured)
- The prompt beside the player measures the distance to every door on every frame. Read and
  not measured. [../profiling.md](../profiling.md#drawing-read-not-measured)
- The times of the audit, and of the run that measured the drawing after it, were taken on
  a machine other sessions kept busy. Both want a run on a quiet machine with a window.
  [../profiling.md](../profiling.md#what-is-expensive-today)

## Physics

`TODO`s of the engine, none described in a document. Whether each is still wanted is the
owner's to say.

- The movement system announces that a body moved on every step, whether or not it did.
  `internal/engine/core/physics/movement.go`
- `Body.SetOrient` and `Body.ApplyTorque` are marked as possibly unused, and `ApplyForce`
  cannot apply a force at a point. `internal/engine/core/physics/body.go`
- The bias in `greaterThan`, which picks the reference face of a contact, has no
  explanation, and a fixture does not know its body.
  `internal/engine/core/physics/contact.go`

## Done

- The base renderer keeps the tile bits that exist only for drawing until the tiles change,
  where it derived them from a clone of the whole map on every frame, and a flush, a
  `Begin`, and a door no longer allocate.
  [../profiling.md](../profiling.md#done-since-the-audit)
- The simulator asks for a contact with an obstacle only where its bounds overlap the
  body's, where it asked of every obstacle after every update. Row 9.
  [../profiling.md](../profiling.md#done-since-the-audit)
- A check holds the shape of a plan and where it lives: `plans` in `dev/harness-lint`, as
  proposed in
  [completed/plans-in-the-repository.md](./completed/plans-in-the-repository.md), under
  its outcome. What it holds is in [README.md](./README.md), under what is checked.
- `doc-paths` does not read completed plans, so moving a file no longer means correcting
  the path in the plans that name it.
- Saving the map writes a file beside `map.dat` and renames it over it, so a write that
  fails leaves the map that was there. `internal/game/client/savedmap`
- `maps.ReadTileMap` returns an error for a file whose width or height is negative, past
  `maps.MaxTileMapSide`, or more than the data after them holds, where it panicked or
  allocated what the file asked for. `internal/game/maps`
- An update that cannot put the new binary in place renames the previous one back, and an
  error says so, or says where the previous one is if that fails too.
  `internal/updates/update.go`
- Collisions push bodies apart by a share of their overlap that depends on the time that
  passed and not on the number of updates. The study and its numbers are in
  [../engine.md](../engine.md), under physics.
- `iterations` of the collision system is `impulsePasses`, named for what it counts.
- What a scientist carried when they died is taken by looting them from the radial menu,
  where it could not be got at. [../world.md](../world.md#objects)
- A search for a way keeps its state in slices on the mesh and its open nodes in a heap,
  where it allocated for each node and scanned every open node for the cheapest.
  [../profiling.md](../profiling.md#done-since-the-audit)
- `Mesh.PlanWhere`, `Mesh.ClosestPoint`, and `Mesh.Within` find the triangles near a point
  through a grid, where they measured the distance to every triangle.
  [../profiling.md](../profiling.md#done-since-the-audit)
- An npc that is walking follows the nodes it last searched for and searches again about
  twice a second, where it searched on every update.
  [completed/npcs-follow-the-nodes-they-planned-through.md](./completed/npcs-follow-the-nodes-they-planned-through.md)
- The `plans` check holds that a link from [goals.md](./goals.md) or this page to a plan
  names one that is there, and that a completed plan is linked from a done list.
  [README.md](./README.md), under what is checked.
- The neighbors of an npc are read from bodies gathered once an update into space the
  system keeps, where each npc copied the scientists and made a slice of its own: 144 KB
  an update to 18 KB with forty npcs.
  [../profiling.md](../profiling.md#done-since-the-audit)
- Straightening a path keeps its portals and points on the mesh, and an npc following its
  nodes has its waypoints written over the ones it had: 43 allocations to 3 on a long
  route of the default map. [../profiling.md](../profiling.md#done-since-the-audit)
- A fixture is not placed across a wall or a door, and no wall is put between two tiles
  that one fixture covers. [../editor.md](../editor.md)
- The objects of a map from the editor are the items placed on it there, in the middle of
  their tiles, and are saved as an optional section of the map.
  [../world.md](../world.md#items-on-a-map)
- A breach and a seal build again only the rooms of the mesh beside the edge, every wall
  near a polygon is taken out of it at once, and the lanes are found through the grid of
  the mesh: a breach between the two largest rooms of the default map went from 6.7 ms
  and 5.19 MB to 2.7 ms and 1.57 MB, and the mesh is what it was.
  [../profiling.md](../profiling.md#done-since-the-audit)
- The player, the rover, and the npcs of a map from the editor are placed there, each with
  a tool of its own, and saved with the map. [../editor.md](../editor.md)
- The floor tool takes no floor from under a fixture or from under anything placed on a
  tile, and no bench is put over what is placed. [../editor.md](../editor.md)
- A collection is handed out without a copy, a component is read from a slice by entity
  id, the door opener reads the scientists once an update, and an npc weighs only the
  neighbors it could meet: an update with forty npcs went from 0.091 ms and 8.9 KB to
  0.043 ms and 2.1 KB, and the simulator prints what it printed.
  [../profiling.md](../profiling.md#done-since-the-audit)
