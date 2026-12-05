# How to check a change before it is committed

**Kind:** how-to guide

This guide shows you how to run what a change has to pass, and what to do with each answer.
The scripts are listed in [scripts and commands](../reference/scripts-and-commands.md), and the
steps of `check.sh` in [conventions](../reference/conventions.md#what-is-checked).

1. **Run `./scripts/check.sh --short`.** Add `--staged` to check what `git commit` would record,
   without another session's uncommitted work. Leave out `--short` before you finish, to
   include the fixed simulator scenarios.
2. **Read the exit code.** 0 is the only pass. 1 means a step found a problem: the output of
   the steps that failed is printed. 2 means a step could not run, which says nothing about
   your tree: report it and do not read it as clean.
3. **If only the documents or the lint configuration are in question,** run
   `./scripts/harness-lint.sh`, or one check with `--check <name>`
   ([the checks](../../dev/harness-lint/README.md)). Each finding carries its fix.
4. **If lint reports something,** run `./scripts/lint.sh` for the findings, not bare `go vet`,
   which reports the unkeyed struct literals the configuration turns off.
5. **If a build fails with Objective-C relocation errors,** pass `-ldflags -linkmode=external`.
6. **If the Go cache cannot be written in the Claude sandbox,** run `go` through `./scripts/go.sh`, as in
   `./scripts/go.sh test ./internal/...`, which moves the cache and links externally for build, test,
   and run; or `source scripts/go-env.sh` before a bare `go` command. A script that sources it says when
   a worktree is behind main.
7. **If a build or a test cannot find sounds,** run `./scripts/generate.sh`.
