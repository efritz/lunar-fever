# Telemetry mode: a game whose player opts in sends its play stats to the server as it runs

**In progress.** Written ahead at the owner's request (through the supervisor, 2026-12-22), from the
code at `7140192`, and read against the code again before milestone 1. The owner said to build it;
milestones 1 to 3 are being built first, and 4 and later wait.

For: *Telemetry mode*, in the table of [goals.md](../goals.md), added there for this plan, since the
work was only asked for: the owner asked for a mode of the game that publishes stats to the server
during play, on a cadence.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A player who turns on *Share play stats* sends the release server, about once a minute while they
play, a small batch of what the game was like: how far they got with the objective, how suspicious
the npcs were, which alarms rang and were answered, how the infections went, and how smooth the
frames were. The owner reads it with a new script, `stats.sh` in `scripts`, and sees where real games stall, get caught,
or hitch, which feedback and the simulator do not show. A player who leaves it off (the default)
sends nothing, and no player, on or off, online or not, ever waits a frame for it. It is seen in the
game (the switch in the menus and a line in the console), in the stats script against a local
server, in the simulator (`cmd/simulate -stats`), and in tests.

## Context

Words of this plan's own:

- A **sample** is what the game is like at one moment of the world's clock, with the counts of what
  happened since the sample before it.
- A **batch** is the samples sent in one request, with what is said of the game once for all of
  them (the header).
- A **session** is one run of the binary, from launch to exit. It has a random id made at launch and
  kept nowhere, so the samples of one run can be put together and two runs cannot.
- **Play stats** is the name the player and the code see. It is not the engine's *telemetry*
  (`internal/engine/core/telemetry`, the spans of a frame), which it does not use; the owner's word
  for the feature is *telemetry mode*, and the plan uses it only as its name.

What there is today:

- **The server** (`cmd/server`, [releases.md](../../docs/explanation/releases.md#the-server)) is
  Echo, one process with a persistent disk at `/var/data` (`render.yaml`), behind Cloudflare and
  Render (`TRUSTED_PROXY_HOPS` 2). It serves the release under `/assets` from that directory through
  `publicFS`, which hides `feedback/`. `POST /feedback` (`feedback.go`) takes JSON from anyone, is
  bounded by a body limit (16 KB), a text limit, and a cap on entries (1000, then 507), and is held to
  five posts an hour for each sender by `limitSenders` and a `rateLimiter` (`limit.go`), whose
  limits come from the environment (`limitsFromEnv`). The entries are one JSON file, held in memory,
  written beside itself and renamed. `/admin/...` routes ask the upload password, and
  `scripts/feedback.sh` is them from a shell. `prune.go` removes release files a week after the
  manifest stops listing them, and leaves everything else.
- **The client's talk with the server** is `internal/updates` (the `updates` layer of
  [layering.md](../../docs/reference/layering.md#updates)), which imports nothing of this module.
  `SendFeedback` posts the text with the version, `runtime.GOOS`, and `runtime.GOARCH`, and nothing
  else, with a five-second timeout (`checkTimeout`), and only 201 counts as sent. The feedback box
  (`client/menu/menu_feedback.go`) calls it on a goroutine of its own and reads the answer from a
  channel of one, so the game's thread never waits. `menu.Screens` holds the senders, and
  `Screens.Offline` swaps them for ones that fail, for tests and the screenshot tool. The release
  docs say that what the game sends "is a decision about the players and not a detail of the code".
- **What is measured is all on the world already**, and kept nowhere new:
  `World.Hosts` (infected, uninfected, dead scientists) and `World.Outcome` (`objective.go`,
  `outcome.go`); `SuspicionComponent` (`suspicion.go`: `Level`, `Wary`, `Watching`) on each npc;
  `World.Alarms` (`alarm.go`, `Raised`); the world's clock (`clock.go`), the only time a world result
  may depend on. The events that count what happened between two samples are on the world's topics
  ([events-and-topics.md](../../docs/reference/events-and-topics.md)): `AlarmRaisedEvent`,
  `AlarmAnsweredEvent` (`answer.go`), `NpcWaryEvent` (`reaction.go`), `NpcAlertedEvent`
  (`suspicion_system.go`), `InfectionStartedEvent` and `InfectionCompletedEvent`
  (`infection_system.go`), `EntityPossessedEvent`, `EntityDeathEvent`, `WallBreachedEvent`,
  `GameWonEvent`, and `GameLostEvent`.
- **Frame time without the spans:** the window reports `window.Rates` once a second through
  `OnRates` (`internal/engine/window/rates.go`, `run.go`): updates and frames a second, the median,
  99th percentile, and longest frame and update, CPU and GPU milliseconds a frame, and garbage
  collection. The debug rates line (`client/debug/rates.go`) reads it. Recording the spans
  (`LUNAR_FEVER_TELEMETRY`) costs time, so play stats reads `Rates` and never turns spans on.
- **The game's systems** are added in `client/gameplay/gameplay.go` (`newUpdateSystems`), after the
  world's (`world/systems`), on the `GameContext` ([client.md](../../docs/explanation/client.md)).
  The console (`client/debug`) is where a state the game has is set and shown.
- **The simulator** (`cmd/simulate`, `world/simulation`) runs levels headless and deterministically
  and reports a `Summary`. Nothing there reaches the network.
- **No setting of the game is saved today.** Every choice is an environment variable
  ([environment-variables.md](../../docs/reference/environment-variables.md)) or the map file. An
  opt-in has to outlive the run, so this plan adds the first settings file.

Read first: [releases.md](../../docs/explanation/releases.md) (the server and feedback),
[layering.md](../../docs/reference/layering.md), [world.md](../../docs/explanation/world.md) (the
update order), [client.md](../../docs/explanation/client.md) (menus, the console, testing without a
window), and [conventions.md](../../docs/reference/conventions.md).

### What a sample holds

Counts only: no position, no entity id, no name, no text the player typed, nothing of the map but
whether it is the built-in level or one saved from the editor.

| Field | From | Meaning |
| ----- | ---- | ------- |
| `clock_ms` | `World.Clock` | the world's time of the sample |
| `outcome` | `World.Outcome` | `playing`, `won`, or `lost` |
| `infected`, `uninfected`, `dead` | `World.Hosts` | the objective's progress, as the player is shown it |
| `npcs`, `wary`, `watching` | each `SuspicionComponent` | how many npcs keep suspicion, how many are wary, how many watch the player's body |
| `suspicion_max`, `suspicion_mean` | each `Level` | in whole points, as `Suspicion` gives them |
| `alarms_raised_now` | `World.Alarms` | alarms ringing at the sample |
| `alarms_raised`, `alarms_answered`, `alarms_cleared` | `AlarmRaisedEvent`, `AlarmAnsweredEvent` | since the sample before (cleared: an answer that called it off) |
| `npcs_wary`, `npcs_alerted` | `NpcWaryEvent`, `NpcAlertedEvent` | since the sample before |
| `infections_started`, `infections_completed`, `switches`, `deaths`, `breaches` | the events of each | since the sample before |
| `frame_ms_p50`, `frame_ms_p99`, `frame_ms_max`, `update_ms_p99`, `fps`, `cpu_ms`, `gc_pause_ms_max` | `window.Rates` | over the seconds since the sample before: medians of the per-second medians, the worst 99th percentile and longest; absent in the simulator |

The header, once a batch: `schema` (1), `session`, `seq` (the batch's number in the session, so a
gap is a batch lost), `version`, `os`, `arch` (as feedback sends them), `map` (`builtin` or
`saved`), and `sample_every_ms`.

## Plan of work

Each milestone leaves `./scripts/check.sh` passing and the game working, with play stats off unless
the player turns it on. Until milestone 5 nothing is sent from a released game.

1. **Count a sample from the world, headless.** A new package of the world layer,
   `world/playstats` (in `internal/game/world`), holds `Sample` (the table above, less the frame fields) and a
   `Counter`, made with the world, that subscribes to the events and keeps the counts since the last
   sample, and `Counter.Take()`, which reads the world's state, adds the counts, clears them, and
   returns a `Sample`. It reads the world and changes nothing of it, holds its state on itself
   (`package_state`), and is deterministic: no wall clock, and the suspicion figures summed over the
   npcs in the order of the collection. It goes on the **Packages** and **Deterministic** lines of the
   world layer ([layering.md](../../docs/reference/layering.md)). Tests (`worldtest`) hold each field:
   an infection started and completed between two takes counts once in the second, an alarm raised
   and answered and cleared, a take with nothing happening is all zeroes but the state, and two worlds
   built alike give the same samples. The game does not use it yet.

2. **The simulator writes the samples.** `cmd/simulate -stats <file>` takes a sample every
   `-stats-every` milliseconds of the world's clock (default 10000, the game's cadence) of each
   scenario that runs a whole level, and writes them as JSON lines with the scenario's name. The
   default output, the `Summary`, the mesh hashes, and the `-random` runs do not change. A test of
   `cmd/simulate` runs a level scenario with `-stats` twice and holds that the files are the same, and
   that a scenario that infects sees `infections_completed` rise. This is what shows the shape of
   the data, and what the owner can read before any game sends it.

3. **The server takes batches.** A new file `stats.go` in `cmd/server` adds `POST /stats`: JSON of the header and
   samples, at most 64 KB (`BodyLimit`) and 60 samples, checked field by field (an unknown field or a
   `schema` it does not know is 400, so a game that sends more than it said is refused rather than
   kept), answered 202 with nothing in the body. It appends one line a batch, with the time received
   and without the sender's address, to `stats/<UTC date>.jsonl` beside `feedback/`, written under a
   lock with `O_APPEND` and one `Write`. `publicFS` hides `stats/` as it hides `feedback/`. It is
   bounded as feedback is: `STATS_LIMIT` and `STATS_WINDOW` (default 120 an hour for each sender:
   one a minute is 60, and a restart or two sends more), a cap on the day's file
   (`STATS_MAX_DAY_BYTES`, default 8 MB since milestone 5, then 507), and days older than `STATS_RETENTION` (default
   `720h`) removed by `prune`, which leaves them alone today since they are not release files.
   `render.yaml` declares the defaults. `/admin/stats` lists the days with their sizes and
   `/admin/stats/<date>` returns one, behind the password and the login limit, and the stats script
   (`list`, `get <date>`, `summary <date>`) is them from a shell, with the exit codes of
   `scripts/feedback.sh` and a test that runs it against a server. Tests in `cmd/server` hold the 202,
   each refusal (size, schema, unknown field, rate, full day), that `/assets/stats/...` is 404, that
   the stored line has no address, and the prune. `docs/explanation/releases.md` gets a section on
   play stats, and `docs/reference/environment-variables.md` and `scripts-and-commands.md` their rows.

4. **The game sends, behind a variable.** A new file `stats.go` in `internal/updates` adds `SendStats(batch []byte)
   error`: a post to `https://www.lunarfever.com/stats` (or `LUNAR_FEVER_STATS_URL`, for a local
   server), with the five-second timeout, where 202 is sent, 429 returns the `Retry-After`, and any
   other answer is an error that says whether to try again (5xx, the network) or not (4xx). The batch
   is built in the client, so `updates` still imports nothing of the module. A new package
   `client/playstats` (in `internal/game/client`) holds the `StatsSystem`, added last in `newUpdateSystems`: it
   owns a `playstats.Counter`, takes a sample every 10 s of the world's clock (so a paused game, or
   the radial menu's slow world, samples less), folds in the `window.Rates` that `OnRates` handed it
   since the last sample, and every sixth sample, and at a win, a loss, leaving to the main menu, and
   exit, marshals a batch and offers it to the **sender** with a send on a buffered channel that
   never waits (`select` with `default`). The sender is one goroutine for the session: it posts one
   batch at a time; on failure it keeps at most ten batches (ten minutes) and drops the oldest past
   that, and waits before trying again, doubling from 30 s to 10 min, or as long as `Retry-After`
   says; on a 4xx other than 429 it stops for the session. At exit it is given one second to post
   what it holds, and what is left is dropped, never written to disk. In this milestone it runs only
   when `LUNAR_FEVER_STATS=on`, for the owner and for tests. The console gets `stats` (on or off, the
   session, batches sent, dropped, and queued, and the last error) and `stats flush`. Tests: with
   `clienttest` and a fake sender that never returns, a thousand updates take no longer than without
   the system and the channel never blocks; the batches carry samples a world-clock cadence apart and
   `seq` with no gap; a sender against `httptest` backs off on 500, waits on 429, stops on 400, and
   drops the oldest past ten. `docs/explanation/client.md` and `releases.md` say how it runs.

5. **The player opts in.** A settings file, `settings.json` in `os.UserConfigDir()/lunar-fever`,
   read and written by a new `client/settings` (the one place that touches it, as
   `savedmap` is for `map.dat`), holds `{"share_play_stats": false}`; a file that is missing or
   cannot be read is every default, and a write is beside itself and renamed. The main menu and the
   pause menu get an entry, *Share play stats: off* / *on*, which shows a screen saying, in a few
   lines, what is sent (counts of the game and frame times, the version and platform), what is not
   (nothing of the player, the machine, or the network address kept, and nothing typed), how often,
   and that it can be turned off here at any time; enter turns it on, escape leaves it off. Turning
   it off stops the sender at once and drops what it holds. `LUNAR_FEVER_STATS=off` forces it off
   whatever the file says, and `on` forces it on without the file (milestone 4's variable, kept for
   tests and the owner). `Screens.Offline` and the screenshot tool force it off. A test of the menu
   turns it on and off and holds the file and the system; a test holds that with the file missing,
   nothing is sent. Whether the game also asks once, at first launch, is the owner's question below:
   until it is answered, it does not. `docs/explanation/client.md` (menus and settings) and
   `releases.md` (what is sent, as a decision about the players) say what is now true.

6. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills (`harvest-feedback`, `profile-game`), `AGENTS.md`, and the comments of
   the code for what this work touched (`/stats`, `playstats`, `settings.json`,
   `LUNAR_FEVER_STATS`, the limits), and make each say what is now true and nothing of what was or
   will be. Add a row to `docs/README.md` if a page is new. The checks of
   `./scripts/harness-lint.sh` hold paths, links, and the reference pages; the rest is read.

## Validation

- Without a window: `./scripts/go.sh test` of `world/playstats`, `internal/updates`, `cmd/server`, and `client/playstats` pass, and
  `CGO_ENABLED=0 go build ./internal/game/world/...` still builds.
- `cmd/simulate -stats /tmp/s.jsonl` on a level scenario writes the same file twice, with samples
  10 s of world time apart; the same run without `-stats` prints what it prints today, and the mesh
  hashes and `-random` runs are unchanged.
- The game against a local server: `go run ./cmd/server` with `AUTH_PASSWORD` set, the game with
  `LUNAR_FEVER_STATS=on LUNAR_FEVER_STATS_URL=http://localhost:8080/stats`, play two minutes, and
  `scripts/stats.sh get <today>` shows two batches of six samples with `seq` 1 and 2, and a final
  batch after the game is left. Stop the server midway: the console's `stats` shows batches queued
  and the error, the frame time on the rates line does not move, and starting the server again
  delivers what was queued (up to ten). Point the URL at a server that accepts and never answers:
  the game plays and exits within a second of being asked to.
- With nothing set and no settings file, a game against the local server sends nothing.
- What must not change: the frame time (the rates line with play stats on and off, within noise),
  the world's determinism (`simulation_determinism` passes, since nothing in `world/playstats` reads
  the clock), the feedback limits and routes, and what feedback sends.

## Progress

- [x] 2026-12-22: Count a sample from the world, headless (`world/playstats`): `Counter`, `Take`, and `Sample`, with tests.
- [x] 2026-12-22: The simulator writes the samples (`cmd/simulate -stats`, `-stats-every`, `Simulation.SampleStats`), with a test of `cmd/simulate`.
- [x] 2026-12-22: The server takes batches (`POST /stats`, storage, limits, admin, the stats script), with tests in `cmd/server` and one that runs `scripts/stats.sh`.
- [x] 2026-12-22: The game sends, behind `LUNAR_FEVER_STATS=on` (`updates.SendStats`, `client/playstats`: `Session`, `StatsSystem`, `Sender`), with the console's `stats` and `stats flush`, and tests of each.
- [x] 2026-12-22: The player opts in (`client/settings` and `settings.json`, *Share play stats* in the main and pause menus, the screen that says what is sent, `Screens.StartPlayStats`), with tests of the menu, the file, and a game with no file; the server's `STATS_MAX_DAY_BYTES` is 8 MB.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-22: **Opt-in, off by default, and counts only.** The release docs make what the game sends
  a decision about the players; the draft sends nothing a player wrote, nothing that names a
  machine or a person, and a session id that lives only as long as the process, and the server keeps
  no address with a batch. Open question: whether that is all the owner wants (below).
- 2026-12-22: **The cadence is the world's clock and the batch is wall time's servant, not the
  other way.** A sample every 10 s of world time follows play (a paused game sends nothing new); a
  batch every sixth sample bounds requests to about one a minute. Considered: sampling on wall time,
  which sends samples of a pause.
- 2026-12-22: **Counting lives in the world layer, sending in the client and `updates`**, so the
  simulator and the world's tests exercise exactly what the game sends, and the network stays in the
  one layer that knows the server.
- 2026-12-22: **Frame time from `window.Rates`, not the spans**, since recording spans costs time
  in every frame and `Rates` is measured anyway.
- 2026-12-22: **Nothing is written to the player's disk but the setting.** A batch that cannot be
  sent within ten minutes, or by exit, is dropped. Considered: a spool file that a later run sends,
  which is more data kept on a player's machine for little gain.
- 2026-12-22: **Append-only day files on the server, not one JSON file in memory as feedback is**,
  since stats grow without bound and are read in bulk, not edited.
- 2026-12-22: **The open questions are built as the plan recommends until the owner says
  otherwise** (the owner said to build it): no prompt at first launch, a random id for each run,
  the measures of the table, no crash line, 10 s samples in batches of six, 30 days kept, the data
  only on the release server's disk, and development builds treated as released ones.
- 2026-12-22 (milestone 1): **`suspicion_mean` is a whole number, rounded down**, as the table
  says "in whole points", and **`deaths` counts every `EntityDeathEvent`**, robots included,
  since the plan names the event and not the kind. `watching` counts every npc whose suspicion
  component says it watches, which is always the controlled body.
- 2026-12-22 (milestone 2): **The simulator samples every scenario it runs, and once more at the
  end of each run.** No scenario plays a whole level with its crew (the simulator places a level's
  base and its own actors), so "each scenario that runs a whole level" is read as each scenario;
  most end before 10 s, and without the sample at the end they would write none. The cadence is
  the time of the run, which on a world of the scenario's own is its clock; a scenario on the
  simulation's shared world clears the counter's counts first, and its `clock_ms` goes on from
  the scenarios before it.
- 2026-12-22 (milestone 3): **A batch is one flat JSON object**: the header's fields at the top
  and `samples` beside them, so that a stored line is the batch with `received` added and `jq`
  reads it without a level between. **Days past keeping are pruned by the first batch of each
  day**, not by an upload: uploads are rare, and the stats store is what knows the retention.
  **The stats limiter is its own**, so a game's batches do not use up its player's five posts of
  feedback.

- 2026-12-22 (milestone 4): **The session is held by `menu.Screens`**, which is made once where
  the program starts and handed to every game, so `seq` runs on across the games of a run; `seq`
  counts every batch made, sent or not. **The cadence of 10 s is `constants.PlayStatsSampleEveryMs`**,
  since the simulator's default and the game share it. **Turning play stats on in a game counts
  afresh** from that moment, and leaving a game takes a last sample only if the world's clock
  moved since the one before, so a game left after its end sends no empty sample. **A 507 (a full
  day) is tried again** like any 5xx, with the backoff. **A version is made a label the server
  takes** (`dev (<commit>)` becomes `dev-<commit>`), since the server refuses spaces and a
  development build would otherwise be stopped for the session by its first batch. **The test
  that the game never waits is a thousand updates, each handing over a batch, finishing against a
  sender that never returns**, with the batches past the channel's ten dropped, and not a timing
  against a game without the system, which on a shared machine is noise.

- 2026-12-22 (milestone 5): **The server keeps at most 8 MB of play stats a day
  (`STATS_MAX_DAY_BYTES` 8388608 in `render.yaml` and `defaultLimits`), not 64 MB**, so the 30
  days kept are at most 240 MB of the release disk's 1 GB, beside the releases (about 35 MB
  each), where 64 MB a day could reach 1.9 GB and fill it. A stored batch of six samples is about
  3.8 KB, so 8 MB is about two thousand batches a day, some thirty hours of play; past it a
  batch is 507 and the game tries it again later. **`LUNAR_FEVER_STATS=on` or `off`, and
  offline screens, decide play stats for the run and the menus cannot change them**: choosing the
  entry says why in the notices, and the settings file is neither read nor written, so the
  screenshot tool and the owner's runs leave a player's choice alone. Any other value of the
  variable is the file's choice. **`Screens` keeps no settings until `StartPlayStats` names the
  store** (`settings.Default()` from `main.go`), so no test can write the settings of the
  machine it runs on. **A choice that cannot be written holds for the run** and is reported in
  the notices. **No prompt at first launch**, as the plan recommends (the open question stays
  the owner's). **The screen is a `Menu` with Turn on and Leave off**, the first chosen by enter,
  so the mouse works on it as on every menu; escape leaves play stats off.

## Discoveries

- 2026-12-22: No setting of the game is saved anywhere today; every choice is an environment
  variable or the map file (a search for `UserConfigDir` and settings files in `internal` and `cmd`
  finds none). Milestone 5 adds the first.
- 2026-12-22: `prune` removes only files named `lunar-fever-*`, so a `stats/` directory is never
  pruned by it today, and retention has to be added (`cmd/server/prune.go`).
- 2026-12-22 (milestone 4): `scripts/run.sh` names a development build `dev (<commit>)`
  (`internal/updates/update.go`), which the server's label check refuses (`isLabel`,
  `cmd/server/stats.go`).
- 2026-12-22 (milestone 3): **The release server's disk is 1 GB** (`render.yaml`), and the
  releases share it (about 35 MB each). The plan's defaults would let play stats reach 64 MB a
  day for 30 days, about 1.9 GB, before retention bounds them. Milestone 5 lowered the cap
  (Decisions).

## Where it went in docs

- [ ] `docs/explanation/releases.md`: play stats on the server (the route, what is kept, the
  limits, the admin routes, retention) and what the game sends, as a decision about the players.
  The server's part is in (*Play stats*, milestone 3), what the game sends and how
  (milestone 4), and the opt-in and the 8 MB cap (milestone 5).
- [ ] `docs/explanation/client.md`: the stats system, the sender, the settings file, and the menu
  entry. *Play stats* and the console's `stats` are in (milestone 4), and the settings file,
  the entry, and the screen (milestone 5).
- [x] 2026-12-22: `docs/explanation/world.md`: `world/playstats` and what it counts (Play stats).
- [ ] `docs/reference/environment-variables.md`: `LUNAR_FEVER_STATS`, `LUNAR_FEVER_STATS_URL`,
  and the server's `STATS_*`. All are in (milestones 3 to 5).
- [x] 2026-12-22: `docs/reference/scripts-and-commands.md`: the stats script and `cmd/simulate -stats`.
- [ ] `docs/reference/layering.md`: the new packages on their layers' lines. `world/playstats` is
  in (milestone 1), `client/playstats` (milestone 4), and `client/settings` (milestone 5).

## Open questions for the owner

- Should the game ask once at first launch whether to share play stats, or only offer the switch in the menus (fewer players will find it)?
- Is a random id for each run enough, or do you want runs of one install linked (an install id kept in the settings file, which is closer to personal data)?
- Are the measures in the table the ones you want, and is anything there more than you want to collect (the frame times, the platform)?
- Should play stats also send a line when the game crashes or a frame takes over a second, or is that a later feature?
- Is 10 s of world time a sample and a batch a minute the cadence you want, and are 30 days the right time to keep the data?
- Should the data stay only on the release server's disk, read with the stats script, or go to a service elsewhere?
- Should development builds (no release time) send at all, or only released ones?
