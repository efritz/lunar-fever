# An infected npc frenzies before it turns: infecting is a risk

**A draft, written ahead at the owner's request (2026-12-16), and not started.** It is read
against the code again before its first milestone ([README.md](../README.md)). It was written
from the code at `b2b136d`.

**Depends on** [the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md), through its
milestone 3 (the look, and the all clear): this plan ends at an alarm raised, and that plan is what
answers it. It is built after that one, and is read against the code that plan leaves.

For: the feature *An infected npc frenzies before it turns* in [goals.md](../goals.md), asked for
by the owner through the supervisor on 2026-12-16, after the comparison of the early design
document with the game (its Infection appendix: infecting is "not immediate: the victim goes
through a frenzy and runs off alerting others").

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A scientist the player has infected does not become a quiet host the moment the three seconds are
done: for a few seconds it **frenzies**. It runs for the nearest alarm, shouting, and every npc that
hears it grows wary; it cannot be entered or ordered until the frenzy is over. The player who wants
it quiet has to stay on it (a victim held within reach frenzies faster and does not shout), cut it
off with a door, or let it go and live with the alarm. So infecting is a choice with a cost, and not
a free three-second action, and the stealthy and the open player both have a game. It is seen in the
simulator (`infection-frenzy-*` scenarios: who grew wary, the alarm raised, the update the frenzy
ended in), in tests, and in the game.

## Context

Read [world.md](../../docs/explanation/world.md) (Infection, Infecting a scientist, Suspicion, The
controlled body) and [navigation.md](../../docs/explanation/navigation.md) (how a watcher backs away
and an order is followed).

- **Infecting** (`internal/game/world/infection_system.go`): the controlled body chooses *Infect*,
  the infection system holds it for `Tuning.Body.InfectionMs` (3000) while the target stays within
  `InfectionReach` with a clear line, then calls `world.Infect` and announces `InfectionCompleted`.
  From then the target is infected (`infected.go`): no observer, enterable (`World.CanPossess`,
  `possession.go`), orderable by a click (`npc.OrderTo`), and counted as infected by the objective
  (`objective.go`). An infected npc keeps no routine.
- **Suspicion** (`suspicion_system.go`) has two ways to rise: signals of the controlled body seen by
  a witness, and spread from a watcher seen within `SpreadReach`, capped at `SpreadCap` and
  alerted for `CauseNone`, so it sends nobody to an alarm. A wary npc that saw something itself
  walks to the nearest alarm (`npc/reaction.go`, `soundTheAlarm`, `nearestAlarm`), which is
  `world.RaiseAlarm` when it gets there (`alarm.go`). The nearest other npc then answers it: walks
  over wary, looks, and clears it if it sees nothing
  ([the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md)).
- **Moving off** (`npc/watch.go`): `flee` takes a robot away from the controlled body by
  `backAwayDirection`, at `Tuning.Robot.FleeFactor` of a walk. An npc follows an order along its
  waypoints at a walk (`npc/steering.go`); nothing walks an npc along a path faster than that today.
- **The simulator** (`internal/game/world/simulation`): `InfectionScenarios` (`poison.go`) and the
  infecting ones of `SuspicionScenarios` (`suspicion.go`), with a carrier that infects the actor named
  in `Actor.Infects`, and `Result.Alarms` for each alarm raised.

Words of this plan: the **victim** is the scientist the controlled body has just infected; it
**frenzies** for a time; it is **held** while an infected controlled body is within `InfectionReach`
of it with a clear line; it **shouts** while it frenzies and is not held.

## Plan of work

1. **The frenzy as a state.** `InfectionCompleted` gives the victim a `FrenzyComponent` (`From`, the
   body that infected it; `RemainingMs`), in `frenzy.go`, beside `world.Infect`, which is unchanged
   (the victim is infected at once, so the objective counts it, and a victim that dies frenzying dies
   infected). A frenzy system (`frenzy_system.go`, added after the infection system and before
   suspicion) counts `RemainingMs` down by the milliseconds of the update, `FrenzyHeldFactor` times as
   fast while the victim is held, and at zero takes the component and announces `FrenzyEnded`;
   `FrenzyStarted` is announced when it is given. `World.CanPossess` and `npc.OrderTo` refuse a body
   that frenzies, so `Successor` passes it over. Poison and the console's `infect` infect with no
   frenzy. New numbers in `Tuning.Frenzy` (`frenzy_tuning.go`), all **chosen, not tuned**:
   `DurationMs` 6000 and `HeldFactor` 3 (two seconds if held throughout). Tests: the victim cannot be
   entered or ordered until the frenzy ends; the time is the same at steps of 1, 16, and 33 ms; held
   ends it three times as fast; a patient placed infected and a body poisoned do not frenzy.
2. **The victim runs for the alarm.** The npc movement system hears `FrenzyStarted` and tells the
   victim to raise the nearest alarm (`soundTheAlarm`, the same choice of alarm a wary npc makes),
   walking its path at `SpeedFactor` of a walk: the `PathfindingComponent` gains a speed factor, 1 for
   everyone else and `Tuning.Frenzy.SpeedFactor` for a victim. In a base with no alarm it can walk to,
   it flees its `From` as a robot flees (`flee`, with the same factor). At `FrenzyEnded` the speed
   factor goes back to 1 and the order is dropped, so it stands where it is, as an infected npc does
   today. Chosen: `SpeedFactor` 1.5 (as fast as the shift key makes a body run, past `RunningSpeed`).
   Tests in `npc/frenzy_test.go`: a victim reaches and raises an alarm a short walk off before the
   frenzy ends; a victim with no reachable alarm ends further from its `From` than it began; a victim
   held at the end of a dead end does not leave reach.
3. **The shout.** The suspicion system gathers the victims that frenzy and are not held at the start
   of an update, as it gathers watchers, and an npc that is not watching and hears one (within
   `ShoutReach`, with nothing between them by `World.ClearBetween`, and no cone: it is heard, not
   seen) rises by `ShoutPerSecond` up to `ShoutCap`, in place of the fall, as spread does; the most
   that any one shout raises it by is what it gains. Its cause is `CauseShout`, a new `Cause` that
   `sawItItself` does not take, so the hearers turn wary without all running for the alarm: the victim
   is the one who runs. The signals, spread, and the shout are one rise per update, the first that
   applies, in that order. Chosen: `ShoutReach` 5 tiles, `ShoutPerSecond` 250, `ShoutCap` 600 (wary,
   below `WatchAt`). Tests: an npc in the next room through an open door turns wary, one behind a shut
   door does not; a held victim raises nothing; the levels do not depend on the order of the
   scientists.
4. **The simulator and the console.** `InfectionScenarios` gains `infection-frenzy-alarm` (the carrier
   infects an npc in room A, which runs to an alarm in room B and raises it; a bystander on its way
   turns wary), `infection-frenzy-held` (the carrier follows the victim and keeps it in reach: no
   alarm, no wary bystander, and a frenzy that ends in about two seconds), and
   `infection-frenzy-shut` (the victim's way to the alarm is a locked door: it flees and raises
   nothing). `Result` gains a `FrenzyRecord` (the victim, the update it began and ended, whether it
   was held at the end). The existing infecting scenarios, whose victims now run, have their
   expectations read and changed with a line of why. The console gains `frenzy` (starts one on the
   scientist at the mouse, cheats), and `what` says how long a victim has left.
5. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work touched
   (`InfectionCompleted`, `CanPossess`, `OrderTo`, `Cause`, the numbers), and make each say what is
   now true and nothing of what was or will be. The summary at the top of `goals.md` says that a
   victim frenzies, and the *Mechanics* line of `debt.md` that infecting costs nothing to try is
   changed to what is still true.

## Validation

- `./scripts/go.sh test ./internal/game/world/...` holds the tests of milestones 1 to 3.
- `./scripts/go.sh run ./cmd/simulate -infect` and `-suspicion` print the frenzy records:
  `infection-frenzy-alarm` with an alarm raised and the bystander's peak at 600 or more,
  `infection-frenzy-held` with no alarm and a frenzy of about 2,000 ms, `infection-frenzy-shut` with
  no alarm.
- **What must not change**: the `-random` runs (no carrier, no infection), the mesh hashes, the
  entity ids (a component, no entity), the update of the default map within its noise
  (`cmd/scale` at 10 npcs), and the scenarios in which the last host is infected and the game is won,
  which end as they did.
- In the game: infect a scientist in the open hub of the default map and let it go: it runs for an
  alarm, those it passes show the ring, and the menu will not enter it until it stops. Infect one in a
  closet and stand in the doorway: it struggles in reach, nobody hears it, and it is enterable within
  about two seconds.

## Progress

- [ ] The frenzy as a state.
- [ ] The victim runs for the alarm.
- [ ] The shout.
- [ ] The simulator and the console.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-16: The victim is infected when the three seconds end, and frenzies after, rather than a
  frenzy that ends in infection. Infection is then certain once it is done, which is what the design
  document asks ("afterward it becomes a controllable PC"), the objective and death need no new case,
  and nobody can learn who is infected by watching a frenzy fail. The cost is in the frenzy's noise and
  in the delay before the host can be used, not in losing the host.
- 2026-12-16: The victim runs for an alarm, and the hearers do not. The design document's victim
  "runs off alerting others"; an alarm is the alerting the base already has, and the reasoning that
  keeps spread from sending a crowd to the alarm (`sawItItself`) holds for a shout too. A victim with
  no alarm to reach flees, so a base built without alarms still frenzies.
- 2026-12-16: Holding the victim is the counterplay, and needs nothing new from the player: staying in
  reach is what infecting already asks. It rewards the player who corners a victim, which today only
  the stealthy approach does, and gives *The fever can knock a human down* an obvious second use.
- 2026-12-16: Only the player's infection frenzies. Poison has no source in play today, and a patient
  placed infected or set by the console has nobody to frenzy at; whether poison should frenzy is for
  the feature that gives it a source.
- 2026-12-16: `InfectionMs` stays at 3000. The frenzy is the cost; shortening the hold to pay for it is
  for the playtest.

## Discoveries

None yet. To check before milestone 2: whether the steering of a path can take a speed factor without
changing the walk of every npc (the golden runs of the simulator say), or whether the victim is
better steered as the scripted carrier is.

### With a generated base

The frenzy reads the map only through the mesh (the walk to an alarm, the flee) and
`World.ClearBetween` (the shout), so it works on any base the world can be made of. What it asks of a
generator is **alarms within reach**: a victim that cannot get to an alarm within the frenzy only
flees, so a generator decides how risky infecting is by how many alarms it places and where. At a
speed factor of 1.5 a victim covers some 30 to 35 tiles in 6 seconds, so one alarm a sector makes
nearly every frenzy reach one; a generator wanting quiet corners leaves some sectors with none behind
a door. A check of the editor's problem list (a room further than the frenzy's run from every alarm)
would let a generated map be read for it, and is not part of this plan.

### With open debt

- *Nothing answers an alarm*: answered by the plan this one depends on. A victim's alarm brings the
  nearest npc, primed, to the alarm, where the victim stands once its frenzy ends; the answerer sees an
  infected npc that does nothing wrong, and clears the alarm unless the player is seen. `CauseShout`
  is refused by `sawItItself` beside the `CauseAlarm` that plan adds. A victim cannot answer an alarm
  (it is infected), and a hearer of the shout may: milestone 4 reads whether the answerer of
  `infection-frenzy-alarm` is the bystander, and says so in its expectations.
- *Infecting costs nothing to try* (Mechanics, `debt.md`): this is that cost, for a try that succeeds.
  A try that is let go still costs nothing, which stays a line.
- *The game ends the moment the outcome is decided* (Mechanics): the last victim's frenzy is not seen,
  since the objective counts it infected at once.
- *Two npcs told to work at one thing wait on each other* (Mechanics): a victim and a wary npc sent to
  the same alarm may meet that stall. The frenzy ends in seconds whatever the walk does, so it cannot
  hold a victim, but the alarm may go unraised.
- *A watcher chooses which way to back from what is within two tiles* (Suspicion): the flee of a victim
  with no alarm uses the same choice and is cornered by the same rooms.
- *A body the player leaves walks a placeholder auto-pilot* and *an infected npc keeps no routine*: a
  victim stands where its frenzy ends, often by an alarm, which a watching npc may then be near.

## Where it went in docs

- [ ] `docs/explanation/world.md`: in Infecting a scientist, the frenzy, holding, and the shout; in The
  controlled body, that a body that frenzies cannot be entered; in Suspicion, the shout and
  `CauseShout`; in Decisions, why the victim is infected first and why it and not the hearers runs for
  the alarm.
- [ ] `docs/explanation/navigation.md`: the speed factor of a path, and the victim's run and flee.
- [ ] `docs/reference/events-and-topics.md`: `FrenzyStarted`, `FrenzyEnded`, and `CauseShout`.
- [ ] `docs/reference/components-and-entities.md`: the `FrenzyComponent`, and the speed factor of the
  `PathfindingComponent`.
- [ ] `docs/explanation/client.md`: the console's `frenzy`, and what `what` says of a victim.
