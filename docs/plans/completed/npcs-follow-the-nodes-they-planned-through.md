# Npcs follow the nodes they planned through

For: "Every npc that is walking plans its whole route on every update" in
[debt.md](../debt.md), under Performance. The owner asked on 2026-11-30 for this to be
drafted on a branch once the three steps before it were on `main`, and later that day,
having seen what the draft did to the simulator's totals, for it to be finished on `main`.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to.

## Goal

An npc that is walking searches the navigation graph for its way about twice a second and
not on every update, and walks as well as it did. In between it follows the nodes it found:
it works out only the way through what is left of them from where it now stands. The
simulator's `-telemetry` shows `npcMovementSystem` cheaper, and its totals (arrived, stuck,
contact) no worse.

## Context

- How an npc is walked is in [../../navigation.md](../../navigation.md). `npcUpdate.plan`
  (`internal/game/world/npc/npc_update.go`) is where a way is planned, and on `main` it
  already gives an npc that has not moved the way it planned last
  (`plannedRoute.from`, `internal/game/world/npc/pathfinding_component.go`).
- A plan (`Mesh.PlanWhere`, `internal/game/maps/navmesh/mesh.go`) is three things: finding
  the nodes at the two ends, searching the graph for the nodes between them, and
  straightening a path through those nodes with a funnel. The search is the cost.
- What a plan is worked out from, and how seldom each of those changes, was measured by
  the audit of 2026-11-30 and the study after it
  ([../../profiling.md](../../profiling.md#what-is-expensive-today)): the goal changes in
  0.12% of plans, the blocked spots hardly ever, the mesh and the locks only when the
  player acts. Other npcs are not part of a plan: they act on what comes after it.

The *nodes* of a way are the nodes of the navigation graph it passes through, in order
(the `route` that `PlanWhere` returns). An npc *follows* them when it is given the way
through them from where it is, without a search.

## Plan of work

1. **A plan is split into its parts.** `Mesh.Locate` is the node a way from a position
   starts in, `Mesh.End` the node and point it ends at, and `Mesh.Follow` the waypoints
   through given nodes. `PlanWhere` is written with them and returns what it returned.
2. **An npc follows the nodes it holds.** `npcUpdate.follow` gives the way through what is
   left of the held nodes when the goal, the blocked spots, the mesh, and the locks are
   what the nodes were searched for with, and the npc is in one of them. An npc that has
   been pushed or carried out of them is searched for again, and so is one whose nodes are
   half a second old (`routeRefreshMs`), or a tenth of one if no way was clear of its
   blocked spots (`fallbackRefreshMs`).
3. **An npc with a `CanEnter` follows too.** What `CanEnter` answers cannot be compared
   with what it answered, so every node of the way that is held is asked of it again on
   every update (`npcUpdate.mayEnter`), after the nodes behind the npc are let go. An npc
   never walks on into a room that has just been shut to it. That there is no way is not
   held for such an npc, since a room may have been opened to it.
4. **The divergence is held by a test.** `TestFollowedWaysAreNearlyAlwaysTheWaysASearchWouldGive`
   (`internal/game/world/npc/divergence_test.go`) walks twelve npcs about the test map for
   a minute with every way that was followed also searched for afresh, and fails if more
   than 1% of them pass through other nodes or more than 0.5% are over 2% longer.
5. **The documents say what is so.** [../../navigation.md](../../navigation.md) (the
   decisions on what is held and when it is searched for again),
   [../../rooms.md](../../rooms.md) (what watches `World.Navigation`), and
   [../../profiling.md](../../profiling.md), under what is done since the audit.

## Validation

- `./scripts/check.sh` passes, with `TestFixedScenarios` as it is.
- `cmd/simulate` before and after, over several seeds, comparing the totals at the end of
  each run and not the text: the fixed scenarios, `-fixed=false -random 20 -crowd 12`,
  `-fixed=false -random 10 -crowd 6 -mixed -seed 7`, `-fixed=false -breach`, and
  `-fixed=false -map default -random 3 -crowd 9` and `-random 2 -crowd 39`. The text does
  change, and is not expected to be the same.
- `-telemetry` on the two runs of the default map: the mean of `npcMovementSystem`.
- The mesh hashes do not change.

## Progress

- [x] 2026-11-30: A plan is split into its parts.
- [x] 2026-11-30: An npc follows the nodes it holds.
- [x] 2026-11-30: An npc with a `CanEnter` follows too.
- [x] 2026-11-30: The divergence is held by a test.
- [x] 2026-11-30: The documents say what is so.

## Decisions

- 2026-11-30: the nodes are kept and the points are not. The way through the same nodes
  from where the npc stands is the way a plan would give, so nothing new follows a path:
  no passing of waypoints, no tolerance for being off it. Keeping the points would need
  both, in corridors with four units to spare.
- 2026-11-30: the nodes are searched for again on a timer as well as when what they were
  searched with changes. Nothing tells an npc that a shorter way has come to be that
  changed neither the mesh nor a lock, and whether a way is clear of a blocked spot
  depends on where the npc stands. The timer is the time of the world and not a count of
  updates, so the game and the simulator agree.
- 2026-11-30, the owner: a simulator that prints something else is acceptable.
- 2026-11-30: `routeRefreshMs` stays at 500 and `fallbackRefreshMs` at 100, and neither is
  worth tuning. The discoveries below say why: any interval from a quarter of a second up
  takes away nearly every search, how the npcs fare does not follow the interval, and the
  nodes that are kept are hardly ever worse than a search would give, however old they
  are. Half a second is kept as the bound on how long an npc can walk a way that is no
  longer the shortest, which costs 1.4% of plans as searches over never looking again.
- 2026-11-30: whether forty npcs is a case to pay for was not answered and no longer
  decides anything: the owner asked for the work to be finished, and it costs the game
  with ten npcs nothing.

## Discoveries

- 2026-11-30: every test passes with the draft as it is, `TestFixedScenarios` among them.
- 2026-11-30: the text differs in every run and the totals hardly do. Lines that differ,
  of the lines of each run: fixed 8 of 86, `-random 20 -crowd 12` 182 of 266, `-mixed` 18
  of 76, `-breach` 8 of 45, the default map with ten npcs 4 of 36 and with forty 12 of 86.
  As many npcs arrive in every run. The one total that is worse is in `-random 20 -crowd
  12`: 266 frames of contact between bodies where there were 84, with 585,568 ms stuck
  where there were 593,616. One seed of each.
- 2026-11-30: the mean of `npcMovementSystem` on the default map, the least of three runs
  on a busy machine: with forty npcs 0.25 ms on `main` and 0.19 ms with the draft, and
  with ten 0.027 ms and 0.015 ms.
- 2026-11-30: one seed says nothing of contact between bodies. Over seeds 1 to 20 of four
  workloads, with the interval at 0 (which is `main`: the output is the same to the
  byte), 100, 250, 500, 1000, 2000, and never:
  - `-random 20 -crowd 12` (5200 npcs): 4367 to 4377 arrive at every setting, against 4374
    on `main`. Frames of contact between bodies are 6650 to 7462 against 7132, with no
    order to them by interval, and at 500 ten seeds are worse than `main` and ten better.
  - `-mixed` (1400 npcs) and the default map with ten (600 npcs): the totals are within
    half a percent of `main` at every setting.
  - The default map with forty (1600 npcs): 1557 arrive on `main` and 1559 to 1562
    otherwise. Contact is 3354 to 3938 frames against 3812, but for 500, where seed 4 has
    two npcs pressed together for 8388 frames and the total is 12,574. Neither 250 nor
    1000 has it, so it is one meeting that went badly and not the interval.
  - The interval of the fallback (50, 100, 250, 500) changes no total by more than a
    rounding.
- 2026-11-30: what makes an npc search again, as a share of all the plans of five seeds.
  On `main` 84% of plans are searches on the test map, 90% on the default map with ten
  npcs and 95% with forty. The rest are the plan handed back to an npc that has not moved.

  | interval | test map | default, 10 | default, 40 |
  | -------- | -------- | ----------- | ----------- |
  | 250 ms   | 2.9%     | 2.9%        | 3.1%        |
  | 500 ms   | 1.6%     | 1.5%        | 1.7%        |
  | 1000 ms  | 0.9%     | 0.8%        | 0.9%        |
  | 2000 ms  | 0.6%     | 0.5%        | 0.5%        |
  | never    | 0.4%     | 0.2%        | 0.3%        |

  The timer is all of the difference. What is left with no timer is a new goal (0.15%),
  no way having been found (0.09%), having left the nodes (0.08%), and the fallback's own
  timer (0.07% at most). So the fallback's interval is not worth a constant of its own
  for what it costs, and is kept only for what it is for.
- 2026-11-30: how stale the kept nodes get. With no timer, every followed update of ten
  seeds of each workload was also searched afresh, 4.8 million in all. The search gave
  other nodes in 0.3% to 0.8% of them, and a way more than 2% shorter in 0.03% to 0.35%,
  highest for nodes one to four seconds old and lower again after. Age hardly matters:
  what changes a way nearly always changes what the nodes were searched with, and that
  already makes the npc search again. Where the kept way was longer on the default map it
  was longer by hundreds of units, which is a way round through other rooms: few, and the
  case the timer is for.
- 2026-11-30: the time follows the searches down and then stops. The mean of
  `npcMovementSystem` on the default map with forty npcs is 0.15 ms on `main` and 0.12 to
  0.14 ms at every interval, with no order to it, and with ten 0.021 ms against 0.012 to
  0.014 ms. Two settings that run the same simulation differ by 0.02 ms, so that is the
  noise. What is left is not searching: it is finding the node the npc stands in and
  working the points out again, on nine plans in ten.
- 2026-11-30: the test of the divergence measures 0.45% of followed ways through other
  nodes and 0.05% longer. With the blocked spots left out of what a held way is compared
  with, and the nodes kept for twenty seconds, it measures 1.3% and 0.5% and fails.

- 2026-11-30: the finished code prints what the draft printed on the six runs under
  Validation, to the byte: no npc of the simulator has a `CanEnter`.

## Outcome

Built as planned, on `main`. An npc that is walking searches for its way about twice a
second and follows the nodes it found in between, with or without a `CanEnter`. Searches
went from 84% to 95% of plans to under 2%, and the mean of `npcMovementSystem` on the
default map from 0.15 ms to about 0.13 ms with forty npcs and from 0.021 ms to about
0.013 ms with ten. The simulator prints something else and its totals are within the
spread between seeds.

- The two intervals were guesses and stayed as they were: three experiments say that
  nothing about how npcs fare follows them.
- One run of twenty on the default map with forty npcs has two npcs pressed together for
  8388 frames at an interval of 500 ms and not at 250 or 1000. Why those two stay pressed
  was not looked into. It is a meeting that goes badly, which the interval only happened
  to bring about, and is the kind of thing "Physics" in [../debt.md](../debt.md) is for.
- What is left of the cost of a plan is in [../debt.md](../debt.md), under Performance:
  finding the node an npc stands in and working out the points, on every update.
- Not seen in a window.
