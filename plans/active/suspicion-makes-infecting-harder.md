# Suspicion makes infecting harder: a watcher keeps out of reach

For: the feature "Suspicion makes infecting harder" in [goals.md](../goals.md). The owner asked
for it to be specced (2026-12-09), after the suspicion MVP
([world.md](../../docs/explanation/world.md#suspicion)).

**This is a draft, written ahead** ([README.md](../README.md#what-gets-a-plan)). It names code
as it is on `main` on 2026-12-09, and is read against the code again before its first
milestone.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A scientist who is watching the player's body (suspicion at `WatchAt` or more) will not be
infected by standing still while it happens: it steps back out of `InfectionReach` of the body
it suspects, so that the `Tuning.Body.InfectionMs` of an infection kept in reach are not had.
A player who wants it must come from where it does not see (behind it, or out of its sight
reach), or wait until it calms (it falls to `CalmAt`) and goes on. A suspicious npc that is not
yet watching (wary) does not walk up to the body either: it goes around it on its way. A player
sees this in the game as a watcher that backs away when they close in and wary npcs that give
them a wide berth, and a tester sees it in the simulator as an infection scenario that does not
complete against a watcher and does against a calm npc.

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
   `Tuning.Suspicion.KeepAway` (a new number, `InfectionReach` plus a margin: two tiles) steps
   away from it, along the line from the subject through the npc, at `Tuning.Suspicion.BackAwaySpeed`,
   and keeps facing it. It is a velocity written to the body, as the npc movement system writes
   one for a walk, not a path: it is stopped by walls as any body is, and it does not leave a
   room by way of a door it was not told to. At or beyond `KeepAway` it stands as it does today.
   The npc keeps its order (`Target`), which waits, as it does now. Checks: a test of the world
   that a watcher at 1 tile is farther after a second, that one at 3 tiles does not move, that
   one with its back to a wall settles against it, and that a calm npc does not move; the
   simulator's `walks`, `runs`, `charge`, and `hidden` scenarios do not change in suspicion,
   and `looks-away` and the witness scenarios are compared by hand, since a watcher now moves.
2. **A suspicious npc avoids the body.** An npc at or above `WaryAt` that is walking (to a stop of
   its routine, or an order) keeps `Tuning.Suspicion.AvoidReach` (a new number, about three tiles)
   from the body it suspects: the subject is a cost on the route and an obstacle to the steering,
   the way a breach or another body is, so it goes around the body and not past it, and it goes
   on with its order. Where the only way past is through that reach it goes through, at the edge.
   A calm npc walks as it does now. Checks: a test that a wary npc sent across a room past the
   body keeps `AvoidReach` from it where the room is wide enough, and that a calm one does not;
   the `-random` and `-crowd` runs do not change (nobody is suspicious with no player); and a
   benchmark that the movement of a calm npc allocates nothing and costs no more, since the
   avoidance is for a wary npc only.
3. **A watcher is not infected where it stands.** No change to `StartInfection`: an npc that
   backs at the speed of a walk is out of reach of a body that walks at it, and so the infection
   is let go by the rule that exists. What is added is a scenario in `simulation/suspicion.go`
   (`-suspicion`): a carrier beside a calm npc infects it, beside a watcher does not, and beside
   a watcher that has its back to a wall does (it is cornered), so that the cost is shown to be
   one a player can pay. Checks: those three scenarios and their lines in the output.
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
- **The simulator.** `./scripts/go.sh run ./cmd/simulate -suspicion` prints the new scenarios
  of milestone 2 and the lines of the others as they were. `-infect` prints what it did (no
  npc there is suspicious, since they have no player to watch). Run twice, the same lines.
- **In the game** (`./scripts/run.sh`, backtick, `on cheats`): `suspect 1000` on an npc and
  walk at it: it backs away facing you. `suspect 0` and it stands to be infected.
- **What must not change**: the mesh hashes, the `-random` and `-crowd` runs (nobody is
  suspicious with no player), and the frame time of a calm base: the new work is for a watcher
  only, which is none in a calm base.

## Open questions for the owner

1. **Should it run, or call for help, when it backs?** *Recommended:* neither. A run is a
   signal that makes the others suspicious, which would make a player who chases one into
   everyone's watch the rule and not the choice; "The base answers" is where a human acts on
   what it saw.
2. **The second half of the row** ("an npc that has seen an infected body in the act tells those
   near it", and one that turns on a host it knows is infected). *Recommended:* the first is
   the existing signal and spread, so strike that sentence from the row when this plan finishes
   and say so in the commit; the second needs a set of known hosts on the observer and a
   reason for an npc to act on one, which is "The base answers" and "An infected host left alone
   grows strange", and stays a line of goals.
3. **How fast does it back, and how far?** *Recommended:* two tiles from the subject, and
   at three quarters of the walking speed of the player, so that a player who walks at one gains
   on it and a player who runs is seen to (which is the first signal) and so is watched by
   others. Both are numbers of `Tuning.Suspicion`, set from the console, and are changed by play.
4. **Is "suspicious" wary, or watching?** The owner said that suspicious people actively avoid
   the body. This plan reads it as every npc at or above `WaryAt` (milestone 2), so that the ring
   is what tells a player who will go around them. The alternative is a watcher only, which is
   milestone 1 alone.

## Progress

- [ ] A watcher backs away.
- [ ] A suspicious npc avoids the body.
- [ ] A watcher is not infected where it stands, and a cornered one is.
- [ ] The player can tell why.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

What was decided that the plan did not already say, and why, newest last.

- 2026-12-09: **The friction is in the npc's movement and not in `CanStartInfection`.** A
  refusal to begin would tell the player no and say nothing about the world; a watcher that
  steps back is a fact the player can see and play around. The rule that lets a target go when
  it leaves reach already exists.
- 2026-12-10: **A watcher backs away, and a suspicious npc actively avoids the body.** Decided by
  the owner, over an infection that is slower against a watcher. Avoiding is milestone 2.
- 2026-12-10: **Anyone within reach for long enough is infected.** Decided by the owner. There is no
  refusal and no multiple of `InfectionMs` for a suspicious npc, so a cornered watcher is infected,
  and a player who means to take one who will not come near needs a way to hold it there: a way to
  strike or knock out a human, which is a feature of its own in [goals.md](../goals.md) and not
  built here.

## Discoveries

What turned out to be true of the code that the plan did not expect, with what showed it.

## Where it went in docs

- [ ] `docs/explanation/world.md`: what a watcher does, in the suspicion section, and what it
  now means for infecting a scientist.
- [ ] `docs/explanation/navigation.md`: a watching npc backs out of `KeepAway`, and a wary one
  keeps `AvoidReach` from the body on its way.
- [ ] `docs/reference/scripts-and-commands.md`: the new scenarios of `-suspicion`.
