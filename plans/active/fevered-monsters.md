# Fevered monsters: bodies merged into a creature the player controls

**A stub, written ahead at the owner's request (2026-12-16), and not started.** It is the idea and
its open questions, not a design. It is read against the code and rewritten before its first
milestone ([README.md](../README.md)).

For: the idea *Fevered monsters* under *Ideas not yet placed* in [goals.md](../goals.md), *stated* by
the owner on 2026-12-16 from the early design document. It has no feature above to go to yet.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Several Fevered bodies can be merged into one creature that the player controls. The first is
Pandora: it does not move, gives off poison around it, and is best put by an air filter, so that the
player has a thing to place and the humans have a thing to answer. The player sees it in the game (a
large body that poisons a room) and in the simulator (the poison spread and the humans' answer to it).

**Why:** the design document's monsters are the fever's strong form, a reward for the group of bodies
and a way to take a room that stealth cannot. A creature that cannot move is a different kind of play
from a body that walks: it is a place made dangerous.

## Context

Read [world.md](../../docs/explanation/world.md) (what is in a level, the controlled body, rooms) and
[rooms.md](../../docs/explanation/rooms.md) (pressure, how a gas fills a room). The player controls one
body at a time and may hold more ([goals.md](../goals.md), *the group of bodies*); nothing merges
bodies, and a body gives off no poison today (a planter that puffs poison is under *Set pieces with a
state*).

**Where it fits a generated world.** A monster is not placed by the generator: the player makes it from
bodies, so the world only has to hold the room for it. What a generator provides is the places it is
good in, a room with a vent and an air filter, and the rooms are generated.

**Names from the design document.** The owner's wording from the early design document, kept unless
the owner changes it. The flesh monsters, named:

- **Tubeworm:** tunnels, eats humans, struggles in corridors, unarmored.
- **Pandora:** an immobile poison emitter, best placed by a base's air filter.
- **Tank:** armored and slow, kills one human at a time.
- **Bomb:** scales with the number of Fevered used.

Infected agents are "Fevered" and the player is "the Fever" (see
[lore-and-districts-with-a-difficulty-curve.md](./lore-and-districts-with-a-difficulty-curve.md)).

## Plan of work

1. **Pandora, placed by hand.** One entity that does not move, is controlled like a body (the player
   switches to it), and adds poison to the room it is in at a fixed rate, in the room's gas model;
   made in the simulator by a scenario and not yet by merging. Checked by a test that the room's
   poison rises and a scenario that shows the humans leave it. How bodies merge is a later milestone.

Open questions, for the owner and for the plan's first read of the code:

- How many bodies, and does merging cost the player their bodies (the win is scored by the share
  absorbed)?
- Does Pandora see, and can it infect, or is it only a gas source?
- What does an air filter do: stop the poison, clear a room, or only slow it? Is a filter a fixture to
  work at, which the humans use too (*a thing is made for both sides*)?
- Are there other monsters than Pandora, and does each need a body of its own to draw?

**Depends on:** rooms and gas, which are built; a poison that a fixture or a body can add to a room
(the planter under *Set pieces with a state*, not built); milestone 1 of
[hosts-the-player-is-not-holding.md](./hosts-the-player-is-not-holding.md), the switch between bodies,
whose `CanPossess` and `NextHost` accept only an infected, living scientist, so that switching to a
creature is a change to them; **an owner's call on the loss** (it counts infected humans today, and the
player would hold something that is not human: *How it is won and lost* in [goals.md](../goals.md),
open); and the humans fleeing poison (*The base answers*, which this makes a use of:
[the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md) is the first of those answers, and
this waits for more of them). Neither the poison source nor fleeing poison has a plan.

## Validation

A test of the room's poison with a monster in it, and a simulator scenario of the humans' reaction.
Nothing else changes: the mesh hashes and `-random` runs hold.

## Progress

- [ ] Pandora, placed by hand.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

None yet.

## Discoveries

None yet.

## Where it went in docs

- [ ] `docs/explanation/rooms.md`: a body that gives off poison, and what puts it out.
- [ ] `docs/explanation/world.md`: the monster, and how it is controlled.
