# Suspicious npcs act: they call for help, run, and tell each other what they saw

**A draft, written ahead at the owner's request (2026-12-16), and not started.** It is read
against the code again before its first milestone ([README.md](../README.md)). It was written
from the code at `3bcab9f`, beside the draft
[the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md), which it builds on and does not
repeat (*What the alarm plan does, and what this adds*, below). Its milestones are built at the places
[goals.md](../goals.md#the-order-the-active-plans-are-built-in) gives them: milestones 1 and 2 after the
alarm plan and milestone 3 of [hosts-the-player-is-not-holding.md](./hosts-the-player-is-not-holding.md),
and before [an-infected-npc-frenzies-before-it-turns.md](./an-infected-npc-frenzies-before-it-turns.md),
whose victim calls with the call of milestone 1; milestones 3 to 5 after that plan, whose milestone 2
builds the run that milestone 3 here uses. Milestone 5 waits for milestone 3 of the hosts plan.

For: two features of [goals.md](../goals.md), *A suspicious npc runs or calls for help* and *An npc
that saw an infection tells those near it*, each of which links here, and the Suspicion line of
[debt.md](../debt.md) *A wary npc looks the same whether it saw the player or a neighbor watch*, which
the call's cause and the runner's look speak to.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

An npc that sees the fever at work does more than watch or walk to an alarm. Far from an alarm, it
**calls for help**, and the npcs within earshot, seen or not, grow wary as if they had seen a watcher.
One that sees an infection close by **runs** from the body, and its run is a thing others see. And one
that saw an infection **tells** the npcs it meets which body it was, so that a host is known to people
who never saw it, and is watched by them whoever controls it. Each is seen in a `suspicion-call-*`,
`suspicion-run-*`, or `suspicion-tell-*` scenario of the simulator, which prints who heard, ran, or was
told and their peak levels, and in tests of the world.

## Context

Read [world.md](../../docs/explanation/world.md#suspicion) (Suspicion, the signals, spread, how a wary
npc reacts), [navigation.md](../../docs/explanation/navigation.md) (a watcher's back-away and a robot's
flee, which a runner reuses), and the draft
[the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md).

- **Suspicion** (`internal/game/world/suspicion_system.go`, `suspicion_tuning.go`). Each npc keeps one
  level, in thousandths of a point, of the body the player controls. In an update it does one thing: it
  rises by the signals it sees (`riseFor`: running 200 a second, a charge 400, infecting 400, out of
  place 150), or, if not watching, rises by **spread** from a watcher it sees (`spreadTo`: 100 a second
  within `SpreadReach`, 4 tiles, to `SpreadCap`, 400), or falls at `FallPerSecond` (130). It is wary from
  `WaryAt` (200) and watches from `WatchAt` (800). `watch` announces `NpcWary` with a `Cause` once each
  time an npc is roused from nothing: the signal that raised it most, or `CauseNone` for spread and the
  console.
- **Reactions** (`npc/reaction.go`). `onWary` asks the rows of `reactions` in order and takes the first
  that applies, once per rousing; its comment says that a feature adding a reaction "(running, calling
  for help) adds a row of reactions, and nothing else". The one row today is `ReactionAlarm`, taken by
  `sawItItself` (a cause other than `CauseNone`), which tells the npc to raise the alarm nearest by walk
  (`nearestAlarm`, which passes over a raised one). `NpcReacted` (`world/reaction.go`) is announced with the reaction and its tile.
- **Running** is a signal of the controlled body only (`isRunning`): faster than `RunningSpeed` (0.3).
  An npc that runs is not a subject, so nothing sees an npc run today.
- **Who infects** (`infection_system.go`): `isInfecting` is a signal; nothing keeps who was seen
  infecting, so no npc knows a host.

Words of this plan: a **call** (a call for help) is the one rise of suspicion that is heard and not
seen, given by a **caller**, an npc with a `CallComponent`: a wary npc where it stands (milestone 1), a
runner where it stops (milestone 3), and a frenzying victim that is not held
([an-infected-npc-frenzies-before-it-turns.md](./an-infected-npc-frenzies-before-it-turns.md), which
uses this call and builds no other); a **listener** is an npc within `Call.Reach` of a caller while it
calls; a **runner** is an npc with a run order (`RunComponent`, built by milestone 2 of the frenzy
plan), whether it runs from a body or for an alarm; a **known host** is a body an npc holds as
infected, because it saw it infect or was told; **telling** passes known hosts from one npc to another
near it.

### What the alarm plan does, and what this adds

The alarm plan gives a raised alarm **an answerer**: one npc, the nearest by walk within its `Reach`,
walks to the alarm already wary (a floor at `WaryAt`, `CauseAlarm`), looks for eight seconds, and clears
the alarm if it sees nothing. It decides that hearing the siren raises nobody else, and leaves "a call
heard and not seen" to this plan. This plan does not answer, walk anyone to a place, or touch the alarm,
the siren, `AnswerComponent`, or `CauseAlarm`:

| | The alarm plan | This plan |
|---|---|---|
| Who acts | the raiser walks to an alarm (built), one answerer walks to it | the caller stays put; the runner moves away; the teller talks where it is |
| Who is raised | the answerer only, by a floor | every listener, by a rate to `SpreadCap`; the told, by known hosts |
| Where | the alarm's tile | where the caller or teller stands |
| What it carries | that something is wrong | the call: that something is wrong; the tell: which body |
| New cause | `CauseAlarm`, refused by `sawItItself` | `CauseCall`, refused by `sawItItself`; `CauseTold`, taken by it: each an entry of the alarm plan's reportable causes |

Where they meet: the reaction table holds both the alarm and the call, and a sighting takes one
(milestone 1 says which); an answerer that hears a call keeps its floor (the alarm plan's floor, the
highest an npc has) and rises by the call too; a caller's `Call.AlarmWalk` is measured to the nearest
alarm that is not raised, since `nearestAlarm` skips a raised one (alarm plan, milestone 1); and an npc
told of a known host that answers an alarm watches that host if it sees it there.

### What this plan owns for the other plans

- **The call**, the one heard rise: `CallComponent`, the listeners, `Tuning.Call`, `CauseCall`, and
  `NpcCalled`. The frenzy plan's victim is a caller while it frenzies and is not held, with these
  numbers; it adds no reach, rate, cap, or cause of its own (the owner, 2026-12-16).
- **The order of the rises in an update**, written once in
  [world.md](../../docs/explanation/world.md#suspicion) by milestone 1 and extended by the plans after:
  the signals an npc sees, summed; else the higher of the heard rise (the call) and spread (from a
  watcher or a runner seen); else the fall, which stops at the npc's floor (the alarm plan). One-time
  raises (a corpse found, a tell) and the floor are applied after that one rise. The frenzy plan's
  victim, the found body's find, and the hosts plan's strange subjects each say where they go in it.

## Plan of work

1. **Call for help.** A row of `reactions` before the alarm, `ReactionCall`, taken by an npc that saw it
   itself (`sawItItself`) whose nearest alarm is a longer walk than `Call.AlarmWalk`, or that has none it
   can walk to: an alarm near is better than a call, and a call is for one too far to reach in time.
   The caller does not move: it is given a `CallComponent` (`call.go` of the world: `RemainingMs`) for
   `Call.CallMs`. The suspicion system gathers the callers at the start of an update, as it gathers
   watchers (every npc with a `CallComponent`, whoever gave it, so that the frenzy plan's victim is
   gathered with no change here), and gives each listener (an npc within `Call.Reach` of a caller in a
   straight line, through walls and shut doors, that is not the caller, infected, fallen, or controlled)
   the spread rate `SpreadPerSecond` while the call lasts, to `SpreadCap`, as a watcher seen would,
   whether or not it sees the caller; of several callers, one call is what it gains, never their sum.
   The order of the rises is written in [world.md](../../docs/explanation/world.md#suspicion) here, as
   *What this plan owns* gives it. A listener that becomes wary from a call does so with `CauseCall`,
   which this milestone adds to the reportable causes as refused, so a call never chains into another
   call or an alarm. `NpcCalled` (`Caller`, `Tile`) is announced once per call; the client plays the
   call from its place (a placeholder sound, [add-a-sound.md](../../docs/how-to/add-a-sound.md)). A group `Tuning.Call`
   (`call_tuning.go`), all **chosen, not tuned**: `CallMs` 2000 (so a call heard whole raises a calm
   listener to exactly `WaryAt`, 200 points), `Reach` 6 tiles (384 units, the next room or two, under
   the alarm's thirty tiles of siren), `AlarmWalk` 8 tiles (512 units). Tests in
   `npc/reaction_test.go` and `suspicion_call_test.go`: an npc that sees a run with no alarm in reach
   calls, and one beside an alarm raises it instead; a listener behind a wall becomes wary with
   `CauseCall` and does not react; one beyond `Reach` hears nothing; a listener that also sees a watcher
   gains the higher of the two rates, not both; one between two callers gains one call; an npc given a
   `CallComponent` by a test, not by a reaction, is heard as any caller; the same levels at steps of 8,
   16, and 33 ms. Simulator,
   in `SuspicionScenarios`: `suspicion-call` (the carrier runs in front of a witness in a room with no
   alarm within `AlarmWalk`, set by the scenario's `Setup` if the test map has none so far; two npcs in
   the next room, out of sight, become wary with `CauseCall`) and `suspicion-call-far` (the listeners
   are beyond `Reach`: no rise), each printing who heard and their peak levels. The console's `call`
   has the npc at the mouse call (cheats), and `what` says a caller's time left.
2. **The caller's look, and the cause shown.** A caller is drawn with its ring flashing while it calls,
   and a listener raised by a call has the ring of a wary npc as today; the debt line that a wary npc
   looks the same whatever raised it is cut to what is left (a witness and a neighbor of a watcher still
   look alike). `render/suspicion_render_system.go` reads `CallComponent`; the mark's pure parts are
   tested as `suspicionMarkAt` is (`render/suspicion_test.go`).
3. **Run.** A row of `reactions` before the call, `ReactionRun`, taken by an npc that became wary with
   `CauseInfecting` within `Run.Reach` of the body: one that sees an infection close by gets away first.
   The runner is given the run that milestone 2 of
   [an-infected-npc-frenzies-before-it-turns.md](./an-infected-npc-frenzies-before-it-turns.md) builds
   (`RunComponent`, with `From` the infecting body and `RemainingMs` set to `Run.Ms`, and no target, so it
   goes by `run` in `npc/watch.go` along `backAwayDirection` from `From` at `Run.Factor` of a walk), and
   when the run ends it calls for help where it stopped (milestone 1's call, whatever the alarm walk),
   and its order resumes as a watcher's does. There is one run and one speed: this milestone adds no
   factor, and `Tuning.Run` gains `Reach` and `Ms` beside the `Factor` that plan chose (the owner,
   2026-12-16). A runner **is seen**: the suspicion system counts an npc with a `RunComponent` as it
   counts a watcher for spread (an npc that sees a runner rises at `SpreadPerSecond` to `SpreadCap`),
   since the npcs' one level is of the controlled body and a runner is not a subject. A frenzying victim
   runs, so it is seen as a runner too; an npc that sees it and hears its call gains the higher of the
   two, by the order of the rises, and not both. Chosen: `Reach` 3 tiles, `Ms` 3000. Tests in
   `npc/watch_test.go` and `suspicion_run_test.go`: an npc beside an infection runs away and then calls;
   one that saw a run does not run; an npc that sees a runner grows wary and no further than `SpreadCap`;
   an npc that sees a frenzying victim run and hears it call rises by one rate; a runner in a dead end
   stops at its end. Simulator: `suspicion-run` (the carrier infects an npc beside a second, which runs
   out of the room and calls, and a third that sees it run grows wary). It prints the whole of what the
   infection sets off, the victim's frenzy among it (third owner decision, below).
4. **Tell.** An npc that sees an infection (the `isInfecting` signal, while it sees it) adds the
   infecting body to its **known hosts** (`KnownHostsComponent`, `known.go` of the world: a short slice
   of entities, kept sorted by id, no more than `Tell.MaxKnown`). Each update, an npc with known hosts
   that is not watching or running tells each npc within `Tell.Reach` that it sees, and that sees it, its
   known hosts; the told npc adds them, and becomes wary with `CauseTold` if it was calm (raised to
   `WaryAt`, a one-time raise, after the update's one rise). Telling takes `Tell.Ms` of the two standing
   within reach, and is cut off if either walks off, so that a tell is something a player can see and
   break up. `CauseTold` is added to the reportable causes as taken: a told npc may raise the alarm,
   since it knows something. A rise from a tell leaves `Subject` by the rule of milestone 3 of the hosts
   plan (a rise with no body of its own leaves it as it is). The console's `known` lists the known hosts
   of the npc at the mouse, and `what` says the count. Chosen: `Reach` 2 tiles, `Ms` 1500, `MaxKnown` 4.
   Tests in `known_test.go` and `npc/tell_test.go`: a witness of an infection knows the carrier; it tells
   a calm npc it meets, which knows it and is wary with `CauseTold`; a tell cut off halfway passes
   nothing; an infected npc keeps no known hosts and tells nothing; the same at every step. Simulator:
   `suspicion-tell` (a witness of an infection in room A walks its routine to room B and tells the npc
   there, which never saw it).
5. **Turn on a known host.** Waits for milestone 3 of
   [hosts-the-player-is-not-holding.md](./hosts-the-player-is-not-holding.md), which makes the
   suspicion system keep subjects beyond the held body. Every known host an npc sees is a subject for it,
   whoever controls it: an npc that sees a known host rises at `Tell.KnownPerSecond` (a signal, which
   watching the host follows from) and watches and backs from it as from the held body. So a host the
   player left where a witness saw it infect is watched by those who were told, and the player has to
   look everywhere they might have left a clue (goals.md). Chosen: `KnownPerSecond` 400 (as infecting:
   two seconds in sight to watch). Tests in `suspicion_known_test.go`: an npc that knows a left host and
   sees it watches it while the player holds another; one that does not know it does not. Simulator:
   `suspicion-known-left` (the carrier infects an npc in view of a witness, switches to another host, and
   the witness, and an npc it told, watch the left one).
6. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work touched
   (`reactions`, the comment of `reaction` that names running and calling, `Reaction`, `Cause`,
   `sawItItself`, `spreadTo`, the numbers), and make each say what is now true and nothing of what was or
   will be. The summary of the game at the top of `goals.md` says that a suspicious npc calls, runs, and
   tells; the two feature lines are deleted, or cut to what is left. The drafts still waiting (the
   frenzy, the found body) are read against the code and changed to match, and *What is shared* of
   `goals.md` says the call is built.

## Validation

- `./scripts/go.sh test ./internal/game/world/...` holds the tests of milestones 1 to 5.
- `./scripts/go.sh run ./cmd/simulate -suspicion` (and `simulation/suspicion_test.go`, which holds the
  same expectations) prints, for `suspicion-call`, the caller and two listeners wary with `CauseCall` and
  peaks of 200 to 400; for `suspicion-call-far`, none raised; for `suspicion-run`, the runner and the npc
  that saw it run, wary below `WatchAt`; for `suspicion-tell`, the told npc knowing the carrier; and for
  `suspicion-known-left`, the left host watched.
- **What must not change**: the existing `suspicion-*` scenarios keep their records, but
  `suspicion-alarm`, whose npc is beside an alarm and so still raises it (if its record moves, the
  milestone that moves it says why); the `-random` runs (no controlled body, so nobody is wary); the mesh
  hashes and entity ids (components, no entities); and the update of the default map within its noise
  (`cmd/scale`: a call is a check of the npcs within `Reach` for two seconds, and a tell a check of the
  npcs within two tiles of one that knows something).
- In the game, with `./scripts/run.sh`: run in front of a scientist in the mess hall, far from the
  alarms: it calls, and the scientists of the next room show the ring. Infect a scientist beside a
  second: the second runs and calls. Let a witness walk off and meet a third: the third shows the ring,
  and `known` at the mouse names the carrier.

## Progress

- [ ] Call for help.
- [ ] The caller's look, and the cause shown.
- [ ] Run.
- [ ] Tell.
- [ ] Turn on a known host.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-16: Call for help is first. It is one row of the reaction table, a component, and a rate the
  suspicion system already has (spread), and it is the response the alarm plan defers to this plan.
- 2026-12-16: A sighting takes one reaction, as the table says today, and the call is taken over the
  alarm only when the alarm is far (`AlarmWalk`). Both at once would double what one sighting does; the
  call alone everywhere would leave the alarms unused.
- 2026-12-16: A call is heard through walls in a straight line, and not by the walk. It is a cry for help; a
  walk through doors would make a locked door soundproof. Whether the hull or a shut door should muffle it
  is for the playtest.
- 2026-12-16: A heard call raises by spread's rate to spread's cap, and not to watching. The goals line
  says "raised as spread raises them"; it also keeps a call from making a base watch with nobody having
  seen anything, which `SpreadCap` exists for.
- 2026-12-16: A runner is seen as a watcher is, by spread, and not as a subject. The one level of an npc
  is of the controlled body; making a running npc a subject would have the npcs suspect each other, which
  nothing asks for.
- 2026-12-16: Telling carries which body, and so needs known hosts, which the alarm and the call do not
  carry. A told npc is wary at once, since it knows something, but watches only once it sees the host.
- 2026-12-16: **Decided by the owner**: *call for help* and the frenzy's shout are **one action**, the
  call, defined once here and used by both plans. A frenzying victim that is not held is a caller, with
  `Tuning.Call`'s reach, rate, and cap and `CauseCall`; the frenzy plan's `ShoutReach`, `ShoutPerSecond`,
  `ShoutCap`, and `CauseShout` are deleted. The call passes walls and shut doors (the decision above),
  so a door no longer silences a victim; it still cuts off its run to an alarm.
- 2026-12-16: **Decided by the owner**: a frenzying victim uses **the same run** as a runner: one
  mechanism (`RunComponent`, built by the frenzy plan's milestone 2) and one set of numbers
  (`Tuning.Run`, one `Factor`, 1.5, chosen). This plan's own factor of 1.4 is deleted. A runner is an npc
  with a run order, so a victim is seen as a runner; the order of the rises keeps its being seen and its
  call from adding up.
- 2026-12-16: **Decided by the owner**: the **whole cascade** of one infection is wanted together: a
  bystander within `Run.Reach` runs and calls, the victim runs for an alarm calling, the alarm is
  answered, and a witness tells what it saw. The frenzy is built after milestone 1 here and retuned
  against it, and each scenario that infects prints the whole of what follows, so that the cascade is
  read as one and stealth and force are both still played.
- 2026-12-16: Not part of this plan: *A watcher thwarts the infected further* (shut a door, keep a fixture
  between, stand in another's view), which is a watcher's act and not a wary npc's reaction, and a line of
  goals of its own.

## Discoveries

None yet. To check before milestone 1: which rooms of the test map are further than `AlarmWalk` from both
of its alarms, which decides whether `suspicion-call` needs its `Setup`.

**Open, for the owner** (not blocking): whether the witnesses of a frenzy learn that the victim is
infected. Today nobody learns who is infected but by milestone 4, of the carrier only; if the owner
wants it, it is a row of milestone 4 (a witness of a victim's frenzy adds the victim to its known hosts).

### With a generated base

Every reach of this plan is a distance and a look (`World.Sees`, the mesh for the alarm walk), so it
works on any base. A generator decides how a base answers through the alarms: a sector with none within
`AlarmWalk` of where the crew works is one where a sighting is called and not raised, so it spreads to
the next rooms and not to an answerer. A large base with a sparse crew hears few calls and tells few
people, a dense one many; `Call.Reach` and `Tell.Reach` are what a difficulty curve would turn
([lore-and-districts-with-a-difficulty-curve.md](./lore-and-districts-with-a-difficulty-curve.md)), in
`world.Tuning` so that it can.

### With open debt

- *A wary npc looks the same whatever it saw* (Suspicion): milestone 2 owns the ring and that line for
  every plan; the alarm's answerer and the found body's shaken npc add causes of the same ring and no look.
- *Spread between coworkers has no effect while every npc is a scientist* (Suspicion): a call raises at
  spread's rate whatever the roles; a coworker's call heard louder is for when there are roles to try it.
- *The numbers of `Tuning.Suspicion` are chosen, not tuned*: those of `Tuning.Call`, `Run`, and `Tell`
  join them.
- *`NpcAlerted` has no sound*: the call's sound is the first sound of suspicion, and a placeholder.
- *Only the controlled body is a subject* (Suspicion): milestone 5 is the second use of the subjects that
  [hosts-the-player-is-not-holding.md](./hosts-the-player-is-not-holding.md) builds.

## Where it went in docs

- [ ] `docs/explanation/world.md`: in Suspicion, the call (who calls, the victim among them, how far, the
  rate and the cap, `CauseCall`), the order of the rises in an update, the run (who, how, seen by
  spread), known hosts and telling, and turning on a known host;
  in Decisions, why the call over a far alarm only, why through walls, why a runner is not a subject, and
  why a tell carries the body.
- [ ] `docs/explanation/navigation.md`: a runner's run from a body, without a target (the run itself is
  written there by the frenzy plan).
- [ ] `docs/explanation/audio.md`: the sound of a call.
- [ ] `docs/explanation/client.md`: the caller's ring, the console's `call` and `known`, and what `what`
  says.
- [ ] `docs/reference/events-and-topics.md`: `NpcCalled`, `ReactionCall` and `ReactionRun`, and
  `CauseCall` and `CauseTold` among the causes of `NpcWary`.
- [ ] `docs/reference/components-and-entities.md`: `CallComponent`, the run of a runner on the
  `RunComponent`, and `KnownHostsComponent`.
- [ ] `docs/reference/scripts-and-commands.md` and `docs/explanation/profiling.md`: the new scenarios of
  `-suspicion`.
