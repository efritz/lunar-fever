# The default base has many rooms and sectors, air locks to the outdoors, and rovers parked outside

For: the feature "A bigger default base" of [goals.md](../goals.md), which the owner asked for
on 2026-12-05 and which had no line there until this plan.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

The game starts on a believable base: about thirty rooms in five sectors, furnished with every
fixture, with vents between sectors, air locks that lead out onto the airless surface, and at
least three rovers parked there that the player can walk to through an air lock and drive. It
is seen in the game, and held in tests: every npc and the player can walk to each other, every
rover can be reached through an air lock, and the game is neither won nor lost at the start.

## Context

- The default map is `level.NewDefaultTileMap` and `level.Default`
  (`internal/game/world/level/default_map.go`). Today it is four rooms of the mesh, one rover in
  the hangar, no air lock and no vent. Read [world.md](../../docs/explanation/world.md#placing-a-level),
  [rooms.md](../../docs/explanation/rooms.md), and [editor.md](../../docs/explanation/editor.md).
- Outside, to the world, is `rooms.Outside`: a tile with no floor, which has no air and no body
  can be planned onto. A rover has to stand on floor that the mesh covers, so it cannot be put
  in `rooms.Outside`.
- `Level` has one `Rover` and `NoRover`; `ItemRover` is a single item. The rover entity itself
  is per entity (`target.Rover`, `world.Driving`), so only the level and the editor assume one.
- Tests that hold the default map: `level/mesh_golden_test.go` (hashes), `level/level_test.go`,
  `level/benchmark_test.go`, `systems/rover_test.go`, `cmd/simulate/main_test.go`,
  `cmd/scale`, and the numbers of [profiling.md](../../docs/explanation/profiling.md).

## Plan of work

1. **Many rovers in a level.** `Level.Rovers` replaces `Rover` and `NoRover`; `ItemRover` is no
   longer single; `Edited` and `Populate` make every one. Tests and the docs of the rover follow.
2. **A room that starts with no air.** `World.Evacuate(tile)` sets the room of a tile to no air
   before the first update, and `Level.Outdoors` lists the tiles whose rooms are evacuated. A
   room with a hole in its hull that is not evacuated starts to empty, as before.
3. **The base.** The default map grows by sectors (habitat, concourse and workshops, utilities)
   around the old core, with a walled surface with a hole in its hull, four air locks to it,
   vents, furniture, four rovers, more npcs, and more charges. The mesh hashes of the default map
   are recorded again and the tests that name its coordinates follow.
4. **Cost.** Measure the update and the build of the larger map with `cmd/scale` and
   `go test -bench`, and put the numbers where the docs cite the default map.
5. **Look at it** with the `screenshot` skill, and fix what looks wrong.
6. **Bring the documentation up to date.** Read every page named under *Where it went in
   docs*, and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what
   this work touched (a name, a path, a command, a number), and make each say what is now
   true and nothing of what was or will be.

## Validation

- `./scripts/check.sh` exits 0.
- `TestDefaultLevel...` in `level_test.go`: every npc, object, and rover can be walked to from
  the player; each rover is reached through an air lock; there is no problem from `Populate`;
  the game is `Playing` after a second of updates; no body starts inside a fixture.
- The mesh hashes of the default map are recorded again, and the rebuild test
  (`TestRebuildDefaultMapIsConstruct`) holds for every wall and door of it.
- A rover parked on the surface is where it was put after the first updates.
- The simulator's `-random` runs on the test map do not change.

## Progress

- [x] 2026-12-05: Many rovers in a level.
- [x] 2026-12-05: A room that starts with no air.
- [x] 2026-12-05: The base: rooms, sectors, air locks, vents, furniture, rovers, npcs.
- [x] 2026-12-05: The cost is measured and written down.
- [x] 2026-12-05: The map is seen in the game.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-05: **The outdoors is a floor room, the surface, with a hole in its hull.** The world
  has no outdoors that a body can stand in: `rooms.Outside` is a tile with no floor. A rover
  and a walking scientist need floor under them for the mesh, so the surface is floor, walled
  on every side as any floor is, with one edge left open (a hole in the hull), so it is a
  room that cannot hold air, and a scientist in it loses health and the rovers cannot leave
  the map. Chosen over a new kind of tile, which changes the format of every tile word, and
  over floor with every edge open, which lets a rover be driven off the map.
- 2026-12-05: **The surface starts with no air** (`World.Evacuate`, `Level.Outdoors`), where
  a map with a hole starts to empty on the first update. A room of 500 tiles takes minutes to
  empty at `ventMsPerTile`, and its burst pushes whatever stands in it all that time. Chosen
  over changing `air.New`, which the breach and poison scenarios rely on.
- 2026-12-05: **Rovers are `Level.Rovers`, and the editor may place any number.** Chosen over a
  second kind of item, since a rover is one thing.

## Discoveries

- 2026-12-05: more than one rover also needed the rover to be a group and not a tag:
  `tag.Manager.SetTag` panics when a second entity takes a tag (`CreateRover` did, in
  `TestEditedLevelHasWhoWasPlacedOnItsMap`). `constants.GroupRover` replaces `TagRover`.

- 2026-12-05: `navmeshtest.AssertRebuilds` costs a build of the whole mesh for each of the
  thousand walls of the new map (minutes). The operations sector is held to every wall and
  door, and the whole map to every 23rd (`AssertRebuildsEvery`).
- 2026-12-05: the update of the default map is 0.074 ms with ten walking npcs where it was
  0.018, nearly all of it the motes, which are stepped over every floor tile. A breach of the
  wall between the gallery and the hub is 13 ms where it was 3.7. `BenchmarkVentHullOfDefaultMap`
  walls up the hull of the surface, since the room of it would otherwise add a burst over five
  hundred tiles to the one it times.
- 2026-12-05: the giant thing has a placeholder sprite (a black square with its name), so it is
  used where machinery is: the reactor, the battery bay, and the workshop.

## Where it went in docs

- [ ] `docs/explanation/world.md`: the default level, the rovers, items, the fixtures.
- [ ] `docs/explanation/rooms.md`: the surface, `Evacuate`, air locks and vents of the default map.
- [ ] `docs/explanation/profiling.md`: the numbers of the larger default map.
- [ ] `docs/explanation/editor.md` and the other pages that cite the map or the single rover.
