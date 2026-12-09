# Space suits: a host seals a suit, crosses the surface, and comes back

For: the feature **Space suits** in [goals.md](../goals.md), *stated* by the owner on
2026-12-07, who asked for this plan ahead of the work.

**This is a draft, written ahead of the work** ([README.md](../README.md)), against `main` as of
2026-12-07. Any file or function named here may have moved by the time a milestone starts, and
the plan is read against the code again before its first milestone. It is kept as the work goes
on. Progress, decisions, and discoveries are written here in the commit they belong to, and it
is deleted in the commit that finishes the work, after what it established is in
[docs](../../docs/README.md).

Two other plans are drafted at the same time and are not repeated here:
plans/active/npc-routines.md (a role may wear a suit as part of its routine, and the
rack is a stop to work at) and
plans/active/acting-naturally-and-suspicion.md (a suit worn outside
its role or place may draw suspicion). This plan builds the state and the checks they ask of,
under [what it leaves for them](#what-it-leaves-for-the-plans-drafted-at-the-same-time), and
makes no npc put one on and no npc suspicious of one.

## Goal

A host can take a suit from beside an air lock, put it on, seal the helmet, walk out through
the air lock onto the surface and across it without losing health, and come back in and open
the helmet. The player can tell from the screen whose helmet is sealed. Sealed, a body does not
suffocate where there is no air, is not infected by poison, and neither infects nor is infected by
being near; with the helmet open, or the suit off, it is a body as it is today. It is seen in the
game, with the console (`give suit`, `suit seal`, `empty`), and in tests that cross the default
map's garage with the helmet open and sealed and compare the health each ends with.

## Context

Read [rooms.md](../../docs/explanation/rooms.md) (air locks, [the
surface](../../docs/explanation/rooms.md#the-surface), decompression),
[interaction.md](../../docs/explanation/interaction.md) (the table of kinds, the receiving locker),
and [world.md](../../docs/explanation/world.md) (objects, health, infection, motes,
[the controlled body](../../docs/explanation/world.md#the-controlled-body)).

**What asks "does this body breathe room air"** today. Three places, each in
`internal/game/world`, and none asks anything of what a scientist wears:

- **Suffocation**: `SuffocationRate(ctx, scientist)` (`suffocation_system.go`) is the health lost
  a second, from the pressure of the room under the middle of the body
  (`ctx.RoomState(ctx.Rooms.AtPoint(...)).Pressure` against `BreathablePressure`, 0.5). It is zero
  for a fallen scientist and for the driver of a rover (`Driving`), which "carries its own air".
  That is the one place to add "or is sealed in a suit".
- **Poison**: `motesSystem.infect` (`motes_system.go`) infects each scientist that
  `CanInfect` and has a poison mote within `PoisonReach` (24), and uses the mote up. `CanInfect`
  (`infected.go`) is also what `Infect` and the console's `infect` ask, so it is not the place
  for a rule about air.
- **Being near**: `infectionSystem` (`infection_system.go`) infects the nearest scientist to the
  controlled body. `carrier()` says who may infect (the controlled body, infected, up, not
  driving), and `nearest()` says who may be infected (`CanInfect`, in reach, not driving, with
  `clearBetween` the two). Sight and air are the same question there.

**What a body carries.** An object is an `ObjectComponent` with a `Kind` (`object.go`: charge,
beacon, case, badge, keycard). It has no body while carried (`PickUp`, `Drop`, `Loot`,
`inventory.go`), at most `Tuning.Body.InventoryCapacity` (4) are carried, and an npc has its badge
in the first place. What a kind means is found by asking the inventory of a scientist, as
`RoleOf` and `HasKeycard` do (`badge.go`). Per-kind state lives on `ObjectComponent` (`Armed`,
`FuseMs`, `Role`). A carried object stays with its body when the player switches
(`Possess`, `possession.go`), which is what "the suit and the infection stay with the wearer"
needs. `world.ObjectKinds` lists every kind that has a `Name`, so `give` and `stock`
(`internal/game/client/debug/command_table.go`, `setup.go`) take a new kind with no change.

**Where a thing is kept.** The receiving locker (`locker.go`) is a set piece: a record on the
`World` (`Locker`, `AddLocker`, `Stow`, `Retrieve`, `Stock`), found by `findLocker`, offering `Put
in` and `Take out` through the table `interactableKinds` (`interactable.go`). Its tile is a
level item (`maps.ItemLocker`, `Level.Lockers`, `level.Edited`, `PlaceBase`), and the default map
has one (`defaultLockers`, row 25, column 41). The rack is a fixture of this kind
([goals.md](../goals.md#what-is-shared)).

**What is placed where.** The default map's four air locks are at `defaultAirLocks` (row 37,
columns 13, 26, 36, 53), between a room of the base and the garage, which has no air
(`defaultOutdoors`). Objects on the floor come from `Level.Objects`
(`defaultObjectSpawns`, `level.go`, `maps.ItemCase` and its kin). A crossing is already tested
by `TestAScientistWalksOutThroughAnAirLockOntoTheSurface` and its pair in
`internal/game/world/systems/default_level_test.go`, which end by asserting the walker has lost
health. The simulator places the same base (`Scenario.Base`, `Scenario.laidOver`,
`simulation/scenario.go`) and has `AirLockScenarios` on `maps.NewAirLockTestMap`, with room B
breached to make a surface (`simulation/air_lock.go`).

**What the console has.** `commandTable` has `give <kind>`, `stock <kind>`, `empty`, `fill`,
`infect`, `control`, `npc [infected]`, and `what`
([client.md](../../docs/explanation/client.md#the-debug-overlay)). A feature that adds a state adds
the command that sets it, as one entry of the table that calls a function of the world, and a
number goes on `world.Tuning` ([conventions.md](../../docs/reference/conventions.md#code)).

**This plan's own words.** *Worn* is a suit that a scientist has on; *sealed* is a worn suit with
the helmet shut on air; *open* is worn and not sealed. The owner's three states are *off* (not
worn), *open*, and *sealed*.

### What it leaves for the plans drafted at the same time

- `world.WearsSuit(ctx, scientist)` and `world.Sealed(ctx, scientist)` are the reads that
  routines and suspicion ask: a role that wears a suit as part of its routine says so by being
  made wearing one (`npc.Spawn`, left to that plan), and a suit worn out of role or place is a
  signal that plan reads off `WearsSuit`, as `RoleOf` is read off a badge.
- A `SuitChanged` event is announced when a suit is put on, taken off, sealed, or opened, so
  that a plan that wants to hear of one subscribes, and nothing here does but the sound cue.
- **No npc puts a suit on, seals one, or acts differently for one** in this plan (see the
  decisions). An npc can be *made* to wear one by `npc.Spawn` or the console, so that the
  player's side is tried.
- The rack here holds suits and has `Put on` and `Take off`. Whether an npc walks to it as a
  stop is the routines plan's, through `npc.Tell`.

## Plan of work

1. **A suit is an object that can be worn, and sealed while there is air.**
   `ObjectSuit` in `object.go` (`Name` "Suit"), and `Worn` and `Sealed` beside `Armed` on
   `ObjectComponent`. A new file `suit.go` beside it holds `CanPutOn`, `PutOn`,
   `TakeOff`, `CanSeal`, `Seal`, `OpenHelmet`, `WearsSuit`, and `Sealed` (all by scientist and
   object, as `inventory.go` and `badge.go` do). Rules: only a scientist who is up, with the suit
   in their inventory, and wearing no other, puts one on; **a helmet seals only where the room
   under the body has breathable air (`BreathablePressure`)**, since a suit has air in it only if
   it was shut on some; opening the helmet and taking the suit off are always possible, in
   vacuum too. A worn suit is still in the inventory and takes its place, so `Drop` and `Loot`
   are told: `Drop` sets down the last object that is not worn, and a fallen scientist's worn
   suit is looted like any object, taken off and open. `SuitChanged` is a topic of the `World`
   ([events and topics](../../docs/reference/events-and-topics.md)). The console gets
   `suit [put|seal|open|off]`, which does it to the body the player holds (`Changes`), with
   `suit` alone saying the state. `give suit` and `stock suit` work with no change. Check: a
   `suit_test.go` that puts one on, refuses to seal in a room at pressure 0 and seals at 1, opens
   the helmet in vacuum, refuses a second suit, leaves a worn suit where `Drop` would have set it
   down, and keeps the state through `world.Possess` away from the wearer and back. `help` lists
   `suit` (the existing test over the table). `./scripts/check.sh --short`.
2. **A sealed body does not suffocate.** `SuffocationRate` returns 0 for a sealed scientist,
   beside the driver of a rover. Tuning: none. Check, a test in `systems_test` over the default
   level on the lines of `TestAScientistWalksOutThroughAnAirLockOntoTheSurface`: the same
   workshop scientist is given a suit, sealed in the base, sent to the surface, and ends on the
   garage at full health; the same with the helmet open ends at less, and the same with no suit
   at less again by the same amount as the open one (so wearing a suit open is no protection,
   which is the owner's table). A second test holds that a sealed scientist whose room is
   breached keeps its health, and that opening the helmet then costs health at the rate
   `SuffocationRate` says.
3. **A sealed body is not poisoned and does not infect or get infected by being near.** Poison:
   `motesSystem.infect` skips a sealed scientist and leaves the mote where it is, as it does one
   that has fallen. Being near: `carrier()` refuses a sealed controlled body, and `nearest()`
   skips a sealed candidate, so the nearest scientist that can be infected is found instead,
   which is not an unfair loss of progress (a target that changes starts again, as today).
   `CanInfect` is not changed, so the console's `infect` and a test that calls `Infect` still
   do. Check: `systems_test` cases: a sealed infected player beside a scientist for ten seconds
   infects nobody and an open one infects it in `Tuning.Body.InfectionMs`; an unsealed infected
   player beside a sealed scientist infects nobody; poison released at a sealed scientist
   infects nobody and the same scientist with the helmet open is infected, and after the helmet
   is opened, a mote that was spared infects it; a spore launched by a sealed player
   (`world.Launch` is not refused) puffs poison that infects an open neighbor and not the
   wearer. A simulator scenario in `simulation.PoisonScenarios` on the same lines, with the new
   `Actor.Wears` (below), so that `cmd/simulate` prints who was infected.
4. **The suit lies by the air lock, and the helmet has a key.** `maps.ItemSuit` (`items.go`;
   name `suit`, which is never changed), `Level.Objects` takes it as it takes a case
   (`level.Edited`, `PlaceBase`), the editor gets a tool with a placeholder sprite
   (`suit.png` beside the other item art in `assets/source/game/world/item`, `pack.json`, `maprender/item_colors.go`,
   `sprites`), and `defaultObjectSpawns` puts a suit beside each of the four air locks, on the
   side of the base, where an npc is not made to stand (`TestDefaultLevelCanBeWalkedAcrossWithItsFurniture`
   holds that none is in a fixture). Taking it is the existing `Take`. **The suit is worked at from the inventory**: the number key of its place, held, opens the radial
   menu on it (`carried.go`), whose first place steps the suit (`Put on`, `Seal helmet`, `Open helmet`)
   and whose second takes it off, and `Put down` sets it on the floor. There is no key of its own
   (the owner, 2026-12-08, after trying `h`). Check: a client test over `clienttest` that holds the number key of the suit and lets go over
   its first place, and the tests of the ring (`carried_test.go`); an editor test that a suit can be placed and is saved by name
   (`maps` round trip); `TestDefaultMapHasASuitBesideEachAirLock`; the whole default-level
   crossing now starts from the suit lying on the floor.
5. **The player can see whose helmet is sealed.** The scientist render system
   (`client/render/scientist_render_system.go`, where an infected body is tinted) draws a worn
   suit as an outline and a sealed helmet as a bright ring, with no new art beyond a
   placeholder; the inventory HUD (`render/inventory_hud_render_system.go`) marks a worn suit
   and says sealed or open; `what` names the state. The cue system plays a placeholder click for
   `SuitChanged` (`client/sound/cue_system.go`, `dev/soundgen`). Check:
   `screenshot` skill run of the crossing in three frames (open helmet, sealed, back in) and read,
   and the render test of the inventory HUD that holds the suit's line.
6. **The rack holds suits.** A set piece of the kind of the locker: `maps.ItemRack`, `Rack` and
   `World.AddRack`, `Level.Racks`, `InteractableRack` in the table after the terminal, with
   `Put on` (takes a suit off the rack onto the scientist, open) and `Take off` (hangs the worn
   suit up, in vacuum too), a `world.Tuning.Fixtures.RackCapacity` (4) beside `LockerCapacity`
   (`locker.go`), a placeholder sprite, an editor tool, an entry in `TestAKindsRingKeepsItsLength`,
   and a `stock suit` that stocks the rack nearest the mouse when there is no locker. The
   default map's four suits move from the floor to a rack inside each air lock's room
   (`defaultRacks`). **The crossing has been played with the suit on the floor** (the owner, 2026-12-08: a suit put on, out of an air lock, and into a rover, safely, with some doubts about the visor's look), so this milestone may start, and may change from what the play said.
   Check: a `rack_test.go` on the lines of `locker_test.go` (put on, take off, capacity, a suit
   is in exactly one of the floor, an inventory, a locker, and a rack), the editor and map
   tests as for the locker, and the crossing again from a rack.
7. **The simulator can run a suited crossing.** `Actor.Wears` (`simulation/scenario.go`:
   whether the body starts with a suit on, and sealed) is applied in `simulation.New` through the
   functions of milestone 1, and the actor's summary line says the health it ended with, which it
   does not today. `AirLockScenarios` gets `air-lock-out-sealed` and `air-lock-out-open` beside
   `air-lock-out`. Check: the existing printed lines of every other scenario are byte for byte
   the same (`go run ./cmd/simulate` before and after), the `-random` and `-crowd` runs and the
   mesh hashes are unchanged, and a test holds that the sealed actor ends at full health and the
   open one at less.
8. **Bring the documentation up to date.** Read every page named under *Where it went in docs*,
   and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work
   touched (the five-kind list of objects in [world.md](../../docs/explanation/world.md#objects), the
   ring of the table of kinds, the keys, the console commands, the list of items placed on a
   map, the events table), and make each say what is now true and nothing of what was or will
   be. Delete the Space suits feature line from `goals.md` and add the suit to the summary of the
   game at its top, linking [rooms.md](../../docs/explanation/rooms.md); a milestone of this plan
   that is left over is a line of `debt.md`.

## Validation

- `./scripts/check.sh` passes. `./scripts/go.sh test ./internal/game/world/...
  ./internal/game/client/...` runs the tests named above.
- **A game that was not told of suits is the same one**: the mesh hashes, the `-random` and
  `-crowd` runs of `cmd/simulate`, and the printed lines of the existing scenarios do not move,
  and no frame time is added (a body with no suit does one component lookup in the suffocation
  and infection systems, which the engine-scale skill measures with 33 npcs and with 500).
- **By hand**, in the game with the `cheats` display up: on the default map, walk to the suit
  beside the workshop air lock, `e` to take it, hold its number to put it on and again to seal, cycle the air
  lock out, and walk across the garage: no health is lost. Try to seal on the surface (the helmet
  does not seal). Open the helmet there and see health fall. `give suit`, `suit seal`, `empty`
  in the room you stand in, and see the room go and the health not. Switch away from a sealed
  infected host with `control` and back: it is sealed still. Stand a sealed host beside a
  scientist for ten seconds and it is not infected; `suit open` and it is in three. `v` with a
  sealed host in the puff and see nobody infected. This is the playtest to run before milestone 6
  and to write what was learned from in the decisions.

## Open questions for the owner

Each has the answer this plan was written to, which stands unless the owner says otherwise.

1. **What does a sealed suit protect against?** The owner's table has vacuum and being near
   another scientist. **Recommended: vacuum, poison (mote and spore puff), and infection by being
   near, in both directions**, which is the table's "the same question of air" (milestones 2
   and 3). The alternative is vacuum alone, which leaves a sealed host that the fever still
   reaches, and the table says no.
2. **Does the fever infect through a sealed suit?** **Recommended: no, by nothing that goes
   through the air (near, poison, spore puff).** `Infect` (the console's) still does, so a
   test or cheat can. A way the fever *does* get through (a spore that hits the suit, a charge
   that breaks the helmet) is not wanted until the suit has been played.
3. **How is a suit put on, sealed, and taken off?** The owner's MVP has "takes a suit, seals
   it". **Recommended: `Take` it from the floor, then its menu in the inventory (milestone 4), and the rack's `Put on` and `Take off` do it from the menu once the rack is built.**
   The alternatives are a third place on the ring of every object (`Put on`, grey for all but
   suits, which changes the ring of the charge and the case), or a place on the host's own
   menu, which has none today (nothing is in reach to open it on).
4. **Can a host wear one?** **Recommended: yes, any scientist the player holds or an npc made
   to** (`npc.Spawn.Carries` takes a suit as it does a charge, and `Actor.Wears` and the console
   do the rest), and the suit and its state stay with the body when the player switches. This
   is the owner's own test ("switching away from a sealed infected host and back"). What an npc
   does about one is the next question.
5. **What does an npc do about a suit?** **Recommended: nothing in this plan.** An npc does not
   put one on, take one off, avoid a sealed body, or notice one; it walks the surface as it does
   (and loses health there) unless it was made to wear a sealed one. A role that wears one in
   its routine is the npc routines draft's (npc-routines.md), and suspicion of a suit out of role
   is the suspicion draft's (acting-naturally-and-suspicion.md). If both are
   written first, the suit in this plan is a thing they call, not a thing they wait for.
6. **Where is a suit kept?** **Recommended: on the floor beside an air lock (milestone 4), then a
   rack of its own (milestone 6)**, the owner's order, and not the receiving locker, which holds
   whatever is handed over and would put a suit among cases and badges. `stock suit` still puts
   one in a locker, for a test.
7. **Does the helmet seal only where there is air?** **Recommended: yes**, so a host that opens
   the helmet on the surface cannot just shut it again and be fine, and a sealed suit is always one
   with air in it. It is the whole of "air in the suit" for the MVP. The alternative is to seal
   anywhere, which makes the open crossing less of a failure.
8. **Does the suit take a place in the inventory?** **Recommended: yes**, one of four, beside the
   badge (an npc has the badge in the first place). A worn suit that took none would make
   `Loot`, `Drop`, and the HUD a second inventory. If four is too few with a badge, a suit and a
   charge, `Tuning.Body.InventoryCapacity` is the number to move and the owner's to say.
9. **Is there a supply of air?** The goal says to decide after one play. **Recommended: no
   supply**; a sealed suit lasts for ever, so the first playtest is of the shape of the crossing
   and not of a clock. If the playtest finds the surface too safe, the next plan is an
   `AirMs` of `Tuning.Suit` that counts down while sealed (and a charger and canisters after).
10. **Does a suit stop a rover or a breach?** **Recommended: no.** A suit changes what a body
    breathes, not what it weighs: a burst still carries it, and a rover still hurts it.

## Progress

- [x] 2026-12-08: A suit is an object that can be worn, and sealed while there is air. The helmet functions are `CanSealHelmet` and `SealHelmet`, since `Seal` is the breach's. The world side is `suit.go`; the key is milestone 4.
- [x] 2026-12-08: A sealed body does not suffocate.
- [x] 2026-12-08: A sealed body is not poisoned and does not infect or get infected by being near. Tests are in `systems/suit_effects_test.go`; the simulator scenario is milestone 7's.
- [x] 2026-12-08: The suit lies by the air lock, and the helmet is worked from the inventory menu. The suits lie at three rows north and two columns west of each air lock's tile (`defaultObjectSpawns`); The number keys are in the legend of the pause menu. The suit art is a placeholder drawn by a program.
- [x] 2026-12-08: The player can see whose helmet is sealed. A worn suit is an orange square behind the body and a sealed helmet a pale ring, the HUD says `Suit sealed` or `Suit open`, and `what` names it. Not looked at in a screenshot, and no sound cue yet (a placeholder click for `SuitChanged` is left).
- [ ] The rack holds suits.
- [x] 2026-12-08: The simulator can run a suited crossing: `Scenario.Wears` and `Actor.Wears`, `air-lock-out-sealed` and `air-lock-out-open`. Only a suited scenario's line gets the health it ended with, so no existing line moves.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07: **The state of a suit is on the object, not a component of the scientist.** A
  suit is an `ObjectComponent` with `Worn` and `Sealed`, in the inventory, and a scientist's
  state is found by asking the inventory as `RoleOf` and `HasKeycard` do. Chosen over a
  `SuitComponent` on the scientist, which would be a second place the object and the body must
  agree on when one is looted, dropped, or put on a rack. It costs a scan of an inventory of at
  most four on each read, and that a worn suit has to be skipped by `Drop`.
- 2026-12-07: **The check is in the three systems that ask about air, and not in `CanInfect`.**
  Chosen over a sealed body that cannot be infected at all, since `Infect` is the one rule of
  who may be infected and the console and tests use it. The cost is that the rule of "breathes
  room air" is in three places, which milestone 1 names as one function (`Sealed`) so that a
  fourth thing that asks is a call.
- 2026-12-07: **No npc behavior.** Chosen over a suit that npcs put on at an air lock, which is
  a routine and is the routines plan's, and a suspicion of one, which is the suspicion plan's.
  The cost is that the first playtest has npcs that suffocate on the surface in front of a
  sealed player, which tells the player nothing of them, and which the routines plan changes.

## Discoveries

- 2026-12-07: nothing in `internal/`, `docs/`, or `plans/` mentions a suit or a helmet, so every
  name here is new. The simulator has no health in its output (`grep -i health
  internal/game/world/simulation` finds only tests), so milestone 7 adds it.

## Where it went in docs

Filled in as the work lands, and finished with it.

- [ ] `docs/explanation/world.md`: the objects (a suit is a kind, with a worn and a sealed state),
  health (a sealed body does not suffocate), infection and motes (a sealed body is not
  poisoned and does not infect or get infected by being near), the items of a map, and the
  decisions.
- [ ] `docs/explanation/rooms.md`: the surface (what crosses it unhurt, and that the helmet
  seals only where there is air).
- [ ] `docs/explanation/interaction.md`: the rack as a set piece and its ring, and the length of
  the objects' ring if it changed.
- [ ] `docs/explanation/client.md`: the key, the render of a worn and a sealed suit, the console
  commands `suit`, and the placement tools of the editor.
- [ ] `docs/explanation/editor.md`: the tools for a suit and a rack.
- [ ] `docs/reference/controls.md`: the number keys of the inventory (done with the suit).
- [ ] `docs/reference/events-and-topics.md`: `SuitChanged`.
- [ ] `docs/reference/components-and-entities.md` and `docs/reference/constants.md`: the suit and
  the rack in the table of entities, and `Tuning.Fixtures.RackCapacity`.
- [ ] `docs/explanation/profiling.md`: the simulator's new line, if it prints one.
