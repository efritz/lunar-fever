#!/usr/bin/env bash
# purpose: Read the play stats that games sent to the release server (cmd/server).
# usage:   AUTH_PASSWORD=... ./scripts/stats.sh <command>
#
#   list              the days there are stats of, oldest first, with their sizes
#   get <date>        one day's batches as the server keeps them, one JSON line each
#   summary <date>    what one day's batches add up to
#
# A date is a day in UTC, as 2026-12-22. STATS_URL names another server, such as one run
# from a checkout.
# Exits 0 when the server answered, 1 when the server refused, and 2 when it could not be asked.

set -u -o pipefail

base="${STATS_URL:-https://www.lunarfever.com}"

usage() {
    sed -n '2,/^$/p' "$0" | sed 's/^# \{0,1\}//'
    exit 2
}

for tool in curl jq; do
    if ! command -v "$tool" >/dev/null; then
        echo "stats: $tool is needed and was not found" >&2
        exit 2
    fi
done

if [ -z "${AUTH_PASSWORD:-}" ]; then
    echo "stats: AUTH_PASSWORD is not set. It is the password of the release server," >&2
    echo "the same one a release is uploaded with. Ask the owner to set it: it is never written down here." >&2
    exit 2
fi

# call <path> prints what the server answered to a GET. The password goes to curl on its
# standard input, so it is in no argument list for another process to read.
call() {
    local path="$1" answer status

    # The status is written on a line of its own after the answer, and taken off again.
    answer="$(
        curl -sS -w '\n%{http_code}' -K - "$base$path" <<<"user = \":${AUTH_PASSWORD//\"/\\\"}\""
    )" || { echo "stats: $base could not be reached" >&2; exit 2; }

    status="${answer##*$'\n'}"
    answer="${answer%$'\n'*}"
    # A day's file ends in a newline, which printf below puts back.
    answer="${answer%$'\n'}"

    if [ "$status" -lt 200 ] || [ "$status" -ge 300 ]; then
        echo "stats: the server answered $status: $answer" >&2
        exit 1
    fi

    printf '%s\n' "$answer"
}

# need_date fails unless its argument is a day written as the server names them.
need_date() {
    case "${1:-}" in
        [0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]) ;;
        *) echo "stats: '${1:-}' is not a date such as 2026-12-22" >&2; exit 2 ;;
    esac
}

# What a day's batches add up to. A game's outcome is that of the last sample of its session.
summary='
    def sum(f): map(f) | add // 0;
    def worst(f): map(f // empty) | max // "none";
    def counts(f): group_by(f) | map("\(.[0] | f) \(length)") | join(", ");
    . as $batches
    | [$batches[].samples[]] as $samples
    | ($batches | group_by(.session) | map(max_by(.seq) | .samples[-1].outcome)) as $ends
    | "\($batches | length) batches from \($batches | map(.session) | unique | length) sessions, \($samples | length) samples",
      "versions: \($batches | unique_by(.session) | counts(.version))",
      "platforms: \($batches | unique_by(.session) | counts("\(.os)/\(.arch)"))",
      "maps: \($batches | unique_by(.session) | counts(.map))",
      "games ending: \($ends | map({o: .}) | counts(.o))",
      "infections: \($samples | sum(.infections_started)) started, \($samples | sum(.infections_completed)) completed; \($samples | sum(.switches)) switches, \($samples | sum(.deaths)) deaths, \($samples | sum(.breaches)) breaches",
      "suspicion: \($samples | sum(.npcs_wary)) npcs became wary, \($samples | sum(.npcs_alerted)) began to watch; highest \($samples | worst(.suspicion_max))",
      "alarms: \($samples | sum(.alarms_raised)) raised, \($samples | sum(.alarms_answered)) answered, \($samples | sum(.alarms_cleared)) cleared",
      "frames: worst p99 \($samples | worst(.frame_ms_p99)) ms, longest \($samples | worst(.frame_ms_max)) ms, worst update p99 \($samples | worst(.update_ms_p99)) ms"
'

command="${1:-}"
[ "$#" -gt 0 ] && shift

case "$command" in
    list)
        [ "$#" -eq 0 ] || usage
        answer="$(call "/admin/stats")" || exit $?
        jq -r '.days[] | "\(.date)  \(.bytes) bytes"' <<<"$answer"
        jq -r '"\(.days | length) days"' <<<"$answer"
        ;;

    get)
        [ "$#" -eq 1 ] || usage
        need_date "$1"
        call "/admin/stats/$1"
        ;;

    summary)
        [ "$#" -eq 1 ] || usage
        need_date "$1"
        answer="$(call "/admin/stats/$1")" || exit $?
        jq -rs "$summary" <<<"$answer"
        ;;

    *)
        usage
        ;;
esac
