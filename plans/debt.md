# Debt and follow-ups

What is known to be unfinished, untried, or wrong in what is already built: the work a plan
left over, a limit a document admits to, a `TODO` in the code. A feature the game does not
have yet is in [goals.md](./goals.md). Friction with the harness is in the struggle log
(`.agents/struggle-log/README.md`). Read this before working in an area, to see what is
already known about it, and add to it when a plan finishes with something left.

- **An item is one line that says what is wrong and where it is written down.** The topic
  document or the code stays the place that describes it. This page is the list.
- An item is removed from the code or the document by the change that fixes it, and its
  line here is deleted in the same commit. Nothing finished is listed.
- An item large enough to need a plan links to it ([README.md](./README.md)), and the plan says
  how it is fixed.

## Releases and updates

What [explanation/releases.md](../docs/explanation/releases.md#what-a-release-does-not-cover)
says a release does not cover. Each waits on the owner or on a machine:

- The self-update has not been run on Windows (swapping the running `.exe` and restarting).
  Wanted: one run of an update on a Windows machine.

## Rooms and the mesh

- A breach beside a large room of the mesh builds all of that room again: 20 ms for the wall
  between the gallery and the hub of the default map. 66% of the 3.2 MB it allocates is
  polygol's `Difference`, which `subtract` calls for each bound, and less than a room cannot be
  built, since the triangles of a room are cut from its whole outline; the graph and the lanes
  are made whole each time as well. Exact rectilinear geometry for the bounds would be a rewrite
  of `subtract`, held to what it is by the golden hashes of the mesh.
  [explanation/rooms.md](../docs/explanation/rooms.md#breaching-a-wall), and
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today), row 4.

## Objects

- A map from the editor with no player placed on it starts the player where the default
  map does, floor or not. `internal/game/world/level/level.go`
- Nothing asks that an npc placed in the editor has any way of dealing with the bodies in its
  way but the first. `internal/game/client/editor/tools.go`
- The surface is drawn as the floor of the base, and the giant thing, which the default map
  uses for machinery, has a placeholder sprite of a black square with its name.
  [explanation/rooms.md](../docs/explanation/rooms.md#the-surface)
- The sprites of the items are placeholders of a shape and a color each, and nobody has art.
  [explanation/editor.md](../docs/explanation/editor.md)
- The inventory draws a square and a letter for every object, so a case shares C with the charge
  and a badge B with the beacon, told apart by color only.
  [explanation/client.md](../docs/explanation/client.md#drawing)
- The vent grate is still drawn as a square and bars, and not as the sprite of its item.
  `internal/game/client/render/vent_render_system.go`
- The slots of a receiving locker are chosen only by the console and by `npc.TellAtSlot`: the
  ring's `Put in` and `Take out` act on the first slot that fits, and no menu names the contents,
  so what is in one is read with `what` in the console. [locker-slots.md](./active/locker-slots.md)
- The case, badge, and keycard are not placed in the default map, since an object shifts the ids
  of the entities after it and the golden hashes with them; the editor places a keycard on the
  floor only, so no npc starts with one but by `Spawn.Carries`.
  `internal/game/world/level/default_map.go`
- Two npcs sent to the same locker share a mesh point, so the second gives up until the first
  is sent away. `internal/game/world/npc/work.go`
- A keycard names no place and a role goes anywhere, until roles exist: it overrides any door of
  an air lock. [explanation/rooms.md](../docs/explanation/rooms.md#air-locks)

## Mechanics

- The numbers of what is drawn (`wind` and `streaks` in `effects/shaders/composite.frag.glsl`,
  the fade and the streak in `effects/dust.go`) are the client's, and have no file or console.
- An npc told to work at a thing (`npc.Tell`) stays in `WorkWalking` until it comes to rest,
  and nothing times the order out, so one that is swept by a burst of air and never settles
  holds it for good (`internal/game/world/npc/work.go`).
- The ring around a body the player can switch to, and the green of the patient item in the
  editor, are placeholders in no art style
  ([explanation/client.md](../docs/explanation/client.md#drawing)). A body that the player
  leaves is an npc with the behavior `BehaviorReroute` whatever it was.
- The test that holds the controls table to the keys the game reads sees `glfw.Key` names in
  a fixed list of source files, and no mouse button or wheel: a new system file in another
  package, or a new click, is not caught until it is added to the test and the table by hand.
  [explanation/client.md](../docs/explanation/client.md#menus-and-screens)
- The menus that list entries are one placeholder style of rectangles and the font, with no art
  ([explanation/client.md](../docs/explanation/client.md#menus-and-screens)); the feedback box and
  the objective panel are not in it, and the pause sprite `Icons.Pause` is drawn by nothing. The game
  ends the moment the outcome is decided, so the player does not see the last infection or death
  play out, and a map from the editor with no npc is won in its first update.
- Every living scientist is a viable host, so one sealed behind a locked door or in the rover
  still counts against a win, and poison or spores in the air when the last infected body dies
  are not counted for a game that is not yet lost
  ([explanation/world.md](../docs/explanation/world.md#the-objective)). Whether that is too harsh
  or too lenient is for play to say.
- Most npcs of the random scenarios of `-map default` never arrive, in a run of ten and of forty:
  some stand behind an idle body or deadlock, and it has not been looked into
  (`-map default -fixed=false -random 6 -mixed`, and with `-crowd 39`).
- The simulator has no way to drive a rover, so there is no rover-door scenario: a driven rover
  through a bay door is a test of the world over the default map
  (`internal/game/world/systems/garage_test.go`).
- The rover door and the operated door are told by tints (shut pale blue, opening yellow), the
  switch is the sprite of its item, and a rover door has no sprites of its own for its states
  ([explanation/client.md](../docs/explanation/client.md#drawing)).
- A scenario of the simulator that does not fork leaves the charges and rovers where the npcs
  shoved them, and something that `PathfindingComponent.Reset` does not clear carries over: on
  the default map a scenario in which the npc replanned is followed by scenarios that never move
  (`traveled 0, planned 0`) and that arrive when run alone with `-scenario`
  (`-map default -fixed=false -random 20`, from `random-20`).
- The margin, the steadiness, and the cycle time of an air lock (`air.Tuning`) are chosen and
  not tuned by playing. [explanation/rooms.md](../docs/explanation/rooms.md#the-air-of-the-chamber)
- The cost of `Motes.Carry` is not measured with `cmd/scale`.
- The motes, air locks, and vents are built to work first, and not for speed: each is to be
  measured with `cmd/scale` and `engine-scale` once the features that lean on it are in, and
  brought under its row of
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today) (the
  owner, 2026-12-05).
- The motes are stepped over the whole map, seen or not: 0.069 ms of the 0.090 ms update of
  the default map, 0.13 ms on 64 rooms, and 0.3 ms on 256 rooms, where the cap of 8,192
  motes of dust is reached and dust is thinner a tile than in a smaller base. Row 1 of
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today).
- A mote of poison that nobody is near is stepped as it is when it is seen, and every living
  scientist asks the grid of the motes for poison within reach on every update that there is
  any. Cheap while there are few, and linear in the scientists times the cells they touch.

## Performance

- The debug counter shows one number for each of updates and frames a second, the average time
  of a frame, and the draws a frame (`internal/game/client/debug/rates.go`). Wanted (the
  owner): the spread of the time of an update and of a frame (a median and the slow ones, so a
  hitch is seen), and how much of a frame the CPU takes and how much the GPU, from timer queries
  that are read a frame later so that the frame does not wait for them.

Each item below is a row of a table in
[explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today), which has
the numbers, the command behind each, and what a fix would probably be. None is felt on the
default map with ten npcs, where an update is 0.090 ms. They are what a larger base or crowd
pays. The breach is under its own heading above.

- Keeping clear of the others is a twelfth of the update with forty npcs: an npc weighs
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
- The flow field of a burst is worked out and sent whole on every frame of it.
  [explanation/profiling.md](../docs/explanation/profiling.md#drawing)
- The times in the profiling document are upper bounds, taken at a load average of 23 to 50
  (2026-12-07), where 5 to 6 is as quiet as this machine gets. Run W (the game in a window, 30
  seconds, the drawing section) and the Scale section are of 2026-12-05, on the default map
  before its garage and the quieter machine, and are to be taken again.
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today)

## Physics

`TODO`s of the engine, none described in a document. Whether each is still wanted is the
owner's to say.

- Two npcs can stay pressed together: seen once, for 8388 frames, in seed 4 of twenty runs of
  the default map with forty npcs and the planned nodes refreshed every 500 ms, and not with
  other intervals. Why is not known, and it has not been tried on the code as it is.
- The bias in `greaterThan`, which picks the reference face of a contact, has no
  explanation. `internal/engine/core/physics/contact.go`
- `Body.Orient` and `Body.Rotation` are exported fields where getters would keep them from
  being written around `SetOrient`, and the engine packages have no package documents.

## Effects

What the effects of the air leave open. The topic document is
[explanation/client.md](../docs/explanation/client.md#effects).

- The numbers of the wind (`wind` and `streaks` in `effects/shaders/composite.frag.glsl`) and of
  the dust (the density, life, drift, wind, and wake in `internal/game/world/motes/motes.go`, and
  the fade and the streak in `internal/game/client/effects/dust.go`) are chosen from stills of a
  hull breach, and are not tuned in motion or by the owner. The ones in `motes.Tuning` can be
  tuned by playing ([explanation/client.md](../docs/explanation/client.md#the-debug-overlay)).
- The wind through an open door is tested in its parts (the share of the force on the tile
  across a hole, the flow field, the shader) and not watched in the running game, and an air
  lock is tested in the simulator and in tests and not played.
- Of the colors of an air lock door, only green (the same pressure) was seen in a screenshot;
  the others are held by tests of `airLockDoorColor`.
  [explanation/client.md](../docs/explanation/client.md#drawing)
- A door held open by an override has no look of its own: it is drawn as any open door, so
  nothing says the chamber was opened by a keycard.
  [explanation/rooms.md](../docs/explanation/rooms.md#air-locks)
