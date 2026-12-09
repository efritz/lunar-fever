# Inventory: one idea of where an item can be kept, shared by a body, a locker, a rover, and a rack

For: the feature **Inventory** in [goals.md](../goals.md), *stated* by the owner on 2026-12-07
("Make an 'inventory' system a goal with its own locker/rover sub-plans"). It is the umbrella of
a plan that exists, rover storage ([world.md](../../docs/explanation/world.md#the-rover)), and the locker slots, which are built
([interaction.md](../../docs/explanation/interaction.md)),
and it touches two more, [space-suits.md](./space-suits.md) and [npc-routines.md](./npc-routines.md).

**This began as a draft, written ahead of the work** ([README.md](../README.md)) against `main` as of
2026-12-07, and was read against the code again on 2026-12-08, when its milestones were found built.
Any file or function named here may have moved by the time a milestone starts, and
the plan is read against the code again before its first milestone. It is kept as the work goes
on, and is deleted in the commit that finishes the work, after what it established is in
[docs](../../docs/README.md), which is also when the sub-plans are deleted or finished.

**This plan does not repeat its parts.** What a locker slot is, and the panel, are
built ([interaction.md](../../docs/explanation/interaction.md), [client.md](../../docs/explanation/client.md)); what a crate and a cargo area are is
rover storage ([world.md](../../docs/explanation/world.md#the-rover)). This plan holds what the parts share, the body's own
inventory, the HUD, and the order they land in.

## Goal

A player sees, and can say, where each thing they own is: on their body, in a locker, in a rover,
or on a rack, and can move a thing between the places that can hold it, in one panel that reads the
same at each of them, with the mouse and the keys. A thing that is too big for a place does not go
in it, and the game says why. It is seen in the game (the panel and the HUD, with sprites that tell
a case from a charge), in the console (`give`, `stock`, `load`, `unload`, `what` all speak of the
same places), and in one test that asks, after any run of moves, that every object is in exactly one
place.

## Context

Read [world.md](../../docs/explanation/world.md) (objects, the rover, `Tuning`),
[interaction.md](../../docs/explanation/interaction.md) (the table of kinds, the ring that keeps its
length, the receiving locker), [client.md](../../docs/explanation/client.md) (the HUD, the debug
overlay and its console, the menus), and [conventions.md](../../docs/reference/conventions.md#code)
(a number goes on `world.Tuning`, a state gets a console command).

**What there is, on `main`, read 2026-12-07.**

- **The body's inventory** is `InventoryComponent` in `internal/game/world/inventory.go`: a
  `SlotStore` of small objects, `Tuning.Body.InventoryCapacity` (4) places, with `CanPickUp`,
  `PickUp`, `Drop`, `DropObject`, `Loot`, `CreateCarriedObject`, and `InventoryFull`. A place is
  independent: an object taken out leaves the others where they are, and one picked up takes the
  first free place. (Updated 2026-12-08; the draft described a list.)
- **An object** is `ObjectComponent{Kind, ...}` (`object.go`; charge, beacon, case, badge,
  keycard), a square body of `ObjectHalfSize` (8) while it lies on the floor, and no body while
  it is `Carried`, which is the state of an object in any holder. `ObjectKinds` lists each with
  a `Name`, and the console's `give` takes the names. There is no size: the idea "too big for
  this place" does not exist yet, and rover-storage adds it as `ObjectSize`.
- **The receiving locker** (`locker.go`) has independent slots, each `LockerSlot{Object,
  Filled}`, as many as `Tuning.Fixtures.LockerCapacity` (8), with `StowAt`, `RetrieveFrom`,
  `World.LockerSlots`, `InteractAtSlot`, and `npc.TellAtSlot`
  ([interaction.md](../../docs/explanation/interaction.md)). The slots belong to a `Locker`
  record that is found by a tile.
- **The rover** (`rover.go`, `rover_component.go`, `rover_cargo.go`) carries large objects in a `SlotStore` of
  `Tuning.Rover.CargoSlots` slots ([world.md](../../docs/explanation/world.md#the-rover)), and its panel
  is the locker panel over it.
- **The terminal** (`terminal.go`) is the one other fixture with a panel, and its reading is
  kept as `world.TerminalReading`; it holds nothing, so it is the precedent for a panel that
  belongs to a fixture and not for a store.
- **The HUD** is `client/render/inventory_hud_render_system.go`: a row of slots, the sprite of its
  kind in each that is taken (`render/object_icon.go`), and a square and a letter for the beacon,
  which has no item. The debt line about the square and the letter is deleted.
- **The console** names places by the commands `give` (the body), `stock <kind> [slot]` (a
  locker), and `what`, and rover-storage adds `load` and `unload`
  ([conventions.md](../../docs/reference/conventions.md#code): a state adds the command that
  sets it).

**What the parts share, and who owns it.** Four plans each answer "where can this thing be
kept" for their own place, and drafted separately they would answer it four times. The owner of
each shared thing is named, so that the others call it and do not copy it.

| Shared thing                                | Owned by                                    | Called by                                              |
| ------------------------------------------- | ------------------------------------------- | ------------------------------------------------------ |
| An item's size (`ObjectSize`, `Size()`)     | rover-storage, milestone 1                  | the body, a locker, a cargo, a rack: "does it fit here" |
| The store: slots, a rule, put and take      | this plan, milestone 1                      | the locker, rover-storage, the rack of space-suits      |
| The place an object is in, exactly one      | this plan, milestone 1 (the test)           | every plan that adds a place                            |
| The panel, over a store                     | the locker panel (built)                    | the rover's `Unload`, the rack, the body (milestone 2 here) |
| The console words and the HUD               | this plan, milestones 2 and 3               | every plan that adds a place                            |

**The invariant: every object is in exactly one place.** Today the places are the floor, a body's
inventory, and a locker's slot. The locker already holds it in a test
(`locker_slots_test.go`: 300 scripted steps over two lockers, asking after each that every object is
in exactly one of the three, twice, for the same slots). Rover-storage adds cargo to the list and
space-suits adds a rack. **It generalizes by asking the world for the places and not by naming
them**: one function, `World.PlacesOf(object)`, that returns every place that claims the object (the
floor if it has a body and is not `Carried`; an inventory that lists it; a store that holds it), and a
test helper `assertEachObjectInOnePlace(t, ctx)` that fails unless every object has exactly one.
A plan that adds a place adds it to `PlacesOf` and its moves to the scripted run, and the helper
needs no change. The existing locker test is changed to call the helper, which it does not
today, in milestone 1.

**The store.** The rover storage that is built asked three things of the locker slots
(*what it needs of the locker slots*), and this plan makes them one interface, so that neither
plan waits for the other to be designed:

1. **A store does not know it is a locker's.** A type `SlotStore` (in a file of its own in
   `internal/game/world`) holds the slots, with `Put(slot, object)`, `Take(slot)`, `Free()`,
   `Slots()` in order, and a capacity given at construction. `Locker` holds one, and so will
   `RoverComponent`.
2. **A slot has an accepted size or kind.** The store has a rule, `Accepts(kind) bool`, given at
   construction: small only for a locker, large only for a cargo, a single kind for a suit rack.
   A refusal returns a reason the panel can say.
3. **The panel takes a store, not a tile.** The panel of the locker (`SlotView`, built) is written
   against a title and a `SlotStore` (and the acting body), so that the rover's `Unload` and a rack
   open the same panel.

**The body's own inventory.** Four places, held as a list. Should it join the slot model?
Recommended yes, below, because the panel is then one panel for every place and `Drop` and
`Loot` stop being special; the cost is that the order of picking up stops meaning anything, and
that [space-suits.md](./space-suits.md) (a worn suit takes one of the four) and
[npc-routines.md](./npc-routines.md) (an npc's badge is in its first place, a case is in the
handler's inventory) read an inventory by its list. Both read it through `RoleOf`, `HasKeycard`,
and `LockerHolds`, which are the functions to keep stable.

**What a plan of this one may not do.** Rewrite `locker.go`, `inventory.go`, or `rover.go`
outside its own milestone: the locker panel is built, and the body's inventory is read by two more plans.

## Plan of work

The sub-plans' milestones are in their plans. These are the milestones of the umbrella, which are
only what is in none of them. **The parts and the order they should land in** are:

| # | Part                                                       | State, 2026-12-08                                              | Waits for                                                  |
| - | ---------------------------------------------------------- | -------------------------------------------------------------- | ---------------------------------------------------------- |
| 1 | The world side of locker slots                             | Done (built)                                                   | Nothing.                                                   |
| 2 | **Umbrella milestone 1**: the store, size, and one-place test | Done (built)                                                 | Nothing.                                                   |
| 3 | The locker panel                                           | Done (built)                                                    | Written against a title and a list of slots; it takes a store (umbrella 1) late. |
| 4 | Rover storage                                              | Done (built), with its panel                                   | Nothing.                                                   |
| 5 | A rack for suits                                           | Drafted ([space-suits.md](./space-suits.md)), the rack the last of its milestones | The store (umbrella 1), and the panel (3), if it wants to show its slots. |
| 6 | **Umbrella milestone 2**: the body's inventory joins       | Done (built), 2026-12-08                                       | The panel (3), and space-suits' worn suit, so that it is moved once. |
| 7 | **Umbrella milestone 3**: sprites in the HUD               | Done (built), 2026-12-08                                       | Art, which is a placeholder to start with; nothing else.   |

Rover storage's size class (its milestone 1) comes before everything else of the umbrella: it is
the one piece the store and the one-place test both need, and it has no dependency. Routines use
the locker as it is and are not on this list; they get chosen slots from `npc.TellAtSlot`.

1. **The shared interface is agreed and held by a test.** `SlotStore` and the `Accepts` rule
   above, `Locker` holding one in place of its `[]LockerSlot` (behavior unchanged: the tests of
   the locker pass as they are), `World.PlacesOf`, and `assertEachObjectInOnePlace`, used by the
   locker's scripted run. The interface is written down in
   the plans that use it by changing their
   draft in the commit that lands it ([README.md](../README.md)): what each plan now calls
   it. Check: `slot_store_test.go` puts, takes, refuses by rule, and refuses a full or out of range
   slot, for a store of small only and a store of large only; a test that adds a fake third place
   (a store held outside any locker) and shows `PlacesOf` finds an object in it, and that the helper
   **fails** for an object put in a store and left on the floor with its body (a test that the check
   can fail); the locker's tests and the golden hashes do not change.
2. **The body's inventory joins the slot model, and the panel shows it.** `InventoryComponent`
   holds a `SlotStore` of `Tuning.Body.InventoryCapacity` places with a rule of "small", `Drop`
   puts down the object of the chosen place (the last put in, without a choice), `PickUp` puts in
   the first free, and `Loot` the first free for each. The panel of the locker shows the body's
   places beside a store's, and the choosing of what to put in a locker is a choice between places
   and not a left and right on a list. The console's `what` names the body's places as a locker's.
   Check: the inventory tests pass as they are (the order of `Items` is the order of places while
   none is taken out), then a test that takes the second of three out and shows the third has not
   moved; `PlacesOf` holds over the scripted run with a body, a locker, and a looted body; the
   suit and badge tests pass (`RoleOf`, `HasKeycard` are unchanged); the simulator's printed lines
   and mesh hashes do not move.
3. **The HUD draws sprites.** `inventory_hud_render_system.go` draws the sprite of each kind, the
   one the editor and the object render already use (`maprender`), in place of a square and a
   letter, and an empty place as an empty frame; a large item that a body cannot hold is never
   drawn there. It shows the same places the panel shows, from the same store. Check: the render
   test of the HUD (`inventory_hud_test.go`) holds that two kinds that shared a letter draw
   differently; `screenshot` of a body carrying a case and a charge, read; the debt line
   [the inventory draws a square and a letter](../debt.md#objects) is deleted in the commit.
4. **Bring the documentation up to date.** Read every page named under *Where it went in
   docs*, and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what
   this work touched (a name, a path, a command, a number), and make each say what is now
   true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold
   paths, links, and the reference pages; the rest is read.

## Validation

- `./scripts/check.sh` passes at every milestone, and `./scripts/go.sh test ./internal/game/world/...
  ./internal/game/client/...` runs the tests above.
- **One test is the whole of the goal, and it can fail**: a scripted run over a body, two
  lockers, a rover with cargo, and a rack, of puts, takes, loads, drops, loots, and a fallen
  body, asks after each step that every object is in exactly one place, twice for the same
  result. It is built up as each part lands, and the first version is milestone 1's.
- The simulator runs of the default map are unchanged, since no place is added to it by this
  plan, and the golden hashes and the mesh hashes do not move.
- In the game, with `cheats` up: `give case`, `give charge`, `stock charge 3`, `what`, then
  at a locker open the panel and move the case from the body to slot 6 and back with the mouse and
  with the keys; the HUD shows each as its own sprite throughout. Switch to another body and back:
  nothing moves.
- What must not change: the ring of any kind keeps its length; `Put in` and `Take out` of
  `npc.Tell` go on working; `RoleOf`, `HasKeycard`, and `LockerHolds` keep their meaning.

## Open questions for the owner

Each has the answer this plan was written to, which stands unless the owner says otherwise.

1. **Should the body's inventory become slots, shown by the same panel?** Recommended: **yes**
   (milestone 2). One panel that reads the same at a locker, a rover, and a rack is the whole point
   of the goal, and a player who can name a locker's slot 3 should be able to name their own. The
   cost is that the body's order of picking up stops being kept. Not doing it leaves two ways to
   show where a thing is, and a panel that handles a store and a list.
2. **Should the HUD show sprites?** Recommended: **yes, and the same ones as the editor and the
   floor**, so that a case is a case wherever it is seen. It ends the debt line and needs no new
   art beyond the placeholders that exist. A name on hover can wait until the panel shows it.
3. **Does a dossier of the items a player has seen belong here?** (An idea the owner floated for
   the pause overlay.) Recommended: **no, it is a feature of its own**, kept in
   [goals.md](../goals.md) under the ideas not yet placed if the owner wants it, because it is a
   record of what a player has met (a thing they have seen and perhaps what it does), kept
   between runs, and not a place an object can be. It would read `ObjectKinds` and the names the
   inventory uses and nothing of the stores, so it does not wait on this plan and this plan
   does not wait on it. If the owner wants it, the pause overlay is its place and it is the
   first reader of the kind table that is not the world.
4. **Is a rack the same store as a locker?** Recommended: **the same type and a different
   rule**: a rack accepts one kind (a suit) and has its own capacity, and it shows in the same
   panel. The locker panel's plan recommended not sharing the type; the store makes the
   two recommendations agree, since only the rule differs, and that is the change this plan asks
   of its question 5.
5. **Does "too big" stay a size class?** Recommended: **yes, small and large, as rover-storage
   proposes**, so the one rule every store asks is `Accepts`. A weight in numbers is the
   alternative, and asks the owner for a number for each item.
6. **Who moves a thing between two stores that are not the body's?** For example a crate from a
   cargo to a rack. Recommended: **nobody; everything goes through a body**, so an unload is a
   take and a put, each checked by the world's `Interact`, and a store is never given to another
   store. It keeps the invariant checkable at the body, and a player or an npc is the only actor.

## Progress

- [x] 2026-12-07: The shared interface is agreed and held by a test: the store, its rule, and one place for
  each object.
- [x] 2026-12-08: The body's inventory joins the slot model, and the panel shows it. The places were already independent and the panel already showed them (commits 85d43eb, 087e8eb); this finished it: `InventoryComponent` holds a `SlotStore` of small objects, and `move.go` reaches the inventory, a locker, and a cargo area through one `storeOf`.
- [x] 2026-12-08: The HUD draws sprites. `render/object_icon.go` draws the sprite of an item in the inventory, the held object, and the boxes of the panel; the beacon, which has no item, stays a square and a letter. Seen in a screenshot of a case, a charge, a suit, and a beacon.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07: **The umbrella is a plan of its own and not a section of the locker slots plan.** The store, its
  rule, and the one-place test are used by three other plans, and a section in one of them would
  make the others wait for it by name. Chosen over putting them in rover-storage (the later
  user) and over leaving each plan to build its own, which is the copy the table above ends.
- 2026-12-07: **The size class stays rover-storage's** and the umbrella calls it. It is the one
  piece with no dependency, and it can land before anything else here.

- 2026-12-07: **`SlotStore` takes its capacity from the caller** (`Free(slot, capacity)`,
  `FirstFree(capacity)`, `Slots(capacity)`), not at construction as the draft said, because the
  locker's number is a tuning that changes while the world runs and a slot past a lowered number
  that still holds an object is kept. The rule is `Accepts(kind) error`, by size. The panel does
  not take the store yet (the panel is still written against a tile): that is left to
  rover-storage milestone 7, and to milestone 2 here.
- 2026-12-07: `Locker.slots` and `RoverComponent.Cargo []entity.Entity` became a `*SlotStore` each,
  `LockerSlot` is an alias of `Slot`, and the two test helpers that listed the places by hand call
  `PlacesOf`.

- 2026-12-08: **`InventoryComponent` keeps its store unexported, and reads go through `Items()`, `At`, `Carried`, `Count`, and `IndexOf`.** Chosen over an exported `Items` field next to the store, which two writers could make disagree. The zero value is an empty inventory, since `SizeSmall` is the zero size, so `&InventoryComponent{}` in the three places that make one is unchanged. `Items()` is a copy, with the zero entity for an empty place, so a write to it changes nothing.
- 2026-12-08: **The inventory is reached by `storeOf` like a locker and a cargo area**, so `CanMoveItem` has one rule (`Accepts`) for all three and the special case for the body is gone. `CanPickUp` and `CreateCarriedObject` ask the same rule.
- 2026-12-08: **A sprite is drawn over its slot with an inset of 2, a square with 4**, since the sprite has a rim of its own.

## Discoveries

- 2026-12-07: the locker's scripted test of the invariant names its three places by hand; a fourth
  place would have to be added in the test itself. That is what `PlacesOf` ends. Found by reading
  `locker_slots_test.go` and the *Where a thing is kept* paragraph of
  rover storage ([world.md](../../docs/explanation/world.md#the-rover)).

## Where it went in docs

Filled in as the work lands, and finished with it.

- [ ] `docs/explanation/world.md`: the places an object can be in and the rule that it is in
  exactly one, the store and its rule, and the body's inventory as places.
- [ ] `docs/explanation/interaction.md`: the receiving locker's store, and the decisions.
- [ ] `docs/explanation/client.md`: the inventory HUD's sprites, the shared panel, and the
  console words (`give`, `stock`, `load`, `unload`, `what`).
