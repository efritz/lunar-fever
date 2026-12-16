# A found body unsettles the npcs: a corpse is a signal of suspicion

**A draft, written ahead at the owner's request (2026-12-16), and not started.** It is read
against the code again before its first milestone ([README.md](../README.md)). It was written
from the code at `b2b136d`.

**Depends on** [the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md), through its
milestone 3 (the look, and the all clear): this plan ends at an alarm raised, and that plan is what
answers it, and that plan builds the floor and the reportable causes this one adds to. It is built
after that one, after milestone 3 of [hosts-the-player-is-not-holding.md](./hosts-the-player-is-not-holding.md)
(which says what a rise with no body of its own does to `Subject`), and after milestone 1 of
[suspicious-npcs-act.md](./suspicious-npcs-act.md) (which writes the order of the rises in an update),
at the place [goals.md](../goals.md#the-order-the-active-plans-are-built-in) gives it, and is read
against the code they leave.

For: the feature *A found body unsettles the npcs* in [goals.md](../goals.md), asked for by the
owner through the supervisor on 2026-12-16, after the comparison of the early design document with
the game (its Trust appendix: "a murdered body is found" lowers the trust of the whole base).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

An npc that sees a fallen scientist for the first time is shaken by it: its suspicion jumps to
wary, it raises the alarm as a wary npc does today, and it stays uneasy (wary, with the wider cone)
for a long while after, so that a base with bodies lying in it grows harder to move through. A body
the player is seen standing over is a signal of its own. **No npc learns who is infected**: a
corpse says that something is wrong in the base, not which body it is in, and an infected corpse is
found as an uninfected one is. It is seen in the simulator (`suspicion-corpse-*` scenarios: the
finder's peak and the update it turns wary in), in tests of the world, and in the game, where a
body left in a corridor makes the next passer-by wary and send for the alarm.

## Context

Read [world.md](../../docs/explanation/world.md#suspicion) (Suspicion, Health and death, and The
controlled body) and [navigation.md](../../docs/explanation/navigation.md) for what a watcher does.

- **Suspicion** is a level on the `SuspicionComponent` of each npc (`internal/game/world/suspicion.go`),
  of whoever the player controls. The suspicion system (`suspicion_system.go`) works out once an
  update which rows of `signals` the controlled body shows, and each npc that sees it
  (`World.Sees`) rises by their rates; one that does not falls at `FallPerSecond`, unless it sees a
  watcher (spread, capped at `SpreadCap`). `watch` turns an npc wary at `WaryAt` (announcing
  `NpcWary` with a `Cause`) and a watcher at `WatchAt` (announcing `NpcAlerted`). The numbers are
  `Tuning.Suspicion` (`suspicion_tuning.go`).
- **Every signal today is of the subject**: something the controlled body is doing. A corpse is
  not: it is a thing in the world that an npc comes across. So this plan adds a second kind of
  rise beside the signals and spread, and a row of `signals` for the part that is of the subject.
- **A fallen scientist** stays in the world and the scientist group with a lying body
  (`World.Fallen`, `health_system.go`). Infected or not, it looks the same. A robot's wreck is not a
  scientist and is not a corpse here (robots are set dressing, `debt.md`).
- **A wary npc reacts** (`npc/reaction.go`): one that became wary of a `Cause` that `sawItItself`
  takes walks to the nearest alarm (`ReactionAlarm`), and the nearest other npc answers it
  ([the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md), which makes `sawItItself` ask a set
  of reportable causes, adds `CauseAlarm` to it as refused, and gives the suspicion system a floor, the
  highest an npc has, with the answerer's as its first line).
- **The simulator** (`internal/game/world/simulation`) has `SuspicionScenarios` in `suspicion.go`
  on the test map, with a scripted carrier standing in for the player and `SuspicionRecord`s of each
  npc's peak and the update it began to watch. An `Actor` cannot start fallen today.

Words of this plan: **found** is an npc's first sight of a given corpse; **shaken** is the time
after a find in which an npc's suspicion does not fall below a floor.

## Plan of work

1. **A found corpse raises suspicion, once, and holds a floor.** The `SuspicionComponent` gains
   `Found []entity.Entity` (the corpses this npc has found, in the order found) and `ShakenMs` (what
   is left of its unease). The suspicion system, after the update's one rise and before the floor (the
   order of the rises that milestone 1 of the suspicious plan writes, where a find is a one-time raise),
   asks of each npc that is up, not infected, and not controlled, whether it sees a fallen scientist
   it has not found (`World.Sees` with `CorpseReach` and its cone, the corpses walked in the order of
   the scientist collection; a corpse is never the observer). On a find the level is raised to at
   least `CorpseFoundAt`, `ShakenMs` is set to `CorpseShakenMs`, and the corpse is added to `Found`.
   While `ShakenMs` is above zero the npc has a floor of `CorpseFloor`, a second line of the alarm plan's
   `floorOf` (so an answerer that is shaken falls to the higher of the two), and `ShakenMs` counts down
   by the milliseconds of the update, so any step length gives the same levels. A find in an update is
   alerted for `CauseCorpse`, a new `Cause`, added to the reportable causes as taken, so the finder walks
   to the alarm (the nearest not raised). A find leaves `Subject` by the rule of milestone 3 of the hosts
   plan, since it has no body of its own. The corpse's `Infected` state is not read. New numbers, all **chosen, not tuned**:
   `CorpseReach` 5 tiles (`SightReach`), `CorpseFoundAt` 350 points (wary, below watching),
   `CorpseFloor` 250 (still wary, so the wider cone holds), `CorpseShakenMs` 90,000 (a minute and a
   half). Checked by tests of the world in `suspicion_corpse_test.go`: a find makes an npc wary with
   `CauseCorpse` and sends it to an alarm; the same corpse seen again raises nothing; a second corpse
   restarts the unease; a wall between them finds nothing; the level is the same at steps of 1, 16,
   and 33 ms; and an infected corpse gives exactly the levels an uninfected one does.
2. **Standing over a body is a signal.** A row of `signals`, `beside a corpse`: the controlled body is
   within `BesideCorpseReach` of a fallen scientist (the corpse found through the body index, nearest
   first, so the order of the collection does not matter), at `BesideCorpsePerSecond`, `CauseCorpse`.
   It is the subject's, so a witness rises by it as by running, and it covers looting, which is done
   from beside the body. Chosen: `BesideCorpseReach` 96 units (`InfectionReach`), `BesideCorpsePerSecond`
   250 (watching in about three seconds with the find, a little quicker than running). Tests in the same
   file: a witness of a body standing over a corpse rises at the rate; one that does not see the body
   rises only by the find.
3. **Corpses in the simulator.** `Actor.Fallen` starts an actor fallen (laid down by `world.Damage`
   before the first update, so it is announced as any death is), and `SuspicionScenarios` gains
   `suspicion-corpse-found` (an npc walks round the wall stub of room A onto a corpse: it turns wary
   with the find, and its record shows the peak at `CorpseFoundAt` and no watch),
   `suspicion-corpse-hidden` (the corpse behind the stub, never in sight: no rise), and
   `suspicion-corpse-beside` (the carrier stands over the corpse in the finder's sight: it watches).
   `SuspicionRecord` gains the update an npc turned wary in, so a find is seen in the output. The
   console gains `corpse` (lays the scientist at the mouse down, cheats) and `what` says `shaken` and
   how long, by the conventions for a new state ([conventions.md](../../docs/reference/conventions.md#code)).
4. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work touched
   (`signals`, `Cause`, `SuspicionComponent`, the numbers), and make each say what is now true and
   nothing of what was or will be. The summary of the game at the top of `goals.md` names the corpse
   among what makes a human suspicious.

## Validation

- `./scripts/go.sh test ./internal/game/world/...` holds the tests of milestones 1 and 2, among them
  the one that an infected and an uninfected corpse give the same levels: the guard that npcs never
  learn who is infected.
- `./scripts/go.sh run ./cmd/simulate -suspicion` (and `simulation/suspicion_test.go`, which holds
  the same expectations) prints, for `suspicion-corpse-found`, a wary update and a peak of 350 with
  no watch; for `-hidden`, a peak of 0; for `-beside`, a watch.
- **What must not change**: the existing `suspicion-*` and `infection-*` scenarios, which have no
  corpse in them (their records stay as they are, but for the new wary column); the `-random` runs,
  which have no controlled body and so raise no suspicion; the mesh hashes and entity ids (no entity
  is made). Scenarios with a death and a carrier (the poison and breach ones) may now turn npcs wary:
  each that does is read and its expectation changed with a line of why.
- In the game: run `./scripts/run.sh`, lay a scientist down with the console's `corpse` in a
  corridor of the default map, and watch the next npc that comes round the corner turn wary and walk
  to an alarm. The `screenshot` skill can hold the frames.

## Progress

- [ ] A found corpse raises suspicion once and holds a floor.
- [ ] Standing over a body is a signal.
- [ ] Corpses in the simulator, and the console's `corpse`.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-16: A find is a one-time raise and a floor that lasts, and not a rate while the corpse is
  in sight. A corpse lies forever, so a rate would keep every npc that walks past it suspicious for
  as long as it is seen, and one in a busy corridor would hold the whole crew at watching; and with
  `FallPerSecond` at 130 a one-time raise with no floor is gone in under three seconds. The floor is
  the nearest the game comes to the design document's Communal trust (a base-wide limit set by events)
  while keeping suspicion per npc, which the owner wants kept.
- 2026-12-16: A find raises suspicion of whoever the player controls, wherever they are, because the
  component has no other subject. It is unease and not an accusation: it stops below `WatchAt`, so it
  never makes an npc watch or back away by itself. A subject of its own per corpse would be the start
  of knowing who is infected, which is the open goal *An npc that saw an infection tells those near it*,
  and is left to it.
- 2026-12-16: Found corpses are kept per observer as a slice, and not as a flag on the corpse, so that
  each npc is shaken by its own find. A base has few deaths, so the slice is short and the walk over
  corpses is the scientists times the fallen, each a look through the walls only when in reach.
- 2026-12-16: A find is not spread. An npc that finds a body is not a watcher, so it makes no one wary
  by being seen. Telling others what was found is *An npc that saw an infection tells those near it*.

## Discoveries

None yet.

### With a generated base

Nothing of this reads the map but through `World.Sees` and the body index, so it works on any base
that the world can be made of. Two things a generator gains: a level can place corpses at the start
(`npc.Spawn` with the fallen flag of milestone 3 carried over to levels, if wanted), which begins the
crew uneasy where they lie and is a lever of difficulty; and long sight lines make finds come sooner,
so a generator that makes open halls makes corpses worth more. A corpse placed by a generator is
found by nobody until seen, so the order the generator places things in does not matter.

### With open debt

- *Only the controlled body is a subject* (Suspicion, `debt.md`): a find raises suspicion of a body
  that was nowhere near. Accepted (second decision), and the line gains that a find is of the
  controlled body too.
- *A wary npc looks the same whatever it saw* (Suspicion): a shaken npc is one more cause of the same
  ring. The playtest asks whether a player can tell why a crowd went wary; if not, the ring wants a
  cause, which is that line's work, owned by milestone 2 of
  [suspicious-npcs-act.md](./suspicious-npcs-act.md); this plan adds no look.
- *Nothing answers an alarm*: answered by the plan this one depends on. A finder's alarm brings the
  nearest npc, primed, to the alarm; if the corpse is in its sight from there it finds it too and is
  shaken, so a body near an alarm unsettles two npcs. The answerer's floor (held at `WaryAt` while it
  answers) and this plan's `CorpseFloor` are two lines of the one floor that plan builds.
- *The numbers of `Tuning.Suspicion` are chosen, not tuned*: four more join them.
- *Two npcs stall nose to nose and lie as corpses* (Physics): in a run with a player those corpses
  would now shake the crew; the random runs have no player, so the measured numbers there stand.

## Where it went in docs

- [ ] `docs/explanation/world.md`: in Suspicion, the find, the floor, the new signal and `CauseCorpse`;
  in Decisions, why a find is a raise and a floor and not a rate, and why it is of the controlled body.
- [ ] `docs/reference/events-and-topics.md`: `CauseCorpse` among the causes of `NpcWary` and `NpcAlerted`.
- [ ] `docs/reference/components-and-entities.md`: `Found` and `ShakenMs` of the `SuspicionComponent`.
- [ ] `docs/explanation/client.md`: the console's `corpse`, and what `what` says of a shaken npc.
