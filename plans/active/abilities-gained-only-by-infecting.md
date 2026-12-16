# Abilities gained only by infecting: a skill the player has by taking the host who has it

**A stub, written ahead at the owner's request (2026-12-16), and not started.** It is the idea and
its open questions, not a design. It is read against the code and rewritten before its first
milestone ([README.md](../README.md)).

For: the idea *Abilities gained only by infecting* under *Ideas not yet placed* in
[goals.md](../goals.md), *stated* by the owner on 2026-12-16 from the early design document. It would
go to *Every npc has a name and a look*.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Some npcs have a skill (open a locked door, work a console, carry a heavy thing) that the player's
bodies do not have. The player cannot learn it, and gets it only by infecting an npc who has it, and
keeps it only while holding that body. So who to infect is a choice with a reason. It is seen in the
game (a menu that offers an action only to a body who has the skill) and in the simulator.

**Why:** it makes the crew's differences matter to the player and not only to the routines, and it
gives the identity of an npc something to carry beyond a name.

## Context

Read [world.md](../../docs/explanation/world.md) (the controlled body, Objects for the badge and the
keycard, Roles) and [interaction.md](../../docs/explanation/interaction.md) (what the radial menu offers
and to whom). Today what a body can do is read from what it carries and its role; there is no per-npc
skill, and the keycard and the badge already gate doors and terminals. The identity of a scientist is
planned in [every-npc-has-a-name-and-a-look.md](./every-npc-has-a-name-and-a-look.md), and that plan
says it is where persona attributes would be kept.

**Where it fits a generated world.** A skill is an attribute drawn with the identity, from the same
seed, so a generated crew has the same skills for the same seed and the generator needs to know only
which skills a role can have. A generator that wants a scene to be possible (a door only a technician
can open) gives the skill to the npc it places for it.

**Voice from the design document.** The owner's examples of an ability, kept unless the owner changes
them: "Poet", "Makes great coffee", "Can pilot XA7 aircraft". They show the voice: a skill may be a
joke, a hobby, or a real use, and wit and dark humor sit beside the dread ([goals.md](../goals.md),
*Names and tone from the design document*). Only some such abilities would be something the game
reads.

## Plan of work

1. **One skill on the identity.** One skill, on a few npcs, drawn with the crew's identities from its
   own source so that no name or look changes; one action of the radial menu that is offered only to a
   controlled body who has it. Checked by a test that the same seed gives the same holders, and one
   that the action is absent from a body without it and present after infecting a holder.

Open questions, for the owner and for the plan's first read of the code:

- Which skills, and are they the same as what a role carries (a keycard), or is a skill a thing of its
  own that the humans use too (*a thing is made for both sides*)?
- Is the skill kept after the player leaves the body, or lost with it?
- How does the player learn who has a skill: from the badge, a terminal, a conversation
  ([timed-conversation.md](./timed-conversation.md)), or the psych-profile cabinet
  ([a-psych-profile-cabinet.md](./a-psych-profile-cabinet.md))?
- Is it an ability the npc uses in its routine, so that watching it tells the player?

**Depends on:** every npc having a name and a look (the identity is where a skill is kept); *Npcs choose
their routine by persona*, which wants the same attributes. A skill is read by an action to be offered,
so it needs more fixtures to work at (*Ideas not yet placed*). It does not wait on the alarm answer
([the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md)).

## Validation

Tests of the draw and of the menu, and a simulator run that shows a holder opening what a non-holder
cannot. The mesh hashes and `-random` runs do not change.

## Progress

- [ ] One skill on the identity.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-16: **Decided by the owner**: abilities are kept, and random stats stay out. The names plan
  draws no attribute beyond a name and a look, and says so as "not drawn by this plan"; a skill is a
  field this plan adds to the identity through that plan's per-index source, so that no name or look
  changes. Random stats are under *Not wanted for now* in [goals.md](../goals.md#not-wanted-for-now).

## Discoveries

None yet.

## Where it went in docs

- [ ] `docs/explanation/world.md`: skills, where they are kept, and how the draw gives them.
- [ ] `docs/explanation/interaction.md`: an action offered only to a body with a skill.
