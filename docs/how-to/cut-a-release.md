# How to cut a release

**Kind:** how-to guide

This guide shows you how to publish a build of the game to everyone playing. Every release is
an update offered to every installed game, so it is cut on purpose and never on a push to
`main`. Why the names of the files and the steps are as they are is in
[releases](../explanation/releases.md).

1. **Make sure `main` passes.** `./scripts/check.sh --short` must exit 0; the workflow runs
   it too.
2. **Tag the commit** with a name that begins with `v` (for example `v0.1.2`) and push the tag.
   That starts the `release` workflow (`.github/workflows/release.yml`). To release a commit
   that is not tagged, run the workflow by hand instead; its version will be the last tag with
   a count of commits and a hash.
3. **Check that the workflow finishes.** It builds the macOS and Windows binaries, writes
   `manifest.json`, signs it, and uploads every file with the manifest last. The repository
   must hold the secrets `AUTH_PASSWORD` and `RELEASE_SIGNING_KEY` and the variable
   `RELEASE_PUBLIC_KEYS`, or the workflow reports the missing one before it builds
   ([the signature](../explanation/releases.md#the-signature) says how to make them).
4. **If you must release from your machine,** run `AUTH_PASSWORD=... RELEASE_SIGNING_KEY=...
   RELEASE_PUBLIC_KEYS=... ./scripts/release.sh`. It needs `jq`, `curl`, `shasum`, and
   mingw-w64, builds as the workflow does, and does not run the checks first. Games refuse
   a release cut at an earlier time than the one they run, so do not release from a machine
   whose clock is behind.
5. **If you add a platform or a kind of file,** read [the names are the contract](../explanation/releases.md#the-names-are-the-contract)
   first: a third file that begins with a platform's prefix hides that platform's update
   from every installed game.
6. **Confirm it:** the front page of the release server links the new binaries, and the game's
   main menu offers the update.

Reading the feedback players sent is the `harvest-feedback` skill, with
`./scripts/feedback.sh` ([scripts and commands](../reference/scripts-and-commands.md)).
