# Scripts and commands

**Kind:** reference

Every script under `scripts` and every program under `cmd`, with its flags and exit codes.
Each script's header comment is the source of truth for its own usage; this page is the
lookup across them. The steps of `check.sh` and what each holds are in
[conventions](./conventions.md#what-is-checked).

In the Claude sandbox the Go build cache cannot be written, and the scripts source
`scripts/go-env.sh` to move it. **Run the `go` command through `./scripts/go.sh`** (as in
`./scripts/go.sh test ./internal/...`): it moves the cache and adds external linking, which
anything that links GLFW needs, to `build`, `test`, and `run`, and an agent in a worktree is
not refused it as it is `source` and commands joined with `&&`.

## Exit codes

The scripts that check something share one meaning: **0 is the only pass**, 1 means findings
or a failed step, and 2 means the check could not run, which says nothing about the tree.

## Scripts

| Script                       | Does                                                                                 | Arguments                                              | Exit codes                          |
| ---------------------------- | ------------------------------------------------------------------------------------ | ------------------------------------------------------ | ----------------------------------- |
| `scripts/check.sh`           | everything a change has to pass, and what CI runs                                    | `--short` skips the fixed simulator scenarios; `--staged` checks the index and not the working tree | 0 passed, 1 a step found a problem, 2 a step could not run |
| `scripts/lint.sh`            | golangci-lint with the layer rules and the custom linters                            | packages (default `./...`); `--linters` lints `dev/linters` | 0 clean, 1 findings, 2 could not build or run the linter |
| `scripts/harness-lint.sh`    | checks documents, lint configuration, skills, the struggle log, and the plans        | `--check name` (repeatable); `struggle-log` prints the log; `headless-packages` prints the packages that build without cgo | 0 clean, 1 findings, 2 could not run |
| `scripts/generate.sh`        | makes the files that are generated and not committed (`assets/sounds`, `assets/atlases`) | none                                               | non-zero when a generator fails     |
| `scripts/run.sh`             | runs the game, or another windowed command, with external linking                    | a package, default `./cmd/lunar-fever`                 | that of the program                 |
| `scripts/screenshot.sh`      | plays the game by script and saves PNGs                                              | see [the screenshot tool](./screenshot-tool.md)        | that of `cmd/screenshot`            |
| `scripts/go.sh`              | runs the go command with a writable cache and external linking, in one command that needs no `source` | the go arguments                          | what go exits with, 2 when it could not start |
| `scripts/go-env.sh`          | moves the Go and lint caches when the defaults cannot be written; sourced, not run   | none                                                   |                                     |
| `scripts/release-build.sh`   | builds the macOS (Apple Silicon) and Windows binaries and their checksums            | an output directory, default the repository root; `VERSION` in the environment; `RELEASE_PUBLIC_KEYS`, required | non-zero when a build fails |
| `scripts/release.sh`         | builds a release, writes `manifest.json` and signs it, uploads every file            | none; needs `AUTH_PASSWORD`, `RELEASE_SIGNING_KEY`, `RELEASE_PUBLIC_KEYS`, `jq`, `curl`, mingw-w64 | non-zero when anything fails        |
| `scripts/release-upload.sh`  | uploads one release file                                                             | the file; needs `AUTH_PASSWORD`                        | 0 uploaded, 1 refused or missing input |
| `cmd/relsign`                | `generate` makes a key pair for signing releases; `sign` and `verify` a manifest     | `generate`, `sign <manifest>`, `verify <manifest>`; run as `./scripts/go.sh run ./cmd/relsign generate` | 0 done, 1 does not verify, 2 could not run |
| `scripts/feedback.sh`        | reads and manages the feedback players sent                                          | `list [new\|triaged] [--json]`, `show <id>`, `consolidate <text> <id>...`, `triage <id> <note>`, `reopen <id>`, `edit <id> <text>`, `remove <id>`, `clear triaged\|new\|all` | 0 done, 1 the server refused, 2 it could not be asked |
| `scripts/stats.sh`           | reads the play stats games sent ([releases.md](../explanation/releases.md#play-stats)) | `list`, `get <date>`, `summary <date>`, a date being a day in UTC such as `2026-12-22` | 0 done, 1 the server refused, 2 it could not be asked |

`run.sh`, `screenshot.sh`, `release-build.sh`, and `check.sh` run `generate.sh` first. The
variables the scripts read are in [environment variables](./environment-variables.md).

## Programs

| Program          | Does                                                                           | Run with                                   |
| ---------------- | ------------------------------------------------------------------------------ | ------------------------------------------ |
| `cmd/lunar-fever`| the game                                                                       | `./scripts/run.sh`                         |
| `cmd/simulate`   | scripted npc and breach scenarios against the real update systems, headless; writes PNGs and prints how each npc got on | `./scripts/go.sh run ./cmd/simulate` |
| `cmd/scale`      | what the update costs as the base and the crowd grow, headless                 | `./scripts/go.sh run ./cmd/scale`          |
| `cmd/screenshot` | the real game, played by script, with the window hidden                        | `./scripts/screenshot.sh`                  |
| `cmd/server`     | the release server behind the download page and the feedback box               | built by CI and deployed with `render.yaml` |

### The flags of `cmd/simulate`

| Flag                | Default                              | Does                                                                              |
| ------------------- | ------------------------------------ | --------------------------------------------------------------------------------- |
| `-out`              | `lunar-fever-simulation` in the temp directory | directory the images go to                                              |
| `-scenario`         | all                                  | runs only the scenario of this name                                               |
| `-closeups`         | 3                                    | most contact closeups per scenario                                                |
| `-map`              | the built-in test map                | a map file saved from the editor, or `default` for the game's default level (random scenarios only). The base of the level is placed: its rovers, charges, air locks, switches, surface, and vents, and not its player or npcs. What is wrong with it is printed first, as `level: <problem>` |
| `-random`           | 0                                    | extra scenarios between random points of the mesh that have air                  |
| `-seed`             | 1                                    | seed for the random scenarios                                                     |
| `-crowd`            | 0                                    | extra npcs walking between random points in each random scenario                  |
| `-mixed`            | false                                | gives the npcs of random scenarios a mix of behaviors                             |
| `-remove-arrived`   | false                                | takes an npc off the map once it has nowhere left to go                           |
| `-fixed`            | true                                 | runs the fixed scenarios on the built-in test map                                 |
| `-breach`           | false                                | runs the scenarios in which a wall or door of the test map is breached; not with `-map` |
| `-poison`           | false                                | runs the scenarios in which poison is released in the test map; not with `-map`   |
| `-infect`           | false                                | runs the scenarios in which an infected body, a scripted `Carrier` actor, infects the actor it is told to (`Actor.Infects`), in the test map; not with `-map` |
| `-suspicion`        | false                                | runs the scenarios in which an infected body, a scripted `Carrier` actor, walks, runs, carries a charge, or is out of the place of its role (with the badge of a freight handler whose routine goes elsewhere, and where it goes) in front of npcs that watch it, one in which the npc raises the nearer of two alarms, which it prints with who raised it and when, four in which another npc answers a raised alarm (`alarm-answer-clear`, which it clears; `alarm-answer-caught`, in which the carrier runs in front of it and it leaves the alarm raised; `alarm-answer-far`, with nobody in reach; and `alarm-answer-decoy`, an alarm the carrier raises), which it prints as an `answer` line with who answered, when it was sent, arrived, and ended, and whether it cleared the alarm, and three in which the carrier stands beside an npc to infect it (a calm one, which is infected; a watcher, which backs out of reach and is not; and a watcher at the end of a dead end, which is cornered and is), in the test map, and prints each npc's peak suspicion and when it began to watch; not with `-map` |
| `-routine`          | false                                | runs the scenarios in which npcs of the freight handler's role keep a routine of stops in the test map (`simulation.RoutineScenarios`), and prints for each the stops it took and when it began each; not with `-map` or `-air-lock` |
| `-robot`            | false                                | runs the scenarios of a robot vacuum in the test map (`simulation.RobotScenarios`): one that sweeps room A, goes to room B past a scientist in its way, and flees a carrier that comes up the corridor, and one that is blocked in the doorway from room A by a body standing there and goes round by room C; prints a `robot` line of what it did and when, and the longest it was blocked; not with `-map` or `-air-lock` |
| `-air-lock`         | false                                | runs `simulation.AirLockScenarios` on `maps.NewAirLockTestMap` in place of the fixed scenarios; not with `-map`, `-breach`, `-poison`, `-infect`, `-suspicion`, or `-routine` |
| `-walk`             | none                                 | one walk between two world positions, `x1,y1:x2,y2`                               |
| `-trace`            | 0                                    | prints where every body is every this many milliseconds                              |
| `-cpuprofile`, `-memprofile` | none                        | files to write a CPU or allocation profile to                                     |
| `-telemetry`        | false                                | prints how much time each system took                                             |
| `-stats`            | none                                 | a file to write the play stats samples of every scenario run to (`playstats.Sample`, [world.md](../explanation/world.md#play-stats)), one JSON line a sample with the scenario's name in `scenario`: one every `-stats-every` milliseconds of the run and one when it ends. What is printed does not change |
| `-stats-every`      | 10000                                | milliseconds between two samples of `-stats`, the game's cadence; must be positive |
| `-tuning`           | none                                 | a JSON file of the numbers that tune the world, by path, laid over the defaults: `{"motes": {"dust_density": 3}}` (`world.ParseTuning`). A path that is none is an error that names it |

It exits 1 on an error and prints it with the `simulate:` prefix.

### The flags of `cmd/scale`

| Flag              | Default | Does                                                                                |
| ----------------- | ------- | ----------------------------------------------------------------------------------- |
| `-rooms`          | 16      | rooms in the base                                                                   |
| `-npcs`           | by room | npcs on it                                                                          |
| `-seed`           | 1       | where npcs start and are sent                                                       |
| `-warmup`         | 500     | steps run before measuring                                                          |
| `-steps`          | 1500    | steps measured                                                                      |
| `-repeat`         | 3       | times each size is measured; the run with the least time for a step is reported     |
| `-ladder`         | none    | a series of sizes instead of one                                                    |
| `-rungs`          | 0       | only the first this many sizes of the ladder; all when zero                         |
| `-json`           | none    | file to write the report to                                                         |
| `-baseline`       | none    | report of an earlier run to compare with                                            |
| `-tolerance`      | 25      | percent a time may grow over the baseline before it is reported slower              |
| `-strict`         | false   | exits with an error if the comparison found anything slower or allocating more      |
| `-cpuprofile`, `-memprofile` | none | files to write profiles to                                                    |
| `-profile-phase`  | steps   | what the CPU profile covers: build, steps, or all                                   |
| `-routines`       | false   | makes the npcs freight handlers that keep a routine of four stops spread over the base, in place of walking to random places |
| `-player`         | false   | adds a controlled, infected body that runs from place to place, which the suspicion system watches |
| `-telemetry`      | false   | prints the time of each system of the last size measured                            |
| `-tuning`         | none    | a JSON file of the numbers that tune the world, laid over the defaults, as for `cmd/simulate` |

How to read what these print is in
[how to profile a slow frame](../how-to/profile-a-slow-frame.md) and the `engine-scale` skill.
