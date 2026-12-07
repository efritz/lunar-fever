# Air lock doors are operated by hand, not by walking up to them

For: the feature "The doors of an air lock are operated by hand" in [goals.md](../goals.md). The
owner asked for it, 2026-12-06, and answered its questions on 2026-12-07.

**Blocked by**, each before the milestone named starts:
- milestones 1, 2, 4, and 5: nothing now, as interactables are a table of kinds
  ([interaction.md](../../docs/explanation/interaction.md)). Each changes the choices of a door,
  and the door of an air lock is the one whose first place follows its state;
- milestone 3: nothing now. An npc is told to act at a thing by `npc.Tell`
  ([navigation.md](../../docs/explanation/navigation.md)), and a run of the default map has its
  four air locks in it;
- milestone 5: nothing now. The keycard is a kind of item (`ItemKeycard`, `world.HasKeycard`).

The margins and times of milestone 4 join the numbers of the air, `air.Tuning` on `world.Tuning`
([world.md](../../docs/explanation/world.md#motes)).

Beyond those, the milestones are built and tested on the air lock test map with a switch on each
doorway, and can be worked on while the other plans are.

This plan is a draft, and not started. It is read against the code again before milestone 1.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A door of an air lock does not open when the player comes near it. The player works at it
from the radial menu and chooses `Open` or `Close`, so getting through a chamber is a
sequence the player does: open the first door, walk in, close it, pressurize or depressurize
the chamber to the air of the far side, open the second. An npc whose way goes through an air
lock does the same for itself. Each door of an air lock is in a state that the pressure of the
room on its side decides, which the player sees, and a refusal is heard. A keycard overrides a
door of an air lock, so that its holder can always open it, its safety with it. Every other door is as it is: a door with a switch
is worked from its switch ([rover-garage-opens-onto-regolith.md](./rover-garage-opens-onto-regolith.md)),
and the rest open by being near them and are locked and unlocked from their menu. It is seen in
the game, in tests of the world and the controls, and in the air lock scenarios of the
simulator, which end with everyone through.

## Context

Read against the code on 2026-12-07.

- **The operated door is built** (`internal/game/world/switch.go`, `door.go`), by the garage plan.
  `DoorComponent.Operated` marks the doors of a doorway that open when asked and not when
  someone is near, and `Held` says they have been asked; `SetDoorHeld` sets `Held` on every door
  of the doorway (`eachDoorOfDoorway`), and refuses an operated doorway that is locked.
  `ActionOpenDoor` and `ActionCloseDoor` exist; a switch and the rover offer them, enabled by
  `canHoldDoor` (`interactable.go`), which asks neither the rules nor whether a body is in the
  doorway. Today only `AddSwitch` makes a doorway operated, and `switch_test.go` already puts a
  switch on a doorway of `maps.NewAirLockTestMap`.
- `internal/game/world/door_opener_system.go` skips an operated door in `hold`, so nobody near
  opens it, and opens one that is held and not locked. It still asks `mayOpen` of it, in the
  order of the doors: a held door that the rules refuse is `Refused` and opens once they allow
  it. A door with a body in it does not shut, held or not.
- `otherDoorwayShut` (`air_lock_rule.go`) refuses a door while a door of the other doorway is
  open, which it reads from the bodies (`doorOpen`), not from `Held`. A new rule goes in
  `airLockRules` in its place in the order ([rooms.md](../../docs/explanation/rooms.md#air-locks)).
- **The air of a room** is `air.RoomState.Pressure` (`internal/game/world/air/room_state.go`): one
  in a sealed base, zero outside. `Air.Refill` (`air/air.go`) puts air back into every room with
  no hole in its hull, a little each update, so a chamber with both doors shut fills to one by
  itself. Rooms even out through an open door (`Equalize`), which is how a chamber loses its air
  to the surface today, and why nothing keeps the air in when someone comes in from a room with
  none ([debt.md](../debt.md#mechanics)).
- An air lock is found from its room, not stored on the door: `World.AirLockOf(edge)`.
  `refreshAirLocks` changes it after a breach, so whether a door is an air lock door can
  change under a door that is already built.
- The menu of a door offers `Lock` then `Unlock` and nothing else. The menu keeps what a kind
  offers in one place on the ring whatever its state
  ([interaction.md](../../docs/explanation/interaction.md)).
- What a scientist carries is its `InventoryComponent` (`internal/game/world/inventory.go`),
  which holds charges today. The keycard is a kind of item of the items plan.
- A sound is a cue that the client plays for an event of the world, where it happened
  (`internal/game/client/sound/cue_system.go`, [audio.md](../../docs/explanation/audio.md),
  [add-a-sound.md](../../docs/how-to/add-a-sound.md)). `DoorOpened` and `DoorShut` are announced
  and have no sound ([debt.md](../debt.md#effects)).
- `internal/game/world/npc` plans around a locked doorway and knows nothing else of doors, so it
  plans through an operated doorway that is shut and waits at it
  ([debt.md](../debt.md#mechanics)). An npc can be told to act at a thing (`npc.Tell`).
- `simulation.AirLockScenarios` has npcs walking through air locks on `maps.NewAirLockTestMap`,
  and "air-lock-both-ways" holds that two of them coming from both sides do not wait for each
  other for good. The tests of `internal/game/world/simulation` run them. `cmd/simulate` builds
  its world from a tile map alone and places no air lock or switch, even with `-map default`
  ([debt.md](../debt.md#mechanics)), so none of its runs meets an operated door.
- Read [rooms.md](../../docs/explanation/rooms.md#air-locks),
  [world.md](../../docs/explanation/world.md#doors),
  [interaction.md](../../docs/explanation/interaction.md),
  [navigation.md](../../docs/explanation/navigation.md),
  [audio.md](../../docs/explanation/audio.md), and
  [client.md](../../docs/explanation/client.md) (door drawing, the controls tests).

## Plan of work

1. **The rules of a chamber hold for held doors, however the requests come.** On the air lock
   test map with a switch on each doorway, as `switch_test.go` sets up, `Open` is grey while the
   other doorway is open or held: `canHoldDoor` asks the rules for `Open`, and
   `otherDoorwayShut` counts a held door of the other doorway as open. So two requests for the
   two sides in one step, before the opener has run, open one side at most, on that update and
   on every one after. A door of an air lock with a body in it stays open, and `Close` on it is
   refused while the body is there. A doorway with a switch that is no air lock's opens and
   closes whenever it is asked, as now. Checked by tests in `air_lock_test.go` and
   `switch_test.go`: opposite requests in one step, every order of requests, and `Close` with a
   body straddling the doorway.
2. **A door of an air lock offers `Open` and `Close` on its own menu.** A door that is an air
   lock's and is operated offers `Open`, `Close`, `Lock`, `Unlock`, with `Lock` and `Unlock`
   where they are on the ring today; every other door offers `Lock`, `Unlock`, as now, a door
   with a switch among them. `Open` is grey while the rules refuse it, so the far side's is grey
   while the near side is open. A door that stops being an air lock's after a breach goes back to
   two. Checked in `interactable_test.go`, and in `controls` with `Press` and `Release` on `e` as
   the other menu tests do.
3. **The doors of an air lock are operated, and an npc opens one on its way.** These land
   together, so no commit strands an npc at a chamber. `AddAirLock` makes both doorways of its
   chamber operated (`setDoorwayOperated`), and `refreshAirLocks` does it again after a breach: a
   doorway that is no longer an air lock's is operated only if a switch is paired with it, and
   its `Held` is cleared if it is not. Nobody opens a chamber door by being near it any more. In
   `npc`, as a step of following a path: when the next node is a doorway of an air lock that is
   shut and not held, the npc stops in reach of the door and chooses `Open` through what the npc
   plan built; it crosses clear of the threshold and chooses `Close`; then it asks for the far
   side, and asks again while it is grey. A door that is held already it walks through, and one
   that shuts in front of it it opens again. Closing behind is not a choice: a doorway left held
   stays open, and would keep the other shut for good. Checked by
   `simulation.AirLockScenarios`, and by the opposing traffic of "air-lock-both-ways" before the
   default map is played.
4. **The air of the chamber decides its doors.** Each door of an air lock is in a state, from the
   pressure of the chamber against that of the room on its side (`air.RoomState.Pressure`), and
   the first place on its ring says what it will do: `Open` while the two are the same within a
   margin, `Pressurize` while the chamber is below the room, and `Depressurize` while it is above
   it. `Open` is offered as the rules allow (`otherDoorwayShut`, then `chamberMatchesSide` in
   `airLockRules`). `Pressurize` and `Depressurize` are enabled while both doorways are shut, and
   bring the chamber to the pressure of that door's room over a few seconds; while they run,
   `Refill` leaves the chamber alone. **A room whose pressure is not steady gives no pressure to
   read**: while the room on a door's side is emptying, filling, or evening out with another by
   more than a margin a second, that door stays shut, and its first place is grey whatever it
   reads, until the room is steady. A chamber that is being brought to a pressure is not steady
   either, so both its doors stay shut until it is done. The first place keeps its place on the
   ring and changes its label, which is the one choice whose label follows the state
   ([interaction.md](../../docs/explanation/interaction.md) says what a thing offers does not
   change): the owner's, below. So going out is: close the inner door, `Depressurize` at the outer,
   `Open` it; and coming in from the surface keeps the air of the base, which is the rule
   [debt.md](../debt.md#mechanics) asks for. The npc's step of milestone 3 does the same, and waits
   while the room beyond is not steady. Checked by tests of the world: no order of choices but the
   override lets the air of a room with air out to the surface through a chamber; the round trip
   out and in leaves the room with air as it was; a door whose room is emptying through a breach
   offers nothing until the room is empty; and "air-lock-both-ways" with room B breached, in
   which room A falls to 0.84 today ([debt.md](../debt.md#mechanics)), ends with room A at the
   pressure it started at.
5. **A keycard overrides a door of an air lock.** A door of an air lock offers a last choice,
   `Override`, enabled for a scientist who carries a keycard while the door is shut, whatever the
   rules, the pressure, or the steadiness of the rooms say. It opens the door: it is held with
   `DoorComponent.Overridden`, which the opener reads to open it without asking `mayOpen`, and
   which `Close` clears. Nothing then keeps the chamber from being open to both rooms, or the air
   of the base from going out through it; the rooms even out as through any open door. An npc
   does not override on its way; one that does so for a reason is
   [The base answers](../goals.md#the-humans-answer). The comment of `airLockRules` that names a
   keycard as a rule that Allows is changed to say that the keycard is no rule but `Override`.
   Checked by tests of the world: a scientist with a keycard opens either door of a chamber
   whose other door is open, and the room with air loses it; one without a keycard finds
   `Override` grey.
6. **What the player sees and hears.** A door that is held open is not drawn, as any open door.
   A shut door of an air lock is drawn in its state: its side's air the same as the chamber's,
   different, being brought to it, or not steady; and a door held open by an override is drawn as
   one. Amber says why `Open` is grey: `Refused` is set for an air lock door
   while the player is in reach of it and the rules refuse it. A refusal is heard: the world
   announces it (`DoorRefusedEvent`, beside `DoorOpenedEvent` and `DoorShutEvent`) when an actor
   asks an air lock door for what it refuses, `Open` while it is grey or `Close` with someone in
   the doorway, and the menu asks the world even when the player lets go on a grey choice of an
   air lock door, so their refusal is heard as well as an npc's; the cue system plays it at the
   door. Every door that opens or shuts is heard as well, of any kind: `DoorOpened` and
   `DoorShut` are announced today and have no sound ([debt.md](../debt.md#effects)), and the cue
   system plays one for each, at the door, beside the refusal. How an operated door is told from
   the others is the garage plan's, and this plan uses it. Checked with the `screenshot` skill: a
   chamber with the first door open, and the second amber and grey on the menu; and by tests of
   the cue system for a door that opens, one that shuts, and a refusal.
7. **Bring the documentation up to date.** `rooms.md#air-locks` (the doors are operated; the rules
   are asked when one is opened; the air of the chamber; the bullets about waiting at a door and
   about two npcs coming from both sides, and about nothing keeping the air in), its Decisions,
   `interaction.md` (what an air lock door offers, and the one choice whose label follows the
   state), `navigation.md` (an npc opening a door on its way), `client.md` (door drawing, amber),
   `audio.md` (the refusal), `world.md#doors` and `#objects` (the keycard), `goals.md`, and the
   `docs/reference` pages of controls and of events and topics. Search `docs`, the skills,
   `AGENTS.md`, and the code comments for `doorOpeningDistance`, `Refused`, `Operated`, `Refill`,
   and the keycard of `airLockRules`. The lines of [debt.md](../debt.md#mechanics) that link this plan move to its done
   list.

## Validation

- `./scripts/check.sh` passes, with the tests of ordinary doors and of the rover's switch
  unchanged.
- `simulation.AirLockScenarios`, "air-lock-both-ways" among them, end with both travelers where
  they were sent, and the two sides of a chamber are never open on the same update.
  Run with room B breached, "air-lock-both-ways" ends with room A at the pressure it started at.
- A test of the world asks `Open` of the two sides in one step: one side at most opens, then and
  after. A breach of a chamber leaves a doorway that has a switch working from its switch.
- In the game, on the default map: walking into an air lock door does nothing; `e` on the inner
  door shows `Open`, `Close`, `Lock`, `Unlock`, `Override`; opening it and walking in, the outer
  door's first choice reads `Depressurize` and is grey, and the door amber, until the inner is
  closed; then `Depressurize`, and it reads `Open`; `Close` is grey while the player straddles the
  doorway; letting go on a grey choice is heard. A host carrying a keycard opens the outer door
  with the inner one open, and the room with air empties. Then in and out of a chamber with an
  npc coming the other way.
- With a breach in the room on one side of a chamber, that door offers nothing until the room
  has emptied.
- `cmd/simulate -fixed=false -random`, `-crowd`, and `-breach` print what they printed before:
  the simulator places no air lock or switch, so nothing here touches them.
- Set up with the console where it can be:
  [the console's commands](../../docs/explanation/client.md#the-debug-overlay) set it up. Here
  that is the room on one side of a chamber emptied (`empty`), a
  keycard in hand (`give keycard`), and an npc on the far side (`npc`).

## Progress

- [x] 2026-12-07: the rules of a chamber hold for held doors, however the requests come.
- [x] 2026-12-07: a door of an air lock offers `Open` and `Close` on its own menu.
- [x] 2026-12-07: the doors of an air lock are operated, and an npc opens one on its way.
- [x] 2026-12-07: the air of the chamber decides its doors.
- [x] 2026-12-07: a keycard overrides a door of an air lock.
- [x] 2026-12-07: What the player sees and hears.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-06: the doors of an air lock are told apart from the others by `AirLockOf`, not by
  a flag of the door's own. A flag would be one more thing for `refreshAirLocks` to keep
  true, and the editor places an air lock as an item, not as a mark on a door
  ([rooms.md](../../docs/explanation/rooms.md#decisions)). `Operated` is set from `AirLockOf`
  when the air locks are made or refreshed, and is not a second record of which they are.
- 2026-12-06, confirmed by the owner 2026-12-07: the rules are asked when a door is opened by
  hand, not when someone comes near it, so `Open` is a grey choice while they refuse it, and the
  cycle is a sequence the player does. Considered: a request that waits until the rules allow
  it, which is what a switch on an air lock doorway does (see Discoveries).
- 2026-12-06: npcs get through an air lock door by choosing `Open` and `Close` as the player
  does, and not by keeping the old proximity opening for every scientist but the player. The
  owner chose this. Deciding to use an air lock to keep poison out is
  [The base answers](../goals.md#the-humans-answer).
- 2026-12-07, the owner: an npc opening an air lock door on its way is built here (milestone 3),
  and not with `npc.Tell`, which stops at an npc that is told to act. Chamber doors stop opening
  by being near for every scientist in the same commit, and no milestone keeps proximity opening
  for npcs alone.
- 2026-12-07, the owner: `Close` on an air lock door with someone in the doorway is refused, and
  a refusal can come with a sound. A door with a switch that is no air lock's is not held to
  this: it opens and closes whenever it is asked
  ([rover-garage-opens-onto-regolith.md](./rover-garage-opens-onto-regolith.md)).
- 2026-12-07, the owner: `Open` and `Close` are on the menu of an air lock door, and of no other
  door. A door with a switch is worked from its switch, and every other door opens by being near
  it and is locked and unlocked from its menu.
- 2026-12-07, the owner: an air lock door is in a state that depends on the pressure of the room
  on its side. It offers `Open` while the chamber and that room are at the same pressure, and
  `Pressurize` or `Depressurize` while they are not; while the pressure of that room is not
  steady, the door stays shut until there is a pressure to read. The three share the first place
  of the ring, whose label follows the state, the one exception to a menu whose choices never
  change. Considered: one `Cycle` choice beside `Open`, and a chamber that cycles by itself.
- 2026-12-07, the owner: a keycard overrides a door of an air lock, so that its holder can always
  open it, its safety with it, where 2026-12-05 had put the keycard aside. It is a choice of its
  own, `Override`, and not a rule in `airLockRules` that Allows, because a rule would turn the
  first place to `Open` for one asker and `Depressurize` for another, and a menu offers the same
  to everyone; whether it can be done is what depends on who asks.

- 2026-12-07: the check of the rules is in `SetDoorHeld` as well as in `canHoldDoor` (both by
  `World.mayHold`), so that a request that does not come by a menu, such as a test's or a later
  npc's, cannot take the second side either. A held door counts as open to `otherDoorwayShut`
  only while it is not locked, since a locked doorway never opens whatever it was asked.

- 2026-12-07: a ring keeps its length whatever the state (`TestAKindsRingKeepsItsLength`), and
  whether a door is an air lock's is state, so a doorway always offers four: `Lock`, `Unlock`,
  `Open`, `Close`, in that order, with `Lock` and `Unlock` where they were. `Open` and `Close` are
  grey for a door that is no air lock's, and not left off, so "goes back to two" is two that are
  grey. Milestone 4's "first place of the ring" for the door's state is then the third place, or
  the ring is reordered there.

- 2026-12-07 (milestone 3): the npc's step is `npc/doors.go`, run after `work` for every npc, and
  only where the world has an air lock. It reads the doorway ahead from the route that was
  planned (`planned.route` after the node the npc is in; the first doorway node of it, which
  `World.AirLockDoorwayAt` says is an air lock's or not), so planning is untouched. It chooses
  `Open` through `world.Interact` once in reach, and `Close` once the route no longer goes
  through the doorway it opened (a refused `Close`, with the npc still in the doorway, is
  asked again on the next update). `Tell` is not used: an npc that is told to act at a switch
  and one that opens a door on its way are two orders, kept apart, and `Tell` stays limited to
  a switch. Doorways that only a switch operates are not asked for, since `Open` is grey on
  a door that is no air lock's; that stays the garage plan's.
- 2026-12-07 (milestone 3): `AddAirLock` keeps its check that the doorways are more than two
  door-opening distances apart. Its reason, a scientist between two doors holding the first
  open, is no longer true of an operated door, and the check stays as a limit on the maps that
  are made until a chamber that close is wanted. Its comments say so.

- 2026-12-07 (milestone 4): the ring is not reordered, since the owner said any ordering is fine
  for now and moving the place changes where every door's `Lock` is. The place that follows the
  state is the third, `Open` today, and its action is `Open`, `Pressurize`
  (`ActionPressurizeDoor`), or `Depressurize` (`ActionDepressurizeDoor`) by the air. `Interact`
  takes the action the place reads now, so a test or an npc that asks for `Open` where the place
  reads `Depressurize` is refused.
- 2026-12-07 (milestone 4): the margins and times are `air.Tuning`: `MatchMargin` 0.05 (the
  difference under which the chamber and a room are the same), `SteadyPerSecond` 0.005 (the change
  a second under which a pressure is steady), and `CycleMs` 4000 (the time for the whole range;
  less for less). A pressure is read as steady from its change over the last update
  (`RoomState.Drift`, by `Air.Track`), and one that was set (`SetPressure`, `Empty`) is not a
  change.
- 2026-12-07 (milestone 4): a chamber that is brought to a pressure is held there
  (`RoomState.Held`) until a door of it opens, and not only while the cycle runs: `Refill` at
  a twentieth of a room each second would fill a chamber that was depressurized to the surface to
  past the margin in under a second, before the player could choose `Open`. A chamber that is
  only refilling (no hold) can be pressurized at once, and is not steady until it is full, so its
  own first place is grey and its far side's reads `Pressurize`. A chamber that stops being an air
  lock is released (`refreshAirLocks`).
- 2026-12-07 (milestone 4): `Pressurize` and `Depressurize` are enabled while both doorways are shut
  and the door is not locked, the room on the door's side is steady, and the chamber is not
  being cycled; a held (asked) door counts as open to this, as it does to `otherDoorwayShut`.
  The target is the pressure the room has when it is chosen.

- 2026-12-07, milestone 5: `Override` is a fifth place on the ring of every door, grey for a door
  that is no air lock's, as `Open` and `Close` are, so the ring keeps its length. It is enabled
  for a keycard holder while the door is shut (a door that is held and waiting is shut) and not
  locked: the lock is the player's own and not a rule, so `Override` does not undo it, and
  `Unlock` comes first. `SetDoorHeld` clears `Overridden` whichever way it is called, and
  `refreshOperated` clears it on a door that stops being an air lock's. The keycard names no
  place yet, so it overrides any air lock door, as the items plan decided. No new console
  command: `give keycard` is the state, and `what` is unchanged.

- 2026-12-07, milestone 6: a door held open by an override is not drawn, like any open door,
  and no look of its own is made for it; the chamber being open to both rooms is seen in the
  doors that are open. Chosen as the conservative reading of "drawn as one".
- 2026-12-07, milestone 6: a shut air lock door is green (same pressure), violet (different),
  light violet (the chamber is being brought to one), or grey (not steady), in place of the pale
  blue of an operated door; a lock (red) and a refusal (amber) come before them. Amber is set by
  the opener for an air lock door that is not asked for, while the *player* is within the
  opening distance and the rules would not open it, and not for an npc beside it.
- 2026-12-07, milestone 6: `DoorRefused` is announced by `World.Interact` for a grey `Open` (not
  held, not locked, rules refuse) or grey `Close` (held, someone in the doorway) of an air lock
  door; a grey choice for another reason (locked, open already) says nothing. The menu asks
  `Interact` for whatever the mouse points at (`InteractionMenu.Pointed`), grey or not. The cue
  system throttles a door to one refusal sound in 600 ms, since an npc asks again on every update.
- 2026-12-07, milestone 6: `door_open`, `door_shut`, and `door_refused` are made by
  `dev/soundgen` and appended to its list, so the seeds of the older sounds do not move.

## Open questions

- **How does an npc waiting at the threshold give way to one leaving the chamber?** Settled with
  the opposing traffic of "air-lock-both-ways": the smallest change to movement that lets both
  finish.
- The margin within which two pressures count as the same, the change a second under which a
  room counts as steady, and how long pressurizing and depressurizing take, are numbers to tune
  by playing, kept with the other numbers of the air (`world.Tuning`,
  [debt.md](../debt.md#mechanics)).
- Does `Override` open the far door with someone in the near doorway, or shut a door on someone?
  Written as neither: it opens, and `Close` keeps its refusal while someone is in the doorway.

## Discoveries

- 2026-12-07, milestone 5: a fifth place changes the wedges of the radial menu (a ring of five
  has its places 72 degrees apart, centered clockwise from the top), so the `controls` test of
  the air lock menu chooses `Open` and `Close` by the lower right and lower left, not by the
  bottom and the left. Found by the test failing.

- 2026-12-07: a held door that the rules refuse waits, and opens once they allow it: the opener
  asks `mayOpen` of a held door and sets `Refused` while it says no. So a request that waits is
  what a switch on an air lock doorway makes, and the grey choice keeps it from the door's own
  menu. Found by reading `door_opener_system.go`.
- 2026-12-07: two requests for the two sides of a chamber in one step are both taken, since
  `canHoldDoor` does not ask the rules and `otherDoorwayShut` reads only doors that are open. The
  opener then opens the first in its order and leaves the second held and refused, so it opens
  later, when the first shuts. Found in `interactable.go` and `air_lock_rule.go`.
- 2026-12-07: a chamber with both doors shut is a room with no hole in its hull, so `Refill`
  fills it to one by itself; a chamber brought down to the surface's air fills again unless
  depressurizing holds it. Found in `internal/game/world/air/air.go`.

- 2026-12-07 (milestone 1, built): the first milestone needed no change to the opener, which
  already keeps a door with a body in it open. The one new piece is `World.doorwayOccupied`,
  which `Close` asks of an air lock door; the context bullets above that say the two requests
  are both taken are now history.

- 2026-12-07 (milestone 3, built): "air-lock-both-ways" needed no change to movement to let both
  finish: the traveler who is second asks for the far door while the first is held, is refused,
  and asks again once the first has shut it behind it, and the lanes and the step aside that
  exist already let the two pass in the chamber. That answers the first open question for the
  default tuning. A door that is held opens for no one, so `DoorOpenedEvent.By` is the zero
  entity for a door opened by hand; nothing reads it for an air lock.
- 2026-12-07 (milestone 3, built): tests of the opener that held "a scientist is at the door" as
  the request now hold the door (a `hold` helper that sets `Held` and skips `mayHold`) and keep
  their assertions. Two doors held directly in one step refuse each other for good, since each
  counts the other as asked (`doorAsked`); `SetDoorHeld` never lets that happen.

- 2026-12-07 (milestone 4, built): an npc that has come up to a shut doorway of an air lock stands
  in its node, and the route it was given no longer has a doorway after that node, so
  `doorwayAhead` found none and the npc never asked for `Depressurize`, where before it had
  opened the door on the way. `doorwayAhead` now counts the doorway whose node the npc is in, while
  it is shut. "air-lock-out" and the default level's walk to the surface found it.
- 2026-12-07 (milestone 4, built): a sealed room that is made short of air refills, so the tests
  that want a surface hold its room at a pressure (`Air.Hold`); the default level's surface has
  holes in its hull and needs no hold. "air-lock-both-ways-breached" (room B breached, both ways
  at once) ends with room A at 1.0 and both npcs through, where "air-lock-both-ways" had no
  breach to fall to 0.84 in. The debt line for that fall is gone.

- 2026-12-07, milestone 6: a door that is `Refused` through a held request (a switch's, an npc's)
  was the only way a door was amber before; a grey `Open` is no request, so the opener had to
  learn who is near an operated door. It already skipped operated doors in `hold`, which is where
  the player's nearness is noted now. The screenshot of the default map from the start shows
  one air lock door in green; the other states were not walked to by script and are covered by
  tests of `AirLockDoorAir` and of the colors only.

## Where it went in docs

- [ ] `docs/explanation/rooms.md`: the air lock section, the air of the chamber, and its decisions.
- [ ] `docs/explanation/interaction.md`: what a door of an air lock offers, and the first place
  of its ring, whose label follows its state.
- [ ] `docs/explanation/navigation.md`: how an npc opens and closes an air lock door on its way.
- [ ] `docs/explanation/client.md`: how the states of an air lock door, and a refused one, are drawn.
- [ ] `docs/explanation/audio.md`: the sounds of a door that opens, shuts, or refuses.
- [ ] `docs/explanation/world.md`: doors, where it says they open by being near, and the keycard.
- [ ] `docs/reference/events-and-topics.md`: `DoorRefused`.
