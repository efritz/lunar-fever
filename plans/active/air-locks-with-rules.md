# An air lock keeps the air in, by a rule that more can be added to

For: "Air locks" in [goals.md](../goals.md). The second of seven plans, in the owner's order.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A room between two doors, placed in the map, that never has both doors open at once, so a
body can go through it from a pressurized room to a breached one without the air following.
The rule that says when a door may open is one place in the code, with room for another
beside it, such as a keycard that overrides the controls. The keycard is not built.

## Context

Written ahead, on 2026-12-05, at the owner's request. Read the code again before starting.

- **A door has no open state of its own** ([world.md](../../docs/explanation/world.md#doors)).
  `doorOpenerSystem` in `internal/game/world/door_opener_system.go` opens a door for any
  living scientist whose middle is within 50 units and for none if it is locked, and the open
  door is a body with its collisions off. `Air.Equalize` lets the air of two rooms even out
  while a door between them is open, through the decompression system's `doorOpen`
  ([rooms.md](../../docs/explanation/rooms.md#decompression)).
- **Locking** is `world.SetDoorLocked` and the `Locked` flag of the `DoorComponent`
  (`internal/game/world/door.go`). A lock is the player's. An air lock's refusal is not a
  lock: it must not show as one, and the player's unlock must not undo it.
- **Rooms and portals.** A room of the partition is one place bounded by walls and doors, and a
  `rooms.Portal` is a door between two floor tiles (`internal/game/maps/rooms`). A room with
  exactly two portals is a place an air lock can be.
- **Items** are things placed on a floor tile and saved in the map's optional section
  (`internal/game/maps/items.go`, [world.md](../../docs/explanation/world.md#items-on-a-map)).
  The editor has a tool for each kind (`internal/game/client/editor/tools.go`,
  [editor.md](../../docs/explanation/editor.md)).
- **Word.** The *chamber* is the room between the two doors of an air lock.

## Plan of work

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so the commit that finishes a
milestone also changes every page of `docs` that the milestone makes untrue, and a page is not left to say what the code no
longer does until the end. What a page says of work that is not built yet is nothing: it is written when the work lands.

1. **One table of item colors.** The editor and the game each pick a color for what is placed
   on a tile (`itemColor` in `internal/game/client/editor/tools.go`, `objectColor` in
   `internal/game/client/render/object_render_system.go`), and agree only because both say so.
   Put them in one table keyed by item kind, so that a new kind is one row, which this plan
   and plans 3 and 4 add. A test says every kind has a color.
2. **An air lock item.** A new `ItemKind` in `internal/game/maps/items.go`, added after the
   others so that saved files read as before, not `Single`. Placed on a floor tile of the
   chamber. The editor gets a tool with a placeholder color, and its square is drawn in the
   game's editor and its render as a floor marker. A saved map round-trips, and
   `maps.ReadMap` refuses one that is off the floor like the others.
3. **The lock in the world.** At level placement, each air lock item finds the room of its
   tile and that room's portals. A room that does not have exactly two is an error of the
   level (reported the way an item on no floor is) and is not an air lock. The world keeps
   the air locks by room id, and `Partition.Update` and a breach tell them: a chamber that
   merges with another room, or is split, stops being one, since there is no longer a place
   with two doors.
4. **The rule, in one place.** `AirLockRule` is a function from the lock, the door, and the
   scientist at it, to whether that door may open. The door opener asks `World.MayOpen` for
   each door it would open, and a door of no air lock is always allowed. The rules are a
   list in the order they are asked, and a rule may allow, refuse, or pass. The first is the
   basic safety rule: **a door of an air lock does not open while the other is open**, and a
   door that is open is not shut by the rule, since no door shuts on a body in it
   (the door opener's own rule). The list is where a keycard that overrides the controls goes,
   which the doc comment says and nothing else does.
5. **The pressure rule, if it is wanted.** The MVP is the one rule above. If the first playing
   shows scientists walking into a vacuum through the one that is open, the second rule is
   that the outer door waits until the chamber is at the pressure of the room beyond. Do not
   build it before that.
6. **Door events.** A door opening or shutting is not an event of the world, so nothing is
   drawn or heard at one. The door opener announces `DoorOpened` and `DoorShut` (the edge, and
   who opened it) on the transition, and a rule that refuses announces nothing. The client
   hears them for a puff of dust at the door and for the marker of a refused door, in the
   style of the cue system of [audio.md](../../docs/explanation/audio.md). The sounds
   themselves are not made: the events are where they go.
7. **Npcs.** An npc that walks to a door that will not open waits and plans again as it does
   for a body in its way. Two npcs from both sides could wait for each other. The MVP lets
   that be, and the simulator scenario says whether it happens.
8. **Seen.** The debug overlay marks a chamber and its two doors, and a door that is refused
   is drawn as a locked door is, in a color of its own.
9. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and search `docs`, the skills,
   `AGENTS.md`, and the comments of the code for what this work touched (a name, a path, a command, a number), and make each say
   what is now true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold paths, links, and the
   references pages; the rest is read.

## Validation

- Tests: the rule alone (open and shut, with two doors), the items section with the new kind,
  the level's finding of the portals, a chamber that a breach merges, and the door opener
  with a rule that refuses.
- A simulator scenario: a pressurized room, a chamber, and a breached room, with an npc sent
  through. The pressure of the pressurized room stays where it was, and the npc arrives.
- In the game: stand in the chamber and see one door shut as the other opens, and watch the
  wind through the open door when the rooms are at two pressures: it has been tested in its
  parts and never watched ([debt.md](../debt.md#effects)).
- What must not change: a map with no air lock plays and prints what it did, the mesh hashes,
  and `-random` and `-crowd`.

## Progress

- [x] 2026-12-05: One table of item colors.
- [x] 2026-12-05: An air lock item.
- [x] 2026-12-05: The lock in the world.
- [x] 2026-12-05: The rule, in one place.
- [x] 2026-12-05: Dropped: the pressure rule is not built. Nothing has been played yet to show it is wanted, as the milestone says, and what it would fix is in the discoveries.
- [x] 2026-12-05: Door events.
- [x] 2026-12-05: Npcs.
- [x] 2026-12-05: Seen.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-05: The client hears the door events for a puff of the dust at the door only. The
  marker of a refused door is not an event: the door opener keeps whether a door is refused as
  state (milestone Seen), since a refusal is announced by no event and lasts as long as the
  scientist waits.

- 2026-12-05: An air lock is a room with exactly two *doorways*, not two portals: doors side by
  side are a portal each in the partition and one doorway everywhere else, so a chamber with a
  two-wide door is one. The world keeps the air lock while its room has two doorways, and not
  while it has the two doors it began with, so a chamber that takes in a closet is still one.
- 2026-12-05: A level that has an air lock which is not one is played, and says so on stderr
  (`level.Populate` returns the problems). The editor's other items off the floor are dropped
  without a word, but an air lock that does nothing is worth a line.

- 2026-12-05: The editor had ten tools, one per number key, and this plan and the poison plan each add one. A tool after the tenth has no key and is selected by its button (`keyedTools`); the toolbar fits twelve in the 576-unit window, and a test says so.
- 2026-12-05: The air lock's floor marker is drawn in the editor and in the debug overlay (milestone Seen), not in the plain game: a marker the player sees would say what the door does, and the doors say it.

- 2026-12-05: An air lock is an item on a tile of its chamber, and the doors are the doors of
  that room. Chosen over a bit on the door edge, which changes the format of every tile
  (a tile word has few bits left) and needs an editor tool to mark two edges as one lock.
- 2026-12-05: The keycard override is a hint for later. The list of rules exists, and no
  rule beyond the first is built.

## Discoveries

- 2026-12-05: A chamber of one tile deadlocks (`simulation.AirLockScenarios` found it as an npc
  that never arrived): a scientist is at a door within 50 units and holds it open, so one in
  the middle of a one-tile chamber holds the inner door open and the outer never opens.
  `AddAirLock` refuses a chamber whose doorways are 100 units apart or less. A chamber of two
  tiles works, and the test map's is two.
- 2026-12-05: Without a pressure rule, an npc who comes in from a room with no air lets the
  chamber's vacuum into the room it goes to: in "air-lock-both-ways" with room B breached, the
  pressure of room A falls to 0.84 on the walk in. A walk out leaves room A at 1. The second rule
  of the plan (the outer door waits until the chamber is at the pressure of the room beyond) would
  fix it, and a rule that runs the chamber to the pressure of the room that is entered is another.

- 2026-12-05: The opener decides a door once every scientist has been held against it, so the
  rule is asked in that last loop, door by door, writing each door's state before the next is
  asked. Asked while the scientists are scanned, two doors that both open in one update would
  each see the other shut.

- 2026-12-05: Only the charge is both an item and an object, so the "one table" is the table of items, `maprender.ItemColor` (a package both the editor and the render system import), and `objectColor` reads the charge's row from it. The beacon is an object with no item.

## Where it went in docs

- [ ] `docs/explanation/rooms.md`: air locks, beside locking a door.
- [ ] `docs/explanation/world.md`: the item, and the door rule.
- [ ] `docs/explanation/editor.md`: the tool, and the table of colors.
- [ ] `docs/explanation/client.md`: the door events and what is drawn at them.
