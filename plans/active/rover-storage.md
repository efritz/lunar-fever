# Rover storage: a rover carries crates that a body cannot

**A part of the [inventory plan](./inventory.md)**, which holds what this plan shares with the locker and the rack.

For: the feature **The rover has a storage area for bigger items** in [goals.md](../goals.md),
*stated* by the owner on 2026-12-07 ("The rover should also have a storage area for (even
bigger) items"), who asked for this plan ahead of the work.

**This is a draft, written ahead of the work** ([README.md](../README.md)), against `main` as of
2026-12-07. Any file or function named here may have moved by the time a milestone starts, and
the plan is read against the code again before its first milestone. It is kept as the work goes
on. Progress, decisions, and discoveries are written here in the commit they belong to, and it
is deleted in the commit that finishes the work, after what it established is in
[docs](../../docs/README.md).

Other plans are drafted at the same time and are not repeated here: the locker slots
(built: the receiving locker is independent slots, with a model of a slot that this plan reuses,
under [what it needs of the locker slots](#what-it-needs-of-the-locker-slots-drafted-at-the-same-time)),
[space-suits.md](./space-suits.md) (a suit is another kind of object, and a size class must leave
it small), and [npc-routines.md](./npc-routines.md) (the freight handler, under
[what the routines want](#what-the-freight-handler-of-the-routines-plan-wants)).

## Goal

A player can find a crate on the floor, which is too big to put in an inventory or a locker,
load it into the cargo area of a parked rover, drive the rover somewhere (the crate rides with
it, wherever it goes), and unload it beside the rover. It is seen in the game (the crate on the
floor, on the rover, and in the HUD), with the console (`load crate`, `unload`, `what`), and in
tests that load, drive, and unload on the default map's garage and apron and hold that the
crate is in exactly one place throughout.

## Context

Read [world.md](../../docs/explanation/world.md) (objects, [the rover](../../docs/explanation/world.md#the-rover),
[the default level](../../docs/explanation/world.md#the-default-level), `Tuning`),
[interaction.md](../../docs/explanation/interaction.md) (the table of kinds, and the rule that a
ring keeps its length), [rooms.md](../../docs/explanation/rooms.md) (the garage and the surface),
and [conventions.md](../../docs/reference/conventions.md#code) (a number goes on `world.Tuning`,
a state gets a console command).

**The rover.** `CreateRover` (`internal/game/world/entities.go`) makes an entity in
`constants.GroupRover` with a body (`newRoverBody` in `rover.go`: a hull 136 wide and 242 long,
axles, tires) and a `RoverComponent` (`rover_component.go`: `Driver`, `Driven`, `Throttle`,
`Steer`, `Brake`, `Steering`). It has no health and nothing removes it, so the rover cannot be
destroyed today. `roverSystem` (`rover_system.go`) drives it and carries its driver, whose body
is put where the rover is on every update. `exitSpot` finds the side of a stopped rover that is
clear to stand on, using `clear`, and `StandingSpeed` is the speed below which the rover counts as
stopped. Its handling is `Tuning.Rover` (`RoverTuning`, `DefaultRoverTuning`). Its ring is
`Enter`, `Exit`, `Open`, `Close` (`roverChoices` in `interactable.go`). A scientist who drives it
has the rover in reach and nothing else (`InteractableInReachOf`). An npc never drives: a switch
from the wheel is refused, so the rover is never left with a driver who is an npc
([world.md](../../docs/explanation/world.md#the-controlled-body)).

**Objects and what a body holds.** An object is an `ObjectComponent` with a `Kind`
(`object.go`: charge, beacon, case, badge, keycard), a square body of `ObjectHalfSize` (8) that
`CreateObject` and `Drop` make with `newObjectBody(position)`, and no body while `Carried`.
`Tuning.Body.InventoryCapacity` (4) objects are carried (`inventory.go`: `CanPickUp`, `PickUp`,
`Drop`, `Loot`, and `CreateCarriedObject`). Every kind is equal there: one place each, whatever
it is. `world.ObjectKinds` lists the kinds with a `Name`, which `give` and `stock`
(`internal/game/client/debug/command_table.go`, `setup_commands.go`) take, so a new kind needs
no command to be given. A map places one with `maps.ItemCase` and its kin
(`internal/game/maps/items.go`), `Level.Objects` (`level/level.go`), and `defaultObjectSpawns`.

**Where a thing is kept.** The receiving locker (`locker.go`) is a record on the `World` with
`held []entity.Entity` and `Tuning.Fixtures.LockerCapacity` (8); `Stow` and `Retrieve` take the
object last put in or out; an object in it is `Carried` and has no body, so it is in exactly one of
the floor, an inventory, and a locker. The terminal (`terminal.go`) is the other set piece.

**The menu.** A kind is an entry of `interactableKinds`, found by the nearest thing within
`Tuning.Body.InteractionReach` (72) and in the order of ties (an object before the rover). A ring
keeps its length whatever the state (`TestAKindsRingKeepsItsLength`). An object offers `Take` then
`Arm`.

**This plan's own words.** A **large** object is one of a kind whose size class is large: it is
not carried in an inventory, set in a locker, or taken from a fallen scientist. A **crate** is the
one large kind this plan adds. The **cargo** is the large objects loaded in a rover. A **small**
object is every kind there is today.

### What it needs of the locker slots (drafted at the same time)

The receiving locker is independent slots (`locker.go`, built). This plan does not
build a slot model of its own and does not repeat that one. It **reuses** the model of a
slot (what is in it, put in and take out of a given one, a count of free ones), and it needs
three things of that model so that the cargo is a second user of it and not a copy:

1. **The store is a value that does not know it is a locker's**: a type holding the slots, with
   `Put`, `Take(slot)`, `Free`, and the order of what is in them, that a locker holds and that
   `RoverComponent` can hold too, with its capacity given at construction (`Tuning.Fixtures`
   for a locker, `Tuning.Rover` for a rover).
2. **A slot has a size it accepts**, or the store has a rule for which kinds it accepts, so a
   locker says "small only" and the cargo "large only" (open question 3 settles whether a cargo
   slot also takes a small thing).
3. **The panel to choose a slot** (what the player points at to put in or take out one) is
   given the store and not a locker tile, so that `Unload` on a rover opens it too.

If the locker plan lands first, milestone 2 uses its store. If this one does, milestone 2 builds
the cargo as a slice and a capacity, as the locker is today, and the locker plan's
store replaces both. Whichever is first changes the other's draft in the commit that lands it
([README.md](../README.md)).

### What the freight handler of the routines plan wants

[npc-routines.md](./npc-routines.md) has a freight handler walk between the receiving locker and
the rover bay (take a case out at the locker, stand at the bay, put it back), which stays as it
is: a case is small, and a handler does not need cargo. What the handler would want of the
rover, once a loop is of crates, is two things that this plan leaves it:

- `npc.Tell` with `ActionLoad` at a crate, and `ActionUnload` at a rover, which are two
  actions of the table of kinds that an npc does like any other (`world.Interact`, which checks
  them by the same rules for every caller), so a stop of a routine can be "load the crate lying
  at the bay" and "unload at the apron".
- **A crate cannot come out of a locker, and an npc cannot drive**, so the loop of crates is
  between where crates lie and where a rover is parked: the handler loads it, and
  whoever holds a body that drives (the player) takes it away. A handler that unloads a crate
  that the player drove in is the natural "someone is expected" of the routines plan, and is
  not built here.

This plan builds the actions and the checks that an npc can do them (milestone 6), and no
stop that uses them.

## Plan of work

1. **A size class, and a crate that is large.** `ObjectSize` (`SizeSmall`, `SizeLarge`) and
   `func (k ObjectKind) Size() ObjectSize` in `object.go`, with every kind there is small, and
   `ObjectCrate` (`Name` "Crate") after `ObjectKeycard` (so no value changes). A large kind has a
   body of its own: `newObjectBody(position)` becomes `newObjectBody(kind, position)`, with a
   half size and a density that follow the size (`ObjectHalfSize` stays the small one; a
   crate's is 20, a 40 unit square beside a scientist's 52, and a mass of a few scientists, so a
   walker pushes it only slowly and a rover moves it). `CreateObject` and `Drop` pass the kind.
   **A large object is not carried by a body**: `CanPickUp` refuses it, `CreateCarriedObject`
   returns false for it, and `Stock` (locker) refuses it. `Take` is grey for a crate. A large
   object is therefore never in an inventory, which `Loot` and `Stow` rely on, and a test holds it.
   Check, `object_test.go`: every kind named has a size, only the crate is large; `PickUp` of a
   crate is refused with room in the inventory; `CreateCarriedObject` and `Stock` refuse it;
   `give crate` answers that it is too big, and `give` of every other kind is unchanged; a crate
   on the floor is pushed less far than a case by the same shove (the same body, the same force,
   for a second). `./scripts/check.sh --short`.
2. **The rover has a cargo area, and a crate rides in it.** `RoverComponent.Cargo` (the store
   of [what it needs of the locker slots](#what-it-needs-of-the-locker-slots-drafted-at-the-same-time),
   or `[]entity.Entity` until that is in), and `RoverTuning.CargoSlots` (2) with `LoadReach` (how
   near a crate has to be to the hull of the rover, in world units: 40) in `rover.go`, in
   `DefaultRoverTuning`, so the file, the console's `get` and `set`, and the simulator's `-tuning`
   see them. A new file, rover_cargo.go, holds `CanLoad(ctx, scientist, crate, rover)`,
   `Load`, `CanUnload(ctx, scientist, rover)`, `Unload`, and `Cargo(ctx, rover)`. Rules: **the
   rover has to be stopped** (below `StandingSpeed`, as `exitSpot` asks), the scientist is up,
   the object is large, not carried and on the floor within `LoadReach` of the hull, and a slot
   is free. A loaded crate is `Carried` and its body is removed (`PhysicsComponentManager.
   RemoveComponent`), exactly as `PickUp` and `Stock` do, so it is in exactly one of the floor,
   an inventory, a locker, and a cargo area, and it **is where the rover is and moves with it
   with no work**: nothing is updated for it by `roverSystem`. `Unload` takes the crate loaded last
   (until the slot panel, milestone 7) and sets it down on the first side of the rover that
   `clear` finds free for the crate's own size (the way `exitSpot` does for a scientist, with the
   crate's half size and not `AgentRadius`, and trying the sides in the same order, so that
   the result is deterministic). It refuses while the rover moves or no side is clear. Check,
   `rover_cargo_test.go`: load, drive forward for three seconds (`roverSystem` with the throttle
   set), stop, unload, and the crate stands beside the rover's new place and not where it
   started; refused while moving, with the slots full, for a small object, for a crate more
   than `LoadReach` away, and when a wall stands on every side; the crate is in exactly one place
   after each step (the invariant test over the four places); the same actions run twice give
   the same entity and position (a determinism test as the others in `world`).
3. **The menu offers it.** Two actions, `ActionLoad` ("Load") and `ActionUnload` ("Unload"), in
   `interactable.go`. **The crate's ring** is `Take`, `Arm`, then `Load` (an object's ring is
   three places, of which `Arm` is grey for all but a charge and `Load` for all but a crate by a
   stopped rover with room), because the crate is what is nearest when it lies against the hull,
   and an object is found before the rover. **The rover's ring** is `Enter`, `Exit`, `Open`,
   `Close`, then `Unload` (five places; its first four keep theirs). `Load` calls `Load` with the
   nearest rover that `CanLoad` (the first of the collection when two are as near, as
   `findRover` does), and `Unload` with the rover itself. The driver, who has only the rover in
   reach, can `Unload` and cannot `Load`, and the cargo is not reached from the seat for
   anything else (open question 2). `TestAKindsRingKeepsItsLength` gets the new lengths and
   fails for a kind with none. The console gets `load <kind>`, which puts a new object of
   a large kind in the cargo of the rover nearest the mouse (as `stock` does for a locker, and
   with a message when it is full or the kind is small), and `unload`, which unloads the rover at
   the mouse. `what` names a rover's cargo as it names a locker's contents. Check:
   `interactable_test.go` for the two rings, the driver's, and an npc's `Interact` (`ActionLoad`
   at a crate by a stopped rover is done by the same rules); `debug` tests that `load crate`
   fills the cargo, `unload` empties it, `help` lists both (the existing test over the table),
   and the length of the rover's ring in a client test of the menu.
4. **The player can see it.** `render/rover_render_system.go` draws a crate on the hull for each
   one in the cargo (a placeholder, drawn in the rover's frame so that it turns with it); the
   object render draws a floor crate at its own size, in a color that tells it from a case
   (`maprender/item_colors.go`); the inventory HUD (`render/inventory_hud_render_system.go`)
   says, beside the rover a player drives or stands at, how many slots of its cargo are full. A
   sound cue for a load and an unload is the placeholder click the suit plan adds, if it is in,
   and none otherwise. Check: `screenshot` skill of a crate on the floor, loaded, driven, and
   unloaded in four frames, read; a render test of the HUD line.
5. **A crate can be placed in a map, and the default map has some.** `maps.ItemCrate` (name
   `crate`, never changed) in `maps/items.go`, `Level.Objects` takes it as it takes a case
   (`level.Edited`, `PlaceBase`), the editor gets a tool with a placeholder sprite (a new
   `crate.png` beside the other item art, in `pack.json`, and a color), and
   `defaultObjectSpawns` puts **two crates on the walk of the garage (row 39), by the first two
   bays**, since a crate cannot be taken through an air lock but can be pushed, and a crate in the
   store is one a player would have to push down a corridor and through the doors of an air lock
   (a crate of 40 units goes through a doorway of 64, which a test holds, but the way is long
   and is a playtest of its own). Check: `TestDefaultLevelCanBeWalkedAcrossWithItsFurniture`
   still holds with the crates in it; a `maps` round trip saves and reads the item by name; an
   editor test places one; `cmd/simulate` prints byte for byte the same lines for every scenario
   (a crate is an object on the garage, which scenarios that do not lay it over do not
   have), the `-random` and `-crowd` runs and the mesh hashes are unchanged, or the lines that
   move are explained in the decisions.
6. **An npc can load and unload, and a scenario runs it.** `npc.Tell` with `ActionLoad` at a
   crate and `ActionUnload` at a rover (`internal/game/world/npc`, the thing it is told to
   work at, as `ActionRetrieve` at a locker): it walks to it, stands, and calls `Interact` once. A
   simulator scenario `Actor`, `rover-cargo`, has a scientist told to load the crate beside a
   parked rover and then, with the rover moved by the scenario's script (the simulator drives
   a rover in `TestEachRoverDrivesOutOfItsBayAndParksAgain`'s way), unload it; the line it prints
   says where the crate was at the start, in the cargo, and where it ended. Check: a test that
   runs it twice and compares the text (determinism), and that a handler told to load a crate
   with the slots full is refused and goes on to its next thing (it must not stall, which
   the routines plan asks of every stop).
7. **The player chooses a slot.** *Waits for the store of the inventory plan; the panel is built.*
   `Unload` opens the panel that the locker's `Open` opens, over the cargo, and takes the
   slot the player points at, and not the last one in. Check: the panel test of that plan, run
   with a rover's store, and a client test that two crates loaded in order are taken out in
   the order the player chooses.
8. **Bring the documentation up to date.** Read every page named under *Where it went in docs*,
   and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work
   touched (the five-kind list of objects in [world.md](../../docs/explanation/world.md#objects),
   the ring lengths and the order of ties in [interaction.md](../../docs/explanation/interaction.md),
   the items of a map, the console commands, the controls HUD), and make each say what is now true
   and nothing of what was or will be. Delete the feature line from `goals.md`, and add the cargo
   of the rover to the summary of the game at its top, linking
   [world.md](../../docs/explanation/world.md#the-rover); a milestone of this plan that is left
   over is a line of `debt.md`.

## Validation

- `./scripts/check.sh` passes. `./scripts/go.sh test ./internal/game/world/...
  ./internal/game/client/...` runs the tests named above.
- **A game that was not told of crates is the same one**: the mesh hashes, the `-random` and
  `-crowd` runs of `cmd/simulate`, and the printed lines of the existing scenarios do not move
  (milestone 5 names the exception to explain), and no frame time is added: a rover with no
  cargo does one length check in the menu and the render, and the crate's body is one more box
  in the body index (`engine-scale` with 33 npcs and with 500, with the crates on the garage).
- **Determinism**: cargo is an ordered list, slots are filled in order, the nearest rover is the
  first of `RoverCollection` when two are as near, and the sides of a rover are tried in a fixed
  order, so no result depends on a map's order. `simulation_determinism` runs over the new files.
- **By hand**, in the game with the `cheats` display up, on the default map: walk out through an
  air lock with a suit-less body (or `empty` the garage first), push a crate against a stopped
  rover with the body, `e` on the crate and pick `Load`, drive out the rover door and across
  the apron with `Enter`, stop, `Exit`, `e` on the rover and pick `Unload`, and see the crate
  beside it. Try `Take` on the crate (grey), `give crate` (too big), `stock crate` (too big),
  `Load` with the rover moving (grey), and `load crate` twice and a third (full). `what` on the
  rover says what it carries. Switch away with `control` and back with the rover loaded: the cargo
  stays with the rover.

## Open questions for the owner

Each has the answer this plan was written to, which stands unless the owner says otherwise.

1. **What does "bigger" mean?** **Recommended: a size class on an object kind, `SizeSmall` and
   `SizeLarge`, and one large kind, the crate**, because a class is the one rule the inventory, the
   locker, and the cargo each ask ("does it fit here"), and a kind is the thing a map places. A
   second large kind (a drum, a spare part) is a line of the kind table and no new rule. The
   alternative is a weight in numbers that an inventory sums, which asks the owner for a number
   for each thing and changes what four slots mean, for no feature yet.
2. **How is cargo reached?** **Recommended: from outside, by the crate for `Load` and by the
   rover for `Unload`, with the rover stopped, and the driver can `Unload` from the seat.** It
   is "a hatch", with no new thing in the world, and it keeps the driver's rule that the
   rover is the only thing in reach. The alternatives are a cargo fixture on the rover (a
   second interactable that moves, which is a new kind and a new `Same` problem) or a `Load`
   in the driver's ring only (a crate could then only be loaded by a body in the seat, which
   a crate that is far from the rover's seat cannot be).
3. **Does the cargo take a small object too?** **Recommended: no, large only**, so the cargo
   is a different thing from an inventory and a case still rides in a driver's hands. The cost
   is that a handler's case does not go in the cargo. If the owner wants one pile, the slot
   rule of the locker plan is "anything" and a crate takes a slot as a case does.
4. **Can a body carry a crate at all?** **Recommended: no. A body pushes one along the floor
   and a rover loads it**, so that a rover is what makes a crate move far, which is the point
   of the owner's sentence. The alternative is a "hands" place beside the inventory that holds
   one large object and slows the body that holds it (a number on `Tuning.Body`); it is the
   next plan if pushing is a chore in play, and needs the player to be seen to carry it.
5. **How much does the rover hold?** **Recommended: two crates (`Tuning.Rover.CargoSlots`)**,
   which fit the hull's bed (136 by 242 units, a crate of 40) with room to draw them, and which
   makes the choice of what to load a choice. A number to move after the first play.
6. **Does the cargo stay with the rover?** **Recommended: yes, always, with no work of its
   own**, since a loaded crate is carried and has no body, as an object in an inventory
   is. A driver that is switched away from keeps the rover's cargo, and the rover is never
   destroyed today, so the rule for that case is: if a rover is ever removed, `Unload` all of
   its cargo around it first. A breach or no air does nothing to it, since an object has no
   health and breathes nothing.
7. **Where do the crates start?** **Recommended: two on the garage walk by the bays**
   (milestone 5), so the first play is a rover and a crate and not a crate pushed through two
   air locks. The alternative is crates in the store and a locker for them, which a crate
   cannot go in, and would ask a way to move one through the base that nobody has played.
8. **Does the freight handler load crates in this plan?** **Recommended: no**; the plan builds
   the actions and the scenario (milestone 6) and leaves the stop to the routines plan, whose
   loop stays the case between the locker and the bay.
9. **Do npcs notice a crate, or a loaded rover?** **Recommended: no, nothing in this plan.** A
   crate by a rover that is not in a handler's routine is out of place, and suspicion of it is the
   suspicion plan's (acting-naturally-and-suspicion.md), which can read `Cargo` as it reads
   an inventory.

## Progress

- [x] 2026-12-07: A size class, and a crate that is large.
- [x] 2026-12-07: The rover has a cargo area, and a crate rides in it.
- [x] 2026-12-07: The menu offers it.
- [x] 2026-12-07: The player can see it. Not yet looked at in a screenshot, which waits for milestone 5 (crates in the map); a floor crate is a brown square and the HUD line is for the driver only.
- [x] 2026-12-07: A crate can be placed in a map, and the default map has some. The crates lie at tile (39, 9) and (39, 23): `defaultBayCols-3` of the first bay, and -2 of the second, since the walk at (39, 22) is not on the mesh. The tool is named `Freight crate`, as the fixture crate has the name `Crate`. The art is a placeholder of 32 by 32 drawn by a program.
- [x] 2026-12-07: An npc can load and unload, and a scenario runs it. The scenario is a test over `simulation.Scenario.Each` (`simulation/rover_cargo_test.go`) and not a line of `cmd/simulate`, see the decisions.
- [ ] The player chooses a slot.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07: **The cargo is large objects only, and a large object is never in an inventory or
  a locker.** Chosen over a cargo that takes anything, which would make the rover a second
  inventory, and over a weight that an inventory sums, which changes four slots for every
  kind. The cost is that `CanPickUp`, `CreateCarriedObject`, and `Stock` each say no to a kind,
  which is one question (`Size`) asked in three places, and that the locker has to ask it
  too.
- 2026-12-07: **`Load` is on the crate's ring and `Unload` on the rover's.** Chosen over both on
  the rover's, since the crate is what is nearest when it lies against the hull, and an object is
  found before the rover in the table of ties, so the rover's ring is never the one that opens
  for a crate by its side. The cost is a third place on every object's ring, grey for all but a
  crate.
- 2026-12-07: **A loaded crate is the same state as an object in a locker** (`Carried`, no
  body, held by its holder), chosen over a body that rides on the rover, so that it needs no
  work in `roverSystem`, is in one place by construction, and costs nothing to move.

- 2026-12-07: **The cargo count in the HUD is shown to the driver alone**, not to a body that stands
  at a rover. Chosen over asking `InteractableFor` on every frame for it; a body at the rover sees
  its cargo with `what`, and a crate on the hull. Fix forward if play wants it.

- 2026-12-07: **The scenario of `Load` and `Unload` is a test, not an `Actor` of the table of
  `cmd/simulate`.** The table has no way to tell an npc to work at a thing or to move a rover, and
  adding both is a feature of the simulator of its own. Chosen over it: a test that drives
  `npc.Tell` from `Scenario.Each` and runs twice for the determinism. Fix forward if the
  routines plan wants it in the table.
- 2026-12-07: **Where an npc stands is not the middle of the thing for a crate and a rover**
  (`npc.standingPlace`). Walking to the middle pushes a crate away along the floor, and presses an
  npc against the tires of a rover it can never reach the middle of, so neither order was ever
  answered.

## Discoveries

- 2026-12-07: `Cargo` is the inventory plan's `SlotStore` of large objects on `RoverComponent` (it was
  a list until the store existed); `Unload` takes the last filled slot. The rover's four sides were lifted out of `exitSpot` into `roverSides`, which `Unload`
  shares, so a body and a crate try the sides in one order.
- 2026-12-07: a ring of three puts the wedges at the top, the lower right, and the lower left, so
  the client test that armed a charge by clicking below it now clicks to its lower right.
  `what` described nothing of a rover, and now says what its cargo holds.
- 2026-12-07: **the collider of a rover reaches 109.5 units to each side** (`roverHalfTrack`,
  the tires), and not the hull's 68, so a crate that lies against the tires has its middle
  129.5 units out. Cargo reach and the side a crate is set down on are measured from the tires.
  A garage hole carries a crate away with its wind (`air.burst_force`), which the tests turn off.
- 2026-12-07: nothing in `internal/`, `docs/`, or `plans/` mentions a crate or cargo, so every
  name here is new. `CreateRover` gives the rover no health, so it cannot be destroyed, and
  `ExitRover` and `exitSpot` already hold the shape of a side that is clear to stand on.

## Where it went in docs

Filled in as the work lands, and finished with it.

- [ ] `docs/explanation/world.md`: the objects (a size class, the crate), the rover (its
  cargo, `Tuning.Rover.CargoSlots`, the rules of load and unload), the items of a map, the
  default level's crates, and the decisions.
- [ ] `docs/explanation/interaction.md`: the object's ring of three, the rover's of five, and
  `Load` and `Unload`.
- [ ] `docs/explanation/client.md`: the render of a crate and of a loaded rover, the HUD, the
  console commands `load` and `unload`.
- [ ] `docs/explanation/editor.md`: the tool for a crate.
- [ ] `docs/explanation/navigation.md`: `npc.Tell` with `ActionLoad` and `ActionUnload`.
- [ ] `docs/reference/constants.md`: `Tuning.Rover.CargoSlots` and `LoadReach`.
- [ ] `docs/explanation/profiling.md`: the simulator's new scenario, if it is in the table.
