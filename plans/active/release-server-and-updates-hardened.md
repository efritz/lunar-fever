# The release server and the update path fail safe, and the feedback box cannot be filled by one sender

For: the items under "Releases and updates" in [debt.md](../debt.md#releases-and-updates),
which the owner asked on 2026-12-05 to have gathered into a plan. They are known gaps in
what is built, not a feature. Everything the page lists is here, but the terminal that is
left in raw mode, which the console plan has since removed (there is no raw mode).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A full disk, a crash, or one noisy sender cannot take the release server or the feedback box
down, and a player's update cannot be redirected or replaced by someone who is not the owner.
Each is shown by a test that fails on the code as it is: an upload that fails halfway leaves
the manifest that was there, 1000 posts from one sender fill no more than that sender's share,
and a manifest with a bad signature is refused by the updater.

## Context

Written on 2026-12-05 from the debt page and [releases.md](../../docs/explanation/releases.md).
Read the code again before starting. Not all of it is equally wanted: the milestones are in
the order of what a failure costs, and the last are decisions for the owner before they are
work.

- **The server** is `cmd/server` (`main.go` for the upload and the files it serves,
  `feedback.go` for the feedback store and its routes, `prune.go` for the removal of old
  releases), deployed from `render.yaml`. It is one process with a disk.
- **The updater** is `internal/updates` (`update.go`, `restart_unix.go`, `restart_windows.go`),
  and the game asks it from the main menu (`internal/game/client/menu/menu_main.go`) and
  `cmd/lunar-fever/main.go`.
- **Releases** are built by `scripts/release-build.sh` and uploaded by `scripts/release.sh`.
- **Known gaps, as the debt page says them:**
  - nothing is signed or notarized on either platform, a browser saves the macOS binary
    quarantined, the manifest and `.sum256` are not signed (ed25519 would do), the update
    follows redirects that are not https, and failed `/upload` logins are not rate limited;
  - the Windows binary and its update have been built and never run on Windows;
  - there is no build for Intel Macs or for Linux;
  - nothing limits how often one sender writes feedback, so one sender can fill the 1000
    entries the server keeps, and feedback is then refused until some are cleared;
  - every `POST /feedback` reads, parses, and rewrites the whole of `feedback.json`, even to
    refuse one at capacity: about 76 ms and 59 MB a request near full;
  - a release upload truncates the final file with `os.Create`, ignores the error of `Close`,
    and prunes only after a successful copy, so a full disk blocks every upload and a
    partial write leaves a truncated `manifest.json`, which breaks `GET /`, the health check;
  - the update check runs on the render thread, and an error panics where it could go to
    `Context.Fail`.

## Plan of work

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so the commit that finishes a
milestone also changes every page of `docs` that the milestone makes untrue, and a page is not left to say what the code no
longer does until the end. What a page says of work that is not built yet is nothing: it is written when the work lands.

1. **An upload cannot leave a broken file.** In `upload` (`cmd/server/main.go`): prune first,
   write to a temp file in the same directory, check the error of `Close`, and rename over the
   final file, as the feedback store and `savedmap.Write` already do. A test that makes the
   write fail (a full or read-only directory, a reader that errors) and checks the manifest
   that was there is still served.
2. **Feedback is kept in memory and written when it changes.** The server is one process, so
   the store keeps the entries, refuses at capacity without any IO, and writes only when an
   entry is accepted or managed, by the temp file and rename it has. Benchmark a post near full
   before and after, and keep the numbers (76 ms and 59 MB today).
3. **One sender cannot fill the box.** Decide the limit (a count in a window for each sender,
   and what a sender is: the address the request came from, as far as the host's proxy
   says), refuse past it, and say in the answer how long to wait. Tests with a fake clock.
   Rate limit the failed `/upload` logins the same way.
4. **The updater asks for its work on a thread that may wait, and fails into the game's own
   error.** Move the check off the render thread, and send an error to `Context.Fail` or into
   the menu's text, where it now panics. A test with an updater that fails.
5. **The update is verified.** The manifest and the checksum files are signed with ed25519:
   the release script signs, the updater holds the public key and refuses what does not
   verify, and a redirect that is not https is refused. This is the one milestone that
   changes what a release is, so the owner decides on the key and on where the private half
   lives before it starts (see the decisions).
6. **Platforms, as the owner wants them.** Run the Windows build and its update on Windows,
   once, and write what happened. An Intel Mac or Linux build is a line in
   `scripts/release-build.sh` and a row of the manifest, if wanted. Signing and notarizing the
   macOS binary needs an Apple account: it is a decision, not a task here.
7. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and search `docs`, the skills,
   `AGENTS.md`, and the comments of the code for what this work touched (a name, a path, a command, a number), and make each say
   what is now true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold paths, links, and the
   references pages; the rest is read.

## Validation

- Each milestone's test, which fails on the code as it is. `./scripts/check.sh`.
- Run the server locally (`cmd/server` with an `AUTH_PASSWORD`), upload a release by
  `scripts/release-upload.sh` into a directory that is then made read-only, and see the old
  release still served and the error reported.
- What must not change: the manifest and the names of the files that a release is
  ([releases.md](../../docs/explanation/releases.md#the-names-are-the-contract)), and a game
  with no update to take.

## Progress

- [x] 2026-12-05: An upload cannot leave a broken file.
- [x] 2026-12-05: Feedback is kept in memory and written when it changes.
- [x] 2026-12-05: One sender cannot fill the box.
- [x] 2026-12-05: The updater asks off the render thread and fails into the game's own error.
- [ ] The update is verified. Done 2026-12-05: a redirect that is not https is refused. Waits on the owner: the signature (see the questions).
- [ ] Platforms, as the owner wants them.
- [ ] Documentation: every page of docs that the work touches says what is now true. Read 2026-12-05 for the milestones that are done (`releases.md`, `debt.md`); the last pass waits on milestones 5 and 6.

## Decisions

- 2026-12-05: The raw-mode terminal item is not here: the console plan removes the raw mode, so
  there is nothing to restore.
- Open, for the owner before milestone 5: where the signing key lives (a repository secret
  beside the upload password is the nearest thing there is), and whether macOS signing and
  notarization is wanted at all before there are players to be warned by it.

## Discoveries

- 2026-12-05: Pruning only before the write would break the rule that the manifest upload
  prunes by the new manifest (`TestUploadPrunesReleasesPastKeeping`), so `saveUpload` prunes
  before the write, to make room, and after it.
- 2026-12-05: The 76 ms and 59 MB of the debt page did not reproduce here: a refused post
  into 1000 entries of 4000 characters took 13.5 ms and 8.6 MB before the store kept the
  entries in memory, and 8 us and 156 KB (the copy `change` makes so that a failed write
  leaves the entries alone) after. `BenchmarkFeedbackPostAtCapacity` holds the number.

- 2026-12-05: The plan was wrong about where the work waits. The check runs once, before the
  first frame (`cmd/lunar-fever/main.go`), where it costs at most two 5 second requests and
  nothing stalls a frame. What ran on the render thread, and panicked, was choosing "Download
  update": up to 5 minutes of download, then `panic(err)`. That is what moved (`Download` on a
  goroutine, `Install` on the game's thread, `updateInstall` in `menu_main.go`), and the
  error goes into the menu's text and not `Context.Fail`, since a failed update leaves a
  game that is fine to play. The start-up check was left where it is: moving it would need
  the entry to appear in a menu that is already up, for a wait that is bounded.

## Open questions for the owner

- **Platforms (milestone 6).** Nothing is done, since all of it needs the owner or a machine
  this plan does not have. (1) The Windows binary and its update need one run on Windows: the
  update restarts by starting the new binary and exiting, and the old one is removed by the
  game it restarts into; say if a Windows machine is at hand and what to record. (2) An Intel
  Mac or Linux build is a `GOOS/GOARCH` line in `scripts/release-build.sh`, a row of
  `currentDownloads` in `cmd/server/index.go`, and a runner that links GLFW with cgo for it
  (neither cross-compiles from the Apple silicon runner as the Windows one does): is either
  wanted, given that no player has asked? (3) Signing and notarizing the macOS binary needs an
  Apple Developer account: is it wanted before there are players to be warned by it?

- **The signature (milestone 5).** Nothing of it is built, since it changes what a release is
  and the key is the owner's. To decide: (1) where the private ed25519 key lives: a
  repository secret beside `AUTH_PASSWORD` that `release.yml` hands to `scripts/release.sh`
  (nearest, and anyone who can edit the workflow can sign), or a key kept offline that signs
  by hand (stronger, and a release is no longer one push of a tag); (2) what is signed: the
  manifest alone, if it carries the SHA-256 of each file (then the `.sum256` files are not
  trusted at all), or the manifest and each `.sum256`; the first is smaller and does not touch
  the names that are the contract; (3) the file name, which must not begin with a platform's
  prefix (`manifest.json.sig`); (4) how a key is replaced once games hold the public half: a
  second key in the binary and a release signed by the first that adds it, or never. Also
  whether to do it before there are players to protect. The tooling is the Go standard
  library (`crypto/ed25519`), and the signing is a small command under `dev/` or `cmd/`.

- **Who is a sender behind Render?** The limit counts the last entry of `X-Forwarded-For`
  (`trustedProxyHops = 1` in `cmd/server/limit.go`). That is right if Render's proxy is the
  only hop that appends. If the host puts another proxy in front (a CDN), the last entry
  is that proxy for every player and the five an hour is shared by all of them. This cannot
  be learned without a request to the deployed server, which this plan does not make: check
  the header Render sends, and set the constant to the number of hops that append.
- **Are five posts an hour and ten failed logins in fifteen minutes the numbers wanted?**
  They are constants in `cmd/server/limit.go`.

## Where it went in docs

- [ ] `docs/explanation/releases.md`: the upload, the store, the limit, the check, the
      signature, and what a release still does not cover.
- [ ] `docs/explanation/profiling.md`: the numbers of a post near full, if it is cited there.
