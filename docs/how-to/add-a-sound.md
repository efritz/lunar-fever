# How to add a sound

**Kind:** how-to guide

This guide points to the steps for adding a sound to the game. The steps, the table of which
noise is made by what, and how the placeholder sounds are made are in
[audio](../audio.md#adding-a-sound), which also explains how a sound reaches the speakers.

In short: put `<name>.wav` in `assets/sounds` (mono, 16-bit PCM, 44.1 kHz) or have
`dev/soundgen` make it, name it in `internal/game/client/sound/cue_system.go`, subscribe to the
topic of what it is about ([events and topics](../reference/events-and-topics.md)), and test
it against a recorder. Run `./scripts/generate.sh` before a bare `go test`: the sounds are not
committed.
