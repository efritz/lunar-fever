# Lunar Fever

A top-down game written in Go on OpenGL/GLFW. Run it with `./run.sh`.

## Building

- Anything that links GLFW needs external linking: `go build -ldflags -linkmode=external ./cmd/lunar-fever`. The same flag is needed for `go test` and `go run` on any package that imports `internal/engine`, `internal/engine/rendering`, `internal/engine/input`, or `internal/engine/camera`: that is `internal/gameplay`, its `menu`, and `maps/editor` and `maps/maprender`. Without it the link step fails with Objective-C relocation errors.
- The world needs neither the flag nor cgo: `internal/gameplay/world`, `internal/gameplay/maps` with its `loader` and `editor/commands`, `internal/engine/physics`, `internal/engine/ecs`, and `cmd/simulate` all build and test with `CGO_ENABLED=0`. Keep it that way: nothing under `world` or `maps` may import a package from the list above.
- `go build ./internal/...` compiles every package without linking and is the quick check.
- `go test ./internal/gameplay/world` runs every fixed simulator scenario, which takes about ten seconds. `-short` skips that. `go vet` reports pre-existing unkeyed struct literal warnings.
- `map.dat` is the local map written by the editor. It is gitignored, so it may be missing. Without it the game uses the default map in `internal/gameplay/world/default_map.go`, which comes with ten npcs of mixed behaviors. `LUNAR_FEVER_MAP=default ./run.sh` uses the default map even when `map.dat` exists.

## Conventions

- World coordinates are in pixels with y pointing down. A tile is 64 units.
- Sprites face up at zero rotation, so a body facing direction `d` has orientation `atan2(d.Y, d.X) + π/2`.
- Velocities are in units per millisecond. The physics system damps linear velocity every step, so a body steered toward a speed settles below it.
- Pressing `p` in gameplay toggles the debug overlay: collider outlines, the navigation mesh, and the navigation graph.

## Layout

- `internal/gameplay/world` is the base and everything in it: entities, components, and the systems that move bodies (`world.AddSystems`). It knows nothing of the window, the keyboard, or drawing. The game and the headless simulator both build their update loop from it.
- `internal/gameplay` is the running game: the `Gameplay` view, the systems that read the keyboard and mouse, and the render systems. Its `GameContext` embeds the world and the engine context. State that belongs to one game, such as whether the debug overlay is on, lives on it and not in package variables.
- `internal/gameplay/maps` is the tile map and the navigation mesh built from it. Drawing a map is `maps/maprender`.
- Tile, scientist collider, and wall sizes are defined once in `maps/dimensions.go`. Bodies and the mesh inset are both built from them.

## Navigation

- `internal/gameplay/maps` builds the navigation mesh from the tile map (`partition.go`): flood fill into rooms, merge tiles into polygons, subtract inflated walls, triangulate. `navigation_graph.go` connects the triangles and adds one node per doorway.
- `internal/gameplay/world/pathfinding.go` runs A* over that graph and straightens the result with a funnel. `nav_mesh.go` wraps it with the other questions asked of the mesh (closest point, distance on foot, triangles near a point) and needs only a `maps.Base`. `npc_movement_system.go` replans every update and steers toward the first waypoint: `Process` runs one named step per decision for each npc.
- The mesh and the search are deterministic: triangles are numbered in the order they are built, doorways after them, and the search breaks ties by id.
- The mesh inset (`obstacleExtents` in `maps/dimensions.go`) is derived from the scientist collider and wall sizes defined beside it, which `world/entities.go` builds the bodies from. The avoidance radii are derived from the same collider. Tests in `maps` and `world` fail if a body outgrows what the mesh was inset for.
- A one-tile corridor leaves a navigable strip only 4 units wide, so there is almost no slack for overshoot there.
- `internal/gameplay/world/avoidance.go` adjusts the velocity an npc is steered toward so that it keeps clear of other scientists. It only turns an npc toward directions the mesh extends in, so in a one-tile corridor or a doorway an npc can slow down or stop but not step aside.
- Each npc is drawn with a badge for its behavior: blue R for reroute, green W for wait, amber H for hold, red S for shove.
- Each npc has a behavior (`NpcBehavior` on its pathfinding component). What a behavior does is one row of the traits table in `world/npc_behavior.go`, and the movement system asks for traits and never for a particular behavior. Reroute, the default, steps around bodies and looks for another way when one blocks it. Wait steps around bodies and otherwise waits. Hold stops short on its line. Shove walks into them, and leans to its right once one has stopped it so that two shove npcs slide past each other.
- Several npcs given the same target each walk to a place of their own near it (`destinations.go`). An npc whose place gets taken by a body with nowhere to go picks another, and one stopped for a while by such a body close to its place settles for where it is.
- An npc stopped by a body has `BlockedMs` and `BlockedBy` set on its pathfinding component, whatever its behavior. `StuckMs` is how long an npc with a target has gone without getting anywhere for any reason. These are the signals for whatever chooses an npc's behavior. A reroute npc blocked for longer than its patience records a blocked spot, and `search` keeps its path clear of those spots while a path exists. With debug on, blocked spots are drawn as red squares.
- An npc with no target that has stopped another for a moment walks to a nearby spot clear of the other's path (`step_aside.go`). Reroute and wait npcs do this; hold and shove npcs stay where they are.
- Doorways and stretches of mesh too narrow for two npcs to pass are lanes (`lanes.go`). An npc claims the lanes ahead of it as it approaches, and a reroute or wait npc stops short of a lane that others are coming through the other way. Hold and shove npcs take turns only with each other: one waits for another coming the other way or about to go in ahead of it, unless that one is stuck.
- A reroute or wait npc on its way somewhere gets out of the way of an npc that it is in a standoff with, then carries on (`yields` in `npc_movement_system.go`). In a lane the one nearer to where it came in backs out, and the npcs queued behind it back out in turn. Hold and shove npcs never do this, with a target or without.
- Planning and avoidance for every npc on every update cost well under a millisecond for a dozen npcs. Collision resolution costs several times more, so profile before throttling replans.
- Mesh triangles are often long slivers. Do not use a triangle's center as a stand-in for where a path crosses it.

## Profiling

- Telemetry (`internal/engine/telemetry`) times spans that nest: `frame` holds `sleep`, `update`, and `render`, and the system and view managers add one span per system and view. It records only when asked to and a span costs about 2 ns when it is not. Bracket new work with `telemetry.Start(name)` and `span.End()` on the game loop's goroutine.
- `internal/engine/profiling` reads environment variables so the game needs no flags: `LUNAR_FEVER_PPROF=1` serves pprof and `/debug/telemetry` on `localhost:6060`, `LUNAR_FEVER_PROFILE_DIR` writes cpu, heap, and allocation profiles and the telemetry report on exit, `LUNAR_FEVER_PROFILE_SECONDS` makes an unattended run exit by itself, `LUNAR_FEVER_CPUPROFILE` writes a CPU profile without telemetry, and `LUNAR_FEVER_START=gameplay` skips the menu.
- `cmd/simulate` takes `-cpuprofile`, `-memprofile`, and `-telemetry`. Its workload is deterministic for a seed, so it is how a change to the update systems is measured before and after. Its output is also the check that a refactor of npc movement changed nothing: run it with `-random` and `-crowd` before and after and compare the text.
- The fixed scenarios (`world.FixedScenarios`) only mean something on the map built by `world.NewSimulationTestMap`. `TestFixedScenarios` runs them all and lists the ones whose npc is not expected to arrive.
- The frame budget is 8 ms. The game sleeps for most of it, and in the real game most CPU samples are `runtime.cgocall` into GL, so read render cost from telemetry and not from a CPU profile.
- The `profile-game` skill (`.claude/skills/profile-game`) covers collecting, reading, validating a fix, and building a PGO profile (`cmd/lunar-fever/default.pgo`).

## Editor

- The tools are listed in `internal/gameplay/maps/editor/toolbar.go`, which also draws the toolbar and the status bar. Adding a tool means a `Palette` value, a pair of command factories in `executor.go`, and an entry and icon in `toolbar.go`.
- What an edit does to the map is a method on `TileMap` in `maps/edits.go` (`AddFloor`, `SetEdge`, `PlaceFixture`, and their opposites). Every editor command is the same snapshot around one of those: it keeps the bits of the tiles the edit can touch and puts them back to undo it. Maps built in code call the `TileMap` methods directly.
- A wall or door is stored on the east or south edge of a tile. The wall and door tools act on the edge nearest the mouse (`targetTile` in `editor.go`).
- The editor grows the map when the mouse nears its edge, which drops the undo history.

## Commits

- Commit directly to `main` in small, cohesive commits.
- Messages are one terse imperative sentence ending with a period, such as `Fix decay rate in physics component.`
