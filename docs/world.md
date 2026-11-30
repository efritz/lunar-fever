# The world

What the `World` holds, what is in it, and the order it is updated in. Read this before
adding a kind of entity, a component, or an update system, before changing how a level is
placed or a map is loaded, and before changing doors. Where npcs go is in
[navigation.md](./navigation.md), rooms and breaches in [rooms.md](./rooms.md), and what
the player can work at in [interaction.md](./interaction.md). What the world is built on is
in [engine.md](./engine.md).

## The `World`

`internal/game/world/world.go`. One value holds the whole state of a game: the tile map, the
navigation mesh and lanes, the rooms, the entity, component, tag, and group managers, the
collections the systems walk, the index of bodies, and the topics things are announced on
(`EntityMoved`, `EntityDamaged`, `EntityDied`, `WallBreached`).

- **It knows nothing of the window, the keyboard, or how any of it is drawn**, so the game,
  the simulator, and the tests run the same world ([layering.md](./layering.md)).
- `world.New` builds the mesh, the lanes, the rooms, and the index from a tile map. It makes
  no entities.
- **The mesh, the lanes, and the rooms are asked of the world each time they are needed and
  never kept.** A breach puts new ones in their place. `Navigation()` counts how often, for
  what must notice.
- The game's `GameContext` embeds the `World` ([client.md](./client.md)). Code under
  `internal/game/world` takes the `World` and never a `GameContext`.

## What is in it

Entities are made by functions in `internal/game/world/entities.go` and
`internal/game/world/npc/create.go`. What a thing is, is its tag or its groups, named by
constants in `internal/constants`.

| Thing        | Made by                 | Tag or groups        | Components                           |
| ------------ | ----------------------- | -------------------- | ------------------------------------ |
| the player   | `world.CreatePlayer`    | player, scientist    | physics, health, interaction         |
| an npc       | `npc.Create`            | scientist, npc       | physics, health, pathfinding         |
| the rover    | `world.CreateRover`     | rover                | physics                              |
| a wall       | `world.CreateMapBodies` | wall                 | physics                              |
| a door       | `world.CreateMapBodies` | door                 | physics, door                        |
| a bench      | `world.CreateMapBodies` | bench                | physics                              |

- A scientist is the player or an npc. What is true of both, such as health and doors
  opening, is written against the scientist group.
- Walls and doors are bodies filed under the edge of the tile they stand on, which is how a
  breach finds the ones to remove.
- A scientist that dies stays in the world: its body is exchanged for one lying down. Ask
  `Fallen` and not whether the entity exists.
- Bodies are built from the sizes in `internal/constants`, and so is the inset of the
  navigation mesh. A body built from a literal of its own would stop fitting the mesh
  without anything failing.

## Placing a level

`internal/game/world/level`. A `Level` is a tile map and where the player, the rover, and
the npcs start. `level.Default` is the built-in base, and `level.Edited` puts the default
cast on a map from the editor.

- **`level.Populate` makes everything in a fixed order** (the player, the npcs, the rover,
  then the bodies of the map tile by tile), so that entities have the same ids on every
  run. Ids order every collection ([engine.md](./engine.md)), so a change to that order
  changes what the simulator prints.
- A tile map (`internal/game/maps`) is one set of bits per tile: floor, walls, doors,
  corners, fixtures. A wall or door is stored on the east or south edge of a tile
  ([editor.md](./editor.md)).
- `map.dat` is the map the editor saves, read from the working directory. Only
  `internal/game/client/gameplay/gameplay.go` decides which level is played: the default one
  if there is no file or `LUNAR_FEVER_MAP=default`, and otherwise the saved map. A file that
  cannot be read, such as one saved with another tile size, stops the game.

## The update

`internal/game/world/systems/systems.go` adds the systems of the world to a manager, and is
the only place they are listed. The game and the simulator both build their loop with it,
so a system added there runs in both. In order:

1. Bodies move, and their collisions are resolved.
2. Health: a scientist whose health is gone is announced dead once and laid down.
3. **The controllers**: whatever decides from outside the world where bodies go. In the game
   these read the keyboard and mouse. The simulator has none.
4. Doors open for the scientists beside them.
5. Npcs plan and steer.
6. Decompression, last, so that the force on a body is worked out from where the update
   leaves it. The next update turns it into velocity.

Controllers run after physics and before doors and npcs so that both react in the same
update to what the player did.

- A system that the world needs goes in `systems.Add`. One that reads the keyboard is a
  controller and lives in the client.
- **The world has no notion of a player's input.** It offers what a controller calls:
  `SteerBody`, `BrakeBody`, and `Facing` to move a body, `Damage`, `Breach`, and the
  functions of [interaction.md](./interaction.md).
- Steering sets a body toward a velocity and physics damps it, so it settles below the
  speed asked for.

## Doors

`internal/game/world/door.go` and `internal/game/world/door_opener_system.go`.

- **A door has no open state of its own.** An open door is a body with its collisions off,
  which the opener decides again on every update from who is near. Drawing skips a door
  whose collisions are off.
- A locked door opens for nobody, and npcs plan around it. One that is locked while someone
  stands in it stays open until they are out. Locking is in [rooms.md](./rooms.md).
