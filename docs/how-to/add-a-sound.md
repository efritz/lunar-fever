# How to add a sound

**Kind:** how-to guide

This guide shows you how to add a sound to the game. How a sound reaches the speakers, and
which noise is made by what, is in [audio](../explanation/audio.md).

1. Put `<name>.wav` in `assets/sounds`: mono, 16-bit PCM, 44.1 kHz. A file the engine
   cannot decode is found by `TestEveryCueHasAFileThatCanBePlayed`. Or have `dev/soundgen`
   make it (below).
2. Name it in `internal/game/client/sound/cue_system.go` and add it to `Sounds`.
3. Subscribe to the topic of what it is about
   ([events and topics](../reference/events-and-topics.md)), and place it with `playAt` or
   `playAtEntity`. If the world announces nothing for it, add a topic to the `World` (as
   `ChargeDetonated` is) and not a call from the world into the client: the world knows
   nothing of sound.
4. Test it against a recorder (`clienttest.RecordAudio`), as `cue_system_test.go` does, and
   add it to the table of [what makes which noise](../explanation/audio.md#what-makes-which-noise).

## Make a placeholder with `dev/soundgen`

The files in `assets/sounds` are made by `dev/soundgen` and are not committed. Add the sound
to its list, then run `./scripts/generate.sh`, which also writes every other generated file.
To run the generator alone, from the root of the repository:

```sh
./scripts/go.sh -C dev/soundgen run . ../../assets/sounds
```

Run `./scripts/generate.sh` before a bare `go test`, or `TestEveryCueHasAFileThatCanBePlayed`
fails and says so.
