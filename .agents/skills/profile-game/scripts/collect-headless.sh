#!/bin/bash
#
# Collect profiles and telemetry from the headless npc simulator.
#
# usage: collect-headless.sh <out-dir> [simulate flags...]
#
# Runs the same deterministic workload twice:
#   pass 1 writes cpu.pprof and allocs.pprof with telemetry off, so measuring does not pollute them;
#   pass 2 writes telemetry.txt (the time spent in each system).
# Read profiles from pass 1 and telemetry from pass 2, and feed only pass 1 to PGO.
#
# environment: RANDOM_SCENARIOS (default 6), CROWD (default 9), SEED (default 1). Compare runs
# only when they used the same values. Extra arguments are passed on to the simulator.

set -euo pipefail

out="${1:?usage: collect-headless.sh <out-dir> [simulate flags...]}"
shift

cd "$(git rev-parse --show-toplevel)"
source scripts/go-env.sh
mkdir -p "$out"

# -pgo=off keeps a default.pgo on disk from changing what is measured, unless PGO says otherwise
go build -pgo="${PGO:-off}" -ldflags -linkmode=external -o "$out/simulate" ./cmd/simulate

flags=(
    -fixed=false -map default
    -random "${RANDOM_SCENARIOS:-6}" -crowd "${CROWD:-9}" -mixed -seed "${SEED:-1}"
    -closeups 0 -out "$out/images"
    "$@"
)

"$out/simulate" "${flags[@]}" -cpuprofile "$out/cpu.pprof" -memprofile "$out/allocs.pprof" >"$out/simulate-pure.txt"
"$out/simulate" "${flags[@]}" -telemetry >"$out/simulate-telemetry.txt" 2>"$out/telemetry.txt"

echo "wrote to $out:"
echo "  cpu.pprof allocs.pprof     (pass 1, telemetry off)"
echo "  telemetry.txt              (pass 2)"
echo "  simulate-*.txt             (the simulator's own summary; compare for behavior changes)"
tail -4 "$out/simulate-pure.txt"
