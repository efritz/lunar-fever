#!/bin/bash
#
# Measure what the update costs as the base and the crowd grow, and profile one size.
#
# usage: run-ladder.sh <out-dir> [scale flags...]
#
# Runs cmd/scale over the `rooms` ladder (base and crowd grow together) and the `crowd` ladder
# (the crowd grows on a base that stays), then profiles one size with cpu, allocation, and
# telemetry output. Extra arguments are passed to every ladder run, such as `-rungs 5` or
# `-steps 3000`.
#
# environment:
#   BASELINE       directory of an earlier run of this script, to compare with (rooms.json, crowd.json)
#   PROFILE        0 to skip the profile of one size (default 1)
#   PROFILE_ROOMS  rooms of the profiled size (default 256)
#   PROFILE_NPCS   npcs of the profiled size (default 3 for each room)
#   PROFILE_PHASE  what the cpu profile covers: steps, build, or all (default steps)
#
# Exit status is that of cmd/scale: 1 for an error, and for a finding when BASELINE is set and
# -strict is among the arguments.

set -euo pipefail

out="${1:?usage: run-ladder.sh <out-dir> [scale flags...]}"
shift

cd "$(git rev-parse --show-toplevel)"
source scripts/go-env.sh
mkdir -p "$out"

# cmd/scale links without cgo, and the flag is harmless to a program that does not need it
go build -pgo="${PGO:-off}" -ldflags -linkmode=external -o "$out/scale" ./cmd/scale

# A time is only the least of several runs, and is only as good as the quietest moment that
# was caught, so say how busy the machine was.
echo "load: $(uptime | sed 's/.*load averages*: //')" | tee "$out/load.txt"

status=0
for ladder in rooms crowd; do
    flags=(-ladder "${ladder}" -json "${out}/${ladder}.json")
    if [[ -n "${BASELINE:-}" ]]; then
        flags+=(-baseline "${BASELINE}/${ladder}.json")
    fi

    echo
    echo "== ladder: ${ladder}"
    "$out/scale" "${flags[@]}" "$@" | tee "${out}/${ladder}.txt" || status=$?
done

if [[ "${PROFILE:-1}" != "0" ]]; then
    rooms="${PROFILE_ROOMS:-256}"
    npcs="${PROFILE_NPCS:-$((3 * rooms))}"

    echo
    echo "== profile: ${rooms} rooms, ${npcs} npcs (${PROFILE_PHASE:-steps})"
    "$out/scale" -rooms "${rooms}" -npcs "${npcs}" -repeat 1 -telemetry \
        -cpuprofile "${out}/cpu.pprof" -memprofile "${out}/allocs.pprof" \
        -profile-phase "${PROFILE_PHASE:-steps}" >"${out}/profile.txt"

    # The costliest functions with what they call, which is where the time goes. The profile
    # says nothing of cgo or the window, which the simulator does not have.
    go tool pprof -top -cum -nodecount=30 "$out/scale" "${out}/cpu.pprof" 2>/dev/null | sed -n '4,40p' | tee "${out}/cpu-top.txt"
fi

echo
echo "wrote to ${out}: rooms.{json,txt} crowd.{json,txt} load.txt, and profile.txt cpu.pprof allocs.pprof cpu-top.txt"
exit "${status}"
