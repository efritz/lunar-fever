# Items and fixtures that look different from one another, and more kinds of both

For: the feature "A fuller world of items and fixtures" in [goals.md](../goals.md). The owner
asked for it, 2026-12-06. This plan is a draft, written from one reading of the code, and is to be
filled in when it is started.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

An item is told from another by what it looks like and not only by the color of a square, in
the editor and in the game. There are more kinds of item to place, and more fixtures that a
player can work at from the radial menu, so that the base has things in it to do. It is seen in
the editor (each tool's item is drawn as itself), in the game, and in tests of the menu.

## Context

- `internal/game/client/maprender/item_colors.go` holds the color of each `maps.ItemKind`: a
  charge, the player, a rover, an npc, an air lock, a vent, a patient. The editor draws an item
  on its tile as a square of that color, and the game reads it for the charge on the floor.
  [debt.md](../debt.md#objects) records that nobody has art for it.
- `internal/game/maps/items.go` is the kinds of item. A kind is a row of `itemColors`, a
  tool of the editor, and a way into a `Level` ([world.md](../../docs/explanation/world.md#items-on-a-map)).
- The fixtures are `maps.FixtureBit`s (`tile_map.go`): bench, chair, giant thing, crate, locker,
  console, table. They are solid and are not something to work at: the interactable kinds are
  a door, a hole, an object, a fallen scientist, the rover, and an infected scientist
  ([interaction.md](../../docs/explanation/interaction.md)).
- The art is one atlas that the build packs from `assets/source/game` (`world/fixture`,
  `world/door.png`, `world/tile`, `world/regolith`, `rover`, `scientist`, `ui`), and the render
  systems place sprites by name ([engine.md](../../docs/explanation/engine.md#atlases)).
- The editor's ten tools use every number key, so a new tool has no key
  ([debt.md](../debt.md#objects)).
- Read [editor.md](../../docs/explanation/editor.md),
  [interaction.md](../../docs/explanation/interaction.md), and
  [client.md](../../docs/explanation/client.md#drawing).

## Plan of work

To be written. The milestones in mind:

1. **A sprite for each kind of item**, in place of the square, in the editor and in the game,
   with its color kept for the button of the tool. A kind with no sprite falls back to the square.
2. **A way to choose a tool without a key for it**: a palette or a cycle. This is the editor
   debt, and every new kind of item and fixture needs it.
3. **New kinds of item.** Which ones is open, below. Each is a kind, a sprite, a tool, a way into
   a `Level`, and what it does in the world.
4. **New fixtures that can be worked at.** A new interactable kind with the actions it offers
   (`Choices`) and what `Interact` does. Which ones is open, below. Each is drawn, placed in the
   default map, and kept clear of the doors and the passages as the others are.
5. **Bring the documentation up to date.** Read every page named under *Where it went in
   docs*, and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what
   this work touched, and make each say what is now true and nothing of what was or will be.

## Validation

To be written. At least: each kind of item has a sprite, and a test holds that a kind added to
`ItemKinds` without one is reported; a test of the menu for each new interactable; and
`./scripts/check.sh` passes. The default map changes if the new fixtures are placed in it, and its
mesh hashes with it.

## Progress

- [ ] Each kind of item is drawn as itself.
- [ ] A tool of the editor can be chosen without a key of its own.
- [ ] New kinds of item.
- [ ] New fixtures that can be worked at.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-06: the owner wants new kinds of item, new fixtures to interact with, and sprites for
  items in place of colored squares, all three.

## Open questions

- Which new kinds of item, and what does each do in the world? Nothing is decided. The
  candidates, with the rest of the ideas, are under
  [Ideas not yet placed](../goals.md#ideas-not-yet-placed): a spore vial, an O2 canister, a
  sealant patch, a portable airflow tracer, a clamp.
- Which new interactable fixtures, and what is each for? A working console, a locker that is
  opened, and a bed are guesses, not choices. The ideas split in two: **furniture** (a bit of the
  tile, solid and drawn, with no state) and **set pieces** (a state, a link to a vent or a room,
  placed as a map item and an entity of the world), and a set piece is made for both sides, used
  by the fever now and against it later. A first batch the reviews agree on is one stateful set
  piece (an air handler), a container (a locker), healing (a bed), carried poison (a vial), and
  an item that costs something (a sealant patch).
- Is a fixture with nothing to change drawn and left out of the radial menu (wheel stops, a
  painted swing arc, a gauge)?
- Who draws the sprites? There is no art today ([debt.md](../debt.md#objects)), so a sprite is
  a placeholder in a style of its own until someone does.
- Does an npc work at the new fixtures? That waits on
  [npcs-work-at-things.md](./npcs-work-at-things.md).

## Discoveries

None yet.

## Where it went in docs

- [ ] `docs/explanation/editor.md`: how items are drawn and how a tool is chosen.
- [ ] `docs/explanation/interaction.md`: the new interactable kinds and what they offer.
- [ ] `docs/explanation/world.md`: the new kinds of item and fixture.
- [ ] `docs/explanation/client.md`: how items are drawn.
