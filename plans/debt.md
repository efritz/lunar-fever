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

What [explanation/releases.md](../docs/explanation/releases.md) says a release does not cover,
and one more.

- Nothing is signed or notarized, on either platform. A browser saves the macOS binary
  quarantined. The manifest and `.sum256` are not signed either (ed25519 would do), the
  update follows redirects that are not https, and failed `/upload` logins are not rate
  limited.
- The Windows binary and its update have been built and never run on Windows.
- There is no build for Intel Macs or for Linux.
- Nothing limits how often one sender writes feedback. One sender can fill the 1000
  entries the server keeps, and feedback is then refused until some are cleared.
  [explanation/releases.md](../docs/explanation/releases.md#feedback).
- Every `POST /feedback` reads, parses, and rewrites the whole of `feedback.json`, even to
  refuse one at capacity: about 76 ms and 59 MB a request near full. The server is one
  process, so the entries could be kept in memory, a full server could refuse without any
  IO, and a write could be made only when an entry is accepted, by the temp file and rename
  it already uses. `cmd/server/feedback.go`
- A release upload truncates the final file with `os.Create`, ignores the error of `Close`,
  and prunes only after a successful copy. A full disk blocks every upload, and a partial
  write leaves a truncated `manifest.json`, which breaks `GET /`, the health check. Prune
  first, write to a temp file in the same directory and rename it, and check `Close`.
  `cmd/server/main.go`
- `cmd/lunar-fever/main.go` closes the terminal only after a normal return, so a panic
  leaves the player's shell in raw mode, and the update restart
  (`internal/updates/restart_unix.go`, `syscall.Exec`) runs without restoring it. A
  `defer`, with the explicit call kept before `os.Exit`, and a hook before the restart (or a
  restart from `main` after `Run` returns) would do.
- The update check runs on the render thread, and an error panics where it could go to
  `Context.Fail`. `cmd/lunar-fever/main.go`, `internal/game/client/menu/menu_main.go`

## Rooms and the mesh

- A breach beside a large room of the mesh builds all of that room again: 1.3 ms for most
  edges of the default map, whose mesh is four rooms with one most of the base, and
  1.5 MB of garbage. Less than a room cannot be built as the mesh is made, since the
  triangles of a room are cut from its whole outline. The graph and the lanes are made
  whole each time as well. [explanation/rooms.md](../docs/explanation/rooms.md#breaching-a-wall), and
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today), row 3.
- Building the base computes the door edges again in `split.go` and `subtract.go` of
  `internal/game/maps/navmesh`, and `combinedVertices` is not sized beforehand.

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
  `internal/game/client/render/object_render_system.go`. Planned:
  [active/air-locks-with-rules.md](./active/air-locks-with-rules.md)

## Mechanics

- The motes, air locks, and vents of [goals.md](./goals.md) are built to work first, and
  not for speed. Measure them with `cmd/scale` and `engine-scale` once they are in, and
  bring each cost under its row of
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today). The
  owner, 2026-12-05.

## Performance

Each is a row of a table in [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today),
which has the numbers, the command behind each, and what a fix would probably be. None is
felt on the default map with ten npcs, where an update is 0.007 ms. They are what a larger
base or crowd pays. The breach is under its own heading above.

- Keeping clear of the others is a quarter of the update with forty npcs: an npc weighs
  some fifty velocities against every body in reach of it, which on a base this small is
  most of the crowd, and `OnMesh` looks at every triangle the npcs hand it from
  `Mesh.Within`. Row 1.
- An npc that is following the nodes it holds still finds the node it stands in on every
  update, and works out the points through them. Small when measured. Row 2.
- The base renderer compares every tile of the map on every frame to learn whether the
  bits it keeps for drawing still hold. Read and not measured.
  [explanation/profiling.md](../docs/explanation/profiling.md#drawing)
- Left out of the atlas work on the owner's word, each a row of the drawing table: the
  composite is a full pass of a target when nothing moves the picture, and the flow field is
  worked out and sent whole on every frame of a burst. [explanation/profiling.md](../docs/explanation/profiling.md#drawing)
- At `cmd/scale -rooms 256` a step is 5.1 ms (p99 35 ms), and about 37% of it is three
  things, from an audit at `1142078eca97`. `crossingPoint` in
  `internal/game/maps/navmesh/search.go` runs a 24-step ternary search (19.8% of step CPU),
  where the exact formula is a reflection of `to` across the edge when both are on one side,
  and the intersection of its line with the segment, clamped to [0, 1]. `Mesh.Locate` and
  `Mesh.Distance` in `mesh.go` take `math.BoundsOf` of every door on every call (about 8%),
  where `NewMesh` could keep `doorRects`. The smoother in `smooth.go` finds portals the
  graph already stores (`appendPortals`, `findSharedEdge`: 7.7%, and `doorApproachPoint`:
  2.3%), where it could look each crossing up in the mesh's `neighbors` as `LaneMap` does
  (`lanes.go`). A fix is a step of about 3.2 ms and a p99 of about 15 ms, changes the
  `engine-scale` digest so its baseline is recorded again, and means correcting the
  profiling document, which names the wrong `crossingPoint` (there are two, and one wants
  renaming).
- The renderer in `internal/engine/window/run.go` calls `gl.LoadIdentity`, a discarded
  `glfw.GetCurrentContext()`, and a depth clear, none of which is used.
- Every time in the profiling document was taken on a machine other sessions kept busy.
  They want a run on a quiet machine.
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today)

## Physics

`TODO`s of the engine, none described in a document. Whether each is still wanted is the
owner's to say.

- Two npcs were seen pressed together for 8388 frames in one run of twenty seeds of the
  default map with forty npcs (seed 4, with the planned nodes refreshed every 500 ms), and not
  with other intervals. Why those two stay pressed was not looked into, and the run was not
  repeated on the current code.

- The bias in `greaterThan`, which picks the reference face of a contact, has no
  explanation. `internal/engine/core/physics/contact.go`

- `Body.Orient` and `Body.Rotation` are exported fields where getters would keep them from
  being written around `SetOrient`, and the engine packages have no package documents.

## Input

- A mouse press that begins and ends between two updates is lost, where `keyboard.go`
  latches a key between updates. `internal/engine/window/input/mouse.go`

## Effects

What the effects of the air leave open. The topic document is
[explanation/client.md](../docs/explanation/client.md#effects).

- The numbers of the wind (`wind` and `streaks` in `effects/shaders/composite.frag.glsl`) were
  chosen by looking at stills of a hull breach, and have not been tuned in motion or by the
  owner. The numbers of the dust are in the plan that moves it into the world
  ([active/poison-motes-in-the-world.md](./active/poison-motes-in-the-world.md)).
- The wind through an open door has been tested in its parts (the share of the force on the
  tile across a hole, the flow field, the shader) and not watched in the running game.
  Planned: [active/air-locks-with-rules.md](./active/air-locks-with-rules.md)
- A door opening or shutting is not an event of the world, so nothing is drawn at one: a
  puff of dust, or a sound. A breach is the only event the effects hear. Planned:
  [active/air-locks-with-rules.md](./active/air-locks-with-rules.md)

## The debug console

- The debug overlay is controlled from a panel in the terminal that the game was started in,
  which needs raw mode and is not there on Windows. The owner, 2026-12-05: a REPL that opens
  in the window on the backtick should take its place, and stdout stays for output that
  must not affect drawing, such as the frame rate counter.
  [active/debug-console-in-the-window.md](./active/debug-console-in-the-window.md)

## CI and the harness

- CI caching never refreshes: `setup-go` in `.github/workflows/check.yml` keys on `go.sum`
  alone. It wants `cache: false` there, one `actions/cache` step for `~/Library/Caches/go-build`
  and `~/Library/Caches/golangci-lint` (a key ending in the SHA, a prefix in
  `restore-keys`, saved only on pushes to main), a `restore-keys` for the `custom-gcl`
  cache, and the same step in `release.yml`, or a requirement of the check run for the same
  SHA in place of running it again. About 20 to 30 s of a check and 100 s of a release.
- Documents still tell an agent to `source scripts/go-env.sh` or to run a bare `go run` or
  `go test`, which a worktree refuses, where `./scripts/go.sh` is meant
  (`docs/reference/scripts-and-commands.md`, `docs/how-to/check-a-change.md`,
  `docs/tutorials/first-change.md`, `docs/how-to/profile-a-slow-frame.md`, and the
  `profile-game` skill). `go.sh` has no row in the scripts reference, the step table of
  `docs/reference/conventions.md` lacks the `atlaspack` step, `AGENTS.md` does not list
  `assets/atlases` among the generated paths, and `render.yaml` names a path for the update
  code that does not exist (it is `internal/updates`). `harness-lint` could check that every
  `scripts/*.sh` has a row in the scripts reference and every `check.sh` step has a row in
  the conventions table.
- `AGENTS.md` is 5992 of its 6000 bytes, so any line added to it fails the budget. Layout
  is what `docs/reference/layering.md` already covers, and could shrink by about 300.
- The enabled-linters check in `dev/harness-lint/linters.go` matches any list item, so it
  can pass for a linter that is not enabled. `uniq-by-line: false` is wanted in the lint
  config, and `doc-paths` does not read comments in code.
- The two golden tests (`navmesh.TestRebuildIsConstruct` and the level golden test) do not
  call `t.Parallel()`.

## Done

- A committed tool plays the real game by script and saves screenshots of it: `cmd/screenshot`,
  run by `./scripts/screenshot.sh`, where the same throwaway program had been written four
  times. [reference/screenshot-tool.md](../docs/reference/screenshot-tool.md)
- A frame of the default map is 3 draws and not 38, the art is one atlas that the build packs
  and the game loads at init, and the render systems place sprites by name and load nothing.
  The scenes, a render system, and the text of the interface each cost less (the scene 0.074
  ms to 0.035 ms), and a rectangle is four vertices and six indices of 24 bytes.
  [explanation/engine.md](../docs/explanation/engine.md#atlases),
  [explanation/profiling.md](../docs/explanation/profiling.md#drawing)
- What the player could work at is looked for once an update and kept on the context
  (`client.Reach`), where the prompt beside the player looked through every door, object,
  rover, and fallen scientist on every frame and built a slice to ask whether one key was to
  be drawn. `AppendChoices` writes into a list that is kept, and the menu keeps a copy.
- The objective is counted from the npcs once for each update and not on every frame, and the
  interface lays out the text that does not change once.
- A scientist's animation is found in a slice by its entity id and given up when the entity is
  removed, and the drivers of the rovers are found once a frame, where it was a map that was
  never pruned and a search of every rover for every scientist.
- Each tile in view is read once and tested against the textures that exist, where the
  base renderer asked a map of textures for every kind of bit, twice a frame (a render of
  32 by 18 tiles went from 131 µs to 23 µs). `tileLayer` in `internal/game/client/maprender`
- The base renderer keeps the tile bits that exist only for drawing until the tiles change,
  where it derived them from a clone of the whole map on every frame, and a flush, a
  `Begin`, and a door no longer allocate.
- The simulator asks for a contact with an obstacle only where its bounds overlap the
  body's, where it asked of every obstacle after every update.
- A check holds the shape of a plan and where it lives: `plans` in `dev/harness-lint`. What
  it holds is in [README.md](./README.md), under what is checked.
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
  [explanation/engine.md](../docs/explanation/engine.md), under physics.
- `iterations` of the collision system is `impulsePasses`, named for what it counts.
- What a scientist carried when they died is taken by looting them from the radial menu,
  where it could not be got at. [explanation/world.md](../docs/explanation/world.md#objects)
- A search for a way keeps its state in slices on the mesh and its open nodes in a heap,
  where it allocated for each node and scanned every open node for the cheapest.
- `Mesh.PlanWhere`, `Mesh.ClosestPoint`, and `Mesh.Within` find the triangles near a point
  through a grid, where they measured the distance to every triangle.
- An npc that is walking follows the nodes it last searched for and searches again about
  twice a second, where it searched on every update.
  [explanation/navigation.md](../docs/explanation/navigation.md#decisions)
- The `plans` check holds that a link from [goals.md](./goals.md) or this page to a plan
  names one that is there. [README.md](./README.md), under what is checked.
- The neighbors of an npc are read from bodies gathered once an update into space the
  system keeps, where each npc copied the scientists and made a slice of its own: 144 KB
  an update to 18 KB with forty npcs.
- Straightening a path keeps its portals and points on the mesh, and an npc following its
  nodes has its waypoints written over the ones it had: 43 allocations to 3 on a long
  route of the default map.
- A fixture is not placed across a wall or a door, and no wall is put between two tiles
  that one fixture covers. [explanation/editor.md](../docs/explanation/editor.md)
- The objects of a map from the editor are the items placed on it there, in the middle of
  their tiles, and are saved as an optional section of the map.
  [explanation/world.md](../docs/explanation/world.md#items-on-a-map)
- A breach and a seal build again only the rooms of the mesh beside the edge, every wall
  near a polygon is taken out of it at once, and the lanes are found through the grid of
  the mesh: a breach between the two largest rooms of the default map went from 6.7 ms
  and 5.19 MB to 2.7 ms and 1.57 MB, and the mesh is what it was.
- The player, the rover, and the npcs of a map from the editor are placed there, each with
  a tool of its own, and saved with the map. [explanation/editor.md](../docs/explanation/editor.md)
- The floor tool takes no floor from under a fixture or from under anything placed on a
  tile, and no bench is put over what is placed. [explanation/editor.md](../docs/explanation/editor.md)
- A collection is handed out without a copy, a component is read from a slice by entity
  id, the door opener reads the scientists once an update, and an npc weighs only the
  neighbors it could meet: an update with forty npcs went from 0.091 ms and 8.9 KB to
  0.043 ms and 2.1 KB, and the simulator prints what it printed.
- An update removes the binary it replaced once the new one is in place, and on Windows,
  where a running binary cannot be removed, the game it restarts into does.
  [explanation/releases.md](../docs/explanation/releases.md#the-update-check)
- An upload to the release server removes the releases the manifest no longer lists that
  were uploaded more than seven days ago. [explanation/releases.md](../docs/explanation/releases.md#the-server)
- The movement system announces a body only on a step that moved or turned it, and clears
  its forces before it does. [explanation/engine.md](../docs/explanation/engine.md), under physics.
- A fixture knows the body it is part of, so its place in the world and a contact between
  two are asked of the fixtures alone. [explanation/engine.md](../docs/explanation/engine.md), under physics.
- The simulator asks the body index for the bodies whose bounds overlap an actor's, where
  it asked for a contact with every other actor and held the bounds of every obstacle
  against it, and asks the mesh how far a point is from it (`Mesh.Distance`), where it
  measured the distance to every node: a run of forty npcs went from 23.2 s to 4.5 s, and
  the simulator prints what it printed.
- The door opener holds each scientist against the doors near them, which it finds in a
  grid of the doors that it makes again when a door or a body comes or goes, where it held
  every door against every scientist. With forty npcs on the default map it costs what it
  did, 0.002 ms an update, and it no longer grows with one count times the other.
- An npc asks a grid of the scientists (`crowd` in `internal/game/world/npc`) for the
  bodies near itself, near where it is going, and near the spots it found blocked, where
  it read every other scientist on every update. The simulator prints what it printed,
  and an update costs what it did with forty npcs on the default map, where most of the
  crowd is in reach of each npc: it is a crowd spread over a larger base that is spared.
- A force can be applied to a body at a point (`Body.ApplyForceAt`), which turns it as
  well as moving it, and a static body keeps no force it is given. `SetOrient` and
  `ApplyTorque` are both used. [explanation/engine.md](../docs/explanation/engine.md), under physics.
- The lanes, the steering, and the npcs asking others to move allocate nothing on an
  update, and neither do the contacts of the collision system, which are values with
  room for their two points. The systems allocated 2.1 KB an update with forty npcs on the
  default map and allocate 0.1 KB, and the simulator prints what it printed.
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today)
