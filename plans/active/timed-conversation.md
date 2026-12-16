# Timed conversation: small talk that tells the player who an npc is, at a price

**A stub, written ahead at the owner's request (2026-12-16), and not started.** It is the idea and
its open questions, not a design. It is read against the code and rewritten before its first
milestone ([README.md](../README.md)).

For: the idea *Timed conversation* under *Ideas not yet placed* in [goals.md](../goals.md), *stated* by
the owner on 2026-12-16 from the early design document. It would go to the badge and the terminal that say a role (built).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

The player can talk to an npc from the radial menu. The talk is timed: it runs for a few seconds,
during which the npc says things that tell the player what it is (its role, its habits, what it
carries), and the longer it lasts the warier the npc grows of the player. So learning about a host
without infecting it costs suspicion, and the player chooses how much to ask. It is seen in the game
(a line of talk at a time) and in the simulator (the suspicion at the end of a talk).

**Why:** the player today reads a host only by watching it and by what it carries. A conversation is
the third way, and it gives the dread of the setting a verb: to speak to someone you will betray.

## Context

Read [world.md](../../docs/explanation/world.md#suspicion) (suspicion is a level on each npc, which rises
by signals of the controlled body) and [interaction.md](../../docs/explanation/interaction.md) (things
to work at, the radial menu). A talk is a new thing to work at on an npc, and a new signal of the
subject beside running and the others.

**Where it fits a generated world.** What an npc says is read from what it is, so it needs nothing of
the map: a generated npc has a role, a name and a look, and the talk is made from those. The generator
only has to give each npc an identity to speak from.

## Plan of work

1. **One talk, one line, one rise.** A radial-menu action on an npc that opens a talk of fixed length,
   in which the npc says its role in a line over its head, and in which a signal (`talking`, at a
   chosen rate) raises the npc's suspicion of the player for as long as it lasts. Checked by a test
   that the level after a talk is the rate times its length and that an interrupted talk stops the rise.

Open questions, for the owner and for the plan's first read of the code:

- Is the talk a menu of questions, or a single timed exchange that the player only chooses to stay
  in? What does "timed" bind: the player's patience, the npc's, or a clock on the screen?
- Does an npc lie, and does what it says depend on how suspicious it is?
- Does it make the others wary if they hear it, or only the npc it is with?
- Does it need the npc to be calm, or can a wary one be talked to?
- `talking` raises only the npc talked to, which a row of the signal table cannot say today (every row
  raises each npc that sees the subject): it needs a row whose `exempt` (`suspicion_system.go`) leaves
  out every observer but the npc talked to.
- Which source tells the player what: the menu, `what`, and the badge (a name and a role), the
  psych-profile cabinet ([a-psych-profile-cabinet.md](./a-psych-profile-cabinet.md): a person), and a
  talk (role, habits, what is carried)? Decided at the first rewrite of whichever of the two comes
  first, so that they do not say the same thing.

**Depends on:** every npc having a name and a look
([every-npc-has-a-name-and-a-look.md](./every-npc-has-a-name-and-a-look.md)), which the talk speaks
from; the badge and the terminal that already say a role ([world.md](../../docs/explanation/world.md#what-is-in-it), [interaction.md](../../docs/explanation/interaction.md));
the suspicion model, which is built. If the answer to a wary npc is an alarm that someone walks to,
the talk raises it in the same way ([the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md)).

## Validation

A test of the suspicion after a talk, and a simulator scenario with a scripted talk. The mesh hashes
and `-random` runs do not change, since no talk happens unless it is started.

## Progress

- [ ] One talk, one line, one rise.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

None yet.

## Discoveries

None yet.

## Where it went in docs

- [ ] `docs/explanation/interaction.md`: the talk as a thing to work at.
- [ ] `docs/explanation/world.md`: the signal in Suspicion.
