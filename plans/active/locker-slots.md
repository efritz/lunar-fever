# Lockers hold objects in slots that a body chooses

**A part of the [inventory plan](./inventory.md)**, which holds what this plan shares with the rover and the rack.

For: the feature **Lockers hold objects in slots** in [goals.md](../goals.md), *stated* by the
owner on 2026-12-07: "expand the lockers to be things where multiple items can be stored (as
independent slots). This could also be an interesting use for the Objective menu if we don't
have any information needed for the user at this point."

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A receiving locker has a number of slots (`world.Tuning.Fixtures.LockerCapacity`, 8), each of
which holds one object or is empty. A body at a locker can put an object it carries that it
chooses in a slot that it chooses, and take out what a slot that it chooses holds, so that two
objects put in are found again each where it was put, and one taken out leaves the others. A
player sees the slots, and picks one with the mouse or the keys, in a panel opened at the
locker. The world side is seen in a test and in the console (`stock <kind> [slot]`, `what`); the
panel is seen in the game.

## Context

Read [interaction.md](../../docs/explanation/interaction.md) (the table of kinds, the ring, the
receiving locker), [navigation.md](../../docs/explanation/navigation.md) (`npc.Tell`), and
[client.md](../../docs/explanation/client.md) (the radial menu, the HUD, the menus).

**Before this work the locker was a stack.** `Locker.held` was a list: `Put in` put the object
the scientist picked up last at its end, and `Take out` gave back the one at the end, so what
was in it was read with `what` in the console and nothing but the order chose it. The ring of a
kind keeps its length whatever the state ([interaction.md](../../docs/explanation/interaction.md),
`TestAKindsRingKeepsItsLength`), and a ring cannot grow with the number of slots, so choosing a
slot is not a place of the ring.

What is in `internal/game/world/locker.go`: `Locker`, `AddLocker`, the checked `CanStow` and
`Stow`, `CanRetrieve` and `Retrieve`, `Stock` (the console's), `findLocker`, `lockerChoices`,
`actAtLocker`. `Interact` (`interactable.go`) runs a ring action through the table of kinds and
sets the cooldown. `npc.Tell` (`npc/work.go`) sends an npc to a thing and has it ask `Interact`
once it stands still. The console's `stock` and `what` are in `client/debug/setup_commands.go`
and `what_command.go`.

**What the panel can reuse of the menus on `main`** (read 2026-12-07, commit `273a681e`, the
menu overhaul that another agent made):

- *Selection rules* of `menu.Menu.updateSelection` (`menu/menu.go`): up and down move and wrap,
  enter chooses, a mouse that moves onto a row selects it, a mouse at rest does not take the
  selection back from the keys, a click chooses and is not read while the view fades in (so the
  press that opened it does not choose). These are the rules to copy; they are written inside
  `Menu`, which is a full-screen view of a column of entries with a backdrop, and a locker panel
  is neither, so it takes the rules and not the type. If the overhaul lifts the selection into a
  value that a panel can own (a list that knows its rows and returns what the mouse or the keys
  chose), the panel uses that, and this plan waits for it.
- *The palette and the text sizes* of `menu/style.go` (`feverColor`, `textColor`,
  `dimTextColor`, `highlightColor`, the scales, `fit` for a name that is too long). They are
  unexported in package `menu`, and the panel is drawn by a render system of package `render`,
  so the overhaul exports them, or the panel repeats five colors; the first is better.
- *`rowAt`* (`menu/menu_entry.go`), the hit test of a row in the column: its layout is the
  column of the main menu, and the panel has its own rows, so only the idea is reused.
- *What it cannot reuse*: `Menu` itself, whose backdrop covers the window and which is a view
  that stops the game. A locker is worked at while the base goes on, so the panel is an
  overlay of the game and not a view (`terminal_hud_render_system.go` is the precedent for a
  panel that belongs to a fixture and is drawn over the game until the player walks away).

**The screen space.** The owner suggested the place of the objective. The objective plate is
`render/objective_hud_render_system.go` (top left, 250 by 40) with the legend of the controls
under it, and another conversation is rethinking the HUD and the objective, so this plan does
not decide what happens to them: the panel is placed by one function (`lockerPanelBounds`,
top left, from `healthHudMargin`, as wide as the objective plate and as tall as its slots), reads
nothing of the objective HUD, and is drawn over it and the legend while it is open, as an
overlay. Whatever the rethink does to the HUD, the panel moves by that one function. The
objective is still needed by the player (the count of hosts), and the panel that tab holds up
still shows it.

## Plan of work

1. **The world has slots.** `Locker.held` becomes `slots`, each a `LockerSlot{Object, Filled}`,
   as many as `LockerCapacity` (a slot past the end of the list is empty, so that the number
   can be tuned while the world runs; an object in a slot past a lowered number can be taken
   out and nothing goes in). New: `StowAt(ctx, scientist, tile, object, slot)` with
   `CanStowAt`, `RetrieveFrom(ctx, scientist, tile, slot)` with `CanRetrieveFrom`,
   `World.StockAt(tile, kind, slot)`, `World.LockerSlots(tile)`, and
   `InteractAtSlot(ctx, scientist, target, action, slot, object)`, which is `Interact` for the
   two actions of a locker with the slot (and the object) that the caller chose: the same
   checks (alive, cooldown, in reach, the ring offers it), the same cooldown. **The ring keeps
   its two places and its length**: `Put in` puts the object picked up last in the *first empty
   slot*, and `Take out` takes out what the *first filled slot* holds (the ring's two places,
   `CanStow`/`Stow` and `CanRetrieve`/`Retrieve`, are the quick path, a slot that is not
   chosen is the first that fits). `npc.TellAtSlot` is `npc.Tell` with a slot and an object, kept
   on the `Work` of the order and asked of `InteractAtSlot`; `Tell` keeps the first fit.
   `LockerHolds` still lists the objects, in the order of the slots. The console: `stock <kind>
   [slot]` (slots counted from 1), and `what` names the slot of each object and how many are
   empty. The number of slots is `Tuning.Fixtures.LockerCapacity`, as before. Check:
   `locker_slots_test.go` puts three objects in three chosen slots and takes the middle one
   out, leaving the others; refuses a filled slot, a slot that is not one, an object that is
   not carried, and a fallen or distant scientist; shows that the ring has the length it had
   (`TestAKindsRingKeepsItsLength`) and acts on the first fit; and runs 300 scripted steps (put
   in, take out, the ring's, stock, drop, pick up) over two lockers and asks after each that
   every object is in exactly one of the floor, an inventory, and a slot, twice, for the same
   slots; the npc test of `systems/work_test.go` has one npc put a case in slot 5 and another
   take it out of slot 5, and an order to a filled slot refused; the console test says the
   output of `stock` and `what`.
2. **A panel at the locker, with the mouse and the keys.** `render/locker_panel_render_system.go`
   draws the slots of the locker the player stands at, one row each (the kind of the object, or
   *empty*), under a title, and under them the objects that the body carries, in the
   inventory's order, with one selected; a control system reads the input (below); the context
   keeps whether the panel is open and on which locker, as the terminal reading is kept
   (`world.TerminalReading` is the precedent, but this is the client's state and not the
   world's). It opens by a key while the body is in reach of a locker (open question 1) and
   closes by the same key, escape, or the body leaving reach or falling, as the terminal's
   reading ends. Input: the mouse over a slot selects it and a click acts on it (a filled slot
   is taken out, an empty one is put the selected carried object in); the keys move the
   selection (up and down), choose the carried object (left and right), act (enter), and close
   (the open key, or escape). The arrows pan the camera, so while the panel is open the camera
   controller does not read them, as the console holds every key while it is open. A refusal is
   said in the panel (no room to carry, the slot is full). The action is `InteractAtSlot`, so
   the cooldown, the reach, and the checks are the world's and the panel decides nothing. It
   waits for the menu overhaul (selection rules and palette, above). Check: a client test that
   opens the panel on a stocked locker and clicks the second slot (it is taken out), types down
   and enter on an empty slot with a case selected (it goes in), and closes by walking away;
   `screenshot` of the open panel, read.
3. **The ring says so.** Whether `Put in` and `Take out` stay on the ring beside the panel or
   are replaced by an `Open` place is decided by playing milestone 2 (open question 2). If they
   stay, nothing changes; if not, the ring of a locker is one place long and
   `TestAKindsRingKeepsItsLength` says so.
4. **Bring the documentation up to date.** Read every page named under *Where it went in
   docs*, and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what
   this work touched (a name, a path, a command, a number), and make each say what is now
   true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold
   paths, links, and the reference pages; the rest is read.

## Validation

- `./scripts/check.sh` passes, with the new tests of milestone 1.
- The simulator runs of the default map are unchanged (no locker is placed in it, and the
  slots add no entity), and the golden hashes do not move.
- In the game, with `cheats` up: `stock case 3`, `stock charge`, `what` at the locker names
  `slot 1 charge, slot 3 case (6 of 8 empty)`; at the locker with the panel open, take the case
  out of slot 3 with the mouse and put it back in slot 6 with the keys; the other slot is
  untouched in both.
- What must not change: the ring of a locker keeps its length, and `Put in` and `Take out` of
  the ring go on working for an npc told by `npc.Tell`.

## Progress

- [x] 2026-12-07: The world has slots: chosen put and take, `InteractAtSlot`, `npc.TellAtSlot`,
  the console's `stock` and `what`, and the tests.
- [x] 2026-12-07: A panel at the locker, with the mouse and the keys: `r` opens it, the world
  goes on, it shuts when the player walks away or falls, by `r`, and by escape. The menu style is
  exported (`menu.FeverColor` and the rest), and `client`, `controls`, and `gameplay` tests hold it.
  Seen in the game with `stock` and `give`: the slots, the carried objects, a take-out by keys.
- [x] 2026-12-07: The ring says so: the panel was played and the owner chose: a locker's ring is
  `Open` alone, which shows the panel. `Put in` and `Take out` are not on the ring and are checked as one
  (`lockerWork`); `npc.Tell`, `TellAtSlot`, and the panel use them.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07: **The ring of a locker is `Open` alone** (the owner, after playing the panel). The
  panel is the way to work at a locker, and a ring beside it of the two places it offered was a
  second, worse way. `Open` is `ActionOpenLocker`, which the world does nothing for and the
  interaction system answers by showing the panel. `Put in` and `Take out` stay actions of the
  world, checked by `interact` with the ring (`lockerWork`) so that an npc told by `npc.Tell`, and
  the panel through `InteractAtSlot`, are unchanged. Considered: dropping the two actions, which
  would have left npcs and the panel nothing to ask.
- 2026-12-07: **The number of slots is `LockerCapacity`, kept.** It is the number of
  independent places now, and its path (`fixtures.locker_capacity`) and default (8) do not
  change, so a tuning file that sets it keeps meaning what it did. Considered: a new
  `LockerSlots` number beside it, which would leave two numbers for one thing.
- 2026-12-07: **The ring keeps two places, and each acts on the first that fits.** `Put in` puts
  the object the scientist picked up last in the first empty slot; `Take out` takes out the
  first filled slot. Before this, `Take out` gave the object put in last, and now it gives the
  one in the lowest slot, since the order of putting in is no longer kept. An npc that is told
  by `npc.Tell` (a routine that does not care which) and the quick path of a player both use
  it. Considered: leaving `Take out` as the last put in, which would keep an order of arrival
  next to the slots and make two states of one locker.
- 2026-12-07: **A chosen slot goes through `Interact`'s checks, in `InteractAtSlot`, and not
  through a new `Action` or a field of `Interactable`.** The choices of a kind are its ring,
  which must keep its length, and `Interactable.Same` is what is in reach and must not depend
  on a choice. A second entry point that takes the slot and the object, and shares everything
  else with `Interact` (`interact` in `interactable.go`), keeps the checks in one place for
  the player, an npc, and a test.
- 2026-12-07: **The slot is counted from 0 in the code and from 1 in the console and the
  panel.** A player counts the first slot as 1. Considered: 1 in the code, which leaves every
  index of a slice to be shifted.
- 2026-12-07: **A slot is a plain list, not a map**, so that iteration order never depends on
  anything (the world is deterministic), and the list is as long as the last filled slot.
- 2026-12-07: **The panel is an overlay of the game and not a `menu.Menu` view.** The world
  goes on while it is up, as it does at a terminal and under the radial menu, and a `Menu` is a
  full-screen column that stops the game. It takes the selection rules and the style of the
  menus (above).
- 2026-12-07: **The panel does not decide what happens to the objective HUD.** It is placed by
  one function and drawn over the HUD while it is open.
- 2026-12-07: **Milestone 2 kept the recommendations of the open questions** (`r` taps it, the
  ring keeps `Put in` and `Take out`, the world goes on, it stands over the objective plate by
  `lockerPanelBounds`, written against `client.SlotView`). Departures and details the code
  settled: the always-on legend of the controls that the plan names is gone from `main`, so
  `r` is a row of `menu/controls_table.go` and of `controls.md`, not of a legend; the panel
  stays up while the cooldown of the last action runs (it asks `InteractableInReachOf`, not
  `InteractableFor`, which is silent during the cooldown), and closes when the locker is no
  longer *the* nearest thing in reach, as the ring does, which is the check `InteractAtSlot`
  makes; the style is shared by exporting the palette and `Fit` from `menu/style.go` (render
  imports `menu`), not by copying it; hit testing and layout are in `render` (exported
  `LockerPanelRowAt`) and `controls` imports it, so the one layout serves both; a click on the
  panel is not the cheats npc command's while it is open, and the camera controller reads
  nothing while it is open (it takes the arrow keys, and the wheel with them).

## Open questions

Each is answered with a recommendation, for the owner to keep or change.

1. **Which key opens the panel?** Recommended: `r`, tapped at a locker (the legend of the
   controls says it while a locker is in reach). `e` is held for the ring and chooses on
   release, so a tap of it is already a choice of nothing, and overloading it would make the
   ring harder to read; clicking the locker with the mouse is a second way if the owner wants
   one, and costs a world-position hit test the panel does not otherwise need.
2. **Do `Put in` and `Take out` stay on the ring beside the panel?** Recommended: yes, until
   the panel has been played: they are the quick path (and the one an npc uses), and removing
   them is one commit once the panel proves better. The ring of a locker would then be
   `Put in`, `Take out`, with the panel opened by its own key.
3. **Does the world go on while the panel is open?** Recommended: yes, as at a terminal, and
   unlike the radial menu, which slows it: the panel is a list and not an aim, and a player
   who is attacked or whose air goes out must be able to walk away from it, which closes it.
4. **Where does the panel go if the HUD is rethought?** Recommended: wherever the rethought HUD
   leaves free space at the left of the window; until then, over the objective plate and the
   legend, which are the owner's suggestion. It is moved by `lockerPanelBounds` alone.
5. **Does the rack of the suits share the slots?** The plan for
   [space suits](./space-suits.md) draws a rack as a fixture of the kind of the locker with its
   own capacity and `Put on` and `Take off`. Recommended: it does not share the type now (a
   rack holds one kind and a locker any), but the panel is written against a list of slots and
   a title, so that the rack can show its slots in the same panel when its plan reaches it.
6. **Can a slot be reserved for a role or a kind?** Recommended: not now. It is a rule that a
   routine would want (a receiver's slot), and it is built when routines ask.
7. **Is an object in a slot of a locker visible in the world?** Recommended: no; the locker is
   drawn as the sprite of its item as before. A slot that holds something could show it, and
   that is art the owner has not asked for.

## Discoveries

- 2026-12-07: `main` already had the menu overhaul's first part (mouse choosing, one style,
  `273a681e`) when this plan was written, and no panel of the game used it: the `Menu` type is
  the only user, and holds the selection rules inside itself.

## Where it went in docs

- [x] `docs/explanation/interaction.md`: the locker's slots, the ring's first fit, the chosen
  slot (`InteractAtSlot`), and why the ring does not grow.
- [x] `docs/explanation/navigation.md`: `npc.TellAtSlot`.
- [x] `docs/explanation/client.md`: the console's `stock <kind> [slot]` and `what`, and the
  panel (milestone 2).
- [x] `docs/reference/controls.md`: the key that opens the panel and the panel's keys
  (milestone 2).
