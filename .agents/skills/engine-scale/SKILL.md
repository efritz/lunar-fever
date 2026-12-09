---
name: engine-scale
description: Measure what the Lunar Fever update costs as the base and the crowd grow, and find what stops it scaling. Builds bases of any number of rooms and crowds of any number of npcs, runs the real update systems headless and deterministically, reports step time, allocations, memory, and how each grew, and profiles one size. Use periodically, after a change to pathfinding, avoidance, collision, the mesh, or the rooms, before a larger map or crowd is built, or when asked whether the game scales, what breaks first, or how big a base can get.
---

# Skill: engine scale

`profile-game` answers what is slow in the game as it is. This answers what **will** be slow
as it gets larger: the default map has twenty-nine rooms and thirty-four npcs, so little in it is felt, and
a cost that grows with the square of the crowd or the length of a walk is invisible there. It
runs `cmd/scale` over bases of 4 to 1,024 rooms and crowds of 10 to 3,072 and reports the
cost of an update at each, so the trend is read and not guessed. The report is the product,
as in `profile-game`: never paste raw tables or `pprof -top` at the user.

The reference for the tool, its flags, and the last measurement is `docs/explanation/profiling.md`
("Scale"). This is the procedure.

## What it runs

- **A base** (`simulation/scale.NewLayout`): a grid of rooms of 8 by 6 tiles, each joined to
  its neighbors by a wall with one door in it, and each with a short wall standing in it.
  Every walk between rooms goes through doors, as in the default base.
- **A crowd** (`scale.NewWorkload`): npcs on tiles of their own, with a mix of behaviors,
  each sent to a random tile and sent to another on arriving, so that a run of any length is
  the same work throughout.
- **The real update systems** (`systems.NewWorld`): the ones the game and `cmd/simulate` run.
  Nothing is measured per npc, so what is timed is the update and not the simulator.
- Two **ladders** (`-ladder`): `rooms` grows the base and the crowd together (3 npcs a room),
  and `crowd` grows the crowd on 64 rooms. The first shows what a larger base costs, the
  second what a crowd costs each npc in it.

Its npcs walk to random places unless `-routines` makes them freight handlers that keep a routine of four stops (`WithRoutines`). It does not run a breach, a burst of air, poison, or any drawing, and no player unless `-player` is given (a running body that the
suspicion system watches; without it that system returns at once). It does run the
motes of the world (dust over every floor tile, up to a cap), which cost the same whatever the
crowd and grow with the base. A finding says
which workload it came from; for render cost use `profile-game` on the real game.

## 1. Run it

```bash
bash .agents/skills/engine-scale/scripts/run-ladder.sh "$TMPDIR/scale-$(date +%s)"
```

It builds `cmd/scale`, runs both ladders, and profiles 256 rooms with 768 npcs. A run takes a
few minutes. `-rungs 5` (an argument, after the directory) adds the 1,024-room and 1,280-npc
sizes, which take several more and are for when the trend is not yet clear. `PROFILE_ROOMS=`
and `PROFILE_NPCS=` choose another size to profile, and `PROFILE=0` skips it.

**Look at the load first.** The script prints it. Other sessions have held this machine at
a load of 12 to 30, where a time swings threefold. The tool reports the least of three runs
of each size, and that is only as good as the quietest moment it caught. What does not move
with the load is **allocations a step, bytes a step, live heap, and the digest**, so those
are compared first and a time is said to be an upper bound. Run again when the machine is
quiet before quoting a time, and say the load with it.

## 2. Read the tables

Each ladder prints three things. Read them in this order.

1. **`workload`** is the same for the same flags on one kind of processor: tiles, bodies,
   nodes, npcs, how many walks were started (`retargets`), and a `digest` of where every npc
   ended. `retargets` near zero means the npcs are stuck and the times mean little. A digest
   that differs from an earlier run of the same flags means **behavior changed**, which is
   a finding by itself when the change was meant to be a refactor.
2. **`measured`**: `step ms` is the mean of a whole update. `µs/npc` is that over the crowd:
   **it should stay flat as the ladder goes up**, and the rise is the cost that does not scale.
   `growth` is the exponent between a size and the one before it (`n^1.00` is linear in
   npcs, `n^2` is a square), and the tool says `superlinear` past `n^1.25`. `p99` and `max`
   against the mean are hitches: a p99 of ten times the mean is a spike (a burst of
   replanning, a collection), and is read apart from the mean. `allocs` and `B/step` are
   what a step allocates, and `gc` the collections during the measured steps.
3. **Where a step goes**: the three costliest systems of each size. A system whose share
   grows up the ladder is the one that does not scale.

Then say, in terms of the 8 ms of a 120 Hz frame (`profile-game`'s yardstick), at what size an
update would no longer fit: name the size where it passes a quarter of it. The game has no
step (`docs/explanation/engine.md`, "The loop"): it runs one update in each frame and tells it the time
since the last, usually a millisecond or a few, where this runs `constants.StepMs`, 8 ms. So a
step here is about what a frame pays for its update. The work done on every update (planning,
avoidance) is the same, and what follows the time told (how far a body moves) is a little more
here than in the game.

## 3. Profile the size that hurts

The script's last step is a profile of one size: `cpu.pprof` covers the measured steps only
(`-profile-phase steps`, so that building a large base is not most of it), `allocs.pprof`
covers the whole run, and `profile.txt` holds the telemetry of each system. `cpu-top.txt` is
the cumulative top. Go on as `profile-game` does (`pprof` lenses, the specifics of this game
in its section 3), with these differences:

- `-profile-phase build` profiles making the base instead: `navmesh.Construct`, rooms, and
  the bodies of the walls. That is the cost of loading a large map, and of a breach in one.
- At scale, `runtime.madvise` and `mheap.allocSpan` high in a profile are a heap that is
  still growing: the steps are allocating faster than the heap settled. Look at
  `alloc_objects` of the allocation profile for who, and at `gc` in the table.
- A function that is 2% in the small run and 25% in the large one is the finding. Compare
  the same function's share between a small profile and a large one
  (`-rooms 16 -npcs 48` against `-rooms 256`) before ranking it.

## 4. Report

Findings are written as `profile-game` writes them (its section 4: what, evidence, why it is
hot, fix, expected effect), with these differences. For each: **what** (function and file:line,
and which ladder and size), **evidence**
(the growth exponent, the µs/npc at each size, the system's share, the profile share),
**why it grows** (from the source: a search that spreads over the whole mesh, an all-pairs
loop, an allocation per npc a step), **fix**, and **what it would buy** at the size that
hurts. Rank by the size at which it first costs a quarter of a frame, soonest first.

**Do not recommend what the workload cannot show.** The base here is a grid of equal rooms
with one door a side, which makes walks long and doors crowded. A real base is not that, so a
cost that comes from the crowding of a single door is a result of this base, and a cost that
comes from the length of a route is a result of any large one. Say which.

## 5. Record it

- Put the new numbers in the "Scale" section of `docs/explanation/profiling.md` with the date and the
  load, in place of the old ones, as "What is expensive today" is kept. What was found and
  fixed before is in the history of the file.
- A finding that is worth doing goes to `plans/debt.md` through the `set-goals` skill.
- A change to the workload itself (the room size in `scale/layout.go`, the behaviors, the
  walk) makes every earlier number meaningless. Say so in the commit, and take a new
  baseline.

## 6. Validate a fix

Do not claim a speedup you did not measure. Take the baseline on a clean tree, change the
code, and compare against it:

```bash
bash .agents/skills/engine-scale/scripts/run-ladder.sh "$TMPDIR/before"
# make the change
BASELINE="$TMPDIR/before" bash .agents/skills/engine-scale/scripts/run-ladder.sh "$TMPDIR/after"
```

The comparison prints the step time of each size before and after, its change, and the
allocations. It calls a size `slower` only past a tolerance (`-tolerance`, 25% unless
changed), since the same code does not take the same time twice, and `allocates more` past
10% and two. `-strict` after the directory makes either an exit status of 1. Allocations are
the stricter proof: fewer `allocs` and `B/step` at the large size is a win even when the
clock is noise. The digest is the behavior: **`same`** after a change that should not move an
npc, and `changed` only for one that is meant to. A digest compares only between runs of the
same flags on one kind of processor.

## What not to do

- **Do not quote a time without the load it was taken at.**
- **Do not compare runs with different `-seed`, `-steps`, or `-warmup`.** They are different
  workloads, and the tool says so when asked to.
- **Do not add a size to a ladder to make a number look better.** A ladder is the thing that
  is compared with itself from one run to the next. A new question is a new ladder
  (`cmd/scale/ladder.go`).
- **Do not fix what only grows when the base has a thousand rooms** before something that
  grows at sixty-four. Rank by where it first matters.
