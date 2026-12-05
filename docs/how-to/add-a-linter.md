# How to add or change a custom linter

**Kind:** how-to guide

This guide shows you how to make a convention that keeps being broken into something that
fails. The procedure, with the judgment about when not to, is the `add-a-linter` skill
(`.agents/skills/add-a-linter/SKILL.md`).

- **If the rule is about which package may import which,** add a depguard rule in
  `.golangci.yml` and the layer in [layering](../reference/layering.md), not a linter.
  `./scripts/harness-lint.sh --check layering` then holds that the two agree.
- **If the rule is about documents, configuration, or files existing,** add a check to
  `dev/harness-lint` ([how it works](../../dev/harness-lint/README.md)).
- **If the rule is about the shape of code,** write a linter in `dev/linters`: fixtures first
  under `dev/linters/testdata/src/github.com/efritz/lunar-fever/`, every shape that must be
  reported marked `// want`, every similar shape that is fine left unmarked; then
  `dev/linters/<name>.go`, starting from the closest existing one; then `go -C dev/linters test ./...`.
- **To wire it in,** run `./scripts/harness-lint.sh --check linters`, which lists what is
  missing: the name in `.golangci.yml`, an entry in `analyzerTests`, and a row in
  `dev/linters/README.md`.
- **To run it over the game,** `./scripts/lint.sh`. The first run builds `./custom-gcl`, which
  needs the network and so the sandbox off.
- **If it reports something that is fine,** teach the linter the shape; only if a person can
  see a reason the linter cannot, write `//nolint:<name> // <the reason>`, true of that line.
- **To prove it fires,** plant one violation in a scratch file, see `./scripts/lint.sh` report
  it, and delete the file.

The linters that exist and what each holds are listed in `dev/linters/README.md`. A rule every
change must respect also gets a line in the invariants of `AGENTS.md`, within its byte budget.
