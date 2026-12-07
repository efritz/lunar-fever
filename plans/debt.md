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

What [explanation/releases.md](../docs/explanation/releases.md#what-a-release-does-not-cover)
says a release does not cover. Each waits on the owner or on a machine:

- The self-update has not been run on Windows (swapping the running `.exe` and restarting).
  Wanted: one run of an update on a Windows machine.

## Rooms and the mesh

- A breach beside a large room of the mesh builds all of that room again: 13 ms for the wall
  between the gallery and the hub of the default map, whose mesh is twenty-eight rooms with the
  hub, the lab, and the hangar the largest. 53% of the 3.1 MB it allocates is polygol's
  `Difference`, which
  `subtract` calls for each bound, and less than a room cannot be built as the mesh is made,
  since the triangles of a room are cut from its whole outline. The graph and the lanes are
  made whole each time as well. Replacing polygol with exact rectilinear geometry for the
  bounds is a rewrite of `subtract`, held to what it was by the golden hashes of the mesh.
  [explanation/rooms.md](../docs/explanation/rooms.md#breaching-a-wall), and
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today), row 4.

## Objects

- The editor places the bench and no other fixture, since its ten tools use every number key:
  the chair, giant thing, crate, locker, console, and table are in the default map and can be
  drawn and played, but not placed. `internal/game/client/editor/tools.go`
- A map from the editor with no player placed on it starts the player where the default
  map does, floor or not. `internal/game/world/level/level.go`
- The rover is placed on one tile, and nothing asks that there is room around it for a
  body wider than a tile, or that an npc placed in the editor has any way of dealing with
  the bodies in its way but the first. `internal/game/client/editor/tools.go`
- A map from the editor cannot have a surface: a room of it with a hole in its hull starts
  full and empties through the hole, where the default level's surface starts with no air
  (`Level.Outdoors`, which `level.Edited` never sets). The surface is drawn as the floor of the
  base, and the giant thing, which the default map uses for machinery, has a placeholder sprite
  of a black square with its name. [explanation/rooms.md](../docs/explanation/rooms.md#the-surface)
- The editor draws what is placed on a tile as a square of a color of its own, and nobody has
  art. The colors are one table of the kinds of item (`itemColors` in
  `internal/game/client/maprender/item_colors.go`), which the charge on the floor of the game
  reads too.

## Mechanics

- Only the numbers of the motes are in the tuning struct (`world.Tuning`). The other constants of
  `internal/game/world` (the rover, the steering and avoidance of npcs, the bursts of air, the spores
  and the vents of the motes, the inventory, and the rest) are still changed by editing the code and
  running it again, and the documents repeat many of them. Each group moves onto the struct the way the
  motes did: a struct beside its package with the numbers and their comments, a field of `world.Tuning`,
  and the package reading it through a pointer. The numbers of what is drawn (`wind` and `streaks` in
  `effects/shaders/composite.frag.glsl`, the fade and the streak in `effects/dust.go`) are the client's,
  not the world's, and have no file or console yet.
  [explanation/world.md](../docs/explanation/world.md#motes)
- What the player's body does with the keys is done in the client, in the update of the world
  (`internal/game/client/controls`), where the simulator cannot reach it. A group of bodies, and
  an npc that chooses what the radial menu offers, both want the same operation asked of a
  body by a name and not by a key, and the world to apply it. It is part of
  [active/npcs-work-at-things.md](./active/npcs-work-at-things.md) as far as that plan needs it,
  and is the rest of the work of a group of bodies.

- The ring around a body the player can switch to, and the green of the patient item in the
  editor, are placeholders in no art style
  ([explanation/client.md](../docs/explanation/client.md#drawing)). A body that the player
  leaves is an npc with the behavior `BehaviorReroute` whatever it was.
- The panel of the end of a game is text over the picture of the pause menu, in no art style
  of its own ([explanation/client.md](../docs/explanation/client.md#menus-and-screens)). The game
  ends the moment the outcome is decided, so the player does not see the last infection or death
  play out, and a map from the editor with no npc is won in its first update.
- Every living scientist is a viable host, so one sealed behind a locked door or in the rover
  still counts against a win, and poison or spores in the air when the last infected body dies
  are not counted for a game that is not yet lost
  ([explanation/world.md](../docs/explanation/world.md#the-objective)). Whether that is too harsh
  or too lenient is for play to say.
- Nothing keeps the air in when someone comes in to an air lock from a room with none: the
  chamber is open to that room and its vacuum is let into the room with air when the inner
  door opens (the pressure of room A falls to 0.84 in the "air-lock-both-ways" run with room B
  breached). The rule to add is that the outer door waits until the chamber is at the pressure
  of the room beyond, or that the chamber is brought to the pressure of the room it is going to
  ([explanation/rooms.md](../docs/explanation/rooms.md#air-locks)).
- `cmd/simulate` cannot run `simulation.AirLockScenarios`, which are of
  `maps.NewAirLockTestMap`: the command runs every scenario on one map and reads no items from
  a map file.
- `cmd/simulate` runs the vent scenario of `-poison` on the test map only, and no vent is placed in
  a map file it reads. The cost of `Motes.Carry` is not measured with `cmd/scale`.

- The motes, air locks, and vents of [goals.md](./goals.md) are built to work first, and
  not for speed. Measure them with `cmd/scale` and `engine-scale` once they are in, and
  bring each cost under its row of
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today). The
  owner, 2026-12-05.
- The motes are stepped over the whole map, seen or not: 0.063 ms of the 0.074 ms update of
  the default map, 0.13 ms on 64 rooms, and 0.3 ms on 256 rooms, where the cap of 8,192
  motes of dust is reached and dust is thinner a tile than in a smaller base. Row 1 of
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today).
- A mote of poison that nobody is near is stepped as it is when it is seen, and every living
  scientist asks the grid of the motes for poison within reach on every update that there is
  any. Cheap while there are few, and linear in the scientists times the cells they touch.

## Performance

- The debug counter shows one number for each of updates and frames a second, the average time
  of a frame, and the draws a frame (`internal/game/client/debug/rates.go`). Wanted, *stated* by
  the owner on 2026-12-07: the spread of the time of an update and of a frame (a median and the
  slow ones, so a hitch is seen), and how much of a frame the CPU takes and how much the GPU,
  from timer queries that are read a frame later so that the frame does not wait for them.

Each is a row of a table in [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today),
which has the numbers, the command behind each, and what a fix would probably be. None is
felt on the default map with ten npcs, where an update is 0.074 ms. They are what a larger
base or crowd pays. The breach is under its own heading above.

- Keeping clear of the others is a tenth of the update with forty npcs: an npc weighs
  some fifty velocities against every body in reach of it, which on a base this small is
  most of the crowd, and `OnMesh` looks at every triangle the npcs hand it from
  `Mesh.Within`. Row 2.
- An npc that is following the nodes it holds still finds the node it stands in on every
  update, and works out the points through them. Small when measured. Row 3.
- The base renderer compares every tile of the map on every frame to learn whether the
  bits it keeps for drawing still hold: 0.17 µs for the default map, 0.28 ms for a map of
  1024 by 1024 tiles (`BenchmarkDecoratedTileMap`). A count of the changes of a tile map
  would make it nothing, and would mean changing every test that compares tile maps with
  `assert.Equal`. [explanation/profiling.md](../docs/explanation/profiling.md#drawing)
- Left out of the atlas work on the owner's word, a row of the drawing table: the flow field
  is worked out and sent whole on every frame of a burst.
  [explanation/profiling.md](../docs/explanation/profiling.md#drawing)
- The times in the profiling document were taken on 2026-12-05 at a load average of 5 to 6,
  which is as quiet as this machine gets (its management services alone keep it there). A
  time is an upper bound. The per-edge range of a breach and the shares of CPU samples in
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today) are
  from 2026-12-01 and have not been taken again.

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

## Effects

What the effects of the air leave open. The topic document is
[explanation/client.md](../docs/explanation/client.md#effects).

- The numbers of the wind (`wind` and `streaks` in `effects/shaders/composite.frag.glsl`) were
  chosen by looking at stills of a hull breach, and have not been tuned in motion or by the
  owner. The numbers of the dust (the density, life, drift, wind, and wake in
  `internal/game/world/motes/motes.go`, and the fade and the streak in
  `internal/game/client/effects/dust.go`) were chosen by looking at stills of a hull breach
  and are the ones the client had before the dust moved into the world: they have not been
  tuned in motion or by the owner. The ones in `motes.Tuning` can be tuned by
  playing now ([explanation/client.md](../docs/explanation/client.md#the-debug-overlay)).
- The wind through an open door has been tested in its parts (the share of the force on the
  tile across a hole, the flow field, the shader) and not watched in the running game, and
  neither has an air lock, which was built and tested in the simulator and in tests and not
  played.
- A door opening or shutting is announced (`DoorOpened`, `DoorShut`) and puffs the dust, and
  nobody plays a sound for it: the events are where one goes
  ([explanation/audio.md](../docs/explanation/audio.md)).

## The debug console

- The debug console runs lines that turn displays on and off, and read and change the numbers
  of the tuning (`get`, `set`), and nothing else. Commands that do more are wanted, each a case
  in `execute` (`internal/game/client/debug/commands.go`) or a command beside it
  (`tuning_commands.go`) and a line of `help`: those that change the running game or ask it
  something. The owner asked on 2026-12-05 for them to be sent through the console later.

## Done

- The numbers of the motes are one struct on the world (`world.Tuning`), handed in when the world
  is made, and changed by a file that the game reloads while it runs (`LUNAR_FEVER_TUNING`), by
  `get` and `set` in the debug console, and by the `-tuning` flag of `cmd/simulate` and
  `cmd/scale`, so that the dust and what carries it can be tuned by playing.
  [explanation/world.md](../docs/explanation/world.md#motes)
- A saved map holds the kind of each item by name, and an item can be joined to another: the
  two ends of a vent are joined by what they hold and not by the order they were placed, an
  old file is read through its numbers, and the editor draws each join and says how many ends
  are joined to none. A switch and the doorway it works, and a valve and its room, are not
  yet joined by it, since a doorway is not an item.
  [explanation/world.md](../docs/explanation/world.md#items-on-a-map)
- The keys that hurt the player (`b`) and release poison (`v`) do nothing unless the `cheats`
  display of the debug overlay is up, so a release has them behind the console and not under
  a key that is pressed in play. [explanation/client.md](../docs/explanation/client.md#the-debug-overlay)
- A game that holds keys refuses a signed manifest that is older than the release it runs,
  by the release time in the signed manifest, so an earlier release put back by whoever
  holds the server is not offered. [explanation/releases.md](../docs/explanation/releases.md#the-signature)
- The debug overlay is controlled from a console that opens in the window on the backtick,
  and stdout is output only: the frame rate, written over itself once a second, and the
  terminal is never put in raw mode, so a panic does not leave it so, and the Windows build
  has the console too. [explanation/client.md](../docs/explanation/client.md#the-debug-overlay)
- The bench and the chair are drawn, and a crate, a locker, a console, and a table are
  added, and the default map is furnished with them: a table and a chair and a bench in the
  hub, consoles and lockers in the lab, consoles in the gallery, crates and lockers in the
  store and the hangar, clear of the doors, the starts, and the passages. The mesh of the
  default map is the one that is held by new hashes, and the simulator's runs on it are not
  the ones before. [explanation/world.md](../docs/explanation/world.md#what-is-in-it)
- A step at 256 rooms is 3.1 ms where it was 5.0, and its p99 is 14 ms where it was 35, and a
  path planned across the default map takes 1.4 µs where it took 5.3: `crossingPoint` is
  worked out from the ends of the path and not by a ternary search, the mesh keeps the
  rectangle of each doorway, and the smoother takes the crossings from the mesh's neighbors
  where it searched the triangles for the edge they share. The simulator prints what it
  printed on the default map, and the digest of `cmd/scale` is what it was up to 48 npcs
  and differs from 192, where the paths cross at a point worked out exactly.
  [explanation/profiling.md](../docs/explanation/profiling.md#scale)
- Merging bounds sizes what it builds beforehand and keeps the shared vertices off the heap,
  and the doors are expanded once for every bound: a breach allocates 1.20 MB in 21,301
  allocations where it was 1.57 MB in 24,521.
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today)
- A frame in which nothing moves the picture is drawn over the window without the scene
  target, the distortion buffer, or the composite pass: the render of a frame of the default
  map is 0.37 ms where it was 0.44, and the scene 0.020 ms where scene, distortion, and
  composite were 0.055. [explanation/client.md](../docs/explanation/client.md#the-gameplay-view)
- A frame no longer clears the depth buffer, loads an identity matrix, or asks GLFW for its
  context, which nothing used. `internal/engine/window/run.go`
- Harness-lint holds that every script, step of `check.sh`, flag of `cmd/simulate` and
  `cmd/scale`, and variable the Go code reads is in its reference page, that no Markdown file
  tells an agent to run `go` bare, that paths in code blocks and in comments of code exist,
  and that every plan has a step for reading the documents again.
  [dev/harness-lint/README.md](../dev/harness-lint/README.md)
- A mouse button that is pressed and let go between two updates is down for the one update
  that follows, where the press was lost. `internal/engine/window/input/mouse.go`
- A save from the editor's key that fails is shown in the status bar and leaves the editor
  open, where it panicked. [explanation/editor.md](../docs/explanation/editor.md)
- CI keeps one cache of the Go build, the modules, and golangci-lint, keyed by commit and
  saved only on a pass of main, that the check and the release start from, where `setup-go`
  saved its own once. `.github/workflows/check.yml`. Written without a run on GitHub: the first
  run of each workflow says whether the keys and paths hold.
- The enabled-linters check reads only the `enable` list of `linters` in the lint
  configuration, and the check holds `uniq-by-line: false` there beside the caps on findings.
  `dev/harness-lint/linters.go`
- The golden tests of the mesh run their maps in parallel: `navmesh` 7.3 s to 5.0 s and
  `level` 4.0 s to 3.3 s.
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
- The release server and the update fail safe: an upload writes beside the file and renames
  it, feedback is held in memory, one sender is limited in posts and failed logins (set by
  the environment), the update runs off the render thread and reports into the menu, a
  redirect to http is refused, and the manifest is signed with ed25519 and refused by a
  game when it does not verify. [explanation/releases.md](../docs/explanation/releases.md)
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
