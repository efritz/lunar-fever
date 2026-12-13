# Suspicion makes infecting harder: a watcher keeps out of reach

For: the feature "Suspicion makes infecting harder" in [goals.md](../goals.md). The owner asked
for it to be specced (2026-12-09), after the suspicion MVP
([world.md](../../docs/explanation/world.md#suspicion)).

**This is in progress** ([README.md](../README.md#what-gets-a-plan)): milestones 1 and 3 and the alarm
row of milestone 2 are built. It names code as it is on `main` on 2026-12-12.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A scientist who is watching the player's body (suspicion at `WatchAt` or more) will not be
infected by standing still while it happens: it steps back out of `InfectionReach` of the body
it suspects, so that the `Tuning.Body.InfectionMs` of an infection kept in reach are not had.
A player who wants it must come from where it does not see (behind it, or out of its sight
reach), or wait until it calms (it falls to `CalmAt`) and goes on. Backing away is the first of
what a watcher does to **avoid or thwart** the infected; more are rows of the same kind. Below
the watch, a suspicious npc (wary) **reacts**: it runs, calls for help, or sounds an alarm, each a
row tagged as a reaction. A player sees this in the game as a watcher that backs away when they
close in and a wary npc that does something about what it saw, and a tester sees it in the
simulator as an infection scenario that does not complete against a watcher and does against a
calm npc.

Anyone kept within reach for `Tuning.Body.InfectionMs` is infected, suspicious or not: the cost
is in getting there and staying there, not a refusal or a slower infection.

Today it is the other way about: a watcher stands where it is
([navigation.md](../../docs/explanation/navigation.md)), which makes it *easier* to infect than
a scientist that walks off. This plan removes that.

## Context

- `internal/game/world/infection_system.go`: `StartInfection` begins an infection and
  `infectionSystem.Process` carries it on while `infectable` holds (reach `InfectionReach`, a
  tile and a half, with nothing between). A target that goes out of reach is let go and the time
  is lost. `CanStartInfection` is marked as where a friction goes.
- `internal/game/world/suspicion_system.go`: `Watching` is set on the `SuspicionComponent` at
  `WatchAt` and cleared at `CalmAt`. `internal/game/world/npc/watch.go` is what a watching npc
  does: it stands, turns to the subject, and its order waits. `npc.movement_system.go` calls it
  before it follows a path.
- The infecting signal already raises suspicion in every witness but the target (`isInfecting`,
  `isInfectionTarget`), and a watcher makes the npcs that see it wary by spread. So "an npc that
  has seen an infected body in the act tells those near it", the second MVP of the goal, is the
  existing signal plus the existing spread, and is not built again here; what it leaves open is
  [the open questions](#open-questions-for-the-owner).
- Read [world.md](../../docs/explanation/world.md#suspicion) and
  [infecting a scientist](../../docs/explanation/world.md#infecting-a-scientist) first.

## Plan of work

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so
the commit that finishes a milestone also changes every page of `docs` that the milestone
makes untrue.

1. **A watcher backs away.** In `npc/watch.go`, a watching npc whose subject is within
   `Tuning.Suspicion.KeepAway` (`InfectionReach` plus a margin: two tiles) steps away from it at
   `Tuning.Suspicion.BackAwayFactor` (0.75 of a walk), and keeps facing it. It weighs a fan of ways
   (`backAwayDirection`, along each as far as `BackAwayProbe` times four) and takes the one that
   leaves it furthest from the body, so that it backs straight away in the open, goes along a
   wall or out of a corner, and is cornered only at the end of a dead end. It is a velocity
   written to the body, as the npc movement system writes one for a walk, not a path: it is
   stopped by walls as any body is, and it does leave a room by an open doorway, which is kept as
   good (see Discoveries). At or beyond `KeepAway` it stands as it does today.
   The npc keeps its order (`Target`), which waits, as it does now. Checks: a test of the world
   that a watcher at 1 tile is farther after a second, that one at 3 tiles does not move, that
   one with its back to a wall settles against it, and that a calm npc does not move; the
   simulator's `walks`, `runs`, `charge`, and `hidden` scenarios do not change in suspicion,
   and `looks-away` and the witness scenarios are compared by hand, since a watcher now moves.
2. **A suspicious npc reacts.** A table of **reactions**, in the way `signals` is a table of
   what raises suspicion: each row has a name, the level it is taken at (from `WaryAt`), a test of
   whether this npc takes it now, and what it does. An npc takes at most one reaction for each time
   it becomes wary, and a reaction is announced (`NpcReacted`, with the row) so that the client and
   a later row can answer it. The rows, each tagged as a reaction so that nothing else is built as
   one:
   - **Run**: the npc walks off from the body at a run, which is the running signal to every npc
     that sees it, so a running human makes others suspicious as a running host does.
   - **Call for help**: the npcs within a call's reach, seen or not, are raised as by spread, which
     is spread that is heard and not seen.
   - **Sound an alarm**: the npc goes to the nearest alarm point and raises the alarm, which "The
     base answers" turns into what the base does; here it is the walk and the event alone.
   The alarm is built (the owner, 2026-12-11), and is the one row of `reactions` in
   `npc/reaction.go`; run and call for help are not built, and stay listed here until each is
   built or struck. Checks: for the row built, a test that a wary npc
   takes it once and a calm one does not, a scenario of `-suspicion` that shows it, and the
   `-random` and `-crowd` runs do not change (nobody is suspicious with no player).
3. **A watcher is not infected where it stands.** No change to `StartInfection`, and none was
   made: an npc that backs at 0.75 of a walk is out of reach of a body that walks at it, and so the
   infection is let go by the rule that exists. It is shown by the simulator: `simulation/suspicion.go` has the scenarios
   `suspicion-beside-calm` (a carrier beside a calm npc infects it), `suspicion-beside-watcher`
   (beside a watcher it does not) and `suspicion-beside-cornered` (beside a watcher at the end of a
   dead end it does: it is cornered; with its back to a wall alone it steps along it), so that the
   cost is shown to be one a player can pay. Checks: those three scenarios and their lines in the
   output.
4. **The player can tell why.** The ring already says a watcher is there. What the player needs is
   that the backing is read as caution and not as a bug: the npc faces the body while it backs
   (milestone 1) and the walk is slower than the player's. Played once with no console: can the
   player say why the npc would not be infected, and what to do? The first answer they cannot give
   is the cue to fix before the next row is built. Fix what the playtest shows; draw nothing new
   until it does.
5. **Bring the documentation up to date.** Read every page named under *Where it went in docs*,
   and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work
   touched, and make each say what is now true and nothing of what was or will be. Delete the
   debt lines this fixes: the watcher that "makes it easier to infect" in the suspicion section
   of [debt.md](../debt.md), and the infecting row that names `CanStartInfection` as the place
   to add a friction.

## Validation

- `./scripts/check.sh` passes at every milestone, and `./scripts/harness-lint.sh --check plans`
  passes for this plan.
- **The simulator.** `./scripts/go.sh run ./cmd/simulate -suspicion` prints the alarm scenario
  of milestone 2, the three scenarios of milestone 3, and the lines of the others as they were. `-infect` prints what it did (no
  npc there is suspicious, since they have no player to watch). Run twice, the same lines.
- **In the game** (`./scripts/run.sh`, backtick, `on cheats`): `suspect 1000` on an npc and
  walk at it: it backs away facing you. `suspect 0` and it stands to be infected.
- **What must not change**: the mesh hashes, the `-random` and `-crowd` runs (nobody is
  suspicious with no player), and the frame time of a calm base: the new work is for a watcher
  only, which is none in a calm base.

## Open questions for the owner

1. **The second half of the row** ("an npc that has seen an infected body in the act tells those
   near it", and one that turns on a host it knows is infected). *Recommended:* the first is
   the existing signal and spread, so strike that sentence from the row when this plan finishes
   and say so in the commit; the second needs a set of known hosts on the observer and a
   reason for an npc to act on one, which is "The base answers" and "An infected host left alone
   grows strange", and stays a line of goals.
2. **What else does a watcher do to thwart the infected?** Backing away is the first. Others are
   rows of the same kind, for after the playtest: shut a door between itself and the body, keep a
   fixture between them, or stand where another npc sees it. *Recommended:* none until the
   playtest of milestone 4 says backing away is not enough.

## Progress

- [x] 2026-12-10: A watcher backs away.
- [x] 2026-12-11: A suspicious npc reacts: the alarm row. Running and calling for help are rows still to build.
- [x] 2026-12-12: A watcher is not infected where it stands, and a cornered one is.
- [ ] The player can tell why.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

What was decided that the plan did not already say, and why, newest last.

- 2026-12-09: **The friction is in the npc's movement and not in `CanStartInfection`.** A
  refusal to begin would tell the player no and say nothing about the world; a watcher that
  steps back is a fact the player can see and play around. The rule that lets a target go when
  it leaves reach already exists.
- 2026-12-10: **A suspicious npc reacts, and a watcher acts to avoid or thwart the infected.**
  Decided by the owner, over an infection that is slower against a watcher. Backing away is the
  watcher's first act (milestone 1). Running, calling for help, and sounding an alarm are
  reactions, tagged so in a table of their own (milestone 2), and not left to "The base answers",
  which builds on the alarm.
- 2026-12-10: **The speed of backing is a fraction of a walk (`BackAwayFactor`), not a speed.** A
  body steered along a direction settles below the speed it is steered at, since the physics damps
  it, so a fraction of the walk is what says "slower than the player" whatever the damping is.
- 2026-12-10: **Anyone within reach for long enough is infected.** Decided by the owner. There is no
  refusal and no multiple of `InfectionMs` for a suspicious npc, so a cornered watcher is infected,
  and a player who means to take one who will not come near needs a way to hold it there: a way to
  strike or knock out a human, which is a feature of its own in [goals.md](../goals.md) and not
  built here.
- 2026-12-11: **How fast it backs, and how far, is as recommended: `KeepAway` two tiles and
  `BackAwayFactor` 0.75 of a walk**, so that a player who walks at a watcher gains on it, and one
  who runs is seen to (the first signal) and so watched by others. Both are numbers of
  `Tuning.Suspicion`, set from the console. The owner has played it: "very obvious, and works great"
  (2026-12-11).

## Discoveries

What turned out to be true of the code that the plan did not expect, with what showed it.

- 2026-12-10: Backing away changes no scenario of `-suspicion` or `-infect`: their output is
  byte-identical before and after. The nearest an npc of `-suspicion` comes to the carrier is two
  tiles, which is `KeepAway` and not within it, so the scenarios of milestone 3 are what show it.
- 2026-12-10: A velocity cannot keep a watcher in its room, as milestone 1 said it would: it backs
  through an open doorway as any body walks through one. The owner, having played it: that is
  good, since it lets a player drive a watcher into an air lock, so it is kept.
- 2026-12-11: **The alarm is the first reaction**, chosen by the owner: an npc knows where the
  nearest alarm of the base is and walks to it. The nearest is the shortest walk, through the doors
  it may go through, and not the nearest in a line.
- 2026-12-11: **Only an npc wary of what it saw itself reacts.** Spread makes the npcs near a watcher
  wary, and if each ran for the alarm one sighting would empty a room. A wary npc is roused once
  from calm (`Wary`, until its level is nothing), so it reacts once for each time it is roused.
- 2026-12-11: Backing straight away let a player pin a watcher against a wall or in a corner that it
  could have stepped out of (the owner, playing it). It now weighs a fan of ways and takes the one
  that leaves it furthest from the body (`backAwayDirection`), and is cornered only at the end of a
  dead end.
- 2026-12-12: **The backing away gives the three outcomes of milestone 3 with no change to the code.**
  `-suspicion` shows it: beside the carrier, a calm npc is infected at 3000ms; a watcher backs 70 units
  into the open room, the infection is let go, and nobody is infected; and a watcher at the end of the
  closet, a dead end a tile wide with the carrier at its mouth, backs to the wall and is infected at
  3000ms, as soon as a calm one. The pocket above the wall stub of room A is not a dead end for this:
  it is two tiles deep, and the watcher slips round the carrier and out of it. To start a watcher, an
  actor of a scenario takes a starting level (`Actor.Suspicion`, `Scenario.Suspicion`).

## Where it went in docs

- [ ] `docs/explanation/world.md`: what a watcher does is in the suspicion section; what it now
  means for infecting a scientist is not, and the infecting section still names `CanStartInfection`
  as the place for a friction.
- [x] `docs/explanation/navigation.md`: a watching npc backs out of `KeepAway`.
- [x] `docs/reference/events-and-topics.md`: the `NpcWary`, `NpcReacted`, and `AlarmRaised` topics.
- [x] `docs/reference/scripts-and-commands.md`: the new scenarios of `-suspicion`.
