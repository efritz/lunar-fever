# The base answers an alarm: a nearby npc walks over and looks

**Started 2026-12-17.** It was written ahead as a draft at the owner's request (2026-12-16), from the
code at `b2b136d`, with the drafts of
[a-found-body-unsettles-the-npcs.md](./a-found-body-unsettles-the-npcs.md) and
[an-infected-npc-frenzies-before-it-turns.md](./an-infected-npc-frenzies-before-it-turns.md),
which both end at an alarm and wait for this plan to give it an answer, and read against the code
again at `a62d685`, after the crowd, names, and hosts work landed, before milestone 1.

For: *answer an alarm*, the first response of the feature *The base answers* in
[goals.md](../goals.md), asked for by the owner through the supervisor on 2026-12-16: when an alarm
rings, a nearby npc walks over and looks. It has a line of its own there, *The base answers an
alarm*, which links here. The other responses of *The base answers* (flee poison, shut a door,
seal a breach, call reinforcements, fight) are not part of it.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A raised alarm stops being only a siren. The scientist nearest it by walk, within reach, leaves
what it is doing, walks to the alarm already wary, and stands there looking all round for a few
seconds. If it sees the player's body do something wrong it is quicker to watch than a calm npc
would be, and the alarm keeps ringing; if it sees nothing, it calls the alarm off (the siren stops)
and goes back to its routine. So an alarm brings eyes to a place, and a player who set one off has
a few seconds to be gone or to look like nobody. The player can raise one too, from the radial
menu, and an answer to it is a decoy. It is seen in the simulator (`alarm-answer-*` scenarios: who
answered, when it arrived, whether it cleared the alarm), in tests of the world, and in the game.

**Name from the design document.** The owner's wording, kept unless the owner changes it: a *Comm
Link* makes a base's alarm global. It is not part of this plan, which has one answerer; it is named
here for the plan that widens the answer.

## Context

Read [world.md](../../docs/explanation/world.md#suspicion) (Suspicion, and how a wary npc reacts),
[interaction.md](../../docs/explanation/interaction.md) (the alarm as a set piece),
[navigation.md](../../docs/explanation/navigation.md) (orders, and how a routine is broken and
resumes), and [audio.md](../../docs/explanation/audio.md#a-sound-that-lasts-the-alarm) (the siren).

- **An alarm** (`internal/game/world/alarm.go`) is a button on a wall, a record on the `World`.
  `world.RaiseAlarm(ctx, scientist, tile)` sets `Alarm.Raised` and announces `AlarmRaised`
  (`By`, `Tile`) once; it stays raised until `world.ResetAlarms` (the console's `alarm reset`), which
  resets every alarm. The client sounds a siren from a raised alarm's button each update
  (`client/sound/alarm_system.go`), heard over thirty tiles. The comment on `Alarm` says what the base
  does about a raised alarm "is a later feature": this one.
- **Who raises one today**: a wary npc that saw something itself (`npc/reaction.go`, `sawItItself`,
  `soundTheAlarm`, `nearestAlarm`, which picks the shortest walk by `Mesh.PlanWhere`), and any
  scientist, the controlled body among them, that chooses *Raise alarm* from the menu. The
  `simulation` records each raise (`Result.Alarms`); the scenario `suspicion-alarm`
  (`simulation/suspicion.go`) has an npc raise the alarm in room B of the test map.
- **Suspicion** (`suspicion_system.go`): each npc rises by the signals of the controlled body it
  sees, or by spread from a watcher, or falls at `FallPerSecond` (130); it is wary from `WaryAt` (200,
  with the wider cone) and watches from `WatchAt` (800). `watch` announces `NpcWary` with a `Cause`
  once each time an npc is roused from nothing, and a `Cause` other than `CauseNone` sends it to an
  alarm. Every level is of whoever the player controls.
- **Orders**: an npc walks to its `PathfindingComponent.Target`; one that is not the routine's breaks
  the routine, which resets `Tuning.Routines.ResumeMs` after the npc has no target, and
  `world.InterruptRoutine` holds a routine off for a time. `npc.SendTo` sends every npc, so this plan
  sets the target of one npc as the routine system does.

Words of this plan: the **answerer** is the npc sent to an alarm; it **answers** from being sent until
its answer ends; it **looks** once it has arrived; it **clears** the alarm when it looked and saw
nothing; an answer that ends any other way is **dropped**. A **floor** is a level below which an npc's
suspicion does not fall while it lasts; a **reportable** cause is one that `sawItItself` takes.

### What this plan owns for the other plans

Five drafts meet in the suspicion system and the reactions (this one,
[suspicious-npcs-act.md](./suspicious-npcs-act.md),
[an-infected-npc-frenzies-before-it-turns.md](./an-infected-npc-frenzies-before-it-turns.md),
[a-found-body-unsettles-the-npcs.md](./a-found-body-unsettles-the-npcs.md), and
[hosts-the-player-is-not-holding.md](./hosts-the-player-is-not-holding.md)). This plan is built before
the others that touch suspicion ([goals.md](../goals.md#the-order-the-active-plans-are-built-in)), and it
builds three things once, which the others extend and do not build again:

| What | Built in | What the other plans add |
|---|---|---|
| **The reportable causes**: `sawItItself` asks a set of causes, not `Cause != CauseNone` | milestone 2 | a row each: `CauseCall` refused (suspicious, milestone 1), `CauseTold` taken (suspicious, milestone 4), `CauseCorpse` taken (found body, milestone 1), `CauseStrange` taken (hosts, milestone 3) |
| **The floor**: the fall stops at the highest floor an npc has | milestone 2 | a floor each: `CorpseFloor` while shaken (found body, milestone 1) |
| **A raised alarm**: `nearestAlarm` skips an alarm that is raised | milestone 1 | nothing: every walk to an alarm (a wary npc, a caller's `Call.AlarmWalk`, a frenzying victim, a finder) goes through `nearestAlarm` and gets the rule |

## Plan of work

1. **Who answers, and the walk.** An `AnswerComponent` (`answer.go` of the world: `Tile`, the
   alarm's; `Phase`, walking or looking; `RemainingMs`, what is left of the phase) and a group
   `Tuning.Answer` (`answer_tuning.go`). The npc movement system hears `AlarmRaised` and chooses one
   answerer (`npc/answer.go`, beside `reaction.go`): of the scientists that are up, not infected, not
   controlled, not watching, not answering, not walking to raise an alarm itself, and not the one that raised it, those within `Reach` of
   the alarm in a straight line are asked for their walk to it (`Mesh.PlanWhere`, as `nearestAlarm`
   does, through the doors each may go through), and the one with the shortest walk no longer than
   `Reach` answers; of two as long, the first in the scientist collection. None in reach, none
   answers. The answerer gets the component and the middle of the alarm's tile as its target, which
   breaks its routine. It begins to look once it is within `ArriveReach` of the middle of the tile and
   slower than `world.StandingSpeed`, or when its walk has ended anywhere (another body on the tile),
   or after `GiveUpMs` of walking. The answer is dropped, and the component taken, if the answerer
   falls, is infected, is entered, begins to watch, is given another target (the console's `send`;
   a click orders only infected npcs, `npc.OrderTo`, and so never an answerer), or the alarm is reset
   before it is cleared. **A raised alarm is skipped**: `nearestAlarm` passes over an alarm whose
   `Raised` is set, so a second wary npc walks to the nearest alarm that is not raised (one that is
   raised is answered already, and raising it again does nothing), and an npc whose every reachable
   alarm is raised has none to walk to, as in a base with no alarm. New numbers, all **chosen, not tuned**:
   `Reach` 16 tiles (1024 units, about half the thirty tiles the siren is heard over, so the nearest
   two or three rooms), `ArriveReach` 2 tiles, `GiveUpMs` 30,000. Tests in `npc/answer_test.go`: the
   nearer by walk answers and not the nearer in a line (an alarm behind a wall); the raiser, an
   infected npc, a watcher, and a robot never answer; one beyond `Reach` does not; a second alarm
   raised while the first is answered sends a second npc; the console's `send` on the answerer drops
   the answer; a wary npc with a raised alarm and one not raised in reach walks to the one not raised,
   even when it is the longer walk, and one with only raised alarms in reach walks to none; the same
   answerer and arrival update at steps of 1, 16, and 33 ms.
2. **An answerer is wary, on a floor, with a cause that is not reportable.** Two pieces the other
   plans extend are built here, each with the answerer as its first use.
   - **The floor.** The suspicion system asks each npc for its floor, the highest of the floors it has
     now (`floorOf` in `suspicion_system.go`, one line per kind of floor, the answer the first: `AnswerAt`
     while the npc has an `AnswerComponent`), and the fall stops there. A floor holds the fall only: a
     witness still rises by the signals and the other rises still raise it. An answerer's level is
     raised to its floor when it is sent, so it shows the ring and sees with `WarySightHalfAngle` all the
     way there, and an answerer that sees a run watches from 200 points instead of 0 (three seconds of
     running instead of four). When the answer ends its floor goes and the level falls as any does.
     The found body plan adds `CorpseFloor` as a second line.
   - **The reportable causes.** `sawItItself` stops being `Cause != CauseNone` and asks a set
     (`reportable` in `npc/reaction.go`, one entry per `Cause`, true where a wary npc of that cause saw
     something itself and may raise an alarm): `CauseNone` false, the signals' causes true, and a new
     `CauseAlarm` false. An answerer becomes wary with `CauseAlarm`, so it does not turn round to raise
     another alarm; and since it is wary already, what it sees on the way does not rouse it again, so it
     watches rather than running off. A plan that adds a cause adds its entry, and a test of the set
     fails for a cause with none.

   `AnswerAt` 200 (`WaryAt`), chosen, in `Tuning.Suspicion`. Tests in `suspicion_answer_test.go`: an answerer that sees
   nothing holds at 200 to the end of its answer and then falls; one that sees a run watches sooner
   than a calm npc beside it that sees the same; one above its floor falls to it and no lower (an npc
   with two floors falls to the higher is the found body plan's test, with the second floor); an answerer
   becomes wary with `CauseAlarm`; and in `npc/reaction_test.go`, one wary with `CauseAlarm` takes no
   reaction, and every `Cause` (`world.Causes`) has an entry in `reportable`.
3. **The look, and the all clear.** While it looks the answerer stands where it arrived for `LookMs`,
   its routine held off (`world.InterruptRoutine`), and sees all round: the suspicion system gives a
   looking answerer no cone (`World.Sees` with a half angle of a half turn), so which way it faces
   does not matter to what it sees, and it turns slowly in place for show
   (`LookTurnPerSecond`), which the steering of a watcher's facing does. At the end of the look, if it
   is not watching, it clears the alarm: `world.ResetAlarm(ctx, tile)` (a new function, one alarm,
   beside `ResetAlarms`) puts it back, the siren stops because the client reads `Raised`, and
   `AlarmAnswered` (`By`, `Tile`, `Cleared`) is announced. If it began to watch during the look, the
   answer is dropped with `Cleared` false and the alarm keeps ringing. Its routine then resumes as
   after any order. Chosen: `LookMs` 8000, `LookTurnPerSecond` a quarter turn. Tests in
   `npc/answer_test.go`: an answerer that sees nothing resets the alarm at its arrival plus `LookMs`
   and announces it cleared; one that sees the body run behind it during the look watches and leaves
   the alarm raised; a raised alarm that is reset by the console drops the answer.
4. **The simulator and the console.** `Result.Answers` gains an `AnswerRecord` per answer (the alarm's
   tile, the answerer, the updates it was sent, arrived, and ended in, and whether it cleared the
   alarm), printed as an `answer` line by `cmd/simulate`. `SuspicionScenarios` gains, on the test map:
   `alarm-answer-clear` (as `suspicion-alarm`, with a second npc in room C: once the alarm in room B is
   raised the second walks to it, looks, and clears it, and the carrier is gone), `alarm-answer-caught`
   (the carrier keeps running in room B: the answerer watches before its look ends and the alarm is not
   cleared), `alarm-answer-far` (the only other npc is further than `Reach`: no answer, the alarm stays
   raised to the end), and `alarm-answer-decoy` (the carrier raises the alarm in room B itself, by
   `world.Interact` as the menu does, and walks off: the npc in room A answers and clears it). The existing `suspicion-alarm` has one
   npc, which raised the alarm and so does not answer, and stays as it is. The console gains `answer`
   (cheats: has the scientist at the mouse answer the nearest raised alarm, or says none is raised),
   and `what` says of an answerer which alarm, the phase, and the time left, by the conventions for a
   new state ([conventions.md](../../docs/reference/conventions.md#code)).
5. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work touched
   (`Alarm`, `ResetAlarms`, `AlarmRaised`, `Cause`, `sawItItself`, the "later feature" of the comment
   on `Alarm` and on `Cause`, the numbers), and make each say what is now true and nothing of what was
   or will be. The summary of the game at the top of `goals.md` says that a raised alarm is answered,
   and the line *answer an alarm* of *The base answers* is deleted, leaving the other responses. The
   drafts that build on this plan (those of *What this plan owns for the other plans*) are read against
   the code and changed to match (the rule of [README.md](../README.md) for drafts), and the shared
   pieces are listed under *What is shared* of `goals.md` as built.

## Validation

- `./scripts/go.sh test ./internal/game/world/...` holds the tests of milestones 1 to 3.
- `./scripts/go.sh run ./cmd/simulate -suspicion` (and `simulation/suspicion_test.go`, which holds the
  same expectations) prints an `answer` line for `alarm-answer-clear` (sent the update the alarm was
  raised, arrived, ended 8,000 ms after arriving, cleared), `alarm-answer-caught` (not cleared, the
  answerer's watch update before its look would have ended), and `alarm-answer-decoy` (cleared), and
  none for `alarm-answer-far`.
- **What must not change**: every scenario with no alarm raised in it, the `-random` runs (whose npcs
  raise none: they have no controlled body to be wary of), the mesh hashes and entity ids (a
  component, no entity), and the update of the default map within its noise (`cmd/scale` at 10 npcs:
  the choice of an answerer is a plan per candidate once per raise, and nothing an update otherwise).
  `suspicion-alarm` keeps its record. A scenario in which an alarm is raised and another npc is in
  reach gains an answer; each that does is read and its expectations changed with a line of why.
- In the game: run `./scripts/run.sh`, raise the alarm in the hub of the default map from the menu,
  and walk off: the nearest scientist comes, shows the ring, turns in place, and the siren stops eight
  seconds after it arrives. Raise it again and run in front of the alarm when the answerer arrives: it
  watches, and the siren keeps going. The `screenshot` skill can hold the frames.

## Progress

- [x] 2026-12-17: Who answers, and the walk.
- [x] 2026-12-17: An answerer is wary.
- [x] 2026-12-17: The look, and the all clear.
- [x] 2026-12-17: The simulator and the console.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-16: One npc answers a raise, the nearest by walk within `Reach`. The owner asked for "a
  nearby npc"; more than one is a crowd at every alarm, which is *call reinforcements* of the same
  feature. The shortest walk and not the nearest in a line, for the reason `nearestAlarm` uses it: an
  npc behind a wall is as far as the way round.
- 2026-12-16: The answerer goes to the alarm, and not to where the raiser saw the body. The alarm is
  all the base knows: a wary npc keeps no place of what it saw, and an alarm that told the answerer
  where the body was would be the start of npcs knowing who is infected, which is the open goal *An
  npc that saw an infection tells those near it*.
- 2026-12-16: The answer raises suspicion by priming and not by a rate. An answerer is held at `WaryAt`
  while it answers, so it sees more and watches sooner, and it gains nothing of its own: an alarm says
  that something is wrong, not what or who. It is `CauseAlarm`, not `CauseNone`, so that the event says
  why, and `sawItItself` refuses it, so that answering never chains into another raise.
- 2026-12-16: An answerer that sees nothing clears the alarm, which is how an alarm calms. Without it a
  raised alarm rings until the console resets it, and the base has a siren it ignores. It costs that a
  player who hides through the eight seconds silences the alarm, which is the reward for hiding.
- 2026-12-16: The player's own raise is answered as any other. A thing is made for both sides
  ([goals.md](../goals.md)), and drawing an answerer off is a use of an alarm the player has today for
  nothing. The answerer does not ask who raised it.
- 2026-12-16: Hearing the siren changes nobody else's suspicion. Every npc within thirty tiles growing
  wary at every alarm would make the alarm the strongest signal there is and turn a false alarm into a
  wary base; a call heard and not seen is *A suspicious npc runs or calls for help*.
- 2026-12-16: This plan owns the reportable causes, the floor, and what a raised alarm is to
  `nearestAlarm`, from the review of where the active plans meet. Each was about to be built twice:
  `sawItItself` was to refuse three new causes and take three others across four plans, and the
  answerer's floor and the found body's `CorpseFloor` are the same kind of thing. This plan is the
  first of them to be built, so it builds each once and the others add a row.
- 2026-12-16: `nearestAlarm` skips a raised alarm, rather than letting a second npc re-raise it. Raising
  a raised alarm does nothing today, and the alarm is answered already; a victim, a finder, or a caller
  that walked to one would spend its walk for nothing, and one that cleared it on arrival would be a
  second answerer. With every alarm in reach raised, an npc has none to walk to, which the call of
  [suspicious-npcs-act.md](./suspicious-npcs-act.md) then covers.
- 2026-12-17: An npc on its way to raise an alarm (told `Raise alarm`, still walking) is not sent to
  answer another: it saw something itself and has that to report, and sending it would undo its
  reaction. Every other order is let go when an npc is sent to answer (`Work` is cleared with it).
- 2026-12-17: The floor raises a level at the start of the suspicion system's update, and not when
  the answerer is sent: the suspicion system is what announces `NpcWary` with a cause, so an answerer
  sent by the npc movement system shows the ring from the next update. An answerer that sees something
  itself in the update it is raised to its floor is wary for what it saw, which is reportable.
- 2026-12-17: `AlarmAnswered` is announced for every answer that ends, `Cleared` false for one that was
  dropped, and not only for one that cleared: the simulator's record of an answer (milestone 4) reads
  the update it ended in from it.
- 2026-12-17: A look that is dropped ends the hold on the routine at once (`world.ResumeRoutine`), so an
  answerer that was sent elsewhere or watched goes on as after any order and not after the rest of the
  look.
- 2026-12-17: In `alarm-answer-caught` the carrier also wears the badge of a freight handler whose
  routine keeps to room A, so that it is out of place in room B. A scripted run slows at every turn and
  is a run (above `RunningSpeed`) only about half the time, so a run alone in room B raised the
  answerer from 200 to about 400 in its eight seconds of looking and it cleared the alarm; with the
  badge it watches within a second of arriving. A carrier raises an alarm by `Actor.Raises`, on the
  first update it is in reach, by `world.Interact`.
- 2026-12-17: The console's `answer` sends the scientist at the mouse to the raised alarm nearest it by
  walk, whatever `Reach`, through `npc.Answer`, which refuses what the choice of an answerer refuses.
  `AlarmAnswered` and the records of the simulator are of every answer, the console's among them.
- 2026-12-16: The answer is the same whatever the alarm was raised for. The `Cause` comment foresees an
  answer that differs for an infection seen and a run seen; the alarm does not carry the cause, and
  making it do so is for a later response.

## Discoveries

- 2026-12-17: `nearestAlarm` did not skip an alarm that was raised (it asked every alarm of
  `World.Alarms`), so a second wary npc walked to a raised alarm and raised it for nothing; milestone 1
  changed it, and `TestAWaryNpcWalksToTheNearestAlarmThatIsNotRaised` holds it.
- 2026-12-17: The tests of the answer run every system (`worldtest`), so they are of package `npc_test`
  in `npc/answer_test.go`; the tests of the reaction's walk to an alarm that is not raised are beside the
  other reactions, in `npc/reaction_test.go`, which call the system directly.

- 2026-12-17: `./scripts/go.sh run ./cmd/simulate -suspicion`: `alarm-answer-clear` sends the answerer
  at 6408 ms (the update `suspicion-alarm` raises its alarm in), it arrives at 11480 ms and clears the
  alarm at 19480 ms; `alarm-answer-decoy` is raised at 464 ms, arrived at at 3784 ms, and cleared at
  11784 ms; `alarm-answer-caught` arrives at 11928 ms and watches at 12720 ms. In *caught* the npc that
  raised the first alarm is roused again later and walks to the alarm in room C, since the one in room B
  is raised, and nobody answers that one: the answerer is watching.
- 2026-12-17: The steering that turns a watcher (`watch` in `npc/watch.go`) turns toward a subject and
  has nothing to turn to without one, so the look turns the body itself (`look` in `npc/answer.go`), at
  `LookTurnPerSecond`, with no subject; it stands as a watcher does and does not step aside.

### With a generated base

The answer reads the map only through the mesh (the walk to the alarm) and `World.Sees`, so it works on
any base the world can be made of. A generator decides how well a base answers by where it places
alarms against where the crew works: an alarm in a sector nobody's routine visits within `Reach` is
never answered and rings on, and one in a busy hub is answered in seconds. A check of the editor's
problem list (an alarm with no stop of any routine within `Reach`) would let a generated map be read
for it; it is one of the *Map checks for a generated base* of [goals.md](../goals.md#ideas-not-yet-placed),
and is not part of this plan.

### With open debt

- *Only the controlled body is a subject* (Suspicion, `debt.md`): the answerer is primed against
  whoever the player controls, wherever. As with spread, it is unease that stops below watching by
  itself.
- *Two npcs told to work at one thing wait on each other* (Mechanics), which milestone 3 of
  [a-crowd-arrives.md](./a-crowd-arrives.md) fixed (2026-12-17) before this plan started: the raiser stands on the
  alarm's tile after raising it, and the answerer walks to it. `ArriveReach`, and a walk that ends
  anywhere beginning the look, keep the answerer from waiting on the raiser; it may still nudge it.
- *A wary npc looks the same whatever it saw* (Suspicion): an answerer shows the same ring as a witness.
  Whether a player can tell an answerer from a witness is a question of the playtest. The ring and that
  line belong to milestone 2 of [suspicious-npcs-act.md](./suspicious-npcs-act.md), and this plan adds
  no look of its own.
- *The numbers of `Tuning.Suspicion` are chosen, not tuned*: those of `Tuning.Answer` join them.
- *The game ends the moment the outcome is decided* (Mechanics): unaffected.

## Where it went in docs

- [ ] `docs/explanation/world.md`: in Suspicion, the answer (who, how far, the walk, the look, the all
  clear), the floor (the highest an npc has, the answerer's the first), the reportable causes that
  `sawItItself` asks and `CauseAlarm` among those refused, and that a raised alarm is skipped by the walk
  to the nearest; in Decisions, why one answerer, why to the alarm, why priming and not a rate, why a
  raised alarm is skipped, and why the siren raises nobody else.
- [ ] `docs/explanation/interaction.md`: an alarm stays raised until it is reset or an answerer clears
  it (`ResetAlarm`).
- [ ] `docs/explanation/navigation.md`: an answer is a third thing that gives an npc an order, beside a
  routine and a reaction, and how it begins to look.
- [ ] `docs/explanation/audio.md`: the siren stops when an answerer clears the alarm.
- [ ] `docs/reference/events-and-topics.md`: `AlarmAnswered`, the npc movement system as a subscriber
  of `AlarmRaised`, and `CauseAlarm` among the causes of `NpcWary`.
- [ ] `docs/reference/components-and-entities.md`: the `AnswerComponent`.
- [ ] `docs/reference/scripts-and-commands.md` and `docs/explanation/profiling.md`: the `alarm-answer-*`
  scenarios of `-suspicion` and the `answer` line.
- [ ] `docs/explanation/client.md`: the console's `answer`, and what `what` says of an answerer.
