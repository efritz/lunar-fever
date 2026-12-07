# Npcs work at things: an npc can do what the radial menu offers the player

For: the feature "Npcs work at things" in [goals.md](../goals.md). The owner asked for it,
2026-12-06, as a prerequisite of
[air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md).

Nothing blocks it. The cooldown moves into the world as a number of `world.Tuning`
(`Body.InteractionCooldownMs`).

**Milestone 3 of [air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md) waits for
milestone 3 here**: that milestone has an npc open an air lock door on its way, which it builds on
the npc that acts here. The rest of both plans can be worked on at once
([goals.md](../goals.md#features-wanted)).

This plan is a draft, and not started. It is read against the code again before milestone 1.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

An npc can do what the player does from the radial menu, by asking the world for an action on a
thing in its reach, and the world checks and applies it by the same rules for both. The first
target is one that is built: the switch of a doorway. An npc told to open a doorway from its
switch walks to it, stops, opens it, and reports what the world did, and the player's body asking
the same gets the same answer. It is seen in tests of the world and in a scene run without a
window.

What this does not do: npcs do not decide to use anything of their own accord. Opening a door
on the way, as a step of following a path, is the air lock plan's. Choosing an action for a
reason (to flee poison, to keep it out with an air lock, to seal a breach) is
[The humans answer](../goals.md#the-humans-answer).

## Context

Read against the code on 2026-12-07.

- `internal/game/world/interaction_component.go`: an `InteractionComponent` is `Interacting`
  and `CooldownTimer`, and `CanInteract` holds that a scientist is alive, slower than
  `StandingSpeed`, and over its cooldown. Only the player's body has one: the player is given it
  in `internal/game/world/entities.go`, and `Possess` (`possession.go`) moves it to the body
  entered with its cooldown cleared. The render reads `Interacting` to draw the frames of a
  reach (`internal/game/client/render/scientist_render_system.go`), so an npc that has one is
  drawn working with nothing more.
- `internal/game/world/interactable.go`: `Choices` offers each kind of thing its actions and
  whether each is enabled, and `Interact` does one. **`Interact` checks only that the action is
  offered and enabled.** Everything else is the client's
  (`internal/game/client/controls/interaction_system.go`): `client.Reach` asks
  `InteractableFor` (`CanInteract`, then the nearest thing in reach) before the menu opens,
  `inReach` asks that what the menu was opened on is still in reach when the key is let go, and
  the system sets the cooldown (`interactionCooldown`, half a second) and counts it down. A world
  with no client, the simulator, never counts it ([debt.md](../debt.md#mechanics)).
- **Operated doorways are built** (`internal/game/world/switch.go`, `door.go`), by the garage plan.
  A doorway with a switch is `Operated`, and `SetDoorHeld` sets `Held` on all of its doors.
  `ActionOpenDoor` and `ActionCloseDoor` exist, and are offered by a switch and by the rover to
  its driver; the menu of a door itself offers `Lock` and `Unlock` and nothing else.
  `canHoldDoor` enables `Open` on an operated doorway that is neither held nor locked, and
  `Close` on one that is held. The tests of the switch (`switch_test.go`) put one on a doorway of
  `maps.NewAirLockTestMap`, which is where this plan's tests can start.
- `internal/game/world/npc` moves the npcs (`movement_system.go`, `npc_update.go`,
  `behavior.go`, `commands.go`). It imports `world`, so it can call `world.Interact`. It plans
  around a locked doorway and knows nothing else of doors.
- The world is deterministic and runs without a window ([AGENTS.md](../../AGENTS.md)):
  whatever an npc chooses is a result of the world's state and its own seeded random source,
  and lives under `internal/game/world`.
- Read [interaction.md](../../docs/explanation/interaction.md),
  [world.md](../../docs/explanation/world.md#doors), and
  [navigation.md](../../docs/explanation/navigation.md#decisions).

## Plan of work

1. **The world checks an action when it applies it, and counts the cooldown.** `world.Interact`
   asks what the client asks today: that the actor is alive and over its cooldown, that the
   target is what is in its reach now (`InteractableInReachOf`, `Same`), and that the action is
   offered and enabled. It then applies the action and sets the actor's cooldown. Whether the
   actor is standing is asked when an interaction starts (the menu opens, or the npc stops), and
   not when it is applied. A world system counts every `InteractionComponent` down
   once a step and clears `Interacting`, `interactionCooldown` moves beside it, and
   `world/systems` runs it. The client keeps the menu and calls `Interact`, and neither sets nor
   counts the cooldown: what the menu shows and what the world does stay two things. Checked by
   tests of the world: an action from out of reach, on cooldown, or by a dead scientist is
   refused and leaves the door as it was; the same `Open` asked by two scientists in one step is
   done for the first and refused for the second; and a switch of bodies during a cooldown,
   played through the same steps with and without a window, ends the same. The tests of
   `controls` pass unchanged, and the simulator prints what it printed.
2. **Every scientist has an `InteractionComponent`.** An npc is given one when it is made
   (`npc/create.go`), and `Possess` leaves each body its own and clears the cooldown of the body
   entered. Checked by the tests of possession,
   and in the game: an npc is not drawn reaching until it acts.
3. **An npc can be told to do an action on a thing, and the first is a switch.** A command of
   `npc` (`commands.go`) names a target and an action. The npc walks to the nearest point of the
   mesh within `InteractionReach` of the thing, settles below `StandingSpeed`, asks
   `world.Interact` once, and records whether the world did it; it does not try again. The
   first command is limited to `Open` and `Close` of an operated doorway. Checked by a test of
   the world that sends an npc across a room to a switch, opens its doorway, and closes it; the
   same done by the player's body, with the door compared after each; and the doorway locked,
   where the npc is refused and the door does not move.
4. **Bring the documentation up to date.** Read every page named under *Where it went in
   docs*, and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what
   this work touched (`Interact`, `CanInteract`, `interactionCooldown`, the cooldown, "an npc
   cannot work at anything"), and make each say what is now true and nothing of what was or
   will be. The line of [debt.md](../debt.md#mechanics) on what `Interact` checks is deleted.

## Validation

- `./scripts/check.sh` passes, and the tests of the switch pass unchanged.
- In a scene without a window: an npc is told to go to a switch, open its doorway, and close it,
  and the player's body is made to do the same; the door is compared after each request. An
  actor out of reach and one on cooldown are each refused without changing the door, and an npc
  that has not settled does not ask. Two actors that ask `Open` in the same step: only the first
  changes the doorway.
- `simulation.AirLockScenarios` and the fixed scenarios print what they printed. The command has
  no caller in them, and `cmd/simulate` places no switch, so `-random`, `-crowd`, and `-breach`
  do not move either.
- In the game: the menu opens, offers, and does what it did, and a switch is worked as before.
- Set up with the console where it can be:
  [the-console-sets-up-the-game.md](./the-console-sets-up-the-game.md) is wanted before this
  check, and blocks nothing. Here that is an npc put down beside a switch (`npc`).

## Progress

- [x] 2026-12-07: The world checks an action when it applies it, and counts the cooldown.
- [x] 2026-12-07: Every scientist has an `InteractionComponent`.
- [x] 2026-12-07: An npc can be told to do an action on a thing, and the first is a switch.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-06: npcs are given the ability to work at things, ahead of the air lock doors being
  operated by hand. The air lock plan had considered keeping the old proximity opening for
  every scientist but the player's body, which changes nothing in npc movement but leaves
  the player doing work that npcs do not. The owner chose to build the ability first.
- 2026-12-07, the owner: standing is asked when an interaction starts and not when it is
  applied, so the player who lets go of the key while walking keeps what they have today, and an
  npc settles before it asks anyway. Considered: asking when it is applied, which refuses a
  moving actor.
- 2026-12-07, the owner: an npc is given its `InteractionComponent` when it is made, so every
  body is alike and `Possess` moves nothing. Considered: on its first action, which leaves npcs as
  they are until one acts and keeps the move in `Possess`.
- 2026-12-07, the owner: a door that is no door of an air lock and has no switch keeps opening by
  being near it, for an npc as for the player, and is locked and unlocked from its menu. So
  only an operated door is chosen, and every run of the simulator on the default map stays as
  it is.
- 2026-12-07, the owner: opening a door on the way, as a step of following a path, is the air
  lock plan's (its milestone 3). This plan stops at an npc that is told to act.
- 2026-12-07: the check of an action is the world's, for every caller (milestone 1), so that the
  menu, an npc, and the simulator call the same thing, and the npc command is limited to `Open`
  and `Close` of an operated doorway. Taken as the simplest for the plans built on this one, by
  the owner's word of the same day to build what is simplest to build on. A table of what each
  kind of target offers (its label, whether it is offered, what it does) is
  the table of kinds ([interaction.md](../../docs/explanation/interaction.md)), which is done.
  Milestone 1 here changes what `Interact` checks, in one place of it.

- 2026-12-07, milestone 1: the cooldown is `world.Tuning.Body.InteractionCooldownMs`
  (`body.interaction_cooldown_ms`, 500), an `int64` of milliseconds like `InfectionMs`. The
  counting is `world.InteractionCooldownSystem`, run by `systems.Add` before the controllers
  (not after, as the other systems of the world are), so that `Interacting`, which it clears,
  lasts the update after `Interact` sets it, as it did when the client did both.
- 2026-12-07, milestone 1: `Interact` refuses a scientist with no `InteractionComponent`,
  chosen as the most conservative reading until milestone 2 gives every scientist one, since
  an actor with none has no cooldown to ask of. It sets `Interacting` and the cooldown only
  when the action succeeded, and not the cooldown on a body the component has left
  (`Possess`), as the client did.
- 2026-12-07, milestone 1: the tests of `controls` could not pass quite unchanged, since the
  system no longer counts the cooldown: they run it behind `world.InteractionCooldownSystem`
  (`newInteractionSystem`) and read the number from the tuning. The tests of the world that ask
  twice in a row clear the cooldown between (`rest`).

- 2026-12-07: `Possess` leaves each body its own component and clears the cooldown and
  `Interacting` of the body entered, and makes one for it if it has none. The body left keeps the
  cooldown that `Interact` set when it took control, which is half a second it would wait out
  as an npc, and the reach of that update is drawn on it and not on the body entered.

- 2026-12-07, milestone 3: the command is `npc.Tell(ctx, npc, target, action)` (`npc/work.go`, with
  the step that carries it out, beside `commands.go`). The order and its answer are `Work` on the
  `PathfindingComponent` (`WorkWalking`, then `WorkDone` or `WorkRefused`), where a test or whatever
  chooses for the npc reads it. `Tell` returns false for anything but `Open` and `Close` at a
  switch, and for a body with no pathfinding component. The npc walks as if sent to the mesh point
  nearest the thing (`ClosestPoint`), and asks `Interact` once the walk has ended and it is
  below `StandingSpeed`. A thing with no mesh point within `InteractionReach` is refused with no
  walk. An npc sent elsewhere (a new `Target`), or that falls, drops the order: the first as
  `WorkNone`, the second as `WorkRefused`. Most conservative choices, since the plan says no more.

## Open questions

None now.

## Discoveries

- 2026-12-07: a held door that the rules of an air lock refuse waits, and opens once they allow
  it (`door_opener_system.go`, which asks `mayOpen` of a held door). Found by reading the opener;
  what that means for an air lock is in the air lock plan.

- 2026-12-07, milestone 3: an npc that never comes to rest (one swept by a burst of air) holds
  `WorkWalking` until it does, as nothing times the order out. Left for what chooses the order.

## Where it went in docs

- [ ] `docs/explanation/interaction.md`: that the world checks an action, and that every
  scientist can work at things, where it says an npc cannot.
- [ ] `docs/explanation/navigation.md`: how an npc told to act at a thing walks to it and stops.
- [ ] `docs/explanation/world.md`: the cooldown, where it says whose job it is to count it.
