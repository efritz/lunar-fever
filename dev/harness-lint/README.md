# harness-lint

Checks the parts of the repository that agents and people read and that nothing compiles:
documents, lint configuration, skills, the struggle log, and the plans. Each check exists because the
failure it catches is silent. A package left out of a layer is simply not held to anything.
A linter that is not enabled does not run. A skill with no description is never offered.

Run it with `./scripts/harness-lint.sh`, or one check with `--check <name>`. It needs
neither cgo nor the network. `./scripts/check.sh` runs it first.

| Check          | What it holds                                                                                                                                                                                                 |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `layering`     | Every Go package under `assets`, `cmd`, and `internal` is in exactly one layer of `docs/reference/layering.md`. Every layer's depguard rule exists, and its `files` patterns match the packages of that layer and no others. No entry of a rule's `allow` or `deny` list is a prefix of another, which depguard would read as allowing imports the list means to deny. A `**Deterministic:**` line names only packages of its layer, and some layer has one: the `simulation_determinism` linter reads those lines when it runs and reports a finding on every package when there are none. |
| `linters`      | Every linter registered in `dev/linters` is enabled and configured in `.golangci.yml`, has an entry in `analyzerTests`, and has a row in `dev/linters/README.md`. Nothing is listed that is not registered. `.golangci.yml` lifts both caps on findings (`max-issues-per-linter` and `max-same-issues` are 0), which otherwise hide all but three findings with the same text. |
| `skills`       | Every directory under `.agents/skills` has a `SKILL.md` whose frontmatter names it and describes it, and `AGENTS.md` mentions it. `.claude/skills` is a symlink to that directory.                                                                               |
| `budget`       | `AGENTS.md` is at most 6000 bytes. It is loaded into every session.                                                                                                                                             |
| `scripts`      | A shell script that runs the go command sources `scripts/go-env.sh`. Without it the script works until it has to build something that is not cached, and then fails inside the Claude sandbox.                   |
| `struggle-log` | Each entry is one line of at most 300 characters in a file named for a unix time, and is not a report. Each line of `handled` names an entry, once (`.agents/struggle-log/README.md`).                           |
| `generated`    | What `scripts/generate.sh` names on its `# generates: <path>` lines is in `.gitignore`, and no file under it is tracked or about to be: git would commit nothing of it. `scripts/check.sh` runs the generator, so that CI builds and tests with what it makes. |
| `docs-index`   | Every document under `docs` has a row in `docs/README.md`, and every row links a document that exists. A document is in `tutorials`, `how-to`, `reference`, or `explanation`, and opens with `**Kind:**` and the kind of its folder (`tutorial`, `how-to guide`, `reference`, `explanation`), the four kinds of Diataxis. A page directly under `docs`, or in another folder (a folder of plans, say: plans are in the top-level `plans`, outside of `docs`), is reported. |
| `plans`        | A Markdown file under `plans` is one of the four at its root or is directly in `active/`; a file in `completed/` is reported, since a finished plan is deleted after what it taught is in `docs`. A plan has the `## ` headings of `plans/template.md`, in order, and is linked from `goals.md` or `debt.md`. A plan whose boxes of progress and of where it went in docs are all checked is finished, and is reported until it is deleted. A link from either file to `active/` names a plan that is there. Neither file has a `## Done` section: a line whose work is finished is deleted, since `docs` describes what is built and git keeps what was. A checked box of progress starts with its date. A plan has a box of progress that starts with `Documentation`, for the milestone that reads every page the work touched again, so that `docs` describes the code as it is when the work is done. |
| `references`   | The reference pages list what exists: every script under `scripts` has a row in `docs/reference/scripts-and-commands.md`, every step of `check.sh` a row under What is checked in `docs/reference/conventions.md`, every flag of `cmd/simulate` and `cmd/scale` a row in its table (and no row names a flag that is not defined), and every variable the Go code reads is in `docs/reference/environment-variables.md`. No Markdown file outside `AGENTS.md`, the struggle log, and the plans tells an agent to run `go test`, `go run`, `go build`, `go vet`, or `go list` bare, where `./scripts/go.sh` is meant. |
| `doc-paths`    | A repository path quoted in backticks in a Markdown file names something that exists, and so does one named in a code block of a Markdown file or in a `//` or `#` comment of a Go file, a shell script, or a workflow (a word with a slash, an extension of a kind of file the repository has, and a first segment that is a directory at the root). Struggle log entries are not read: each is a record and is not corrected when a file moves. |
| `doc-links`    | A link from one Markdown file to another file of the repository names a file that exists, and a heading that file has if it names one. Links elsewhere are not followed. Struggle log entries are not read, as for `doc-paths`. |

`./scripts/harness-lint.sh struggle-log` prints the struggle log with dates, newest first,
and under each entry what `.agents/struggle-log/handled` says answers it.
`./scripts/harness-lint.sh headless-packages` prints the packages of the layers marked
`**Headless:** yes`, which `./scripts/check.sh` builds and vets with `CGO_ENABLED=0`.

## How it behaves

- **Exit 0 means it ran and found nothing, 1 means findings, 2 means it could not run.** A 2
  says nothing about the tree.
- **The same tree gives the same output.** Findings are sorted and nothing reads the clock.
- **A finding carries its fix.** Each prints the check, a code, the path, what is wrong, and
  what to change. If acting on one needs this source open, the message is wrong.
- **It reads what git would.** Tracked files, and untracked files that are not ignored, so a
  new file counts before it is committed.
- **`doc-paths` reads little on purpose.** Only inline code, only spans with a slash and no
  spaces or wildcards, and only those whose first segment is a directory at the root or that
  resolve from the document's own directory. `maps/tile_map.go` is not checked. Paths that
  are named and deliberately not in the tree are in `docPathAllowlist` in `docs.go`.
- **`plans` reads the template and not a list of its own.** The headings a plan must have
  are the `## ` headings of `plans/template.md`. A plan may have headings of its own between
  them. A plan is finished when it has a box of progress and a box of where it went in docs,
  and every box of both is checked.
- **The lint configuration is read by indentation**, not parsed as YAML, so the program has
  no dependencies. It expects `linters.settings.depguard.rules.<name>.files` in the shape
  golangci-lint documents.

## Adding a check

Add a `run` function and a row in `checks` in `main.go`, and tests in both directions: that
it reports the bad input, and that it stays quiet on good input. The second matters more. A
check that reports correct input teaches everyone to ignore the tool.
