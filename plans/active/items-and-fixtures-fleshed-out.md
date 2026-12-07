# Items and fixtures that look different from one another, and more kinds of both

For: the feature "A fuller world of items and fixtures" in [goals.md](../goals.md). The owner
asked for it, 2026-12-06, and chose its first items and fixtures on 2026-12-07.

Milestones 3 and 4 add kinds or choices: a case that offers `Take` and not `Arm`, the locker,
and the terminal are each an entry of the table of kinds
([interaction.md](../../docs/explanation/interaction.md)). Nothing blocks any milestone
([goals.md](../goals.md#features-wanted)).

This plan is a draft, written from one reading of the code, and is to be filled in, and read
against the code again, when it is started.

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
  charge, the player, a rover, an npc, an air lock, a vent, a patient, and the switch of a
  doorway. The editor draws an item
  on its tile as a square of that color, and the game reads it for the charge on the floor.
  [debt.md](../debt.md#objects) records that nobody has art for it.
- `internal/game/maps/items.go` is the kinds of item. A kind is a row of `itemColors`, a
  tool of the editor, and a way into a `Level` ([world.md](../../docs/explanation/world.md#items-on-a-map)).
- The fixtures are `maps.FixtureBit`s (`tile_map.go`): bench, chair, giant thing, crate, locker,
  console, table. They are solid and are not something to work at: the interactable kinds are
  a door, a hole, an object, a fallen scientist, the rover, an infected scientist, and the
  switch of a doorway ([interaction.md](../../docs/explanation/interaction.md)). The switch is
  the first thing placed as an item that is worked at, and is the pattern for a fixture with a
  state (`internal/game/world/switch.go`): a kind of item, a record on the `World`, a kind of
  `Interactable`, and its choices.
- The art is one atlas that the build packs from `assets/source/game` (`world/fixture`,
  `world/door.png`, `world/tile`, `world/regolith`, `rover`, `scientist`, `ui`), and the render
  systems place sprites by name ([engine.md](../../docs/explanation/engine.md#atlases)).
- The editor has fourteen tools. The first ten have a number key, and a tool after them is
  chosen by its button, in a second column when the first is full (`toolsPerColumn` in
  `internal/game/client/editor/toolbar.go`), so a new tool needs no key. The fixture tool places
  the bench and no other fixture ([debt.md](../debt.md#objects)).
- The first humans' feature, routines, has an npc work at a place on its way
  ([goals.md](../goals.md#the-humans-answer)), and no fixture offers anything today, so the
  first fixture that can be worked at is what a routine's stop can be.
- Read [editor.md](../../docs/explanation/editor.md),
  [interaction.md](../../docs/explanation/interaction.md), and
  [client.md](../../docs/explanation/client.md#drawing).

## Plan of work

To be written in full when it starts. The milestones in mind, in this order: one whole
pickup and handoff, with one item and one fixture, chooses what comes before the catalog grows
(milestones 3 and 4 start with that pair).

1. **A sprite for each kind of item**, in place of the square, in the editor and in the game,
   with its color kept for the button of the tool. A kind with no sprite falls back to the square.
2. **The editor places every fixture, and the surface.** A tool past the tenth is chosen by its
   button already (Context), so what is left of the editor debt is the fixtures: a tool for each
   of the six that the editor cannot place, or the fixture tool cycling through the kinds. And a
   map from the editor can have a surface: an item that marks a tile of it as outdoors, which
   `level.Edited` puts in `Level.Outdoors`, so that the room of the tile starts with no air, as the
   default level's surface does ([debt.md](../debt.md#objects)). `World.Evacuate` refuses a room
   with no hole in its hull, and the editor says so in its status bar. A test map with vacuum on
   one side is what the suits, the pressure of an air lock, and the garage are tried on. Checked
   by `editor_test.go`, placing each and saving it, and by a test of `level` that a map with the
   item starts that room empty.
3. **New kinds of item.** The sample case first, then the badge and the keycard; the rest is
   open, below. Each is a kind, a sprite, a tool, a way into a `Level`, and what it does in the
   world. A badge names the role of whoever carries it and a keycard where they may go, and a
   keycard overrides a door of an air lock, so that its holder can always open it
   ([air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md), milestone 5, which waits
   for the keycard and nothing else here). Every npc carries a badge, and its role is the
   scientist until routines give roles; a keycard is carried by those placed with one
   ([goals.md](../goals.md#the-humans-answer)). Both are seen in the inventory of the host the
   player holds, which is how the player reads a host: nothing shows it outright.
4. **New fixtures that can be worked at.** A new interactable kind with the actions it offers
   (`Choices`) and what `Interact` does, made as the switch is. The receiving locker first, which
   holds objects (put one in, take one out) and is a stop a routine can have; it is the kind the
   rack of the space suits is too. Then the terminal, a console that is worked at to look up the
   roles of the base and where each goes. Each is drawn, placed in the default map, and kept
   clear of the doors and the passages as the others are. An npc works at one through `npc.Tell`
   ([navigation.md](../../docs/explanation/navigation.md)), with nothing of its own.
5. **Bring the documentation up to date.** Read every page named under *Where it went in
   docs*, and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what
   this work touched, and make each say what is now true and nothing of what was or will be.

## Validation

- `./scripts/check.sh` passes. Each kind of item has a sprite, and a test holds that a kind added
  to `ItemKinds` without one is reported.
- Each new kind is placed in the editor, its placing undone and done again, the map saved,
  opened again, and played; the same item is told apart on the floor in the editor and in the
  game.
- A fixture that offers nothing (a bunk) placed beside one that is worked at: only the second has
  a menu.
- The first pair: a case is taken, carried to receiving, and put in the locker. The floor, the inventories, and the locker hold one case between them at
  every step, after a deposit made twice and a take with no room to carry it too. Someone who did
  not do it can say where the case went, from the locker or its menu.
- The host the player holds shows its badge and keycard in its inventory, and the terminal
  lists the roles of the base and where each goes; nothing else on the screen says a host's role.
- A test of the menu for each new interactable. The default map changes if the new fixtures are
  placed in it, and its mesh hashes with it.
- Set up with the console where it can be:
  [the console's commands](../../docs/explanation/client.md#the-debug-overlay) set it up. Here
  that is a case, a badge, and a keycard in hand (`give`).

## Progress

- [x] 2026-12-07: each kind of item is drawn as itself.
- [x] 2026-12-07: the editor places every fixture, and the surface.
- [x] 2026-12-07: new kinds of item (the sample case, the badge, the keycard).
- [x] 2026-12-07: new fixtures that can be worked at (the receiving locker and the terminal).
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-06: the owner wants new kinds of item, new fixtures to interact with, and sprites for
  items in place of colored squares, all three.
- 2026-12-07, the owner: the first pair is a sample case and a receiving locker, for the
  delivery of [the first shift](../goals.md#a-first-shift-to-play-through). Together they try placing, taking, carrying, and handing over, and the locker is a
  stop a routine can have, which a host the player holds can work at too. The locker of today is
  a bit of the tile with no state, so this one is a set piece, placed as an item and made as the
  switch is, and it meets the reviews' rule that working at a thing changes something: what it
  holds.
- 2026-12-07, the owner: a host's role is learned by watching, and from what it carries, a badge
  or a keycard, and a role can be looked up at a computer terminal
  ([goals.md](../goals.md#the-humans-answer)). So the badge, the keycard, and the terminal are
  this plan's, after the first pair. The keycard also overrides an air lock door, the owner's of
  the same day, which the air lock plan builds on it.

- 2026-12-07, milestone 1: the sprites are 32 by 32 placeholders, one shape and the color of the
  kind each, with a dark outline, generated once and committed under
  `assets/source/game/world/item`. Drawn in the editor, and in the game for the charge on the
  floor, the one item that is an object there; the player, npcs, rover, and patient are bodies
  with art already, and the air lock, vent, and switch are drawn by their own systems, which
  are left as they are. An armed charge's blink is a red square behind its sprite. The buttons
  of the toolbar keep the color square, as this plan says.
- 2026-12-07, milestone 2: each fixture has a tool of its own (the bench keeps the sixth place and
  its key, the rest follow the vent and have buttons only), in place of one tool that cycles,
  so that every fixture is one click away and a tool takes away only a fixture of its own kind
  (`edits.RemoveFixture` is told which). The surface is an item kind, `ItemSurface` ("surface"),
  with a placeholder sprite, that `level.Edited` lists in `Level.Outdoors`. The editor does not
  say in its status bar that a surface item is in a room with no hole, as the plan proposed:
  that needs the rooms of the map, which the editor does not build. `Populate` already
  returns the `OutdoorsProblem` and the game prints it as it starts, as it does for an air
  lock. The editor now lists the problems of the map, this one among them (the owner asked,
  2026-12-07), by `level.Problems`, which needs no rooms of the editor's own.

- 2026-12-07, milestone 3: the case, the badge, and the keycard are each an item kind
  (`ItemCase`, `ItemBadge`, `ItemKeycard`) that `level.Edited` makes an object on the floor
  (`ObjectCase`, `ObjectBadge`, `ObjectKeycard`), with a tool, a placeholder sprite, and a color
  of its own; the console's `give` takes each by name already. Taken, carried, and set down
  as any object is: a case offers `Take` and a disabled `Arm`, so the ring of an object stays
  whole. A badge's `Role` is the scientist's, the only role there is; every npc carries one
  (`npc.Create`, first in the inventory, so an npc that carries a full inventory of `Carries`
  loses the last). The keycard's effect is `world.HasKeycard`, which the air lock plan's
  milestone 5 reads; nothing here opens a door with it. The keycard names no place yet: "where
  they may go" waits for roles, and for now it overrides any door of an air lock. A keycard
  is carried by an npc whose `Spawn.Carries` has one, and the editor has no way to say that
  (an item is one to a tile), so it places keycards on the floor only; the owner may want an
  npc-with-keycard item.
- 2026-12-07, milestone 3: the inventory shows a badge and a keycard as a square of their
  color with a letter, as every object is. A case shares its letter with the charge and a
  badge with the beacon, and are told apart by color. A sprite in the inventory is left for
  the owner's say.

- 2026-12-07, milestone 4: the receiving locker and the terminal are each an item kind
  (`ItemLocker` saved as `receiving_locker`, `ItemTerminal`), a record on the `World`
  (`Locker`, `Terminal`), and a kind of `Interactable` with a ring (`Put in`, `Take out`; `Look
  up`), made as the switch is. They are not entities, are not solid, and are drawn by their own
  render system as the sprite of their item; they stand on free floor (`AddLocker` and
  `AddTerminal` report a tile that is not, or is taken, as a `FixtureProblem`, which the editor
  lists). They are separate from the locker, console, and table fixtures of the tile map, which
  stay furniture: the owner may want those to be what is worked at, and the item kinds replaced.
- 2026-12-07, milestone 4: a locker holds `Tuning.Fixtures.LockerCapacity` (8) objects, a new
  group of the tuning. `Put in` takes the object picked up last and `Take out` gives the one put
  in last, so that a locker is a stack like the inventory; the owner may want to choose which.
  An object in a locker is `Carried` with no body, so it is in one of the floor, an inventory,
  and a locker, and `what` in the console names what a locker holds, which is how someone who
  did not hand it in says where it went. The menu names no contents. `stock <kind>` in the
  console puts a new object in the locker at the mouse.
- 2026-12-07, milestone 4: the terminal's `Look up` shows the player a plate in the corner of the
  window (not the world, which has no screen) listing each role, how many living scientists
  carry a badge that names it, and where it goes, until they walk out of its reach. The only
  role is the scientist's and it goes "anywhere", since the keycard names no place and nothing
  keeps a role from a place until routines give them; the line will say more then. An npc that
  looks up changes nothing the player sees. `npc.Tell` takes `Put in`, `Take out`, and `Look
  up`, with nothing of its own.
- 2026-12-07, milestone 4: the default map has one receiving locker, in the concourse in front
  of its north wall (row 25, column 41), and one terminal, in the lab in front of its consoles
  (row 5, column 22); an item is not part of the tile map, so the mesh and its golden hashes
  did not change, and nothing else got another entity id (neither is an entity). The case, the
  badge, and the keycard are still not placed in the default map (an object changes the ids of
  the entities after it), so a delivery is tried with `give case` and the locker at the
  concourse, and it is the owner's say whether the first shift places a case.

## Open questions

- Which kinds of item come after the case, the badge, and the keycard, and what does each do in
  the world? The candidates, with the rest of the ideas, are under
  [Ideas not yet placed](../goals.md#ideas-not-yet-placed): a spore vial, an O2 canister, a
  sealant patch, a portable airflow tracer, a clamp. The suit is a feature of its own
  ([goals.md](../goals.md#space-suits)).
- Which fixtures come after the locker and the terminal? The ideas split in two: **furniture** (a
  bit of the tile, solid and drawn, with no state) and **set pieces** (a state, a link to a vent
  or a room, placed as a map item and an entity of the world), and a set piece is made for both
  sides, used by the fever now and against it later. The reviews also name an air handler and a
  bed.
- Is a fixture with nothing to change drawn and left out of the radial menu (wheel stops, a
  painted swing arc, a gauge)?
- Who draws the sprites? There is no art today ([debt.md](../debt.md#objects)), so a sprite is
  a placeholder in a style of its own until someone does.
- An npc works at the new fixtures through `npc.Tell`
  ([navigation.md](../../docs/explanation/navigation.md)), and needs nothing of this plan to.

## Discoveries

- Milestone 3: a badge on every npc moves the entity ids that come after each npc, and shows
  in what an npc is asked to carry (`what` on a scientist says "carrying badge, ..."), so the
  tests of the default level and of the console were told of it.

- Milestone 1: the map editor's items are the only thing in the game that draws every kind, so
  the sprites are read there; in the game no other kind of item is drawn from `ItemColor`
  except the vent, whose render system still draws its grate as a square.
- Milestone 2: the toolbar is now 21 tools in two columns; a tool past the tenth has no key, so
  the editor tests choose one by clicking its button (`selectNamed`).

- Milestone 4: the tuning has one more group, so the console's `get` lists one more number and
  its test names the place of it, which conflicts with any plan that adds a number; the
  `Interact` of an npc at a locker found a standoff: two npcs sent to one locker share a mesh
  point, so the second gave up until the first was sent away (the test does that).

## Where it went in docs

- [x] `docs/explanation/editor.md`: how items are drawn (done, milestone 1), the fixtures the
  editor places, and the surface (done, milestone 2).
- [x] `docs/explanation/rooms.md`: the surface of a map from the editor (done, milestone 2).
- [ ] `docs/explanation/interaction.md`: the new interactable kinds and what they offer.
- [ ] `docs/explanation/world.md`: the new kinds of item and fixture.
- [ ] `docs/explanation/client.md`: how items are drawn.
