# purpose: Point the Go and golangci-lint caches somewhere writable. Sourced, not run.
# usage:   source scripts/go-env.sh
#
# Inside the Claude sandbox the default build cache can be read and not written, and the go
# command then fails with "operation not permitted" on whatever it has not built before. A
# cache under TMPDIR works there. It starts cold, so the first build compiles GLFW again.

if command -v go >/dev/null; then
    cache="$(go env GOCACHE)"
    if ! { mkdir -p "${cache}" && touch "${cache}/.write-test" && rm -f "${cache}/.write-test"; } 2>/dev/null; then
        export GOCACHE="${TMPDIR:-/tmp}/lunar-fever-go-build"
        export GOLANGCI_LINT_CACHE="${GOLANGCI_LINT_CACHE:-${TMPDIR:-/tmp}/lunar-fever-golangci-lint}"
    fi
    unset cache
fi

# A worktree is cut from wherever its creator was, which can be older than main: the task then
# names files that are not there. Say so, once, when main has commits this checkout lacks.
git_dir="$(git rev-parse --git-dir 2>/dev/null)"
common_dir="$(git rev-parse --git-common-dir 2>/dev/null)"
if [ -n "${git_dir}" ] && [ "${git_dir}" != "${common_dir}" ] \
    && git rev-parse --verify -q main >/dev/null \
    && ! git merge-base --is-ancestor main HEAD 2>/dev/null; then
    echo "note: this worktree is behind main ($(git rev-list --count HEAD..main) commits); \
git merge --ff-only main brings it up to date" >&2
fi
unset git_dir common_dir
