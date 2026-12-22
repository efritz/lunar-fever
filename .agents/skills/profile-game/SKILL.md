---
name: profile-game
description: Find where Lunar Fever spends its frame time and fix the hot spots. Collects telemetry (time per subsystem) and pprof CPU and allocation profiles from the headless simulator or the running game, turns them into a prioritized hot-spot report, validates a fix with a before/after run, and builds PGO profiles. Use when asked why the game is slow or hitching, what to optimize, where allocations come from, or to refresh the PGO profile.
---

# Skill: profile the game

Turn "it feels slow" into "this function, this share of the frame, this fix". The report is
the product. **Never paste raw `pprof -top` output at the user.**

Two instruments answer different questions, and the mistake is to use only one:

| Instrument                                 | Answers                                                                        | Blind to                                       |
| ------------------------------------------ | ------------------------------------------------------------------------------ | ---------------------------------------------- |
| **Telemetry** (`internal/engine/core/telemetry`) | Which subsystem, how many ms per frame, how bad the worst frames are          | What inside a subsystem; cgo (GL) internals    |
| **pprof** (CPU, allocs, heap)              | Which function and which line inside a subsystem; who allocates; what is live | Wall time spent waiting; frames and hitches    |

Start with telemetry to pick the subsystem, then use pprof to pick the function.

## Before you start

- Anything linking GLFW needs `-ldflags -linkmode=external` (see AGENTS.md). Inside the Claude sandbox the default Go build cache cannot be written, so run `go` through `./scripts/go.sh`; opening a window needs the sandbox off.
- **Look at the load before trusting a time.** `uptime` prints the load average, and other sessions on this machine have held it near 40 on 14 cores, where a time swings threefold from one run to the next. On a busy machine a time of the clock is evidence only as the least of several runs (`-count 5` for a benchmark, three runs of the simulator), and is reported with the load it was taken under. What does not move with the load is what to compare first: bytes and allocations an op (`-benchmem`), a function's share of CPU samples, and `alloc_space`. A benchmark that allocates megabytes an op spends most of its clock in the runtime (starting and stopping the collector, touching new pages), and those samples are under `runtime.systemstack` and not under the function, so its time an op is far more than its CPU samples.
- Write profiles to the scratchpad or `$TMPDIR`, never the repo. `*.pprof` is gitignored as a backstop.
- The game updates and renders as fast as it can (`docs/explanation/engine.md`, "The loop"), so there is no step for a frame to fit in. The yardstick is a frame of a 120 Hz display, **8 ms**: a frame longer than that is one the player can see. A game whose frames are a millisecond or two has no CPU problem; only its worst frames or its update path do.

## 1. Collect

Pick the workload that exercises the code in question. Details, environment variables, and
the HTTP endpoints: [references/collecting.md](./references/collecting.md).

| Question                                          | Workload                                                                              |
| ------------------------------------------------- | ------------------------------------------------------------------------------------- |
| Update path: physics, pathfinding, avoidance, npcs | **Headless simulator**, deterministic, no window: `bash .agents/skills/profile-game/scripts/collect-headless.sh <out-dir>` |
| Render path, GL, swap, hitches, load time          | **Real game, unattended**: `LUNAR_FEVER_START=gameplay LUNAR_FEVER_PROFILE_DIR=<out-dir> LUNAR_FEVER_PROFILE_SECONDS=30 ./scripts/run.sh` (opens a window) |
| Something a person does (clicking, editor, menus)  | **Real game, live**: `LUNAR_FEVER_PPROF=1 ./scripts/run.sh`, then pull from `localhost:6060` while they play |

**What players' frames are like** is in the play stats of the players who turned them on:
`scripts/stats.sh summary <date>` gives a day's worst frames, and each sample holds the
median, 99th percentile, and longest frame of its ten seconds
([releases.md](../../../docs/explanation/releases.md#play-stats)). It says where to look, not
why: profile a workload like theirs.

The headless script runs the simulator twice with the same seed: once for CPU and allocation
profiles with telemetry **off** (so measuring does not pollute the profile), once for
telemetry. Both are needed; do not read the telemetry run's profile.

The simulator's workload is a crowd of npcs walking the default map. It says nothing about
the player, the editor, or rendering, and nothing about **a larger base or crowd**: ten npcs
on twenty-nine rooms hide a cost that grows with the square of the crowd or the length of a walk.
For that, use the `engine-scale` skill, which runs the same systems over bases of up to a
thousand rooms and reports how the cost grew, and then come back here to read the profile it
writes. Say which workload a finding came from.

## 2. Read telemetry first

`telemetry.txt` is a tree of spans. `wall%` is the share of elapsed time including children,
`self%` excludes them. Rows are costliest first at each level.

How to read the real game's tree:

- `sleep` is the loop waiting for the first whole millisecond before an update. It is headroom, not work, and it goes to nothing as a frame nears a millisecond.
- `swap` is the buffer swap. With vsync it waits for the display, so it is mostly waiting.
- `frame` mean and `p99`/`max` against 8 ms is the verdict: mean says throughput, p99 and max say hitches.
- A `systems` child with high `self%` is a subsystem to open in pprof. `game/world/npc.npcMovementSystem` and `engine/core/physics.collisionResolutionSystem` are the update-path leaders.
- High `max` with a modest `p99` is a rare spike (GC, a replan, a mesh rebuild). Look at `runtime` GC pause and the `init` span, not the average.
- `runtime:` line: `allocs/s` and GC pause. Thousands of GC cycles a minute means allocation is the finding.

Say what the time is, in ms per frame and as a share of an 8 ms display frame, before naming a function.

## 3. pprof the subsystem

```bash
P=<out-dir>/cpu.pprof; A=<out-dir>/allocs.pprof
go tool pprof -top -nodecount=30 $P                         # flat: where work happens
go tool pprof -top -cum -nodecount=30 $P                    # cumulative: the map
go tool pprof -top -focus 'CollisionResolutionSystem' $P    # one subsystem from step 2
go tool pprof -traces -focus 'getSupportPoint' $P | head -60 # who calls the hot leaf
go tool pprof -list 'search$' $P                            # per-line cost
go tool pprof -sample_index=alloc_space   -top $A           # large allocations
go tool pprof -sample_index=alloc_objects -top $A           # chatty small ones
go tool pprof -sample_index=inuse_space   -top <out-dir>/heap.pprof  # what stays live
```

Always check both allocation indices; a function that makes millions of tiny objects hides
in `alloc_space` and shows in `alloc_objects`. The lenses in depth, and how to read them:
[references/pprof-lenses.md](./references/pprof-lenses.md).

Specifics of this game:

- **`runtime.cgocall` is GL.** In the real game it is most of the CPU profile (77% idle-world), and pprof cannot see inside it. Render cost is read from telemetry spans (`swap`, `clear`, the render systems), not from the CPU profile. Reduce GL call counts at the caller, such as sprite batching.
- **GC-bound.** If `runtime.mallocgc`, `gcBgMarkWorker`, `scanobject`, and `memclrNoHeapPointers` sum above 10% flat, allocation reduction beats any compute fix.
- **Map access in hot loops.** `runtime.mapaccess*` and `maps.(*Map).getWithKey*` high in the simulator's profile mean a per-step lookup that could be hoisted or held in a slice.
- **Measurement overhead.** A span costs about 80 ns. `telemetry.newNode` in a heap profile and `telemetry.Start*` over `time.Now` in a CPU profile are the instrument, not the game. Ignore them, or use the pure run.
- **Startup is in the CPU profile.** Navigation mesh construction and level load land in `cpu.pprof` of an unattended run. Read the `init` span to size it, and use `-focus` or a longer run when you want steady state.
- **Read the source.** The reasons in `docs/explanation/navigation.md` (the mesh inset from the collider, lanes, a search about twice a second) often explain a hot path and constrain the fix. Do not recommend what you have not read.

## 4. Rank and report

Rank by impact times ease. Lead with the largest. Priorities:

| Priority | Meaning                                                                                       |
| -------- | --------------------------------------------------------------------------------------------- |
| **P1**   | On every frame, local fix, and at least 1% flat CPU, 5% of `alloc_space`, or a frame-budget share you can name. |
| **P2**   | Real cost but the fix changes an interface or a design (spatial index for collisions, say).   |
| **P3**   | Startup, editor, or off-path cost. Report; do not lead with it.                               |

Format each finding as: **what** (function and file:line), **evidence** (the telemetry row,
the pprof share, the workload), **why it is hot** (read from source: per-step allocation,
redundant recomputation, needless work), **fix** (concrete), **expected effect** in ms per
frame. Then offer a flamegraph (`go tool pprof -svg -output=x.svg`) so a human can check
visually.

**The caveat to hold onto:** a high flat percentage does not promise an end-to-end win.
Fixing a 20% hot spot in a function that runs while the loop would be asleep anyway saves
nothing the player sees. The telemetry tree is how you check: the win is real only if the
subsystem's `self%` or the `frame` p99 moves.

## 5. Validate a fix

Do not claim a speedup you did not measure. The simulator is deterministic for a seed, so
before and after are comparable. Measure on a clean tree at both commits, three runs each,
and compare `systems` mean ms and the subsystem you changed:

```bash
bash .agents/skills/profile-game/scripts/collect-headless.sh <out-dir>/before
# make the change
bash .agents/skills/profile-game/scripts/collect-headless.sh <out-dir>/after
diff <(grep -E 'systems|System' <out-dir>/before/telemetry.txt) <(grep -E 'systems|System' <out-dir>/after/telemetry.txt)
```

The allocation profile is stricter than the clock: `alloc_space` of the changed function
falling is proof of an allocation fix even when the wall time is noise. Report a win inside
run-to-run noise as noise. Check the simulator's summary lines too: a speedup that changes
`arrived` or the contact counts has changed behavior.

## 6. PGO

The game builds with PGO from `cmd/lunar-fever/default.pgo` when it exists (`go build` and
`go run` pick it up with `-pgo=auto`). Generate it, measure it, and when to refresh it:
[references/pgo.md](./references/pgo.md). Only commit a profile when asked.

## What not to do

- **Do not stop at one lens or one instrument.** Telemetry without pprof names a subsystem; pprof without telemetry cannot say whether it matters.
- **Do not profile with telemetry on and call it a CPU profile**, or feed one to PGO. `LUNAR_FEVER_CPUPROFILE` and the simulator's `-cpuprofile` are the pure ones.
- **Do not read the CPU profile for GL cost.** It is `cgocall`.
- **Do not analyze a 3 second run.** Use 30 seconds or more of the real game, or the full headless run. One sample is noise.
- **Do not optimize `sleep`, `swap`, or `poll`.** They are waiting.
- **Do not recommend changes to third-party code** (`polygol`). Reduce the call rate at the caller.
- **Do not leave profiles in the repo.** Clean up anything you wrote outside the scratchpad.
