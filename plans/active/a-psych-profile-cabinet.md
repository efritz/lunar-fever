# A psych-profile cabinet: a file that says what the base's npcs are, if read unseen

**A stub, written ahead at the owner's request (2026-12-16), and not started.** It is the idea and
its open questions, not a design. It is read against the code and rewritten before its first
milestone ([README.md](../README.md)).

For: the idea *A psych-profile cabinet* under *Ideas not yet placed* in [goals.md](../goals.md),
*stated* by the owner on 2026-12-16 from the early design document. It would go to the badge and the terminal that say a role (built).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A cabinet in a medical bay holds a file on each npc of the base, and a player who reads it, at the
cost of being at it for a while and unseen, learns what each npc is: its name, its role, and the
traits that the game reads (how easily it turns wary, what it does in its routine). So a player can
plan a base before they walk in. It is seen in the game (a screen of profiles) and in the simulator
(the time spent at the cabinet, and what a watcher does about it).

**Why:** the design document has the player learn the crew from a file kept by the base. It is the
reading half of what the badge and the terminal do: they say a role, and a
cabinet says a person.

## Context

Read [interaction.md](../../docs/explanation/interaction.md) (things to work at, which a host works from
the radial menu) and [world.md](../../docs/explanation/world.md) (the terminal that lists roles, Objects,
suspicion: being seen at a thing is a signal). A cabinet is a fixture with a state, in the family of
the receiving locker and the terminal, which are built; a medical bay is not a room anything places
yet (a medbay bed is under *Set pieces with a state*).

**Where it fits a generated world.** The file is made from the crew, so it reads whatever the generator
placed: the identities of the level, drawn from the seed ([every-npc-has-a-name-and-a-look.md](./every-npc-has-a-name-and-a-look.md)).
A generator places one cabinet in a room of the kind that holds it (a medical bay) and the file is
filled in from the level's npcs. It needs no new data of its own beyond what an npc already has.

**Name from the design document.** The owner's wording, kept unless the owner changes it: the
profiles are "psych profiles", kept in a cabinet in a medical bay. The Communal, General and Personal
trust tiers of the same document are history only: suspicion replaced them ([goals.md](../goals.md),
*Suspicion is the model, and Trust is not*).

## Plan of work

1. **A cabinet that lists the crew.** A fixture, placed by hand in a room of the test map, that is
   worked at for a fixed time from the radial menu and then opens a screen listing the name and role of
   each npc. While it is worked at, the controlled body is at a thing (a signal, as the terminal is).
   Checked by a test that the list is the level's npcs in a stable order, and that the screen opens
   only after the time.

Open questions, for the owner and for the plan's first read of the code:

- What is in a profile beyond a name and a role, and does each field map to something the game reads,
  so that it never lies? (Random stats are not wanted: the owner, 2026-12-16, under *Not wanted for
  now* in [goals.md](../goals.md#not-wanted-for-now). Abilities are kept, and they and the persona add
  fields to the identity, each when something reads it; the names plan draws none beyond a name and a
  look: [every-npc-has-a-name-and-a-look.md](./every-npc-has-a-name-and-a-look.md).)
- Which source tells the player what: the menu, `what`, and the badge (a name and a role), this
  cabinet (a person), and a talk ([timed-conversation.md](./timed-conversation.md): role, habits, what
  is carried)? Decided at the first rewrite of whichever of this and the talk comes first, so that the
  two do not say the same thing.
- Is the cabinet locked (a keycard), and is reading it an act the humans notice, a signal of suspicion
  or something that an npc finds the next day?
- Does the file cover the whole base or one district, and can it be incomplete?
- Is there a copy that the humans use (*a thing is made for both sides*), such as the base reading it
  to place who should answer an alarm?

**Depends on:** every npc having a name and a look (a file needs names); the terminal, which is the nearest built thing; a medical bay (not built); and, if reading it is
noticed, the base answering to what it sees ([the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md)).
It would be fuller once *Abilities gained only by infecting*
([abilities-gained-only-by-infecting.md](./abilities-gained-only-by-infecting.md)) give a profile
something to say.

## Validation

A test of the list and of the time it takes, and a simulator scenario of a scripted body at the
cabinet. The mesh hashes and `-random` runs do not change: nothing reads the cabinet but the player.

## Progress

- [ ] A cabinet that lists the crew.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

None yet.

## Discoveries

None yet.

## Where it went in docs

- [ ] `docs/explanation/interaction.md`: the cabinet as a thing to work at.
- [ ] `docs/explanation/world.md`: what a profile holds and where it is read from.
