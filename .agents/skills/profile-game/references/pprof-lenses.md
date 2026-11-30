# pprof lenses

Each lens answers a different question. The mistake is running one and stopping.

## The four

```bash
go tool pprof -top -nodecount=30 $P                  # flat: where work actually happens
go tool pprof -top -cum -nodecount=30 $P             # cumulative: entry points, your map
go tool pprof -top -focus 'Fn|Other' $P              # focused: the cost of one subsystem
go tool pprof -traces -focus 'Fn' $P | head -60      # full stacks for samples hitting Fn
```

`-traces` is the one that turns "Fn is hot" into "Fn is called from X, in a loop over Y". Pair it
with `-peek 'Fn$'` for callers above and callees below with their shares. Also:

- `-list 'regexp$'` annotates source with per-line cost. Needs the source of the checked-out commit.
- `-tree -focus 'Fn'` is the call tree around one function.
- `-svg -output=x.svg` is a flamegraph. Offer it at the end so a human can look.
- `-diff_base=before.pprof after.pprof` shows what a change moved, with signs. The strongest evidence for a fix.
- `-http=:8080` opens the interactive viewer when a person will look.

## Reading `-top`

`flat` is self cost, `cum` is self plus callees.

- **High flat, low cum**: a leaf doing real work. A direct candidate.
- **Low flat, high cum**: an orchestrator. Interesting for what it calls, usually not itself.
- **Flat in a runtime or stdlib leaf** (`runtime.mapaccess2_fast64`, `runtime.mallocgc`, `sort.*`, `runtime.efaceeq`): find the first frame in `github.com/efritz/lunar-fever` above it with `-peek` or `-traces`. The finding is that caller's. A map lookup that has to happen per call is intrinsic; the same lookup done again for every pair of bodies on every step is not.
- **Interface compares and boxing** (`runtime.efaceeq`, `runtime.convT*`, `runtime.assertE2I`): values passing through `any` or an interface in a hot loop.

## Sample indices

Allocation profiles carry four dimensions. Check at least the first two:

```bash
go tool pprof -sample_index=alloc_space   -top $A   # bytes: what feeds GC, what pre-sizing fixes
go tool pprof -sample_index=alloc_objects -top $A   # count: what pooling and reuse fix
go tool pprof -sample_index=inuse_space   -top $H   # bytes live now
go tool pprof -sample_index=inuse_objects -top $H   # objects live now
```

A function that makes millions of small objects dominates `alloc_objects` and looks modest in `alloc_space`;
a few large buffers are the reverse. `alloc_*` is cumulative over the run, so only ratios matter. `inuse_*` is as of the
last GC, so one leak shows as a function whose `inuse_space` grows from one profile to the next; compare two.

## Patterns in this game

| In the profile                                                                  | Diagnosis                                         | Typical fix                                          |
| ------------------------------------------------------------------------------- | ------------------------------------------------- | ---------------------------------------------------- |
| One function owns most of `alloc_space` (a search allocating its open set and maps per call) | Scratch state rebuilt per call           | Reuse buffers across calls, pre-size, clear in place |
| `mapaccess*` high flat under a per-step system                                  | Lookup per entity per step                        | Hold the value; index by slice position; hoist        |
| `Collection.Entities` in `alloc_space`                                          | A fresh slice per call to list entities           | Iterate without copying, or reuse a slice            |
| `mallocgc`, `scanobject`, `gcBgMarkWorker` above 10% flat                       | GC-bound                                          | Cut allocations; the compute is not the problem      |
| `memclrNoHeapPointers` flat                                                     | Big or frequent buffer zeroing                    | Pre-size; reuse                                      |
| `image.NewRGBA`, `png.*`, `RenderSimulation`                                    | The simulator drawing its pictures                | Not game cost. Ignore, or run with fewer scenarios.  |
| `runtime.cgocall` dominant in the real game                                     | GL calls                                          | Read telemetry; fewer, larger draw calls             |
| `runtime.madvise`, `runtime.(*mheap).*` high in the simulator                   | Heap growth and release churn from allocation     | Same as GC-bound                                     |

## Noise versus signal

Investigate flat CPU above 1%, cumulative above 10% (trace the path), `alloc_space` above 5% when per-step,
`inuse_space` above 5% when persistent. Short runs, a single scenario, and anything under about 100 samples
are not evidence. `runtime.systemstack`, `runtime.mcall`, and `runtime.schedule` in cumulative are
plumbing, not problems.
