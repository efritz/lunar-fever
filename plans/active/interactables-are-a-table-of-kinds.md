# Interactables are a table of kinds: one entry for each thing a scientist works at

For: the item of [debt.md](../debt.md#mechanics) on how the kinds of interactable are written.

**This plan blocks**, until milestone 1 is done:
[npcs-work-at-things.md](./npcs-work-at-things.md) milestone 1;
[air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md) milestones 1, 2, 4, and 5;
[items-and-fixtures-fleshed-out.md](./items-and-fixtures-fleshed-out.md) milestones 3 and 4; and
the space suits of [goals.md](../goals.md#space-suits). Each of them adds a kind or a choice, or
changes what a choice checks, in the same three chains of one file, and worked on at once they
would each edit those chains. This plan waits for nothing.

This plan is a draft, and not started. It is read against the code again before milestone 1.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Each kind of thing a scientist can work at is one entry of one table: how one is found in reach
and where it stands among things as near, what it offers, whether each choice can be done by
the one who asks, and what each does. Adding a kind, or a choice to one, is adding or changing
its entry and nothing else, so the plans built on this one each touch their own entry. Nothing a
player or an npc can do changes: every test of the interactables, the menu, and the controls
holds as it is.

## Context

Read against the code on 2026-12-07.

- `internal/game/world/interactable.go` holds the seven kinds (`InteractableKind`: a doorway,
  the rover, a breach, an object, a fallen scientist, an infected scientist, a switch) in three
  chains, one case of each kind in each:
  - `InteractableInReach` looks for the nearest of each kind in a loop of its own, each loop
    taking a thing only where it is nearer than the nearest so far, and returns whatever was
    found last. So the order of the loops is the order of ties: a door, then a switch, a
    breach, an object, a fallen scientist, the rover, and an infected scientist, which is taken
    only where it is nearer than all the rest
    ([interaction.md](../../docs/explanation/interaction.md)).
  - `AppendChoices` returns what each kind offers, an `if` for each.
  - `Interact` runs `Choices` again and switches on the action, with a case for the rover's
    `Open` and `Close`, which find the switch near the rover.
- `Interactable` has a field for each kind (`Door`, `Rover`, `Breach`, `Object`, `Fallen`,
  `Infected`, `Switch`), and `Same` compares all of them, so a new kind is a new field and a
  longer `Same`.
- The client names no kind: `client.Reach` asks `InteractableFor`, the interaction system asks
  `InteractableInReachOf`, `AppendChoices`, and `Interact`, and the menu draws a ring of any
  number of choices (`internal/game/client/reach.go`,
  `internal/game/client/controls/interaction_system.go`). Kinds are named by tests:
  `interactable_test.go`, `switch_test.go`, `charge_test.go`, `seal_test.go`, `rover_test.go`,
  `take_control_test.go`, `inventory_test.go` in `internal/game/world`, and
  `systems_test.go`, `control_systems_test.go`, `switch_test.go` in
  `internal/game/client/controls`.
- **What is coming, and why it is first.** The plans this one blocks bring, at the same time: a
  check in `Interact` of who asks (the npc plan); a door of an air lock with a ring of five,
  `Open` greyed by the rules, a first place whose action follows the pressure, and `Override`
  for one who carries a keycard (the air lock plan); a sample case that offers `Take` and not
  `Arm`, a receiving locker, and a terminal (the items plan); a suit to put on and a rack (the
  suits): five kinds or changes of kind at once.
- The world is deterministic and runs without a window ([AGENTS.md](../../AGENTS.md)): the table
  is a value of package `world`, not state in a package variable that changes
  (`package_state` linter), and the order of its entries is the order of ties.
- Read [interaction.md](../../docs/explanation/interaction.md) and
  [world.md](../../docs/explanation/world.md#objects).

## Plan of work

1. **A kind is an entry of the table.** An entry has: what it finds in reach of a point and how
   far that is, measured as the kind measures it today; the choices it offers a scientist, in
   their places on its ring; and what each of its actions does. Its place in the table is its
   place in the order of ties. `InteractableInReach`, `AppendChoices`, and `Interact` become a
   loop over the table and nothing else, and `Interactable` names its thing by its kind and one
   value (an entity, an edge, or a tile) in place of a field for each kind, which `Same`
   compares. The rover's `Open` and `Close` stay the rover's entry's. Asking allocates nothing,
   as `AppendChoices` does not today. Checked by every test named under Context, unchanged but
   where one builds an `Interactable` by hand, and by `./scripts/check.sh`; the simulator prints
   what it printed.
2. **A kind's ring keeps its length.** A test over the table holds that each kind offers the same
   number of choices whatever its state and whoever asks, which is the menu's rule that a choice
   keeps its place. What a place holds may follow the state, which the air lock plan uses for the
   first place of an air lock door (`Open`, `Pressurize`, or `Depressurize`); the test holds the
   length and not the action, and says so.
3. **Bring the documentation up to date.** `interaction.md` (what an `Interactable` is, how one
   is found, the order of ties, and how to add something to work at or an action, which becomes
   adding or changing an entry), and the comments of `interactable.go`. Search `docs`, the
   skills, `AGENTS.md`, and the comments of the code for `InteractableInReach`, `AppendChoices`,
   `Same`, and the fields of `Interactable`. The line of [debt.md](../debt.md#mechanics) that
   links this plan is deleted.

## Validation

- `./scripts/check.sh` passes.
- The tests named under Context pass, changed only where one builds an `Interactable` by hand.
- In the game: the menu of a door, a hole, a charge, a fallen scientist, the rover (on foot and
  from the seat), an infected scientist, and a switch offers what it did, in the same places,
  and does what it did.
- `cmd/simulate` prints what it printed: nothing in it works at anything.

## Progress

- [x] 2026-12-07: A kind is an entry of the table.
- [ ] A kind's ring keeps its length.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07, the owner: this is a plan, and comes before the plans that add kinds and choices,
  so that they can be worked on at once.
- 2026-12-07: the table changes how the kinds are written and nothing they do. What `Interact`
  checks of who asks is the npc plan's milestone 1, which comes after this and changes one
  place of the table in place of seven cases.

## Discoveries

- 2026-12-07: the order of ties is the order of the loops of `InteractableInReach`, which puts
  the switch after a door and before a breach; its comment and
  [interaction.md](../../docs/explanation/interaction.md) give the order without the switch.
  Found by reading the function; the test of milestone 1 holds the order the code has.

- 2026-12-07, milestone 1: `Interactable` is `Kind`, `Position`, and one of `Entity`, `Edge`,
  `Tile`, all comparable, so `Same` stays four comparisons. A switch is named by its `Tile`
  and its door is found from `ctx.switches` (`switchOn`) when asked. An entry is `find`,
  `choices`, and `act` functions in `interactableKinds`, an array only read (`package_state`
  allows that); each `find` takes the distance to beat and returns its own, so the reach
  number stays one local `InteractionReach` in `InteractableInReach`. `Interact` still checks
  the choice is enabled, then calls the entry's `act`. Tests that read `target.Door`,
  `.Fallen`, `.Infected`, `.Object`, or `.Rover`, or build one by hand, now use the new fields.
- 2026-12-07, milestone 1: the one behavior difference is when the nearest door has no
  doorway, which cannot happen for a made door: the old code returned nothing, and a kind
  that is found farther away now is not hidden by it.

## Where it went in docs

- [ ] `docs/explanation/interaction.md`: what an interactable is, the table of kinds, the order of
  ties, and how to add something to work at or an action.
