# An infected npc frenzies before it turns: infecting is a risk

**A draft, written ahead at the owner's request (2026-12-16), and not started.** It is read
against the code again before its first milestone ([README.md](../README.md)). It was written
from the code at `b2b136d`.

**Depends on** [the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md), through its
milestone 3 (the look, and the all clear): this plan ends at an alarm raised, and that plan is what
answers it. **And on** milestone 1 of [suspicious-npcs-act.md](./suspicious-npcs-act.md), the call for
help, which is the noise a victim makes: the owner decided (2026-12-16) that the call and this plan's
shout are one action, defined there. It is built after both
([goals.md](../goals.md#the-order-the-active-plans-are-built-in)), is read against the code they leave,
and is retuned against the call.

For: the feature *An infected npc frenzies before it turns* in [goals.md](../goals.md), asked for
by the owner through the supervisor on 2026-12-16, after the comparison of the early design
document with the game (its Infection appendix: infecting is "not immediate: the victim goes
through a frenzy and runs off alerting others").

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A scientist the player has infected does not become a quiet host the moment the three seconds are
done: for a few seconds it **frenzies**. It runs for the nearest alarm, calling for help, and every
npc within reach of the call grows wary; it cannot be entered or ordered until the frenzy is over. The
player who wants it quiet has to stay on it (a victim held within reach frenzies faster and does not
call), shut a door across its way to the alarm, or let it go and live with the alarm. So infecting is a choice with a cost, and not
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
- **Suspicion** (`suspicion_system.go`) has two ways to rise today: signals of the controlled body seen
  by a witness, and spread from a watcher seen within `SpreadReach`, capped at `SpreadCap` and
  alerted for `CauseNone`, so it sends nobody to an alarm. Before this plan starts, milestone 1 of
  [suspicious-npcs-act.md](./suspicious-npcs-act.md) adds a third, **the call**: every npc with a
  `CallComponent` is a caller, and each npc within `Call.Reach` of one, through walls, rises at
  `SpreadPerSecond` to `SpreadCap` with `CauseCall`, which is not reportable; that milestone also writes
  the order of the rises in an update. A wary npc that saw something itself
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
of it with a clear line; it **calls** (the call of the suspicious plan, with nothing of its own) while
it frenzies and is not held. **The run** is how an npc moves faster than a walk: one mechanism, built
here in milestone 2 and used by the suspicious plan's runner too (the owner, 2026-12-16).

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
   entered or ordered until the frenzy ends; `world.NextHost` (the `q` of milestone 1 of
   [hosts-the-player-is-not-holding.md](./hosts-the-player-is-not-holding.md), built before this plan)
   skips a frenzying host; the time is the same at steps of 1, 16, and 33 ms; held ends it three times
   as fast; a patient placed infected and a body poisoned do not frenzy.
2. **The run, and the victim runs for the alarm.** **The run** is built here, once, for this plan and
   for the runner of [suspicious-npcs-act.md](./suspicious-npcs-act.md) (milestone 3): a
   `RunComponent` (`run.go` of the world: `From`, the body run from; `RemainingMs`, what is left of
   it), and a speed factor that the steering reads for an npc that has one (`npc/steering.go`): it
   follows its path at `Tuning.Run.Factor` of a walk, and with no target it is moved away from `From`
   by `run` in `npc/watch.go`, beside `flee`, along `backAwayDirection` at the same factor. Every other
   npc walks as it does today. At `RemainingMs` zero the component is taken. A group `Tuning.Run`
   (`run_tuning.go`) holds `Factor`; the suspicious plan adds its runner's `Reach` and `Ms` to it and no
   factor of its own. The npc movement system hears `FrenzyStarted`, gives the victim a run (`From` its
   infecting body, `RemainingMs` the frenzy's), and tells it to raise the nearest alarm (`soundTheAlarm`,
   the same choice of alarm a wary npc makes, which skips a raised alarm: alarm plan, milestone 1). In a
   base with no alarm it can walk to, it has no target, so it runs from its `From`. At `FrenzyEnded` the
   run is taken and the order dropped, so it stands where it is, as an infected npc does today. Chosen:
   `Run.Factor` 1.5 (as fast as the shift key makes a body run, past `RunningSpeed`; the suspicious
   plan's 1.4 is deleted, one factor for every run). Tests in `npc/run_test.go` and
   `npc/frenzy_test.go`: an npc with a run and a path moves at the factor and one without a run at a
   walk; one with a run and no target ends further from its `From`; a victim reaches and raises an
   alarm a short walk off before the frenzy ends; a victim with no reachable alarm ends further from its
   `From` than it began; a victim held at the end of a dead end does not leave reach.
3. **The victim calls.** The victim's noise is the call of milestone 1 of
   [suspicious-npcs-act.md](./suspicious-npcs-act.md), and nothing of its own: the frenzy system keeps a
   `CallComponent` on the victim while it frenzies and is not held (taken while it is held, given back,
   with the frenzy's time left, when it is let go), so the suspicion system gathers it as any caller and
   raises each listener within `Call.Reach`, through walls and shut doors, at `SpreadPerSecond` to
   `SpreadCap`, with `CauseCall`, which is not reportable, so the listeners turn wary without all
   running for the alarm: the victim is the one who runs. `NpcCalled` is announced once, when the frenzy
   starts. No reach, rate, cap, or cause is added (the owner, 2026-12-16). A victim runs, so the npcs
   that see it are raised by it as by a runner too (suspicious plan, milestone 3, once built); by the
   order of the rises an npc gains the higher of its call and its run, never both. Tests: a listener in
   the next room within `Call.Reach` turns wary with `CauseCall`, through a wall; one beyond `Call.Reach`
   does not; a held victim raises nothing, and a victim let go calls again; the levels do not depend on
   the order of the scientists. **Retune**: the frenzy's `DurationMs` and `HeldFactor` are read again
   against the call's numbers in the scenarios of milestone 4, and changed there with a line of why.
4. **The simulator and the console.** `InfectionScenarios` gains `infection-frenzy-alarm` (the carrier
   infects an npc in room A, which runs to an alarm in room B and raises it; a bystander on its way
   turns wary), `infection-frenzy-held` (the carrier follows the victim and keeps it in reach: no
   alarm, no wary bystander, and a frenzy that ends in about two seconds), and
   `infection-frenzy-shut` (the victim's way to the alarm is a locked door: it runs from the carrier and
   raises no alarm, and the npcs within `Call.Reach` of it still turn wary). `Result` gains a
   `FrenzyRecord` (the victim, the update it began and ended, whether it was held at the end). **Each
   scenario prints the whole cascade** of the infection (the owner, 2026-12-16): the victim's run and
   call, every npc raised and by what, the alarm and its answer, and, once the suspicious plan's
   milestones 3 and 4 are built, the bystander that ran and called and the witness that told; those
   milestones add their lines to these scenarios. The existing infecting scenarios, whose victims now
   run, have their expectations read and changed with a line of why. The console gains `frenzy` (starts
   one on the scientist at the mouse, cheats), and `what` says how long a victim has left.
5. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work touched
   (`InfectionCompleted`, `CanPossess`, `OrderTo`, `Cause`, the numbers), and make each say what is
   now true and nothing of what was or will be. The summary at the top of `goals.md` says that a
   victim frenzies, and the *Mechanics* line of `debt.md` that infecting costs nothing to try is
   changed to what is still true.

## Validation

- `./scripts/go.sh test ./internal/game/world/...` holds the tests of milestones 1 to 3.
- `./scripts/go.sh run ./cmd/simulate -infect` and `-suspicion` print the frenzy records:
  `infection-frenzy-alarm` with an alarm raised and the bystander's peak between 200 and 400
  (`SpreadCap`, the call's cap),
  `infection-frenzy-held` with no alarm and a frenzy of about 2,000 ms, `infection-frenzy-shut` with
  no alarm and the listeners of the call wary.
- **What must not change**: the `-random` runs (no carrier, no infection), the mesh hashes, the
  entity ids (a component, no entity), the update of the default map within its noise
  (`cmd/scale` at 10 npcs), and the scenarios in which the last host is infected and the game is won,
  which end as they did.
- In the game: infect a scientist in the open hub of the default map and let it go: it runs for an
  alarm, those it passes show the ring, and the menu will not enter it until it stops. Infect one in a
  closet and stand in the doorway: it struggles in reach, it does not call, and it is enterable within
  about two seconds.

## Progress

- [ ] The frenzy as a state.
- [ ] The run, and the victim runs for the alarm.
- [ ] The victim calls.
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
  keeps spread from sending a crowd to the alarm (`sawItItself`) holds for a call too. A victim with
  no alarm to reach runs from its infecter, so a base built without alarms still frenzies.
- 2026-12-16: Holding the victim is the counterplay, and needs nothing new from the player: staying in
  reach is what infecting already asks. It rewards the player who corners a victim, which today only
  the stealthy approach does, and gives *The fever can knock a human down* an obvious second use.
- 2026-12-16: Only the player's infection frenzies. Poison has no source in play today, and a patient
  placed infected or set by the console has nobody to frenzy at; whether poison should frenzy is for
  the feature that gives it a source.
- 2026-12-16: `InfectionMs` stays at 3000. The frenzy is the cost; shortening the hold to pay for it is
  for the playtest.
- 2026-12-16: **Decided by the owner**: the frenzy's shout and the suspicious plan's call for help are
  **one action**, the call, defined in [suspicious-npcs-act.md](./suspicious-npcs-act.md) and used here.
  `ShoutReach` (5 tiles), `ShoutPerSecond` (250), `ShoutCap` (600), and `CauseShout` are deleted in favor
  of `Tuning.Call` and `CauseCall`. The call is heard through walls and shut doors, so a door cuts a
  victim off from its alarm and not from being heard; whether the hull should muffle it is for the
  playtest, as the suspicious plan says.
- 2026-12-16: **Decided by the owner**: a frenzying victim uses **the same run** as the suspicious plan's
  runner, one mechanism and one set of numbers. This plan builds it (it is built first), as a
  `RunComponent` and `Tuning.Run.Factor`, in place of a speed factor on the `PathfindingComponent` named
  for the frenzy; 1.5 is kept and the suspicious plan's 1.4 deleted.
- 2026-12-16: **Decided by the owner**: the **whole cascade** of one infection stays (the frenzy, the
  call, the alarm and its answer, a bystander's run and call, a found body): none is cut for the others.
  It is held in balance by building this plan after the call and retuning against it, and by printing
  the whole cascade in every scenario that infects.

## Discoveries

None yet. To check before milestone 2: whether the steering of a path can take a speed factor without
changing the walk of every npc (the golden runs of the simulator say), or whether the victim is
better steered as the scripted carrier is; and whether `backAwayDirection` (`npc/watch.go`) can be
called for a runner with no subject in reach, as `flee` calls it.

### With a generated base

The frenzy reads the map only through the mesh (the walk to an alarm, the run from its infecter) and a
straight-line distance (the call), so it works on any base the world can be made of. What it asks of a
generator is **alarms within reach**: a victim that cannot get to an alarm within the frenzy only
runs from its infecter, so a generator decides how risky infecting is by how many alarms it places and where. At a
speed factor of 1.5 a victim covers some 30 to 35 tiles in 6 seconds, so one alarm a sector makes
nearly every frenzy reach one; a generator wanting quiet corners leaves some sectors with none behind
a door. A check of the editor's problem list (a room further than the frenzy's run from every alarm)
would let a generated map be read for it; it is one of the *Map checks for a generated base* of
[goals.md](../goals.md#ideas-not-yet-placed), and is not part of this plan.

### With open debt

- *Nothing answers an alarm*: answered by the plan this one depends on. A victim's alarm brings the
  nearest npc, primed, to the alarm, where the victim stands once its frenzy ends; the answerer sees an
  infected npc that does nothing wrong, and clears the alarm unless the player is seen. A victim cannot
  answer an alarm (it is infected), and a listener of its call may: milestone 4 reads whether the
  answerer of `infection-frenzy-alarm` is the bystander, and says so in its expectations.
- *Infecting costs nothing to try* (Mechanics, `debt.md`): this is that cost, for a try that succeeds.
  A try that is let go still costs nothing, which stays a line.
- *The game ends the moment the outcome is decided* (Mechanics): the last victim's frenzy is not seen,
  since the objective counts it infected at once.
- *Two npcs told to work at one thing wait on each other* (Mechanics), which milestone 3 of
  [a-crowd-arrives.md](./a-crowd-arrives.md) fixes before this plan starts: a victim and a wary npc sent
  to the same alarm could meet that stall. The frenzy ends in seconds whatever the walk does, so it
  cannot hold a victim, but the alarm may go unraised.
- *A watcher chooses which way to back from what is within two tiles* (Suspicion): the run of a victim
  with no alarm uses the same choice and is cornered by the same rooms.
- *A body the player leaves stands where it was left* (the debt line about the placeholder auto-pilot
  is gone: [hosts-the-player-is-not-holding.md](./hosts-the-player-is-not-holding.md) deleted the
  auto-pilot) and *an infected npc keeps no routine*: a victim stands where its frenzy ends, often by
  an alarm, which a watching npc may then be near.

## Where it went in docs

- [ ] `docs/explanation/world.md`: in Infecting a scientist, the frenzy, holding, and that a victim not
  held calls; in The controlled body, that a body that frenzies cannot be entered; in Suspicion, the
  victim among the callers; in Decisions, why the victim is infected first and why it and not the
  listeners runs for the alarm.
- [ ] `docs/explanation/navigation.md`: the run (`RunComponent`, `Tuning.Run.Factor`, on a path and
  without one), and the victim's run for an alarm.
- [ ] `docs/reference/events-and-topics.md`: `FrenzyStarted` and `FrenzyEnded`.
- [ ] `docs/reference/components-and-entities.md`: the `FrenzyComponent` and the `RunComponent`.
- [ ] `docs/explanation/client.md`: the console's `frenzy`, and what `what` says of a victim.
