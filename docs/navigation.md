# Navigation and npc movement

How npcs find their way and get past each other. Read this before changing anything under
`internal/game/world` that plans a path, steers an npc, or decides who gives way, and
before changing how `internal/game/maps/navmesh` builds the mesh or answers questions
about it.

A change here is checked with the simulator: run `cmd/simulate` with `-random` and `-crowd`
before and after and compare the text ([profiling.md](./profiling.md)). The packages named
here are held to determinism ([layering.md](./layering.md#determinism)).

- `internal/game/maps/navmesh` is the navigation mesh and knows nothing of entities. `navmesh.Construct` builds it from the tile map (`partition.go`): flood fill into rooms, merge tiles into polygons, subtract inflated walls, triangulate. `navigation_graph.go` connects the triangles and adds one node per doorway.
- `navmesh/search.go` runs A* over that graph and straightens the result with a funnel. `navmesh.Mesh` (`mesh.go`) wraps it with the other questions asked of the mesh (closest point, distance on foot, triangles near a point) and needs only a `navmesh.Base`. A path keeps clear of the `navmesh.Obstruction`s it is given. The `World` builds one `Mesh` and one `LaneMap` when it is made.
- `internal/game/world/npc_movement_system.go` replans every update and steers toward the first waypoint: `Process` runs one named step per decision for each npc.
- The mesh and the search are deterministic: triangles are numbered in the order they are built, doorways after them, and the search breaks ties by id.
- The mesh inset (`obstacleExtents` in `navmesh/dimensions.go`) is derived from the scientist collider and wall sizes in `internal/constants`, which `world/entities.go` builds the bodies from. The avoidance radii are derived from the same collider. Tests in `maps`, `navmesh`, and `world` fail if a body outgrows what the mesh was inset for.
- A one-tile corridor leaves a navigable strip only 4 units wide, so there is almost no slack for overshoot there.
- `internal/game/world/avoidance.go` adjusts the velocity an npc is steered toward so that it keeps clear of other scientists. It only turns an npc toward directions the mesh extends in, so in a one-tile corridor or a doorway an npc can slow down or stop but not step aside.
- Each npc is drawn with a badge for its behavior: blue R for reroute, green W for wait, amber H for hold, red S for shove.
- Each npc has a behavior (`NpcBehavior` on its pathfinding component). What a behavior does is one row of the traits table in `world/npc_behavior.go`, and the movement system asks for traits and never for a particular behavior. Reroute, the default, steps around bodies and looks for another way when one blocks it. Wait steps around bodies and otherwise waits. Hold stops short on its line. Shove walks into them, and leans to its right once one has stopped it so that two shove npcs slide past each other.
- Several npcs given the same target each walk to a place of their own near it (`destinations.go`). An npc whose place gets taken by a body with nowhere to go picks another, and one stopped for a while by such a body close to its place settles for where it is.
- An npc stopped by a body has `BlockedMs` and `BlockedBy` set on its pathfinding component, whatever its behavior. `StuckMs` is how long an npc with a target has gone without getting anywhere for any reason. These are the signals for whatever chooses an npc's behavior. A reroute npc blocked for longer than its patience records a blocked spot (`blocked_spots.go`), and the mesh keeps its path clear of those spots while a path exists. With debug on, blocked spots are drawn as red squares.
- An npc that has fallen (`World.Fallen`) is not moved: `Process` lays it to rest, with no target and nothing it is stepping aside for, and it ignores where it is sent from then on. To the npcs around it, it is a body in their way with nowhere to go. `world/death_test.go` and `client/death_test.go` follow a death through every system.
- An npc with no target that has stopped another for a moment walks to a nearby spot clear of the other's path (`step_aside.go`). Reroute and wait npcs do this; hold and shove npcs stay where they are.
- Doorways and stretches of mesh too narrow for two npcs to pass are lanes, which `navmesh.LaneMap` finds (`navmesh/lanes.go`). Who holds each lane is kept by the movement system (`world/lanes.go`, where `negotiateLane` claims a lane or waits short of it). An npc claims the lanes ahead of it as it approaches, and a reroute or wait npc stops short of a lane that others are coming through the other way. Hold and shove npcs take turns only with each other: one waits for another coming the other way or about to go in ahead of it, unless that one is stuck.
- A reroute or wait npc on its way somewhere gets out of the way of an npc that it is in a standoff with, then carries on (`yields` in `world/standoff.go`). In a lane the one nearer to where it came in backs out, and the npcs queued behind it back out in turn. Hold and shove npcs never do this, with a target or without.
- Planning and avoidance for every npc on every update cost well under a millisecond for a dozen npcs. Collision resolution costs several times more, so profile before throttling replans.
- Mesh triangles are often long slivers. Do not use a triangle's center as a stand-in for where a path crosses it.
