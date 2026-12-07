# Air lock doors are operated by hand, not by walking up to them

For: not yet a line in [goals.md](../goals.md). The owner asked for it, 2026-12-06. Add a
line under the air lock feature ("An air lock never has both of its doors open") in the same
commit that starts this plan, and link it here.

**Blocked by [npcs-work-at-things.md](./npcs-work-at-things.md).** An npc cannot work at
anything, so it could not get through an air lock door that has to be operated. Do not start
milestone 1 until that plan lets an npc open and close a door by choosing it.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A door of an air lock does not open when the player comes near it. The player works at it
from the radial menu and chooses `Open` or `Close`, so getting through a chamber is a
sequence the player does: open the first door, walk in, close it, open the second. Doors that
are no door of an air lock open and shut as they do now. It is seen in the game (the menu of
an air lock door has two more choices, and the door stays shut until one is chosen), and in
tests of the world and the controls.

## Context

- `internal/game/world/door_opener_system.go` opens every door while a scientist who is up
  and on foot is within `doorOpeningDistance` (50 units) of it, and shuts it behind them. A
  door a body is in never shuts. Doors that would open are asked of `World.MayOpen`
  (`air_lock_rule.go`) in the order of the doors, and `DoorComponent.Refused` records that the
  rules said no.
- `internal/game/world/interactable.go` offers a door `Lock` then `Unlock`, and
  `Interact` does them (`SetDoorLocked`). `Interactable` already has a door kind that
  carries the edge. The menu keeps what a kind offers in one place on the ring whatever its
  state ([interaction.md](../../docs/explanation/interaction.md)).
- An air lock is found from its room, not stored on the door: `World.AirLockOf(edge)`.
  `refreshAirLocks` changes it after a breach, so whether a door is an air lock door can
  change under a door that is already built.
- Only the body the player is has an `InteractionComponent`; an npc cannot work at anything,
  and nothing in npc movement knows of air locks
  ([rooms.md](../../docs/explanation/rooms.md#air-locks)). `simulation.AirLockScenarios` has npcs
  walking through air locks and "air-lock-both-ways" holds that two of them do not deadlock.
- Read [rooms.md](../../docs/explanation/rooms.md#air-locks),
  [interaction.md](../../docs/explanation/interaction.md), and
  [client.md](../../docs/explanation/client.md) (door drawing, the controls tests).

## Plan of work

1. **Say which doors are operated, and what has been asked of them.** Add to
   `DoorComponent` a `Held bool`, true while the door has been told to stay open. The opener
   reads it for a door of an air lock and ignores who is near; every other door is
   unchanged. Whether a door is an air lock door is asked of `AirLockOf` where the doors are
   listed, and listed again when `refreshAirLocks` changes the air locks (put the air lock
   count under the version the opener already watches, or have `refreshAirLocks` mark the list
   stale). The doors of a doorway side by side are one: set and read `Held` for all the bodies
   as `SetDoorLocked` does (`World.doorway`). Checked by a test in `door_opener_system_test.go`:
   a scientist beside an air lock door leaves it shut, beside any other door opens it.
2. **`world.SetDoorHeld(ctx, edge, open)` and the rule that decides it.** `Open` is allowed
   only where `MayOpen` allows, the door is not locked, and the scientist is in reach. `Close`
   is allowed while no body is in the doorway (the opener's own test for a body in a door,
   `bounds.Intersects`), so a door never shuts on someone; if one is in it, `Close` is disabled.
   Opening is the one place the rules are asked now, so `otherDoorwayShut` keeps working
   unchanged. Locking a door that is held open leaves it open until clear, as today.
   Checked by tests in `air_lock_test.go`: the chamber is never open to both rooms by any order
   of `SetDoorHeld`, and `Close` with a body in the doorway does nothing.
3. **Put `Open` and `Close` on the menu of an air lock door.** In `interactable.go` add
   `ActionOpenDoor` and `ActionCloseDoor`, and have `Choices` offer a door of an air lock
   `Open`, `Close`, `Lock`, `Unlock` and any other door `Lock`, `Unlock`, as now. `Open` is
   disabled when the door is open already or the rules refuse it, `Close` when it is shut or a
   body is in it, `Lock` and `Unlock` as they are. `Interact` does them. A door that is no
   longer an air lock door (a breach changed the room) goes back to offering two. Checked in
   `interactable_test.go`, and in `controls` with `Press` and `Release` on `e` as the other
   menu tests do.
4. **What the player sees.** `render/door_render_system.go` draws a door that is held open as
   it draws an open one (it is not drawn) and keeps amber for a door the rules would refuse,
   which is now set for an air lock door while the player is in reach of it and `Open` is
   disabled for the rules, so that amber says why the choice is grey. The prompt `e` is drawn
   as for any door. Checked with the `screenshot` skill: a chamber with the first door
   open, the second grey on the menu.
5. **Npcs.** An npc chooses `Open` and `Close` at an air lock door through what
   [npcs-work-at-things.md](./npcs-work-at-things.md) builds, and the opener no longer opens
   an air lock door for anyone who is near it. Where the npc decides to (its movement, or a
   system of its own) is open in that plan. The simulator's `air-lock-both-ways` and every
   other air lock scenario must still end with everyone through. Checked by
   `simulation.AirLockScenarios` and the `-random` and `-crowd` runs, which must not move.
   Milestones 1 and 2 stop the opener opening for npcs at an air lock door, so this
   milestone is done together with them or after the npc plan has an npc opening doors
   (see Open question).
6. **Bring the documentation up to date.** `rooms.md#air-locks` (the door is operated; the
   rules are asked when it is opened; the bullets about waiting at a door and about two npcs
   coming from both sides), its Decisions, `interaction.md` (what an air lock door offers),
   `client.md` (door drawing, amber), `world.md` where it describes doors, `goals.md`, and the
   `docs/reference` page of controls if the menu is listed there. Search `docs`, the skills,
   `AGENTS.md`, and the code comments for `doorOpeningDistance` and `Refused`.

## Validation

- `./scripts/check.sh` passes.
- In the game, on the default map: walking into an air lock door does nothing; `e` on it
  shows `Open`, `Close`, `Lock`, `Unlock`; opening the inner door and walking in, the outer
  door's `Open` is grey until the inner is closed; closing it with the player standing in the
  doorway is grey.
- `cmd/simulate -fixed=false -random`, `-crowd`, and `-breach` print what they printed
  before. No wall is breached, so nothing here touches them.

## Progress

- [ ] A door of an air lock is not opened by being near it, and is held open by a flag.
- [ ] `SetDoorHeld` and the rule for opening and closing it.
- [ ] `Open` and `Close` on the menu of an air lock door.
- [ ] The door is drawn right and the amber says why.
- [ ] Npcs still get through the air locks.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-06: the doors of an air lock are told apart from the others by `AirLockOf`, not by
  a flag of the door's own. A flag would be one more thing for `refreshAirLocks` to keep
  true, and the editor places an air lock as an item, not as a mark on a door
  ([rooms.md](../../docs/explanation/rooms.md#decisions)).
- 2026-12-06: the rules are asked when a door is opened by hand, not when someone comes near it,
  so `Open` is a grey choice while they refuse it. Considered: a request that waits until the
  rules allow it, which needs a pending state and a way to cancel it, for no more than the
  player can do by choosing again.
- 2026-12-06: npcs get through an air lock door by choosing `Open` and `Close` as the player
  does, and not by keeping the old proximity opening for every scientist but the player. The
  owner chose this, and made the ability of an npc to work at things a plan of its own that
  blocks this one ([npcs-work-at-things.md](./npcs-work-at-things.md)). This is the "npcs
  use air locks" step of [goals.md](../goals.md) only as far as the npc following its path
  through the door; deciding to use one to keep poison out is "The base answers" of
  [goals.md](../goals.md#the-humans-answer).

## Open question

**When does an air lock door stop opening for npcs by being near it?** Milestone 1 makes
the opener ignore who is near an air lock door, which strands every npc at it until an npc
chooses `Open` for itself, and each milestone must leave `air-lock-both-ways` passing. Either
the npc plan has npcs choosing `Open` and `Close` at every door they meet before milestone
1 (so the npc side is finished first), or milestone 1 keeps the proximity opening for npcs
(every scientist that is not `World.ControlledBody`) until milestone 5 removes it. The
second is a smaller step and is probably right; it is for the owner and the npc plan to
settle.

## Discoveries

None yet.

## Where it went in docs

- [ ] `docs/explanation/rooms.md`: the air lock section and its decisions.
- [ ] `docs/explanation/interaction.md`: what a door of an air lock offers.
- [ ] `docs/explanation/client.md`: how a door held open and one the rules refuse are drawn.
- [ ] `docs/explanation/world.md`: doors, where it says they open by being near.
