# Navigation and npc movement

**Kind:** explanation

How npcs find their way and get past each other. Read this before changing anything under
`internal/game/world` that plans a path, steers an npc, or decides who gives way, and
before changing how `internal/game/maps/navmesh` builds the mesh or answers questions
about it.

A change here is checked with the simulator: run `cmd/simulate` with `-random` and `-crowd`,
each with a count (`-random 20 -crowd 12`), before and after and compare the text
([profiling.md](./profiling.md)). A run of `-map default` has the base of the default level in it
(its rovers, charges, air locks, surface, and vents, as the game places them, but not its npcs),
so its charges and rovers are bodies to walk around and can be shoved from one scenario to the next.
The packages named
here are held to determinism ([layering.md](../reference/layering.md#determinism)).

- `internal/game/maps/navmesh` is the navigation mesh and knows nothing of entities. `navmesh.Construct` (`base.go`) builds it from the tile map and is the one place that numbers its triangles. The stages are in `partition.go`, each in a file of its name: flood fill the floor into the places a body can walk between (`traverse.go`), leave out the tiles under fixtures, make a polygon of each tile, merge them where no wall or door is between (`merge.go`), drop the points along straight sides (`simplify.go`), subtract the walls and doors, each inflated by the inset (`subtract.go`; walls are joined into straight runs first, and all that are near a polygon are taken from it at once, or one at a time where that would divide it or leave a hole), split polygons where they meet partway along a side (`split.go`), and triangulate (`triangulate.go`). `navigation_graph.go` connects the triangles and adds one node per doorway. Doors side by side are one doorway and one node, crossed through its middle. `Base.Rebuild` is `Construct` for a map that differs from the one the base was built from by what stands on one edge: it gives the same base, and triangulates only the rooms with one of the six tiles that touch the edge, which are all that a wall or door on it can reach ([rooms.md](./rooms.md#breaching-a-wall)). A map with no wall or door left on it is built whole.
- `navmesh/search.go` runs A* over that graph, with a `searcher` that the mesh keeps between searches so that one allocates only the path it returns, and `navmesh/smooth.go` straightens the result with a funnel. `navmesh.Mesh` (`mesh.go`) wraps it with the other questions asked of the mesh (closest point, distance on foot, triangles near a point) and needs only a `navmesh.Base`. It finds the triangles near a point through a grid (`triangle_grid.go`) that answers as a scan of every triangle in order would, and because the grid and the searcher keep what they write down, a mesh is asked by one goroutine at a time. `PlanWhere` keeps a path to the nodes a function lets it enter, which is how an npc is kept out of a room. A `Mesh` knows which nodes have a way between them, so a plan to somewhere that cannot be reached fails without a search. The `World` builds one `Mesh` and one `LaneMap` when it is made, and makes them again, from a base built again beside the edge, when a wall is breached or a breach is sealed ([rooms.md](./rooms.md)): nothing may keep a triangle, node, or lane by its number across an update without comparing `World.Navigation()` with the count it saw last.
- A path keeps clear of the `navmesh.Obstruction`s it is given: the search takes no leg that comes within reach of one. A leg that begins within reach and only gets further away is allowed, so that a body standing by one can leave. The funnel does not look at obstructions, so a straightened path can pass nearer one than the search did.
- The cost of a step of the search is measured along the path, from where it enters a triangle to where it leaves, and not between centers. Of two nodes that cost the same, the lower id is taken.
- `internal/game/world/npc` is the npcs: what one knows of where it is going (`PathfindingComponent`), and the system that walks it there. `npc.Create` makes one and `npc.SendTo` gives it a target. `movement_system.go` gives each npc its way on every update, which is nearly always the way through the nodes it last searched for and a search only about twice a second ([below](#decisions)), and steers toward the first waypoint.
- `Process` runs one named step per decision for each npc (the steps are in `npc_update.go`), in this order: `chooseDestination` (its own place near the target), `chooseGoal` (the target, or a spot to step aside to), `planRoute` (the path, with lanes negotiated and standoffs yielded inside it), `approachVelocity`, `avoidBodies`, `lean`, `laneBlocker`, `updateBlocked`, `steer`, `turn`, `checkArrival`. The waypoint an npc heads for is fixed for the whole of its update. An npc with no waypoints is stopped and skips the rest.
- **An npc can be told to work at a thing** (`npc.Tell`, `npc/work.go`), which today is `Open` or `Close` at a switch, `Put in` or `Take out` at a receiving locker (the first slot that fits, or with `npc.TellAtSlot` the slot and object named, asked of `world.InteractAtSlot`), and `Look up` at a terminal (`tellable`). The order is `Work` on the `PathfindingComponent`: `WorkWalking`, then `WorkDone` or `WorkRefused`, which whatever chose it reads. The npc walks as if sent to the mesh point nearest the thing (`ClosestPoint`), and once the walk has ended and it is slower than `world.StandingSpeed` it asks `world.Interact` once and keeps the answer; it does not try again. A thing with no mesh point within `InteractionReach` is refused with no walk. An npc sent elsewhere drops the order (`WorkNone`), and one that falls refuses it. An npc that stops out of reach of the thing, because another npc stands where it was to go, walks to the place again and so waits its turn, which is a different place once the other has left. **An order that has not been answered within `Patience.WorkTimeoutMs` (60 seconds) is refused**, whatever kept the npc, and it stops where it is. Nothing in the world gives an order yet: it is told by a test or by whatever is built to choose ([interaction.md](./interaction.md)).
- The mesh and the search are deterministic: triangles are numbered in the order they are built, doorways after them, and the search breaks ties by id.
- The mesh of a map is held to a hash, because the simulator's output moves with it: `navmesh/golden_test.go` for the test map and awkward shapes, `world/level/mesh_golden_test.go` for the default map, both with walls and doors breached. A change that is not meant to alter the mesh leaves every hash alone. `NAVMESH_GOLDEN_DIR=<dir>` writes the text behind each hash, to diff before against after.
- The mesh inset (`obstacleExtents` in `navmesh/dimensions.go`) is derived from the scientist collider and wall sizes in `internal/constants`, which `world/entities.go` builds the bodies from: the collider's radius of 26, the 3 units a wall's body reaches past its tile edge, and 1 to spare, which is 30. The avoidance radii are derived from the same collider. Tests in `constants`, `navmesh`, and `world` fail if a body outgrows what the mesh was inset for.
- The mesh is built on a grid of half units, where the orientation of three points is worked out exactly. That is why `constants.AgentRadius` is the collider's reach rounded up, and not the reach itself.
- A one-tile corridor leaves a navigable strip only 4 units wide (64 less 30 on each side), so there is almost no slack for overshoot there.
- `npc/avoidance.go` adjusts the velocity an npc is steered toward so that it keeps clear of other scientists. It only turns an npc toward directions the mesh extends in, so in a one-tile corridor or a doorway an npc can slow down or stop but not step aside.
- **An npc asks about the bodies near a place, and never reads them all.** The scientists that can be run into are gathered once an update into a `crowd` (`npc/crowd.go`), which files them in a grid by where they are (`datastructures.PointGrid`). Each question is of the bodies around one place: the npc itself for avoidance, as far off as the fastest body could be and still be met inside the horizon; the place it walks to; a spot it found blocked; the places it could step aside to. What the crowd gives holds every body within the distance and may hold others, in the order of their ids, so whoever asks measures them as it did when it was given everyone, and decides what it decided. The body an npc waits on for a lane is looked up by its id, wherever it is. The positions are those the update began with, which no npc changes; the velocities are read from the bodies as they are asked for.
- Each npc is drawn with a badge for its behavior: blue R for reroute, green W for wait, amber H for hold, red S for shove.
- Each npc has a behavior (`npc.Behavior` on its pathfinding component). What a behavior does is one row of the traits table in `npc/behavior.go`, and the movement system asks for traits and never for a particular behavior. Reroute, the default, steps around bodies and looks for another way when one blocks it. Wait steps around bodies and otherwise waits. Hold stops short on its line. Shove walks into them, and leans to its right once one has stopped it for a quarter of a second, where the mesh goes that way, so that two shove npcs slide past each other.
- **The numbers of how an npc moves are six groups of `world.Tuning`** ([world.md](./world.md#motes)), read through `World.Tuning` on every update, so a file, `get` and `set`, or `-tuning` changes them: `steering` (speed, gain, force, turn rate, corners, arrival, how often the nodes are searched for again), `avoidance` (the horizon, the weights, the lean), `patience` (how long an npc stays stopped, the blocked spots, which of two gives way), `lanes`, `step_aside`, and `destinations`. What is a size or is worked out of one stays a constant: `avoidanceRadius`, `destinationSpacing` and its rings, the directions that avoidance and stepping aside try, and the cell of the crowd's grid.
- Two traits are told apart only by a row that has one without the other, and no row does: `givesWay` is about lanes (staying out of one that others are coming through), and `stepsAside` is about getting out of another's way, with a target (`yields`) or without (`step_aside.go`).
- An npc steps to its right of a body sooner than to its left (`avoidance.left_cost`), so that two meeting head on go to opposite sides. Of two reroute npcs that have stopped for each other, the one created first waits and the other looks for another way, so that they do not both turn back.
- Several npcs given the same target each walk to a place of their own near it (`destinations.go`). An npc whose place gets taken by a body with nowhere to go picks another, and one stopped for a while by such a body close to its place settles for where it is.
- An npc stopped by a body has `BlockedMs` and `BlockedBy` set on its pathfinding component, whatever its behavior. One waiting for a lane with nothing touching it is blocked by the npc coming through. `StuckMs` is how long an npc with a target has gone without getting 32 units from where it was, for any reason. These are the signals for whatever chooses an npc's behavior. A reroute npc blocked for longer than its patience (`Patience`, a second and a half (`patience.default_ms`) unless it is set) by a body that is at rest records a blocked spot (`blocked_spots.go`), and the mesh keeps its path clear of those spots while a path exists. With debug on, blocked spots are drawn as red squares.
- **"Stuck" means two things.** On the pathfinding component it is the above. In what the simulator prints it is time spent slower than `constants.RestingSpeed` with somewhere to go.
- An npc that has fallen (`World.Fallen`) is not walked: `Process` lays it to rest, with no target and nothing it is stepping aside for, and it ignores where it is sent from then on. A burst of air still carries it ([rooms.md](./rooms.md)). To the npcs around it, it is a body in their way with nowhere to go. `world/systems/death_test.go` and `client/gameplay/death_test.go` follow a death through every system.
- An npc whose target cannot be reached gives the target up. It does not walk straight at it.
- **An npc opens the doorways of an air lock on its way** (`npc/doors.go`, after `work` in each update, and only where the world has an air lock). The next doorway of the route that it has planned, if it is a doorway of an air lock (`World.AirLockDoorwayAt`), is asked for with `Interact` as the player does, in reach of the doorway and while nobody holds it: the first choice of its door as the air reads it (`World.AirLockFirstAction`), which is `Pressurize` or `Depressurize` where the air of the chamber is not that of the door's side ([rooms.md](./rooms.md#the-air-of-the-chamber)) and then `Open`. Each is asked again each update while the choice is grey, which is how it waits while the room beyond is not steady or the chamber is being brought to a pressure; an npc that has come up to a doorway and stands in its node still asks for it. It asks for `Close` once the route no longer goes through it, which a doorway left held would keep the other of the chamber shut for good. A doorway that is held already it walks through, and one that has shut in front of it it asks for again. Planning knows nothing of this: it plans through a shut doorway of an air lock as through any door that is not locked. An npc does not override a refusal, and one that is not walking to a place (no target) still shuts what it opened. A doorway that only a switch operates is not asked for, and is not planned through while it is shut ([rooms.md](./rooms.md#locking-a-door)): the npc goes round by another way, or gives its target up.
- An npc with no target that has stopped another for a moment walks to a nearby spot clear of the other's path (`step_aside.go`). Reroute and wait npcs do this; hold and shove npcs stay where they are.
- Doorways and stretches of mesh too narrow for two npcs to pass are lanes, which `navmesh.LaneMap` finds (`navmesh/lanes.go`). Who holds each lane is kept by the movement system (`npc/lanes.go`, where `negotiateLane` claims a lane or waits short of it). An npc claims the lanes ahead of it as it approaches, and a reroute or wait npc stops short of a lane that others are coming through the other way. Hold and shove npcs take turns only with each other: one waits for another coming the other way or about to go in ahead of it, unless that one is stuck.
- A reroute or wait npc on its way somewhere gets out of the way of an npc that it is in a standoff with, then carries on (`yields` in `npc/standoff.go`). In a lane the one nearer to where it came in backs out, and the npcs queued behind it back out in turn. Hold and shove npcs never do this, with a target or without.
- Avoidance for every npc on every update, and a search for each about twice a second, cost well under a millisecond for a dozen npcs. Collision resolution costs several times more, so profile before changing how often either happens.
- Mesh triangles are often long slivers. Do not use a triangle's center as a stand-in for where a path crosses it.
- `npc/steering.go` holds `Seek`, `Flee`, `Arrival`, and the `SteeringManager` that weighs several behaviors together, beside the `VelocityMatch` that the movement system steers with. Only their tests call those four: the movement system has one behavior, and works it out in place so that steering allocates nothing.
- The numbers that tune all of this are constants at the top of the file that uses them, each with a comment that says what it means: `npc_update.go` (speeds, turning, arrival), `avoidance.go`, `blocked_spots.go`, `destinations.go`, `standoff.go`, `step_aside.go`, and `lanes.go` in both packages. They are distances in world units and times in milliseconds. Read them there: a copy here would be wrong by the next change.

## Decisions

Choices that were made between alternatives, with what each was chosen over and what it
costs. [README.md](../how-to/write-a-document.md#where-a-fact-goes) says what belongs here.

- **An npc searches for its way about twice a second, and follows the nodes it found in
  between.** `npcUpdate.plan` (`npc_update.go`) holds the last way it searched for
  (`plannedRoute`): the nodes of the navigation graph it passes through, and everything
  they were searched for with. An npc that stands exactly where it stood is given the
  same way again. One that has moved is given the way through what is left of those nodes
  from where it now stands (`npcUpdate.follow`, `Mesh.FollowInto`), which is the way a
  plan through them would give, written over the waypoints it had. Chosen over searching on every update, which was 84% to 95% of
  all plans and most of the cost of walking a crowd, and over keeping the points of a
  path, which would need waypoints to be passed and a tolerance for being off them in
  corridors with four units to spare.
- **The nodes are searched for again when anything they were searched for with changes**:
  the goal, the blocked spots, the mesh (`World.Navigation`), or the locks
  (`World.Locks`). Also when the npc is no longer in any of them, having been pushed or
  carried out, and when they are half a second old (`steering.route_refresh_ms`), since nothing tells
  an npc that a shorter way has come to be. A way taken for want of one clear of the
  blocked spots is looked at again after a tenth of a second (`steering.fallback_refresh_ms`).
  **Anything new that a plan comes to depend on has to be part of what is compared**
  (`plannedRoute.to`), or an npc will keep a way that is no longer the one it would plan.
- **The nodes of an npc with a `CanEnter` are asked of it again on every update**
  (`npcUpdate.mayEnter`), since what a function answers cannot be compared with what it
  answered. It never walks on into a room that has just been shut to it. That there is no
  way is not held for such an npc: a room may have been opened to it.
- **What this costs is a way that may be up to half a second out of date.** Measured, it
  hardly ever is: with every followed way also searched for afresh, under 1% pass through
  other nodes and under 0.5% are more than 2% longer, however old the nodes are, and
  `TestFollowedWaysAreNearlyAlwaysTheWaysASearchWouldGive` (`npc/divergence_test.go`)
  holds that. Over twenty seeds of four simulator workloads, as many npcs arrive and the
  time stuck and in contact do not follow the interval. The interval itself is not worth
  tuning: from a quarter of a second up it takes away nearly every search. Other npcs are
  not part of a way. They act on what comes after it, on every update as before.
- **The mesh is inset by the size of a scientist, and a path is a line for a point.**
  Chosen over a mesh of the bare floor with clearance checked along each path. Any point of
  the mesh is somewhere a scientist fits, so planning, standing room, and "is it on the
  mesh" are all questions about a point. The cost is one size of walker: the rover has no
  mesh, and a body of another size would need a mesh of its own.
- **A doorway is a node of its own and not a shared side of two triangles.** It is crossed
  straight through, between a point before it and a point after, and it is what a lock, a
  lane, and a room boundary are attached to.
- **Behaviors are a table of traits.** The movement system asks whether an npc avoids,
  sidesteps, reroutes, gives way, steps aside, or leans, and never which behavior it has,
  so a new behavior is a row and not a branch in every step.
- **Ties are broken by id.** The search takes the lower node, the older of two reroute npcs
  waits, and the younger of two in a standoff in the open backs off. Entities and nodes are
  numbered in the order they are made, so the same run always breaks a tie the same way.
- **The mesh is held to hashes.** A change that is not meant to move the mesh is known not
  to have, without anyone reading triangles. The cost is that a change that is meant to
  has to update each hash by hand, after reading the text behind it.
