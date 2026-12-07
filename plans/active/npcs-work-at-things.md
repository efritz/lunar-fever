# Npcs work at things: an npc can do what the radial menu offers the player

For: the feature "Npcs can work at things" in [goals.md](../goals.md). The owner asked for it,
2026-12-06, as a prerequisite of
[air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md).

**This plan blocks [air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md).** That
plan makes the doors of an air lock open only by hand, and an npc that cannot work at anything
would stop at the first one for good. Nothing of milestones 1 to 4 of that plan may land
until this plan has given an npc a way to open and close a door by choosing it, because each
milestone leaves `air-lock-both-ways` and the other air lock scenarios passing.

This plan is a draft: the owner will add detail before it is started, and the sections below
hold what is known now and what is not.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

An npc can do what the player does from the radial menu, by choosing an action on a thing in
its reach, and the world applies it by the same rules as for the player. First of all it can
`Open` and `Close` a door, which is what the air lock plan needs; that it can do the rest of
what a menu offers (lock a door, seal a hole, loot, enter the rover) is open, below. It is seen
in the simulator, where an npc is made to choose an action and the world does it or refuses it
as it would for the player, and in tests of the world.

What this does not do: npcs do not decide to use anything of their own accord. Choosing which
action to take and when (to flee poison, to keep it out with an air lock, to seal a breach) is
"Npcs react to the fever", which is not wanted yet ([goals.md](../goals.md#not-wanted-for-now)).

## Context

To be read and filled in when the plan starts. What is known today:

- Only an entity with an `InteractionComponent` can interact, and only the body the player is
  has one: it moves to the body the player switches into. An npc cannot work at anything
  ([interaction.md](../../docs/explanation/interaction.md)).
- `internal/game/world/interaction_component.go`: `CanInteract` holds that a scientist is
  alive, slower than `StandingSpeed`, and over its `CooldownTimer`. The interaction document
  says the cooldown is counted down by the client's system and not by the world, so a world
  with no client (the simulator) never counts it down, and that whatever lets an npc interact
  has to move the count into the world first.
- `internal/game/world/interactable.go`: `Choices` offers each kind of thing its actions and
  whether they are enabled, and `Interact` does one. These are asked of a scientist and a
  target, not of the player, which may mean much of this is already usable for an npc.
- `internal/game/world/npc` moves the npcs (`movement_system.go`, `behavior.go`,
  `commands.go`). Nothing in it knows of interactions or of air locks
  ([rooms.md](../../docs/explanation/rooms.md#air-locks)).
- `internal/game/world/door_opener_system.go` opens a door for any scientist who is near it
  and shuts it behind them; the air lock plan changes that for the doors of an air lock.
- The world is deterministic and runs without a window
  ([AGENTS.md](../../AGENTS.md)): whatever an npc chooses must be a result of the world's state
  and its own seeded random source, and live under `internal/game/world`.
- Read [interaction.md](../../docs/explanation/interaction.md),
  [world.md](../../docs/explanation/world.md), and
  [navigation.md](../../docs/explanation/navigation.md#decisions).

## Plan of work

To be written. The milestones the owner has in mind so far, in order, each to be made a
paragraph that says what is changed and where, and how it is checked:

1. **Give an npc an `InteractionComponent`, and count its cooldown in the world.** Which
   npcs, and when (all of them from creation, or on the first action), is open.
2. **A way for an npc to ask for an action on a thing.** A command or a field of its state
   that `npc` movement reads, and the world does through `Interact`. `Open` and `Close` of a
   door first, once the air lock plan has added them as actions.
3. **The npc stands to work, and reaches the thing.** `CanInteract` wants a standing body in
   reach, so the npc has to stop at the door before it chooses.
4. **Bring the documentation up to date.** Read every page named under *Where it went in
   docs*, and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what
   this work touched, and make each say what is now true and nothing of what was or will be.

## Validation

To be written. At least: a test of the world in which an npc is made to choose an action on a
door and the world does it, and refuses it when the rules refuse it; `./scripts/check.sh`
passes; and the simulator's `-random`, `-crowd`, `-breach`, and fixed scenarios print what
they printed before, since no npc chooses anything until the air lock plan asks one to.

## Progress

- [ ] An npc has an `InteractionComponent` and its cooldown is counted in the world.
- [ ] An npc can ask for an action on a thing, and the world does it.
- [ ] An npc stands in reach of a thing before it chooses.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-06: npcs are given the ability to work at things, ahead of the air lock doors being
  operated by hand. The air lock plan had considered keeping the old proximity opening for
  every scientist but the player's body, which changes nothing in npc movement but leaves
  the player doing work that npcs do not. The owner chose to build the ability first.

## Open questions

- (2026-12-07, from two outside reviews.) Should the operation be asked of an actor by name,
  `Open` this door as this scientist, with reach, cooldown, and the air lock rules checked when
  the world applies it, so that the radial menu, the npc, and the simulator all call the same
  thing, and `Interact`'s switch on the kind of target becomes a table of what each kind offers
  (label, whether it is offered, what it does)? A test that two actors see the same `Open`,
  and the second gets a sensible answer when the first has already changed the door, would hold
  it. Generalize past doors when a second kind of target shows what repeats. Wanted by
  [the humans answer](../goals.md#the-humans-answer), which has npcs choose for themselves.
- Does an npc need an `InteractionComponent` of its own, or can `Choices` and `Interact`
  be used for an npc without one?
- How far does the ability go on this plan: doors only, or every thing a menu offers? The
  rest is not needed by the air lock plan.
- Where does the npc decide to open and close an air lock door: in `npc` movement, as a step
  of following its path, or in a system of its own? That is the air lock plan's milestone 5
  today, and may move here.
- Do the other doors keep being opened by being near them for an npc, or does an npc open
  every door by choosing it? The latter changes every run of the simulator.
- Does it hold the doors an npc has opened until it is through (the air lock plan's `Held`)
  or close them behind it?

## Discoveries

None yet.

## Where it went in docs

- [ ] `docs/explanation/interaction.md`: that an npc can work at things, and how, where it says
  an npc cannot.
- [ ] `docs/explanation/navigation.md`: how an npc stops at and works at a thing on its way.
- [ ] `docs/explanation/world.md`: the cooldown, where it says whose job it is to count it.
