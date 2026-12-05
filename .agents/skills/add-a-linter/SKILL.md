---
name: add-a-linter
description: Add or change a custom Go linter (a golangci-lint module plugin under dev/linters) or a depguard layer rule for Lunar Fever, with fixtures, and wire it in so that it actually runs. Use when a convention keeps being broken without anything failing, when asked to enforce a rule mechanically, or when a linter reports the wrong thing.
---

# Skill: add or change a linter

The reference is `dev/linters/README.md`. This is the order to work in, and the judgment
the reference leaves out.

## 1. Decide whether it should be a linter

Write one when all three hold:

- **It has happened more than once**, or once with a cost that was high. Check
  `./scripts/harness-lint.sh struggle-log` and `git log`. One slip is not a pattern.
- **It is silent.** The build and the tests pass with the mistake in. If a test already
  fails, the test is the guard.
- **It can be decided from the code.** If telling right from wrong takes judgment, the rule
  goes in `AGENTS.md` or a document under `docs`, and no linter.

Then pick the cheapest tool that holds it:

| The rule is about...                          | Use                                                        |
| --------------------------------------------- | ---------------------------------------------------------- |
| which package may import which                | a depguard rule in `.golangci.yml` and `docs/reference/layering.md`  |
| a function that must not be called somewhere  | `forbidigo` in `.golangci.yml`, if a pattern is enough     |
| the shape of code, or anything needing types  | a custom linter in `dev/linters`                           |
| documents, configuration, or files existing   | a check in `dev/harness-lint`                              |

## 2. Write the linter and its fixtures together

1. Write the fixture first: `dev/linters/testdata/src/github.com/efritz/lunar-fever/<pkg>/`,
   with every shape that must be reported marked `// want` and a regexp, and every shape
   that looks similar and is fine left unmarked. The unmarked ones are the half that keeps
   the linter from being suppressed everywhere.
2. Write `dev/linters/<name>.go`. Start from the closest existing one:
   `telemetry_span_name.go` for a rule about the arguments of a call,
   `component_lookup.go` for a rule about how a result is used, `package_state.go` for a
   rule over a whole package, `simulation_determinism.go` for one that applies only to some
   packages.
3. Scope it with `inPackages` when the rule is about some packages. Skip test files unless
   the rule is about tests (`newFileLinter` already does). Do not compile in a list that
   changes as the game grows: any edit under `dev/linters` changes the stamp in
   `scripts/lint.sh` and forces a rebuild that needs the network. Read it from a document
   when the linter runs, as `simulation_determinism` reads `docs/reference/layering.md`
   (`layering.go`, with `newGatedFileLinter`, which reports a finding when the document
   cannot be read: golangci-lint drops an error returned by an analyzer and the run reads
   as clean). golangci-lint caches findings by sources, so also make `scripts/lint.sh`
   cache by that document, as it does for the layering one.
4. `go -C dev/linters test ./...`

The message is the documentation most people will read. Say what is wrong, then why it
matters, then what to write instead, and name the file to read for more.

## 3. Wire it in

`./scripts/harness-lint.sh --check linters` lists what is missing: the name under
`linters.enable` and `linters.settings.custom` in `.golangci.yml`, an entry in
`analyzerTests`, and a row in `dev/linters/README.md`.

## 4. Run it over the game

`./scripts/lint.sh` (sandbox off; the first run rebuilds the binary, which takes a minute).
For each finding, in this order of preference:

1. **It is a bug.** Fix it. If the fix changes what the world does, run `cmd/simulate` before
   and after.
2. **It is fine, and the linter could know.** Teach the linter the shape and add it to the
   fixture as a clean case.
3. **It is fine for a reason only a person can see.** `//nolint:<name> // <the reason>`.
   The reason has to be true of that line, not of the linter.

If more than a handful end up in the third group, the rule is wrong or too broad. Narrow
it before committing. Do not exclude a path in `.golangci.yml` to make findings go away
unless the rule really does not apply to that path, and say so in a comment there.

## 5. Prove it fires

A layer rule or a path-scoped linter can be configured so that it matches nothing and passes
forever. Before committing, plant one violation in a scratch file in the package, run
`./scripts/lint.sh`, see it reported, and delete the file. For depguard, note that a `files`
pattern ending in `/**/*.go` does not match files directly in the directory: name each
package as `**/<package>/*.go`. `harness-lint --check layering` checks the patterns against
the layers.

## 6. Say that it exists

If the rule is one every change must respect, add a line to the invariants in `AGENTS.md`
naming the linter (mind the byte budget). Otherwise the row in the README is enough.
