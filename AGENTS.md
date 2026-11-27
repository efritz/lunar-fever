# Lunar Fever

A top-down game written in Go on OpenGL/GLFW. Run it with `./run.sh`.

## Building

- Anything that links GLFW needs external linking: `go build -ldflags -linkmode=external ./cmd/lunar-fever`. The same flag is needed for `go test` and `go run` on any package that imports `internal/gameplay` or `internal/engine`. Without it the link step fails with Objective-C relocation errors.
- `go build ./internal/...` compiles every package without linking and is the quick check.
- There are no tests, and `go vet` reports pre-existing unkeyed struct literal warnings.
- `map.dat` is the local map written by the editor. It is gitignored, so it may be missing.

## Conventions

- World coordinates are in pixels with y pointing down. A tile is 64 units.
- Sprites face up at zero rotation, so a body facing direction `d` has orientation `atan2(d.Y, d.X) + π/2`.
- Velocities are in units per millisecond. The physics system damps linear velocity every step, so a body steered toward a speed settles below it.
- Pressing `p` in gameplay toggles the debug overlay: collider outlines, the navigation mesh, and the navigation graph.

## Navigation

- `internal/gameplay/maps` builds the navigation mesh from the tile map (`partition.go`): flood fill into rooms, merge tiles into polygons, subtract inflated walls, triangulate. `navigation_graph.go` connects the triangles and adds one node per doorway.
- `internal/gameplay/pathfinding.go` runs A* over that graph and straightens the result with a funnel. `npc_movement_system.go` replans every update and steers toward the first waypoint.
- The mesh inset (`obstacleExtents` in `maps/subtract.go`) is derived from the scientist collider in `entities.go` and the wall bodies created in `createWalls`. Change one and the others need to follow.
- A one-tile corridor leaves a navigable strip only 4 units wide, so there is almost no slack for overshoot there.
- Mesh triangles are often long slivers. Do not use a triangle's center as a stand-in for where a path crosses it.

## Commits

- Commit directly to `main` in small, cohesive commits.
- Messages are one terse imperative sentence ending with a period, such as `Fix decay rate in physics component.`
