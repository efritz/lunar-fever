# Lore and districts with a difficulty curve: a base with a history, each place harder than the last

**A stub, written ahead at the owner's request (2026-12-16), and not started.** It is the idea and
its open questions, not a design. It is read against the code and rewritten before its first
milestone ([README.md](../README.md)).

For: the idea *Lore and districts with a difficulty curve* under *Ideas not yet placed* in
[goals.md](../goals.md), *stated* by the owner on 2026-12-16 from the early design document's
setting. It would go to the generated base (*The base is generated*), as what the base is generated
from.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A base has a history and is made of districts the player passes through in turn, each harder than
the last (more npcs, more watchers, less cover), ending at a place that is the end of the game. The
player reads the history in what they find (a name on a door, a log at a terminal), and sees the
difficulty rise as they move on. It is seen in the generator's output (the districts of a seed, in
order, with the numbers that make each harder) and in the simulator.

**Why:** the owner's setting for the game is a base with a past and a way through it, and today a
level is one map with no order. A curve is what makes a run a story and not a sandbox.

## Context

Read [goals.md](../goals.md) (*The base is generated*, *The tone is dread*) and
[world.md](../../docs/explanation/world.md) (Placing a level, The default level). Nothing generates a
base today: the 62x56 default base is one seed of a generator that does not exist, so this plan is a
property of that generator and cannot start before it.

**Where it fits a generated world.** The lore and the districts are the generator's input before any
tile is placed: a seed draws a history (what the base was for, what went wrong), and the history
names the districts and their order. Each district is a region of the map with a difficulty, which
the generator reads to place npcs (`Level.Npcs`), the number of watchers, and the doors that gate it.
The same seed gives the same history and the same order.

**Names and tone from the design document.** The owner's wording from the early design document,
kept unless the owner changes it; nothing here is invented.

- *Setting:* occupied Luna, 2155. In 2067 the rail and freight giant NR-Sikong founds Heritage, a
  helium-3 mining outpost of inflatable Kevlar tents in a mile-wide lava tube near the Marius Hills.
  By 2155 the "Heritage Hole" is a boomtown dozens of miles deep, with a pirate economy.
- *Districts:* named after Verne, Wells and Selene (the document says "and others"). They give a
  narrative progression and a difficulty curve toward an endgame.
- *Premise names:* the player is "the Fever", a "sentient virus simulator"; infected agents are
  "Fevered"; the first host is "Patient Zero"; the targets are every human and animal on the Moon.
- *Tone:* *The Thing* is the stated influence. The document's pages end in joke verse, so wit and
  dark humor sit beside the dread.

Heritage's district names and the tone are open to rename by the owner.

## Plan of work

1. **One history, three districts, in order.** Name the districts of the default base by hand (a
   data table, no generator yet), give each a difficulty number and a crew size read from it, and
   show them in the simulator's output with the number of npcs placed in each. Checked by a test of
   the table and a simulator scenario that lists them. The generator reads the same table later.

Open questions, for the owner and for the plan's first read of the code:

- Is a district a region of one map, or a map of its own that the player moves to (a lift, an air
  lock)? The first needs the room graph; the second needs a way to carry the player between levels.
- What is difficulty made of: the number of npcs, how watchful they are, how few places to hide,
  or all of them? Which of those the world's tuning can already vary. The drafts name these numbers
  of `world.Tuning` as the knobs a curve would turn, each kept there so that it can: `Answer.Reach`
  ([the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md)), `Call.Reach` and `Tell.Reach`
  ([suspicious-npcs-act.md](./suspicious-npcs-act.md)), and `Strangeness.DriftPerSecond`
  ([hosts-the-player-is-not-holding.md](./hosts-the-player-is-not-holding.md)). The rewrite lists
  them with the ones it adds.
- Where is the history told, and does the player have to find it, or does it only decide the map?
- What is the end: the last district, a room, a thing to do?

**Depends on:** the generated base (*The base is generated*, nothing built) and every npc having a
name and a look ([every-npc-has-a-name-and-a-look.md](./every-npc-has-a-name-and-a-look.md)), which
the history would name. It is not waiting on the alarm answer, but the harder districts are only
harder if the base answers ([the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md)).

## Validation

A test of the table and a simulator run that lists the districts in order and the npcs placed in each;
the mesh hashes and the `-random` runs do not change.

## Progress

- [ ] One history, three districts, in order.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

None yet.

## Discoveries

None yet.

## Where it went in docs

- [ ] `docs/explanation/world.md`: the districts, what they are made from, and how difficulty rises.
