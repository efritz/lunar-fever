# The player carries objects in an inventory

For: **Objects and an inventory** in [goals.md](../goals.md), which the owner asked to have
built on 2026-11-30.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to.

## Goal

There are things lying on the floor of the base that are neither part of it nor scientists.
The player picks one up from the radial menu, sees it in a row of slots in the corner of
the window, and sets it down again in front of them with a key. The first kind of object is
the explosive charge, which does nothing yet: setting it off is its own feature in
[goals.md](../goals.md).

## Context

- What is in the world, and how an entity is made, is in [../world.md](../world.md). A
  kind is a group and the name of a body (`internal/constants`), a component is a struct,
  a type, and a manager on the `World` ([../conventions.md](../conventions.md)).
- What a scientist can work at is an `Interactable`
  (`internal/game/world/interactable.go`, [../interaction.md](../interaction.md)): it is
  found in `InteractableInReach`, and its actions are listed in `Choices` and done in
  `Interact`. The radial menu draws whatever those offer.
- A level says where everything starts (`internal/game/world/level`), and the simulator
  does not use one, so nothing placed by a level is in a simulator run.
- The interface is drawn in the space of the window by a manager of its own in
  `internal/game/client/gameplay/gameplay.go` ([../client.md](../client.md)), which holds
  the player's health today.
- Nothing passes through anything ([../engine.md](../engine.md)): a body either collides
  with every body or with none.

An *object* here is an entity of the object kind. It is *carried* while it is in an
inventory, and then has no body.

## Plan of work

1. **Objects lie in the world.** `world.CreateObject` makes an entity of
   `constants.KindObject` with an `ObjectComponent` (what kind of object it is, and who
   carries it) and a small, light body. A `Level` lists the objects it starts with, and
   `level.Populate` makes them after the bodies of the map, so that no entity that was
   there before changes its id. `render` draws each one on the floor, under the
   scientists. Checked by tests of the world and of the level, and by seeing them in the
   game.
2. **The player picks an object up and sets it down.** An `InventoryComponent` on the
   player holds the objects carried, up to a capacity. An object in reach is an
   `Interactable` that offers `Take`, which is disabled while the inventory is full.
   `world.PickUp` takes the body of the object out of the world and `world.Drop` puts the
   object carried last back in front of the scientist, where nothing is in the way. A
   control of the client turns `q` into `world.Drop`. Checked by tests of the world, and
   by a test of the control.
3. **The inventory is shown.** A render system of the interface draws a slot for each
   place in the inventory, above the player's health, with the object in it. Checked by a
   test of where the slots are, and by seeing it in the game.

## Validation

- `./scripts/check.sh` passes.
- The simulator's output does not change: `cmd/simulate` makes no objects, so the fixed
  scenarios, `-random`, `-crowd`, and `-breach` print what they printed. The mesh hashes
  do not change.
- A test of the world walks an npc down a corridor with an object lying in it, and the npc
  arrives: an object on the floor is pushed aside and does not stop anybody.
- In the game: walk to an object, hold `e`, choose `Take`, see it in a slot, press `q`, see
  it on the floor ahead.

## Progress

- [x] 2026-11-30: Objects lie in the world.
- [x] 2026-11-30: The player picks an object up and sets it down.
- [x] 2026-11-30: The inventory is shown.

## Decisions

- 2026-11-30: an object on the floor has a body that collides, and a carried object has no
  body at all. There are no collision categories, so the other choice was a body that
  collides with nothing, which a later burst of air would carry through walls. The cost is
  that a scientist walking into an object pushes it along.
- 2026-11-30: a burst of air does not move an object yet. "Objects are carried by a
  decompression" is its own feature in [goals.md](../goals.md), and a body this light is
  pushed fast enough to pass through a wall between two updates, which that feature has to
  deal with. The decompression system passes objects over until then.
- 2026-11-30: `Choices` is told which scientist is asking. Whether `Take` can be done
  depends on the room in that scientist's inventory, and nothing else it offered depended
  on who asked.

- 2026-11-30: what a scientist carried when they died stays in their inventory. Spilling
  it on the floor was the other choice, and wants a place for each object that is clear,
  which `DropSpot` finds for one. It is a line in [debt.md](../debt.md).

## Discoveries

- 2026-11-30: an npc walks through an object in a corridor one tile wide without any change
  to how npcs move. `TestAnObjectOnTheFloorStopsNobody` (`world/systems/object_test.go`)
  showed it: the npc arrives and the object ends up pushed along, still on the floor.

- 2026-11-30: the simulator prints what it printed. The fixed scenarios, `-random 20
  -crowd 6`, and `-breach` were run from the tree before the first milestone and from the
  tree after the last, and the 274 lines are the same.

## Outcome

Built: objects of one kind, the charge, that a level lays on the floor and the game draws;
an inventory of four on the player, filled from the radial menu (`Take`) and emptied with
`q`, which sets the last object down ahead where nothing is in the way; and a row of slots
above the player's health that shows it. [../../world.md](../../world.md#objects),
[../../interaction.md](../../interaction.md), and [../../client.md](../../client.md)
describe it.

Not built, and where it is recorded:

- Nothing was seen in a window. The tests hold where things are placed and what the keys
  do, and the game was not run: opening a window needs the sandbox off. The validation in
  the game is the owner's to do, and is the last line of the validation above.
- A charge does nothing, and a burst of air does not carry an object. Both are features in
  [../goals.md](../goals.md).
- An object has no art, a dead scientist keeps what they carried, and a map from the
  editor gets its one charge wherever the default level's player starts. The last two are
  in [../debt.md](../debt.md), under Objects.

For the next plan: an object as light as this one was the reason to leave it out of the
bursts. The feature that carries objects by a decompression has to settle how a fast, small
body is kept from passing through a wall four units thick before it gives one any force.
