# A crowd arrives: npcs that share corridors, lanes, and stops get where they are sent

**A draft, written ahead at the owner's request (2026-12-16), and not started.** It is read
against the code again before its first milestone ([README.md](../README.md)). It was written
from the code at `3bcab9f`.

For: the navigation items of the Mechanics and Performance sections of [debt.md](../debt.md),
each of which links here: *Some npcs of the random scenarios of `-map default` with a crowd never
arrive* (the step-aside ping-pong, the deadlocks, and the lanes without fairness), *Two npcs told
to work at one thing wait on each other for the whole work timeout*, and *A crowd that keeps a
routine to a few shared stops costs the movement system a third more*. It is a plan of debt, which
[goals.md](../goals.md) puts before the parts of features that need it: every feature of the npcs is
measured in the simulator, and a crowd that stalls skews every scenario a feature adds. Milestones 1
to 3 come first of the active plans
([goals.md](../goals.md#the-order-the-active-plans-are-built-in)), before the alarm, the suspicious
npcs, the frenzy, and the found body pin their scenarios to exact updates; milestone 4 waits for nothing
and starts any time.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A crowd on the default base gets where it is sent. Today 56 of the 400 npcs of
`./scripts/go.sh run ./cmd/simulate -fixed=false -map default -random 10 -crowd 39` never arrive,
about 13 of them stalled behind an idle npc in a 1-wide corridor and about 10 in deadlocks. When this
is done the idle and deadlocked counts of that run are near nothing, an npc that waits for a lane is
let through within a bound, two npcs sent to work at one thing take turns instead of waiting out the
60-second timeout, and the cost of a crowd on shared stops is known and brought down. It is seen in
the `blocked` lines that `cmd/simulate` prints for random runs, in new fixed and routine scenarios,
and in `cmd/scale -routines`.

## Context

Read [navigation.md](../../docs/explanation/navigation.md) whole (the steps of an update, step
aside, lanes, standoffs, the work of an order) and [profiling.md](../../docs/explanation/profiling.md)
(how a run is compared before and after). The packages are held to determinism
([layering.md](../../docs/reference/layering.md#determinism)).

- **Step aside** (`internal/game/world/npc/step_aside.go`). Once an update, `askers()` makes a map
  from each body that has stopped an npc for at least `StepAside.DelayMs` (300 ms) to the one npc it
  has stopped **for the longest**, and `chooseGoal` (`npc_update.go`) has an idle npc that is in the
  map look for a place with `stepAsidePoint(npc, position, asker)`: the cheapest place within
  `MaxDistance` that keeps `MinClearance` from the next `PathLength` of that one asker's path, is
  clear of other bodies, and is reached without passing the asker. It looks again after `CooldownMs`
  (1000 ms). With askers waiting on both sides of an idle npc in a 1-wide corridor, the longest asker
  changes as the npc moves, and the npc steps toward one and then toward the other: the
  **ping-pong** of the debt line. `negotiateLane` (`npc/lanes.go`) and `planRoute` call
  `beginStepAside` for one asker too, with `forLane`.
- **What the simulator calls a block** (`internal/game/world/simulation/block.go`): at the end of a
  run, an npc that set out and did not arrive is `moving`, `idle` (stopped by, or queued behind, a body
  with nowhere to go), `deadlock` (in or behind a ring of npcs each stopped for the next), or `busy`.
  `Summary` (`summary.go`) counts them, and `cmd/simulate` prints them for the random runs.
- **Lanes** (`npc/lanes.go`). `laneReservations` keeps who holds each lane; `negotiateLane` claims the
  next lane of the route or waits `Lanes.Standoff` short of it while `opposing` finds a holder coming
  the other way. Whom a non-firm (reroute or wait) npc waits for is `holdsLane`, which accepts every
  holder, stuck or not; a firm (hold or shove) npc counts only `holdsFirm`, which leaves out a stuck
  one. Nothing counts how long an npc has waited, so a lane with a stream of npcs one way **starves**
  one waiting the other way.
- **The work of an order** (`npc/work.go`, `work`). An npc told to work at a thing walks to the mesh
  point nearest it, and once stopped asks `world.InteractableInReachOf`, which gives **the nearest
  thing in reach**; if that is not the work's target it walks to the place again. A second npc that
  stops nearer a doorway than the thing finds the doorway, walks back to where it began, and waits
  out `Patience.WorkTimeoutMs` (60 s). It reproduces in `DeliveryScenarios`
  (`simulation/routine.go`) with a second freight handler started on rows 5 to 7 of column 3; the
  exact link between the destination it picks and `work` is not found.
- **A crowd on shared stops** costs 3.9 ms against 2.6 ms, and 170 KB against 34 KB a step, at 768
  npcs on 256 rooms (`./scripts/go.sh run ./cmd/scale -routines`, [scripts and
  commands](../../docs/reference/scripts-and-commands.md)). Where is not looked at.
- **The mesh hashes** (`navmesh/golden_test.go`, `world/level/mesh_golden_test.go`) hold the mesh;
  nothing in this plan changes the mesh, so every hash stays.

Words of this plan: an **asker** is an npc stopped by a body for at least `DelayMs`, which asks it to
move; the **askers of a body** are all of them, not only the longest; **starving** is waiting for a
lane while npcs keep coming through it the other way.

## Plan of work

1. **Step aside for every asker.** `askers()` keeps, for each body, every npc it has stopped past
   `DelayMs` (a slice per body, reused between updates, in the order of the npc collection so that it
   is deterministic, longest first), and `stepAsidePoint` takes them all: a place counts as clear only
   if it keeps `MinClearance` from the path ahead of each asker, its clearance cost is of the nearest
   of those paths, and every asker is an obstruction the walk to it may not pass. Where no place clears
   them all (the 1-wide corridor with an asker at each end), it falls back to the place for the longest
   asker, as today, and **keeps that asker** until it has arrived or `StepAside.CommitMs` has passed, so
   that it walks out of the corridor one way instead of turning back at each cooldown. New number,
   chosen and not tuned: `Tuning.StepAside.CommitMs` 3000 (three cooldowns, long enough to walk four tiles at
   a walk). Tests in `npc/step_aside_test.go`: an idle npc in the middle of a 1-wide corridor with an
   asker at each end walks out by one end and does not turn back; one in a room with askers on two
   sides takes a place clear of both paths; with one asker the place is the one chosen today (the
   existing tests stand). Check: in `-map default -random 10 -crowd 39`, `idle` goes from about 13
   toward 0 (the aim, chosen: 3 or fewer), and no other count gets worse by more than its noise between
   seeds 1 to 3.
2. **Lanes are fair, and a stuck holder is not waited for.** `laneReservations` keeps, per lane and end,
   how long the npc that has waited there longest has waited, in milliseconds summed from the steps, as the work and routine timers count. An npc about to go
   into a lane does not claim it while an npc has waited at the other end longer than
   `Lanes.FairAfterMs`, and waits instead, so the stream stops and the waiter goes through; a holder
   inside the lane is never sent back by this. `holdsLane` leaves out a holder that is `Stuck`, as
   `holdsFirm` does, so a non-firm npc does not wait on a claim that is going nowhere. New number,
   chosen: `Tuning.Lanes.FairAfterMs` 4000 (about the time two npcs take to go through a 4-tile lane). Tests
   in `npc/lanes_test.go`: a stream of npcs through a doorway one way lets one waiting the other way
   through within `FairAfterMs` and a walk of the lane; a reroute npc does not wait for a stuck holder;
   two npcs that meet in a lane still resolve by the standoff (`standoff_test.go` stands). Check: the
   `deadlock` count of the same run, and the fixed scenarios whose npcs meet in a doorway, read before
   and after.
3. **Two npcs take turns at one thing.** `work` (`npc/work.go`) asks whether **the work's target** is
   within reach of the npc (`world.InReachOf`, beside `InteractableInReachOf`, which is given the target
   so that a doorway nearer to the npc does not hide it, and which `Interact` asks as well), and an npc
   that has stopped within reach of it, short of the place it was sent to, asks there instead of
   walking to the place again. Done: the behavior is held by `npc/work_test.go` and by
   `TestTwoNpcsAtOneLockerTakeTurns` in `simulation/routine_test.go`. The scenario `routine-delivery-pair`
   of the draft is dropped (see the decisions).
4. **A crowd on shared stops costs what one walking to random places does.** Profile
   `cmd/scale -routines` at 768 npcs on 256 rooms against the same without `-routines` (the
   `profile-game` and `engine-scale` skills), write where the extra third and the five times the bytes
   go in the discoveries, and fix the largest part. What is likely, from the code and not measured: the
   destinations of a crowd at one stop (`destinations.go`, which looks at rings of places around one
   target for each npc), the lanes into a shared room, or the step-aside search of milestone 1 run by
   more npcs. The aim, chosen: within 15% of the time and twice the bytes of the random walk at that
   size. Check: the rows of the Scale section of `profiling.md` taken again.
5. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work touched
   (`askers`, `stepAsidePoint`, `holdsLane`, `negotiateLane`, `InteractableInReachOf` in `work`, the
   numbers of the random runs, `CommitMs`, `FairAfterMs`), and make each say what is now true and
   nothing of what was or will be. The debt lines this plan serves are deleted, or cut to what is left.

## Validation

- `./scripts/go.sh test ./internal/game/world/npc/... ./internal/game/world/simulation/...` holds the
  tests of milestones 1 to 3.
- `./scripts/go.sh run ./cmd/simulate -fixed=false -map default -random 10 -crowd 39`, seeds 1 to 3,
  before and after each of milestones 1 and 2: the `idle` and `deadlock` counts fall, and the arrived
  count rises from 344 of 400. The aim for the whole plan, chosen: 380 or more of 400 at the default
  60 s, with `idle` and `deadlock` 3 or fewer each.
- `./scripts/go.sh run ./cmd/simulate` (the fixed scenarios) and `-routine`: every expectation of
  `simulation/scenarios_test.go` and `routine_test.go` holds, or is changed with a line of why in the
  commit.
- `./scripts/go.sh run ./cmd/scale -routines -rooms 256` and the same without `-routines`, for
  milestone 4.
- **What must not change**: the mesh hashes (no milestone touches the mesh), the entity ids, the
  update of the default map with ten npcs within its noise (`cmd/scale`), and determinism: the same
  run twice prints the same, at steps of 8 and 16 ms (`simulation_determinism` lint holds the maps
  that are walked).

## Progress

- [x] 2026-12-17: Step aside for every asker.
- [x] 2026-12-17: Lanes are fair, and a stuck holder is not waited for.
- [x] 2026-12-17: Two npcs take turns at one thing.
- [x] 2026-12-17: A crowd on shared stops costs what one walking to random places does. Bytes reached (1.4 times), time not (see the discoveries).
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-16: The ping-pong is fixed first. It is diagnosed (the longest asker changes as the npc
  moves), its fix is in one file, and it is the largest stalled count of the random run. Lanes and the
  shared work stop come after, since a fix of either is read against a run that the ping-pong no
  longer muddies.
- 2026-12-16: An idle npc that cannot clear every asker commits to one, instead of standing still.
  Standing still keeps both askers waiting for good; walking out one end lets that side through and
  frees the other once it is out.
- 2026-12-16: Fairness is by how long an npc has waited, in milliseconds summed from the steps, and
  not by a queue of turns or a count of updates. A count of updates would give a different answer at a
  step of 8 ms than at 16 ms; milliseconds summed are what the routine and work timers keep.
- 2026-12-17: Milestone 3 asks at the place the npc has stopped at, and does not wait for the place.
  The draft expected a second npc to wait where it stands until the thing is free; there is nothing to
  wait for, since taking out and putting in at a locker is done at once, and a first npc that has done
  its work stays at the place for good. The scenario `routine-delivery-pair` is dropped: no start of a
  second handler in `DeliveryScenarios` reproduced the stall through the routine, which gives up a stop
  by its own time (`Routines.GiveUpMs`), and the stall is reproduced by two npcs told to work at one
  locker (`TestTwoNpcsAtOneLockerTakeTurns`: five pairs of starts, each of which timed out at 60 s before).
- 2026-12-16: Not part of this plan, and left as lines of debt: the nose-to-nose stall in a 1-wide
  corridor that `BlockedMs` misses (its suffocation is not diagnosed, and may be the air and not the
  walk), the few npcs pinned off the mesh with thousands of frames of obstacle contact (not diagnosed),
  and the editor's check of an npc placed with no way past the bodies in its way. Each is read again
  once this plan's runs are clean, when it is easier to see.

## Discoveries

- Milestone 1, read against the code at `adc06a08`: the random run of `-map default -random 10 -crowd 39`
  no longer ends with the counts the Goal cites. Seeds 1 to 3 end with `idle` 5, 4, 2 and `deadlock` 5, 2, 0
  and 344, 345, 343 of 400 arrived, before and after milestone 1 alike (seed 1 prints the same lines; seeds 2
  and 3 differ only in the contact and stuck totals by under 2%). The ping-pong is not what stalls those npcs
  any more, or not in these seeds, so the aim of `idle` 3 or fewer is read against what the two other
  milestones do. The behavior is held by `TestStepAsideCommitsInCorridor` in `npc/step_aside_test.go`.

- Milestone 2, seeds 1 to 3 of the same run (arrived, `idle`, `deadlock`, summed or listed by seed):
  after milestone 1: 344, 345, 343 (1032); 5, 4, 2; 5, 2, 0. With `holdsLane` leaving out a stuck
  holder and no fairness: 346, 371, 353 (1070); 2, 2, 3; 5, 2, 4. With the fairness as first written
  (a fair wait of any length): 342, 347, 349; 0, 0, 1; 8, 5, 8, so it made rings of waiting npcs and
  is capped at `FairAfterMs` (`laneReservations.yield`). With the cap: 346, 350, 339 (1035); 1, 2, 2;
  0, 4, 3. At `FairAfterMs` 8000 with the cap: 351, 354, 361 (1066); 7, 4, 0; 8, 2, 3. The runs are
  chaotic, so a difference of a few npcs or of a deadlock is no more than noise between configurations,
  and the stuck-holder change alone accounts for most of the arrival gain. The fair wait is kept at the
  plan's 4000 ms, chosen and not tuned. It is held at the reservations by `TestLaneReservationsStarved`
  and `TestLaneReservationsYield`, and a stream of 12 npcs through the corridor from room B to room C
  one way with one npc waiting at the other end is the scenario `corridor-stream`, which arrives. A
  scenario where the stream outlasts the wait is hard to make: the first shapes of it jammed at the
  stream's own destination beside the corridor mouth, which blocked the waiter whatever was done.
- The plan's aim for the whole run (380 or more of 400, `idle` and `deadlock` 3 or fewer) is not reached
  by milestones 1 and 2: the ending counts are 339 to 350 of 400. The npcs that do not arrive are mostly
  `moving` ones that are late, not stalled ones.


- Milestone 4, `cmd/scale -rooms 256 -npcs 768`, random walks against `-routines`, before: 2.94 ms and
  34.8 KB a step against 4.09 ms and 174 KB, at a load of 3 to 7 (the p50 is 2.67 against 2.96 ms; the
  gap is the mean, which the p99 of 13 against 29 ms carries). The CPU profile put 0.69 s of 5.3 s in
  `npcMovementSystem.destination` (0.50 s of it in the loop over the candidate places, each asking
  `free` of every place spoken for, which was every npc's destination: 768 of them, for up to 90
  candidates) and its allocations at 520 MB of 1.5 GB (the `taken` slice, rebuilt from every npc per
  call). Only places within the rings of the anchor can matter, so `destination` keeps those, and its
  `taken`, `candidates`, and triangles are scratch of the system: the digest is unchanged. A second
  allocation, `world.WearsSuit` making a list of what is carried (70 MB), is now `FindCarried`, and
  random walks gain from it too. After: 3.9 ms and 31 KB against 3.2 ms and 22 KB (1.4 times the
  bytes, the aim being twice), 3.8 to 3.9 against 2.9 to 3.2 ms in four measurements: **+23% to +33%
  of time, and the aim of 15% is not reached.** What is left is not shared stops: `destination` is 9%
  and the rest is `planRoute` (`PlanWhere` 1.04 s against 0.64 s, 21% against 16%), since the handlers
  walk long routes and set out together. A fix would be to spread replans over steps, which changes
  when npcs move and is left as the debt line.

### With a generated base

A generated base has more of what stalls a crowd: long 1-wide corridors, doorways between many rooms,
and routines whose crews share stops. Each milestone is held to the mesh and to the bodies near an npc,
never to a room of the default map, so it carries over; what a generator should be told by this plan is
the cost of a corridor: one longer than `StepAside.MaxDistance` (seven tiles) with traffic both ways has
no place to step aside in, and a lane whose length times its traffic is over what `FairAfterMs` allows
starves whoever waits at its far end. A check of the editor's problem list for a 1-wide corridor longer
than that would let a generated map be read for it; it is one of the *Map checks for a generated base*
of [goals.md](../goals.md#ideas-not-yet-placed), and is not part of this plan. `cmd/scale` builds
bases of any size, and milestone 4 measures on the largest it is run at.

### With open debt

- *Two npcs stall nose to nose in a 1-wide corridor* (Physics): left out, above. A fix of the lanes may
  change how often it happens in seed 3.
- *Nothing asks that an npc placed in the editor has any way of dealing with the bodies in its way*
  (Objects): left out, above.
- The plans of features that add npcs to a scenario (the alarm's answerer, the found body, the frenzy)
  read their scenarios against the runs of this plan, and their numbers move with it where npcs meet.

## Where it went in docs

- [ ] `docs/explanation/navigation.md`: an idle npc steps aside for every asker, and commits to one
  where it cannot clear them all; a lane is fair after `FairAfterMs`, and a stuck holder is not waited
  for; an npc at work asks for its target and not the nearest thing; in Decisions, why every asker, why a
  commit, and why fairness by time waited.
- [x] 2026-12-17: `docs/explanation/profiling.md`: the Scale rows of `-routines` taken again, and the random run's
  counts if the page cites them.
- [x] 2026-12-17: `docs/reference/scripts-and-commands.md`: dropped, no scenario was added to `-routine`.
