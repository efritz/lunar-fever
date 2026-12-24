# Environment variables

**Kind:** reference

Every environment variable the repository reads. The game takes no flags: a setting from
outside is a `LUNAR_FEVER_...` variable, read in one place ([conventions](./conventions.md)).
The simulator and the screenshot tool take flags, listed by `-help`.

## The game

| Variable                      | Values                                                     | Default                          | Read in                                         |
| ----------------------------- | ---------------------------------------------------------- | -------------------------------- | ----------------------------------------------- |
| `LUNAR_FEVER_MAP`             | `default` plays the built-in level even when `map.dat` exists | the map saved from the editor (`map.dat` in the directory the game runs from), else the built-in one | `internal/game/client/gameplay/gameplay.go`     |
| `LUNAR_FEVER_START`           | `gameplay` starts in the game and skips the menu and the update check | the main menu                    | `cmd/lunar-fever/main.go`                       |
| `LUNAR_FEVER_SCENES`          | `off` plays no scene on a new game (the opening and the tutorial) | a new game from the main menu plays the scenes of the level | `internal/game/client/gameplay/gameplay.go` |
| `LUNAR_FEVER_VOLUME`          | a number from 0 to 1; 0 opens no sound device               | 0.5                              | `internal/engine/window/audio/context.go`       |
| `LUNAR_FEVER_TUNING`          | the path of a JSON file of the numbers that tune the world, such as `{"motes": {"dust_density": 3}}`; the game reads it again whenever it changes | no file is read | `internal/game/client/gameplay/gameplay.go` |
| `LUNAR_FEVER_STATS`           | `on` sends play stats to the release server for this run, and `off` sends none, whatever the player chose; the menus cannot change either | what the player chose in the menus (`settings.json`), else off | `cmd/lunar-fever/main.go`                       |
| `LUNAR_FEVER_STATS_URL`       | another place to post play stats, such as `http://localhost:8080/stats` for a server run from a checkout | `https://www.lunarfever.com/stats` | `internal/updates/stats.go` |

A volume that is not a number from 0 to 1 stops the game from starting. A tuning file that is
wrong does not: the game says so in the debug console and keeps the numbers it had
([the console](../explanation/client.md#the-debug-overlay)). `cmd/screenshot`
sets `LUNAR_FEVER_MAP=default` itself unless it is given `-map saved`. See
[the world](../explanation/world.md#placing-a-level) for the maps and
[audio](../explanation/audio.md) for the sound, and
[play stats](../explanation/client.md#play-stats) for what `LUNAR_FEVER_STATS` sends.

## Profiling

All are read once, by `profiling.OptionsFromEnv` in `internal/engine/core/profiling/profiling.go`.
How to use them is in [how to profile a slow frame](../how-to/profile-a-slow-frame.md), and
what they record in [telemetry and profiling](../explanation/profiling.md).

| Variable                       | Values                                         | Effect                                                                                |
| ------------------------------ | ---------------------------------------------- | ------------------------------------------------------------------------------------- |
| `LUNAR_FEVER_PPROF`            | `1` or `true`, or an address                   | serves pprof and telemetry over http while the game runs; `1` and `true` mean `localhost:6060` |
| `LUNAR_FEVER_PROFILE_DIR`      | a directory                                    | on exit, writes `cpu.pprof`, `heap.pprof`, `allocs.pprof`, `telemetry.txt`, and `telemetry.json` there   |
| `LUNAR_FEVER_CPUPROFILE`       | a file                                         | on exit, writes a CPU profile there, without recording telemetry                      |
| `LUNAR_FEVER_MEMPROFILE`       | a file                                         | on exit, writes an allocation profile there, without recording telemetry              |
| `LUNAR_FEVER_PROFILE_SECONDS`  | a number of seconds, not negative              | the session ends on its own once it has run this long; any other value is an error    |
| `LUNAR_FEVER_TELEMETRY`        | anything not empty                             | records telemetry without the others, and prints it to stderr on exit                 |

`LUNAR_FEVER_PROFILE_DIR` and `LUNAR_FEVER_PPROF` record telemetry as well, so their CPU
profiles include the cost of measuring; `LUNAR_FEVER_CPUPROFILE` alone does not, and is the
one for a profile that is to be treated as the truth about the code or fed to PGO. Control-C
ends a session as `LUNAR_FEVER_PROFILE_SECONDS` does, and writes the files. `LUNAR_FEVER_PPROF`
listens on loopback by default, and should not be exposed. Allocation sampling is raised to
one sample per 4 KB whenever profiles are written or served, because the runtime default of
512 KB leaves a small game's allocation profile nearly empty. A real-game run that nobody
sends the npcs in (a click, with the `cheats` display up) measures the render path and an idle update, since the npcs move only when sent.

## Tests, scripts, and the release server

| Variable             | Used by                                                             | Effect                                                                                     |
| -------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| `NAVMESH_GOLDEN_DIR` | the golden tests of the mesh (`internal/game/maps/navmesh/navmeshtest`) | writes the text behind each hash into this directory, so that a moved hash can be diffed |
| `AUTH_PASSWORD`      | `cmd/server`, `scripts/release.sh`, `scripts/release-upload.sh`, `scripts/feedback.sh`, `scripts/stats.sh`, the release workflow | the release server's password. The server refuses to start without one; the scripts exit when it is not set |
| `RELEASE_SIGNING_KEY` | `scripts/release.sh`, `cmd/relsign`, the release workflow (a secret)   | the base64 private key that signs `manifest.json`; the release is refused without it |
| `RELEASE_PUBLIC_KEYS` | `scripts/release-build.sh`, `scripts/release.sh`, `cmd/relsign`, the release workflow (a variable) | the comma separated base64 public keys that the binaries trust, linked into them; a release build is refused without one |
| `FEEDBACK_LIMIT`, `FEEDBACK_WINDOW` | `cmd/server`                                      | posts of feedback one sender may make (default `5`) in a window (default `1h`)             |
| `STATS_LIMIT`, `STATS_WINDOW` | `cmd/server`                                            | batches of play stats one sender may post (default `120`) in a window (default `1h`)       |
| `STATS_MAX_DAY_BYTES` | `cmd/server`                                                  | the most bytes the play stats of one day grow to (default `8388608`, 8 MB, so the 30 days kept are at most 240 MB of the server's 1 GB disk), past which a batch is answered 507 until the next day |
| `STATS_RETENTION`    | `cmd/server`                                                   | how long a day of play stats is kept after it ends (default `720h`, a Go duration)         |
| `LOGIN_FAILURE_LIMIT`, `LOGIN_FAILURE_WINDOW` | `cmd/server`                            | failed logins one sender may make (default `10`) in a window (default `15m`) before it is refused |
| `TRUSTED_PROXY_HOPS` | `cmd/server`                                                   | how many proxies in front of the server append to `X-Forwarded-For` (default `1`, `0` for none; `render.yaml` sets `2`, Cloudflare and Render) |
| `FEEDBACK_URL`       | `scripts/feedback.sh`                                               | another server to read feedback from, such as one run from a checkout                      |
| `STATS_URL`          | `scripts/stats.sh`                                                  | another server to read play stats from, such as one run from a checkout                    |
| `VERSION`            | `scripts/release-build.sh`                                          | the name of the release linked into the binaries; `scripts/release.sh` sets it to `git describe --tags --always --dirty` |
| `GOCACHE`, `GOLANGCI_LINT_CACHE` | `scripts/go-env.sh`                                      | set by the script to a directory under `TMPDIR` when the default cache cannot be written   |
