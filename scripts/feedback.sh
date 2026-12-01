#!/usr/bin/env bash
# purpose: Read and manage the feedback players sent to the release server (cmd/server).
# usage:   AUTH_PASSWORD=... ./scripts/feedback.sh <command>
#
#   list [new|triaged] [--json]      the entries, oldest first; --json for all of each entry
#   show <id>                        one entry, with the entries it was made from
#   consolidate <text> <id> <id>...  make one entry of several, with the given text
#   triage <id> <note>               mark an entry as read, with what became of it
#   reopen <id>                      mark it new again
#   edit <id> <text>                 change its text
#   remove <id>                      drop one entry
#   clear triaged|new|all            drop every entry in that state
#
# FEEDBACK_URL names another server, such as one run from a checkout.
# Exits 0 when the server did it, 1 when the server refused, and 2 when it could not be asked.

set -u -o pipefail

base="${FEEDBACK_URL:-https://www.lunarfever.com}"

usage() {
    sed -n '2,/^$/p' "$0" | sed 's/^# \{0,1\}//'
    exit 2
}

for tool in curl jq; do
    if ! command -v "$tool" >/dev/null; then
        echo "feedback: $tool is needed and was not found" >&2
        exit 2
    fi
done

if [ -z "${AUTH_PASSWORD:-}" ]; then
    echo "feedback: AUTH_PASSWORD is not set. It is the password of the release server," >&2
    echo "the same one a release is uploaded with. Ask the owner to set it: it is never written down here." >&2
    exit 2
fi

# call <method> <path> [json body] prints what the server answered. The password goes to
# curl on its standard input, so it is in no argument list for another process to read.
call() {
    local method="$1" path="$2" body="${3:-}" answer status

    # The status is written on a line of its own after the answer, and taken off again.
    answer="$(
        curl -sS -w '\n%{http_code}' -X "$method" -K - \
            ${body:+-H 'Content-Type: application/json' --data-binary "$body"} \
            "$base$path" <<<"user = \":${AUTH_PASSWORD//\"/\\\"}\""
    )" || { echo "feedback: $base could not be reached" >&2; exit 2; }

    status="${answer##*$'\n'}"
    answer="${answer%$'\n'*}"

    if [ "$status" -lt 200 ] || [ "$status" -ge 300 ]; then
        echo "feedback: the server answered $status: $answer" >&2
        exit 1
    fi

    printf '%s\n' "$answer"
}

# need_id fails unless its argument is the number of an entry.
need_id() {
    case "${1:-}" in
        '' | *[!0-9]*) echo "feedback: '${1:-}' is not the id of an entry" >&2; exit 2 ;;
    esac
}

# The text of an entry is whatever someone typed. It is printed on one line with its control
# characters taken out, so that it cannot move the cursor or pass for a line of this list.
summary='
    def clean: explode | map(if . < 32 or (. >= 127 and . < 160) then 32 else . end) | implode;
    def reports: if (.sources // []) | length == 0 then 1 else [.sources[] | reports] | add end;
    .entries[]
    | "#\(.id)  \(.status)  \(reports) report(s)  \(.received[0:10])  \(.version // "" | clean)  \(.os // "" | clean)"
      + (if (.note // "") != "" then "\n    note: \(.note | clean)" else "" end)
      + "\n    \(.text | clean)"
'

command="${1:-}"
[ "$#" -gt 0 ] && shift

case "$command" in
    list)
        status="" json=""
        for arg in "$@"; do
            case "$arg" in
                new | triaged) status="?status=$arg" ;;
                --json) json=1 ;;
                *) usage ;;
            esac
        done

        answer="$(call GET "/admin/feedback$status")" || exit $?
        if [ -n "$json" ]; then
            jq . <<<"$answer"
        else
            jq -r "$summary" <<<"$answer"
            jq -r '"\(.entries | length) entries, \(.reports) report(s)"' <<<"$answer"
        fi
        ;;

    show)
        need_id "${1:-}"
        answer="$(call GET "/admin/feedback")" || exit $?
        jq --argjson id "$1" '.entries[] | select(.id == $id)' <<<"$answer"
        ;;

    consolidate)
        [ "$#" -ge 3 ] || usage
        text="$1"
        shift
        for id in "$@"; do need_id "$id"; done

        body="$(jq -n --arg text "$text" '{text: $text, ids: [$ARGS.positional[] | tonumber]}' --args "$@")"
        call POST "/admin/feedback/consolidate" "$body" | jq -r '"#\(.id) made from \(.sources | length) entries"'
        ;;

    triage)
        [ "$#" -eq 2 ] || usage
        need_id "$1"
        call PATCH "/admin/feedback/$1" "$(jq -n --arg note "$2" '{status: "triaged", note: $note}')" | jq -r '"#\(.id) \(.status)"'
        ;;

    reopen)
        [ "$#" -eq 1 ] || usage
        need_id "$1"
        call PATCH "/admin/feedback/$1" '{"status": "new"}' | jq -r '"#\(.id) \(.status)"'
        ;;

    edit)
        [ "$#" -eq 2 ] || usage
        need_id "$1"
        call PATCH "/admin/feedback/$1" "$(jq -n --arg text "$2" '{text: $text}')" | jq -r '"#\(.id) edited"'
        ;;

    remove)
        [ "$#" -eq 1 ] || usage
        need_id "$1"
        call DELETE "/admin/feedback/$1" | jq -r '"\(.cleared) cleared"'
        ;;

    clear)
        # What to clear is always said: a bare clear that dropped everything would be one
        # mistyped line away from losing what nobody has read.
        case "${1:-}" in
            triaged | new) call DELETE "/admin/feedback?status=$1" | jq -r '"\(.cleared) cleared"' ;;
            all) call DELETE "/admin/feedback" | jq -r '"\(.cleared) cleared"' ;;
            *) usage ;;
        esac
        ;;

    *)
        usage
        ;;
esac
