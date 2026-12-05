# How to add or change a custom linter

**Kind:** how-to guide

This guide shows you how to make a convention that keeps being broken into something that
fails. The reference for the linters that exist, and what each holds, is
[dev/linters/README.md](../../dev/linters/README.md). Whether a rule should be a linter at all
is a judgment, which the `add-a-linter` skill (`.agents/skills/add-a-linter/SKILL.md`) makes.

## Pick the cheapest tool that holds the rule

| The rule is about...                          | Use                                                                                        |
| --------------------------------------------- | ------------------------------------------------------------------------------------------ |
| which package may import which                | a depguard rule in `.golangci.yml` and the layer in [layering](../reference/layering.md); `./scripts/harness-lint.sh --check layering` then holds that the two agree |
| a function that must not be called somewhere  | `forbidigo` in `.golangci.yml`, if a pattern is enough                                     |
| the shape of code, or anything needing types  | a custom linter in `dev/linters`                                                           |
| documents, configuration, or files existing   | a check in `dev/harness-lint` ([how it works](../../dev/harness-lint/README.md))           |

## Write the linter and its fixtures together

1. Write the fixture first, under `dev/linters/testdata/src/github.com/efritz/lunar-fever/<pkg>/`:
   every shape that must be reported marked `// want` and a regexp, and every shape that looks
   similar and is fine left unmarked. The unmarked ones keep the linter from being suppressed
   everywhere.
2. Write `dev/linters/<name>.go`, starting from the closest existing one:
   `telemetry_span_name.go` for a rule about the arguments of a call, `component_lookup.go` for
   a rule about how a result is used, `package_state.go` for a rule over a whole package,
   `simulation_determinism.go` for one that applies only to some packages.
3. Scope it with `inPackages` when the rule is about some packages. Skip test files unless the
   rule is about tests (`newFileLinter` already does).
4. Do not compile in a list that changes as the game grows: any edit under `dev/linters`
   changes the stamp in `scripts/lint.sh` and forces a rebuild that needs the network. Read it
   from a document when the linter runs, as `simulation_determinism` reads
   [layering](../reference/layering.md) (`layering.go`, with `newGatedFileLinter`, which reports
   a finding when the document cannot be read: golangci-lint drops an error returned by an
   analyzer and the run reads as clean). golangci-lint caches findings by sources, so also make
   `scripts/lint.sh` cache by that document, as it does for the layering one.
5. Run `./scripts/go.sh -C dev/linters test ./...`.

The message is the documentation most people will read. Say what is wrong, then why it
matters, then what to write instead, and name the file to read for more.

## Wire it in

`./scripts/harness-lint.sh --check linters` lists what is missing: the name under
`linters.enable` and `linters.settings.custom` in `.golangci.yml`, an entry in `analyzerTests`,
and a row in `dev/linters/README.md`. If the rule is one every change must respect, add a line
to the invariants in `AGENTS.md` naming the linter, within its byte budget.

## Run it over the game

`./scripts/lint.sh` (sandbox off: the first run builds `./custom-gcl`, which needs the network
and takes a minute). For each finding, in this order of preference:

1. **It is a bug.** Fix it. If the fix changes what the world does, run `cmd/simulate` before
   and after.
2. **It is fine, and the linter could know.** Teach the linter the shape and add it to the
   fixture as a clean case.
3. **It is fine for a reason only a person can see.** `//nolint:<name> // <the reason>`, true
   of that line and not of the linter.

If more than a handful end up in the third group, the rule is wrong or too broad: narrow it
before committing. Do not exclude a path in `.golangci.yml` to make findings go away unless the
rule really does not apply to that path, and say so in a comment there.

## Prove it fires

A layer rule or a path-scoped linter can be configured so that it matches nothing and passes
forever. Plant one violation in a scratch file in the package, run `./scripts/lint.sh`, see it
reported, and delete the file. For depguard, a `files` pattern ending in `/**/*.go` does not
match files directly in the directory: name each package as `**/<package>/*.go`.
`harness-lint --check layering` checks the patterns against the layers.
