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

- A breach beside a large room of the mesh builds all of that room again: 13 ms for the wall
  between the gallery and the hub of the default map. 53% of the 3.1 MB it allocates is
  polygol's `Difference`, which `subtract` calls for each bound, and less than a room cannot be
  built, since the triangles of a room are cut from its whole outline; the graph and the lanes
  are made whole each time as well. Exact rectilinear geometry for the bounds would be a rewrite
  of `subtract`, held to what it is by the golden hashes of the mesh.
  [explanation/rooms.md](../docs/explanation/rooms.md#breaching-a-wall), and
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today), row 4.

## Objects

- The editor places the bench and no other fixture: the chair, giant thing, crate, locker,
  console, and table are in the default map and can be drawn and played, but not placed.
  `internal/game/client/editor/tools.go`,
  [active/items-and-fixtures-fleshed-out.md](./active/items-and-fixtures-fleshed-out.md),
  milestone 2.
- A map from the editor with no player placed on it starts the player where the default
  map does, floor or not. `internal/game/world/level/level.go`
- The rover is placed on one tile, and nothing asks that there is room around it for a
  body wider than a tile. `internal/game/client/editor/tools.go`
  [active/rover-garage-opens-onto-regolith.md](./active/rover-garage-opens-onto-regolith.md),
  milestone 5.
- Nothing asks that an npc placed in the editor has any way of dealing with the bodies in its
  way but the first. `internal/game/client/editor/tools.go`
- A map from the editor cannot have a surface: a room of it with a hole in its hull starts
  full and empties through the hole, where the default level's surface starts with no air
  (`Level.Outdoors`, which `level.Edited` never sets). The surface is drawn as the floor of the
  base, and the giant thing, which the default map uses for machinery, has a placeholder sprite
  of a black square with its name. [explanation/rooms.md](../docs/explanation/rooms.md#the-surface),
  [active/items-and-fixtures-fleshed-out.md](./active/items-and-fixtures-fleshed-out.md),
  milestone 2.
- The editor draws what is placed on a tile as a square of a color of its own, and nobody has
  art. The colors are one table of the kinds of item (`itemColors` in
  `internal/game/client/maprender/item_colors.go`), which the charge on the floor of the game
  reads too.

## Mechanics

- Only the numbers of the motes are in the tuning struct (`world.Tuning`); the other numbers of
  `internal/game/world` are constants, changed by editing the code, and the documents repeat many
  of them. [explanation/world.md](../docs/explanation/world.md#motes),
  [active/world-numbers-are-tuned-in-one-place.md](./active/world-numbers-are-tuned-in-one-place.md).
  The numbers of what is drawn (`wind` and `streaks` in `effects/shaders/composite.frag.glsl`,
  the fade and the streak in `effects/dust.go`) are the client's, and have no file or console.
- What the player's body does with the keys is done in the client, in the update of the world
  (`internal/game/client/controls`), where the simulator cannot reach it. A body that acts
  without the keys (an npc, a body of a group while it is not selected) wants the same action
  asked by name and applied by the world:
  [active/npcs-work-at-things.md](./active/npcs-work-at-things.md), milestone 1.
- `world.Interact` checks only that an action is offered and enabled (`Choices`). That the one
  who acts is alive, standing, over its cooldown, and in reach of the thing is checked by the
  client before it calls (`client.Reach`, which asks `InteractableFor`), and the cooldown is set
  and counted down by the client (`internal/game/client/controls/interaction_system.go`). So a
  caller with no client, an npc or the simulator, can do an action from anywhere and at once.
  [active/npcs-work-at-things.md](./active/npcs-work-at-things.md)
- The kinds of interactable are written as three chains of one case for each kind
  (`InteractableInReach`, `AppendChoices`, and `Interact` in
  `internal/game/world/interactable.go`), and `Interactable` has a field for each kind, which
  `Same` compares. A new kind or choice is a case in each chain.
  [active/interactables-are-a-table-of-kinds.md](./active/interactables-are-a-table-of-kinds.md)
- Nothing in npc movement knows of an operated doorway, one with a switch: an npc plans through
  one that is shut as through any door that is not locked (`internal/game/world/npc/npc_update.go`
  asks only for locks), and waits at it until someone opens it. The default map has no switch
  and `cmd/simulate` places none, so only a map from the editor with a switch on a way the npcs
  take strands them.
  [active/rover-garage-opens-onto-regolith.md](./active/rover-garage-opens-onto-regolith.md),
  milestone 2, and [active/air-lock-doors-are-operated.md](./active/air-lock-doors-are-operated.md),
  milestone 3.
- Two requests for the two sides of an air lock in one step are both taken, and the second side
  opens later, when the first shuts: `canHoldDoor` does not ask the rules, and `otherDoorwayShut`
  reads only doors that are open (`internal/game/world/air_lock_rule.go`). Only a switch on an
  air lock doorway can ask.
  [active/air-lock-doors-are-operated.md](./active/air-lock-doors-are-operated.md)
- Nothing keeps the air in when someone comes in to an air lock from a room with none: the
  chamber is open to that room, and its vacuum is let into the room with air when the inner
  door opens (room A falls to 0.84 in "air-lock-both-ways" with room B breached).
  [explanation/rooms.md](../docs/explanation/rooms.md#air-locks),
  [active/air-lock-doors-are-operated.md](./active/air-lock-doors-are-operated.md), milestone 4.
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
- `cmd/simulate` reads no items from a map file, and `-map default` is the tiles of the default
  level without its air locks, switches, vents, surface, rovers, or charges. It cannot run
  `simulation.AirLockScenarios`, which are of `maps.NewAirLockTestMap`, and runs the vent
  scenario of `-poison` on the test map only.
  [active/simulator-runs-a-whole-level.md](./active/simulator-runs-a-whole-level.md)
- The cost of `Motes.Carry` is not measured with `cmd/scale`.
- The motes, air locks, and vents are built to work first, and not for speed: each is to be
  measured with `cmd/scale` and `engine-scale` once the features that lean on it are in, and
  brought under its row of
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today) (the
  owner, 2026-12-05).
- The motes are stepped over the whole map, seen or not: 0.063 ms of the 0.074 ms update of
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
default map with ten npcs, where an update is 0.074 ms. They are what a larger base or crowd
pays. The breach is under its own heading above.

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
- The flow field of a burst is worked out and sent whole on every frame of it.
  [explanation/profiling.md](../docs/explanation/profiling.md#drawing)
- The times in the profiling document are upper bounds, taken at a load average of 5 to 6,
  which is as quiet as this machine gets. The per-edge range of a breach and the shares of CPU
  samples there are older than the rest, and are to be taken again on the code as it is.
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
- A door opening or shutting is announced (`DoorOpened`, `DoorShut`) and puffs the dust, and
  nobody plays a sound for it: the events are where one goes
  ([explanation/audio.md](../docs/explanation/audio.md)).
  [active/air-lock-doors-are-operated.md](./active/air-lock-doors-are-operated.md), milestone 6.

## The debug console

- The debug console runs lines that turn displays on and off, and read and change the numbers
  of the tuning (`get`, `set`), and nothing else. Commands that change the running game or ask
  it something are wanted (the owner).
  [active/the-console-sets-up-the-game.md](./active/the-console-sets-up-the-game.md)
