# Releases, updates, feedback, play stats, and the release server

**Kind:** explanation

How a build reaches a player, and how what a player has to say reaches us: the release
workflow, the server it uploads to, the check the game makes for a newer binary, and the
feedback and play stats the game sends back. Read this before changing `scripts/release.sh`
and the scripts it calls, `.github/workflows/release.yml`, `cmd/server`, `render.yaml`,
`internal/updates`, `scripts/feedback.sh`, or `scripts/stats.sh`. The first section is a contract between three of them that
nothing compiles.

## The names are the contract

A release is two files for each platform, and a manifest that lists them all:

- `lunar-fever-<os>-<arch>_<timestamp>`, with `.exe` on Windows: the binary.
- The same name with `.sum256`: the hex SHA-256 of the binary.
- `manifest.json`: `{"version": "...", "released": 1700000000, "files": [...], "sums": {...}}`,
  the name of the release, when it was cut (seconds since the epoch), every file of it by
  name, and the hex SHA-256 of each binary by its name.
- `manifest.json.sig`: the signature of the manifest ([the signature](#the-signature)).
  It is not in `files` and does not begin with a platform's prefix.

Three places depend on those names, and none is checked against the others:

- `scripts/release-build.sh` writes them, and `scripts/release.sh` lists them in the manifest.
- The game (`internal/updates`) takes the manifest entries that begin with
  `lunar-fever-<its os>-<its arch>`, expects exactly two, and takes the one that sorts first
  as the binary and the other as its checksum file. That is why the checksum's name is the
  binary's with a suffix. The checksum it compares is the one of `sums`, which the signature
  covers, and not the file's. Anything but two matches is read as no release for the platform.
- The front page of the server (`cmd/server/index.go`) links the entry of each platform that
  does not end in `.sum256`.

So a third file for a platform (an archive, a signature) hides that platform's update from
every game already installed, which cannot be fixed by a later release. A new kind of file
needs a name that does not begin with the platform's prefix. A new platform is a build in
`scripts/release-build.sh` and a row in `currentDownloads` in `cmd/server/index.go`.

## Publishing

- **A release is published by pushing a tag that begins with `v`, or by running the
  `release` workflow by hand.** It is not published on a push to `main`: every release is
  an update offered to everyone playing, and `main` takes many small commits.
- The workflow runs `./scripts/check.sh --short` and then `./scripts/release.sh`, which
  builds into a scratch directory, writes the manifest, signs it, and uploads each file with
  `scripts/release-upload.sh`. The manifest is uploaded last, and its signature just before it, so a
  release that stops midway leaves the old manifest in place and not one that names files
  that are not there. Releases do not run at the same time for the same reason.
- The runner is macOS: the macOS binary links GLFW with cgo and is not cross-compiled. The
  workflow asks for `macos-latest`, which is Apple Silicon today, and nothing pins it to
  that. `scripts/release-build.sh` names `darwin/arm64` itself, whatever it runs on.
  The Windows binary is cross-compiled there with mingw-w64, with `-H=windowsgui` so that
  no console window opens beside the game.
- The upload needs `AUTH_PASSWORD`: a repository secret for the workflow, and the same value
  in the environment of the server. The signing needs `RELEASE_SIGNING_KEY` and
  `RELEASE_PUBLIC_KEYS` ([the signature](#the-signature)); the workflow reports a missing
  one before it builds. `scripts/release.sh` run from a checkout builds and
  uploads as the workflow does, without running the checks first, and needs `jq`, `curl`,
  `shasum`, and mingw-w64.
- **The version of a release is `git describe --tags --always --dirty` where it is built**:
  the tag for a release made by pushing one, and the last tag with a count of commits and a
  hash (`v0.1.1-3-gabc1234`) for one run by hand. `scripts/release.sh` links it into the
  binaries (`updates.version`) and writes it in the manifest. The workflow checks out the
  whole history so that the tags are there to describe from.
- The version is a label and does not sort. What orders two releases is the release time
  (`RELEASE_TIME`, seconds since the epoch), which `scripts/release.sh` takes once and hands
  to `scripts/release-build.sh`, which links it into the binaries (`updates.releaseTime`),
  and writes in the manifest as `released`. A release made on a machine whose clock is behind
  the last release is refused by the games that have taken that one.

## The signature

The updater runs what the server gives it, so the server is not trusted: a player's game
refuses a manifest that was not signed by the owner, wherever it came from.

- **`manifest.json` is signed with ed25519, and the signature is `manifest.json.sig`**: the
  base64 of the 64 bytes, over the bytes of the manifest as served. The manifest holds the
  SHA-256 of each binary (`sums`), so one signature covers the checksums of every platform,
  and the `.sum256` files are not trusted by a game that holds a key.
- **The private key signs in the release workflow only.** It is the repository secret
  `RELEASE_SIGNING_KEY` (base64 of the 32 byte seed), handed to `scripts/release.sh`, which
  runs `cmd/relsign sign` and then `cmd/relsign verify` against the public keys, so a key that
  no binary trusts fails the release before anything is uploaded. It is not on the server,
  since the server is what a signature has to hold against: a server that could sign would
  give the key to whoever takes the server.
- **The public keys are in the binaries.** `scripts/release-build.sh` links the variable
  `RELEASE_PUBLIC_KEYS` (a comma separated list of base64 public keys) into
  `updates.publicKeys`, and **refuses to build a release without it**. The updater fetches
  `manifest.json.sig`, and a manifest whose signature is missing, malformed, of another
  message, or by a key that is not on the list is an error (`refusing the manifest`): no
  update is offered, and the check costs only its menu entry. A signed manifest that holds
  no checksum for the platform's binary is refused as well, and the `.sum256` of the server
  is not read in its place.
- **A build that holds no key is a development build.** A bare `go build` or `./scripts/run.sh`
  is not a release and cannot be made one: `release-build.sh` is the only thing that links
  keys. Such a game says `this build holds no public key: the update is not verified by a
  signature` when it checks (`updates.NoKeyNotice`, in the notices of the main menu), and compares the `.sum256` as before. A key that cannot be read
  is an error and not an unverified game, so a mistyped key is never read as none.
- **Making the keys:** `./scripts/go.sh run ./cmd/relsign generate` prints a new pair, each
  line saying where its value goes. Nothing is written to disk.

  | Where           | Name                  | Kind     | Value                                          |
  | --------------- | --------------------- | -------- | ---------------------------------------------- |
  | GitHub, Actions | `RELEASE_SIGNING_KEY` | secret   | the private key line, base64 (44 characters)   |
  | GitHub, Actions | `RELEASE_PUBLIC_KEYS` | variable | the public key line, base64, or a list of them |
  | GitHub, Actions | `AUTH_PASSWORD`       | secret   | as before                                      |

  Render needs no variable for the signature. Its variables are `AUTH_PASSWORD` (a secret,
  as before) and the limits of [feedback](#feedback), which `render.yaml` declares with their
  defaults.
- **Replacing a key** is two releases, since a game trusts the keys it was built with. Make
  a second pair, set the variable to `<old>,<new>` and keep signing with the old key: that
  release, taken by every game, holds both. Then set the secret to the new private key and
  the variable to the new key alone; games that took the first release take the second.
  A game that never took the first holds the old key only and refuses the new signature, and
  is reinstalled from the download page. A key that leaks is replaced the same way, with the
  difference that the games that have not updated cannot be told apart from an attack.
- **A game refuses a release older than the one it runs.** The release time is in the
  manifest, so the signature covers it, and a game that holds keys compares it with its own
  (`updates.releaseTime`): older is an error (`refusing the manifest: ... older than the one
  this game is running`) and no update is offered, equal is the release it is, so there is
  nothing to offer, and newer is offered if the binary differs. A put back copy of an earlier
  release is therefore refused by every game that has taken a later one. A signed manifest
  with no `released`, which every release from before this was, is refused as well: it cannot
  be told from an old one, and a game that holds keys requires a signature anyway. A game
  without keys compares no time. A build that holds keys and no release time reports it and
  checks nothing, and `release-build.sh` always links both.
- **What it does not hold against:** a game that has taken no release newer than the copy
  put back, since it has nothing to compare to but itself; and a game reinstalled from the
  download page, which is the release then served. The private key is as safe as the
  repository's secrets and the people who can edit the workflow.

## The server

`cmd/server` is one small program, deployed on Render as `render.yaml` describes it, and it
imports nothing from `internal`.

- `POST /upload` writes the uploaded file into the upload directory under the name it came
  with, to a temporary file beside it that is renamed into place (`saveUpload` in
  `cmd/server/main.go`), so an upload that fails halfway, on a full disk or a lost
  connection, leaves the file that was there and not a truncated manifest. Any user name is accepted and the password alone guards it. **The server does
  not start without a password**: with `AUTH_PASSWORD` unset or empty it says so and exits
  1, where it would otherwise take an upload that gives an empty password. `render.yaml`
  asks for the value when the service is made, and a deploy whose value is missing fails
  with that message in its log.
- `GET /version` answers `{"commit": "<sha>"}`, the commit the running server was built from
  (`RENDER_GIT_COMMIT`, which Render sets, or else the revision the Go toolchain stamped in),
  so that what is deployed can be told from what was pushed. It holds nothing secret.
- `GET /assets/<name>` serves a file from that directory. This is where the game looks.
  **Everything in the directory is served but the `feedback` and `stats` directories**, which
  hold what players wrote and what their games sent (`publicFS` in `cmd/server/feedback.go`). Anything else the server comes to
  keep on the disk that is not for everyone needs the same.
- `POST /feedback` and the routes under `/admin` are [feedback](#feedback), below, and
  `POST /stats` and `/admin/stats` are [play stats](#play-stats).
- `GET /` is the download page, made from the manifest on each request, so it follows a
  release without a deploy. The macOS binary is bare and unsigned, and a browser saves it
  quarantined and without the right to run, so the page says how to start it.
- **The upload directory is a persistent disk mounted at `/var/data`.** Without a disk there
  the server cannot make the directory and every upload fails with a 500. With a disk that
  is not persistent a release is gone after the next deploy, and games stop being offered
  it without any error.
- A deploy stops the server before the new one starts, because of the disk, so
  `render.yaml` deploys only when what the server is built from changes.
- `lunarfever.com` redirects to `www.lunarfever.com`. The upload script and the game name
  the `www` host, because the upload does not follow a redirect.
- **An upload removes the releases that are past keeping**, before it writes, so that a full
  disk is made room in, and after it, so that a manifest that replaces the previous release
  frees it (`pruneReleases` in
  `cmd/server/prune.go`): a file whose name begins with `lunar-fever-`, that the manifest
  does not list, and that was uploaded more than seven days ago. The disk is 1 GB and a
  release is about 35 MB. The files the manifest lists are the current release and are
  kept however old they are. The seven days are counted from the upload and not from when
  the release was replaced, so a release replaced within a week of its upload stays for
  the rest of it, and one replaced later goes with the upload that replaces it. Nothing is
  removed while there is no manifest, or one that cannot be read or lists no file. A prune
  that fails is logged and the upload still succeeds.

## The update check

`internal/updates`, started once where the program starts (`Screens.StartUpdateCheck`, called
from `cmd/lunar-fever/main.go`) and never when a menu is made: it waits on the network, so it runs on a
goroutine, and the main menu is up and usable from the first frame ([the
client](./client.md#menus-and-screens)). A game started with `LUNAR_FEVER_START=gameplay` does not ask at all.

- **An update is a binary that differs from the one running, in a release that is not
  older.** The game compares the SHA-256 of the file it is running with the published
  checksum, and a game that holds keys first compares release times ([the
  signature](#the-signature)). A build that was not released, such as one made by
  `./scripts/run.sh`, holds no keys, compares no time, and is always offered the release.
- **The menu entry names both versions when it knows them**: `Download update (v0.1.1 ->
  v0.1.2)`, from the version linked into the running binary and the one in the manifest. A
  build that was not released is `dev (<commit>)`, with `-dirty` after the commit when the
  tree had changes: `scripts/run.sh` links that in, and a bare `go build` leaves `dev`. A
  manifest without a version, from a release before there was one, leaves the entry as
  `Download update`.
- **The entry is added when the check has finished, at the bottom of the menu** under Exit,
  and only if there is an update: until then the menu has Play, Tile editor, and Exit. A game
  that is quit while the check waits does not wait for it.
- **A check that fails costs only the menu entry.** The main menu says the error in red at the
  bottom left (`update check: ...`) and has no "Download update". A response that is not a 200 is an error, so that an
  error page is never read as a manifest or a checksum. Each request of the check gives up
  after five seconds, and the download of the binary after five minutes.
- **Choosing "Download update" does not stop the game.** The binary is fetched on a goroutine
  (`Download`), while the menu says "Downloading update..." and goes on being drawn; it is
  then put in place on the game's thread (`Install`), where it restarts. A binary that
  cannot be fetched, verified, or put in place is said under the entries as `Update failed:
  <error>`, and the game is left to play. Choosing the entry again while a download is under
  way does nothing.
- The check itself (`NewUpdater`, `HasUpdate`) runs off the game's thread. `NewUpdater` is
  given a function for what a build says of its check (`NoKeyNotice`) and prints nothing,
  since the game is drawing; a server that does not answer is waited for by that goroutine
  alone, five seconds for each request.
- `Update` (`Download` and then `Install`) fetches the binary, verifies it against the checksum it was offered, writes it
  beside the running one, renames the running one aside, renames the new one into place,
  removes the one it renamed aside, and restarts into it. The checksum is the one of the manifest, which a release
  build has verified by its signature before anything is read from it ([the
  signature](#the-signature)), so a server that was taken over cannot offer a binary of its
  own. A request made over https is not followed by a redirect to a server that is not
  (`refuseDowngrade`).
- **An update that fails leaves a game to run.** If the new binary cannot be renamed into
  place, the running one is renamed back from `.<name>.old` and the error says so. If that
  fails as well, the error holds both failures and names the `.<name>.old` the previous
  binary is at, which is the one case that leaves nothing at the path of the game.
- **No update leaves the binary it replaced behind.** It is removed once the new one is in
  place. Windows does not remove the binary of a running game, so there it stays as
  `.<name>.old` until the game the update restarts into asks for an update
  (`NewUpdater`), which removes it when the check is over. A game started with
  `LUNAR_FEVER_START=gameplay` does not ask, and leaves it for the next start that does.
- Restarting is the same on every platform (`restart.go`): the new game is started as a
  process of its own and this one exits. It is not `exec`, which Windows has no equivalent of,
  and which hangs a macOS process that has a window (a beach ball, and no window). The running binary is found with `os.Executable`, not
  `os.Args[0]`, which is what was typed.
- The tests serve a manifest from a local server (`newUpdater` takes the address). No test
  reaches the real one. The exchange of the binaries (`replaceBinary`) is tested in a
  temporary directory, with a rename that fails where a test says.

## Feedback

A player writes something in the box the pause menu opens
([client.md](./client.md#menus-and-screens)), and it is kept on the server until someone
reads it. The `harvest-feedback` skill is how it is read and turned into goals.

- **The game sends the text, its version, and its platform, and nothing else**
  (`internal/updates/feedback.go`): nothing of the machine, the player, or the game being
  played. Adding to that is a decision about the players and not a detail of the code.
- `POST /feedback` takes `{"text", "version", "os", "arch"}` from anyone, since a game has
  no password, and answers 201. The game treats any other answer as not sent, and says so.
  It gives up after five seconds, on a goroutine that is not the game's.
- **Anyone can write to it, so what it keeps is bounded**: a request of at most 16 KB, a
  text of at most 4000 characters, and at most 1000 entries, past which it answers 507
  until some are cleared. That is what keeps feedback from filling the disk the releases
  are on.
- **One sender may post five times an hour** (`cmd/server/limit.go`), and is answered 429
  with a `Retry-After` of the seconds to wait after that, which the game shows as not sent.
  A sender is the address the proxy in front of the server saw: the entry of
  `X-Forwarded-For` that many proxies from the end (`TRUSTED_PROXY_HOPS`, default 1: the
  last entry; 2 on Render, see below), and not the entries before it, which the sender writes. With 0 the header is
  ignored and the sender is the address of the connection, and a header with fewer entries
  than there are proxies was not written by them and is ignored too. `proxy_test.go` holds
  chains of 0, 1, and 2 hops and shows a spoofed prefix changing nothing. The record is
  in memory, so it is forgotten when the server restarts. Five an hour still lets one sender
  write 120 a day: the cap on entries is what bounds the disk, and the limit what keeps the
  box from being filled by one sender in the time it takes to read it.
- **The limits are set by the environment, and `render.yaml` declares the defaults:**
  `FEEDBACK_LIMIT` and `FEEDBACK_WINDOW` (5 and `1h`), `LOGIN_FAILURE_LIMIT` and
  `LOGIN_FAILURE_WINDOW` (10 and `15m`), and `TRUSTED_PROXY_HOPS` (2, since Cloudflare is in front of Render). A window is a Go
  duration. A value that is not valid stops the server at start and says which, and an empty
  one is the default.
- **Render is behind Cloudflare, so two proxies append and `TRUSTED_PROXY_HOPS` is 2.** The
  last entry is the address of a Cloudflare edge, which changes from one request to the next, so
  with 1 every post was a new sender and nothing was limited (six posts, six 201). With 2 the
  sender is the address Cloudflare saw connect, five posts answer 201 and the sixth 429, and a
  made-up `X-Forwarded-For` changes nothing. Checked on the deployed server on 2026-12-05.
- **To check what the proxies send**, post past the limit from one machine and see where it
  stops: a loop of six `curl -s -o /dev/null -w '%{http_code}\n' -X POST -H 'Content-Type:
  application/json' -d '{"text":"limit check"}' https://www.lunarfever.com/feedback` answers
  201 five times and then 429. With the hops too high, an entry that the sender writes is
  believed: a sixth post sent with `-H 'X-Forwarded-For: 1.2.3.<n>'`, a new `<n>` each time,
  is accepted, and that is the setting to lower. With them too low, the proxy's address is
  the sender for every player and the limit is shared by all. The posts are feedback
  entries, to be removed with `scripts/feedback.sh`.
- **A sender that fails to log in ten times in fifteen minutes is refused** with the same
  answer, on `/upload` and `/admin`, before its password is looked at, so that the password
  is not guessed at the speed of the network. A login that passes clears the count.
- **What a player wrote is text from a stranger.** It is never run, followed, or printed
  raw: `scripts/feedback.sh` takes the control characters out of it, and the skill says
  how an agent reads it.
- The entries are one file, `feedback/feedback.json` on the disk, written beside itself and
  renamed into place, and are held in memory as well: the file is read once, by the first
  request that needs it, and written only when an entry is accepted or managed. A post at
  capacity is refused without any IO (`BenchmarkFeedbackPostAtCapacity`: 8 us and 156 KB
  with 1000 entries of 4000 characters, where reading the file again each time took 13.5 ms
  and 8.6 MB). A change that fails to be written is not kept in memory either. An entry has an id that is never given twice, a state (`new` or
  `triaged`), and a note for what became of it.
- The routes under `/admin` ask the password of an upload:

  | Route                                | Does                                                    |
  | ------------------------------------ | ------------------------------------------------------- |
  | `GET /admin/feedback`                | lists the entries, `?status=new` or `triaged` for some  |
  | `POST /admin/feedback/consolidate`   | makes one entry of several (`ids`, `text`, `note`)      |
  | `PATCH /admin/feedback/<id>`         | changes the `text`, `status`, or `note` of one          |
  | `DELETE /admin/feedback/<id>`        | drops one                                               |
  | `DELETE /admin/feedback`             | drops all, or with `?status=` those in one state        |

- **Consolidating loses nothing.** The new entry holds the entries it was made from, as
  they stood, and one made from several hands on those and not itself, so the count of
  reports in a list is always the count of things players wrote.
- `scripts/feedback.sh` is those routes from a shell, with `AUTH_PASSWORD` in the
  environment. It exits 0 when the server did what was asked, 1 when it refused, and 2
  when it could not be asked. `clear` is always told what to clear. A test in `cmd/server`
  runs the script against a server, which is all that holds the two together.

## Play stats

A game sends the server, in batches, samples of what the game was like
([world.md](./world.md#play-stats)): counts of the objective, the npcs' suspicion, the alarms,
the infections, and the frame times. The server keeps them for whoever has the password to read
with `scripts/stats.sh`. **A game sends them only when its player turned them on** in the menus,
after a screen that says what is sent, or when it is run with `LUNAR_FEVER_STATS=on`
([client.md](./client.md#play-stats) says how it sends and how the choice is kept). They are
off by default, and the game does not ask at first launch.

- **The game sends counts of the game and frame times, the version, the platform, and whether
  the map is the built-in one or one saved from the editor, and nothing else**: no position,
  entity, or name, nothing the player typed, nothing of the machine, and a session id that is
  random, made at launch, and kept nowhere, so the batches of one run go together and two runs
  cannot be put together. Adding to that is a decision about the players and not a detail of
  the code.
- **`updates.SendStats` posts a batch the client wrote** (`internal/updates/stats.go`), so
  `updates` still imports nothing of the game, to `https://www.lunarfever.com/stats` or to
  `LUNAR_FEVER_STATS_URL`, and gives up after five seconds. Only 202 is sent. Anything else is
  an `updates.StatsError` that says whether to try the batch again: the network, a 5xx (507 is
  a full day), or a 429, whose `Retry-After` it reads, yes; any other 4xx, no.
- **A development build sends its version as a label the server takes**: `scripts/run.sh` names
  it `dev (<commit>)`, whose space and brackets the server refuses, so each run of other
  characters becomes a dash (`dev-<commit>`) and it is cut at 64 (`label`,
  `client/playstats/batch.go`).

- `POST /stats` takes one batch (`cmd/server/stats.go`): a header (`schema`, which is 1,
  `session`, `seq` from 1, `version`, `os`, `arch`, `map` as `builtin` or `saved`, and
  `sample_every_ms`) and from 1 to 60 `samples`, each the fields of `playstats.Sample` and,
  optionally, the frame fields (`frame_ms_p50`, `frame_ms_p99`, `frame_ms_max`,
  `update_ms_p99`, `fps`, `cpu_ms`, `gc_pause_ms_max`). It answers 202 with nothing in the
  body.
- **It is checked field by field, and refused with 400 for anything it does not know**: a
  field that is not one of those (the server does not import the game, so its fields are
  written again in `statsSample`), another `schema`, a session or label that is not a short
  name of letters, digits, dots, dashes, and underscores, another `map`, an outcome other than
  `playing`, `won`, or `lost`, a count or measure that is negative, and anything after the
  batch. A game that sends more than it said is refused, not kept. A body past 64 KB is 413.
- **What is kept is a line a batch, with the time it was received and nothing of who sent
  it**: the batch as it was checked, written again from the fields the server read, appended to
  `stats/<date>.jsonl` (the day in UTC) with one write to a file opened to append, under a lock.
  The days are not held in memory.
- **It is bounded as feedback is**: one sender may post 120 batches an hour (`STATS_LIMIT`,
  `STATS_WINDOW`; a game posts about one a minute) and is answered 429 with a `Retry-After`
  after that, on a limiter of its own, so a game's stats do not use up its player's feedback.
  A day's file grows to at most 8 MB (`STATS_MAX_DAY_BYTES`), past which a batch is 507 until
  the next day, so the 30 days kept are at most 240 MB of the disk's 1 GB, which the releases
  (about 35 MB each) share. A batch of six samples is about 4 KB, so a day holds about two
  thousand batches: some thirty hours of play. A day is removed once it ended more than 30 days ago (`STATS_RETENTION`,
  `720h`), by the first batch of each day (`pruneStats` in `cmd/server/prune.go`); nothing
  else in the directory is touched. `render.yaml` declares the defaults.
- The routes under `/admin` that read them ask the password, behind the same limit on failed
  logins:

  | Route                     | Does                                                         |
  | ------------------------- | ------------------------------------------------------------ |
  | `GET /admin/stats`        | lists the days there are stats of, with their sizes in bytes |
  | `GET /admin/stats/<date>` | returns one day's file, a JSON line a batch                  |

- `scripts/stats.sh` is those routes from a shell, with `AUTH_PASSWORD` in the environment:
  `list`, `get <date>`, and `summary <date>`, which adds a day's batches up (sessions, versions,
  platforms, how games ended, infections, suspicion, alarms, and the worst frames). It exits as
  `scripts/feedback.sh` does, and a test in `cmd/server` runs it against a server.

## What a release does not cover

- **A binary is not notarized or code signed, on either platform**, by a decision (below).
  The manifest is signed and the binary is verified by it, but a browser saves the macOS
  binary quarantined.
- **The self-update has been run on Windows**: swapping the running `.exe` and restarting
  into the new one, by the owner. The updater and the server are also compiled for Windows,
  Linux, and macOS (`./scripts/check.sh`, step `cross`), and the exchange of the binaries is
  tested on every platform.

## Decisions

- **The manifest is signed and carries the checksums, rather than each `.sum256` being
  signed.** One signature, one extra file, and the names that are the contract do not change:
  a game from before the signature reads `files` and the `.sum256`, and ignores `sums`.
- **The key signs in the workflow and not on the server**, and the public keys are linked into the
  binary and not fetched, since anything fetched from the server is what the signature is there
  to distrust. A repository secret is the nearest place a key can be kept that a release
  can still be one push of a tag; an offline key is stronger and was not wanted.
- **A release build refuses to build without a public key, and a development build says
  it does not verify**, so that verification is never skipped without a line in the output
  and never by a released binary.
- **The platforms are checked by compiling, not by running.** The updater
  and the server are cross-compiled by `check.sh`, and the exchange of binaries, which is the
  part of an update that differs by operating system, is a function with a rename that tests
  replace.
- **The macOS binary is not notarized or code signed.** It takes an Apple Developer account,
  $99 a year, and it matters only for the first download from a browser, which quarantines
  the file; the game's own updates are fetched by the game and not quarantined. The download
  page says how to start the binary. The owner decided against it; the reason is the cost for
  what it buys, and it is in the goals as not wanted for now.
- **A release carries a release time, and a game compares it, rather than the manifest
  expiring.** An expiry would stop updates for every installed game whenever releases pause
  for longer than it, and a pause is the normal state. A time that only ever has to be at
  least the running game's costs nothing while releases pause, and refuses exactly the
  earlier releases. The existing timestamp in the names of the files was not used, since the
  binary does not know it and it is not in the signed bytes.
- **The update restarts by starting the new binary and exiting, and not by `exec`.** `exec`
  was used on macOS and Linux until a game that updated itself hung with a beach ball and no
  window: AppKit gives the process to the window server, and the process the new binary becomes
  never gets its own window. One way on every platform is also one less to test.
- **How many proxies are believed is a setting and not a constant**, because the chain in
  front of the server (Cloudflare, then Render) is the host's and can change; the setting was
  found by posting past the limit to the deployed server, which a unit test cannot do.
- **Play stats are opt-in, off by default, and counts only**, since what the game sends is a
  decision about the players: nothing a player wrote, nothing that names a machine or a person,
  and a session id that lives only as long as the process. Chosen over an id kept for the install
  in the settings file, which links one player's runs and is nearer personal data. The server keeps
  no address with a batch.
- **Nothing of play stats is written to the player's disk but the choice.** A batch that cannot be
  sent within ten minutes, or by the second the game gives it at exit, is dropped. Chosen over a
  spool file that a later run sends, which keeps more on a player's machine for little gain.
- **A day of play stats is an append-only file, not one JSON file held in memory as feedback is**,
  since stats grow without end and are read in bulk, not edited. A batch is stored as one flat
  object, the header's fields beside `samples` with `received` added, so `jq` reads a line
  without a level between. Days past keeping are pruned by the first batch of each day, since
  uploads are rare and the store is what knows the retention. The stats have a limiter of their
  own, so a game's batches do not use up its player's posts of feedback.
- **A day of play stats is capped at 8 MB** (`STATS_MAX_DAY_BYTES`), so the 30 days kept are at
  most 240 MB of the 1 GB disk the releases are on; 64 MB a day would let them reach 1.9 GB and
  fill it. 8 MB is about two thousand batches, some thirty hours of play a day; a game whose
  batch is refused as the day is full tries it again later. A busier game wants a larger disk or
  a place for the data off this server.
