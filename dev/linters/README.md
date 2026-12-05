# Custom linters

Analyzers for the conventions that are specific to this game. They are built into
golangci-lint as a [module plugin](https://golangci-lint.run/plugins/module-plugins), so
each is enabled in `.golangci.yml`, runs with every other linter, and is suppressed with
`//nolint:<name> // <why>` like any other.

Run them with `./scripts/lint.sh`. The script builds `./custom-gcl`, a golangci-lint that
holds this module (`.custom-gcl.yml` names it), and rebuilds it when a source file here,
the pinned golangci-lint version, or the Go toolchain changes. This directory is a module
of its own so that the game does not depend on `golang.org/x/tools`.

## The linters

| Name                     | What it reports, and why                                                                                                                                                                                                                                                                                              |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `component_lookup`       | A `GetComponent` call on a component manager whose second result is assigned to `_` while the component is kept. The component is nil when the entity does not have one, and entities lose components while systems hold them.                                                                                          |
| `package_state`          | A package-level variable under `internal/game` that code writes to: assigned, incremented, indexed into, deleted from, or address taken. Such a variable is shared by every world in the process, and the tests and the simulator build many. Tables built in their declaration and only read are fine.              |
| `simulation_determinism` | In the packages `docs/reference/layering.md` marks deterministic, which it reads when it runs (so marking a package needs no rebuild; it reports a finding if it cannot read the document): `time.Now`, `time.Since`, `time.Until`, the package-level functions of `math/rand`, and a range over a map whose body can tell what order the entries came in. `docs/reference/layering.md` says why the simulation must be repeatable. |
| `telemetry_span_end`     | A telemetry span that is dropped, held in a variable that `End` is never called on, or left open by a `return` between its start and its first `End`. Spans are a stack, so one left open nests every later span beneath it.                                                                                           |
| `telemetry_span_name`    | A name given to `telemetry.Start` that is not a constant in lower_snake_case. Telemetry keeps a node per name forever and allocates on a new one, and reports join names with `/`.                                                                                                                                     |

The layer rules (which package may import which) are not here: they are depguard rules in
`.golangci.yml`, described in `docs/reference/layering.md`.

`simulation_determinism` leaves a range over a map alone when its body does the same thing
in any order: it binds neither key nor value, or it only adds to integers, deletes from the
map being ranged, and appends to a slice that the function sorts afterward. Anything else,
such as picking a minimum with ties broken by id, takes a `//nolint` that says why the order
cannot reach the result.

## Writing one

A linter is worth writing when a convention has been broken more than once, the breakage is
silent (the build and the tests pass), and it can be decided from the code. A convention
that needs judgment belongs in a document. The `add-a-linter` skill is the procedure; in
short:

1. One file, `<name>.go`, that registers the linter in `init` with `register.Plugin` and
   builds it with `newFileLinter` or `newPassLinter` from `linter.go`. Resolve callees with
   `calleeIn`, which uses type information, and never by matching names in the syntax.
2. A message that says what is wrong, why it matters, and what to write instead. The person
   reading it has not read this file.
3. Fixtures under `testdata/src/github.com/efritz/lunar-fever/`, with a `// want` comment
   holding a regexp on each line that should be reported. Code with no comment is asserted
   clean, so write the clean counterpart of every reported shape. Stub the game packages the
   fixture imports under the same root.
4. An entry in `analyzerTests` in `linter_test.go`, the linter's name under `linters.enable`
   and under `linters.settings.custom` in `.golangci.yml`, and a row in the table above.
   `./scripts/harness-lint.sh --check linters` fails until all four are there, because a
   linter that registers itself and is not enabled never runs and nothing says so.

Run the tests with `./scripts/go.sh -C dev/linters test ./...`. A `//nolint` is applied by golangci-lint
and not by the analyzer, so fixtures cannot exercise one.

Then run `./scripts/lint.sh` over the game. Every finding in existing code is either a bug
to fix, a shape the linter should recognize as fine, or a `//nolint` with a true reason. A
linter that needs more than a handful of suppressions is reporting the wrong thing.
