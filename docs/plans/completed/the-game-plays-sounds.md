# The game plays sounds for what happens in the world

For: the feature "The game plays sounds" in [goals.md](../goals.md). The owner asked for it
on 2026-12-03: "start drafting out a system for playing sounds during updates or renders".

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to.

## Goal

A player hears a charge go off, a wall give way, a scientist get hurt or die, and a rover
hit something, louder and panned toward the side of the window it happened on, and quieter
the further from the player it was. The headless simulator and the tests run the same
world and hear nothing, and a test can say which sounds the world asked for. A beacon that
lies in the base hums, louder and higher as the player comes up to it.

## Context

No audio code or dependency exists, and there is no document. `assets/sounds` holds seven
placeholder sounds made by `dev/soundgen` (see the decisions). What the sounds are about already happens as events on the
`World` ([engine.md](../../explanation/engine.md#events)): `WallBreached`, `EntityDamaged`, `EntityDied`,
and `EntitiesCollided`, whose `ClosingSpeed` tells a blow from a touch. A charge going off
breaches a wall, so it is heard as one.

Two rules of [layering.md](../../layering.md) decide the shape:

- **The world runs without a window and is deterministic.** It may not open a device, read
  a clock, or wait on a goroutine. So the world never plays anything.
- **The engine core needs no window and no cgo.** A sound device is the opposite of both.

Update or render? A sound is a consequence of an event, and events are published in the
middle of an update, so the decision to play is made in an update. A render system is the
wrong place: renders are not repeatable, and one that played a sound would play it again
for every frame of an update. The device mixes on its own thread, so neither blocks on it.
What may follow the frame is the mix of a sound that is still playing (its volume and pan
as the listener moves). That is left out of the first cut and added in milestone 5.

The shape, from the bottom ([audio.md](../../audio.md) describes what was built):

1. **`engine/core/audio`** (core, headless): the vocabulary and no device. `Sound` is a name,
   `Player` is an interface (`Play(Sound, Options)`, which returns a `Voice` to update or
   stop), `Options` is volume, pan, pitch, and whether to loop, `Recorder`
   is a `Player` that remembers what it was asked for, and `Discard` drops everything. The
   `MixingPlayer` (loads, caches, and mixes) and the decoding of a WAV file are here too, as is `Listener`, which places a
   sound between the speakers by where it happened. None of it needs a device, so all of it
   is tested without one.
2. **`engine/window/audio`** (window layer): the `Context` that a game plays through, held
   by `window.Context` as `AudioContext` beside the rendering and input contexts, and named
   in `window.Config` as `Audio`. It opens the output device through oto, and is silent
   where there is none.
3. **`game/client/sound`** (game): a system that subscribes to the world's topics in `Init`
   and turns each into a `Play` call, placed as heard from the middle of the camera. It is
   added to the game's update manager in `gameplay.go`, last.
4. **`assets/sounds/<name>.wav`**, loaded through `assets.Source.LoadSound`.

A cue is a pure function of an event and the listener's position, so it is tested without a
device or a window, against a `Recorder`.

## Plan of work

1. **The vocabulary.** `audio.Sound`, `Options`, `Player`, `Recorder`, `Discard`,
   `Listener.Place`, `DecodeWAV`, and the `Mixer`, with tests, in the engine-core layer
   and its depguard rule, which also now refuses a sound-device import.
2. **The cues.** `client/sound`: the system and its table for the events of the world,
   tested against a `Recorder`. The world gains a `ChargeDetonated` topic, as no event said
   that a charge went off.
3. **The device.** `window/audio`: open oto, load on first use, play the mixer, close with
   the window. `LUNAR_FEVER_VOLUME` sets the volume and zero opens no device.
4. **The sounds.** The seven files of `dev/soundgen` in `assets/sounds`, and
   [audio.md](../../audio.md) for how one is added.
5. **A mix that follows the frame.** A sound that lasts: `Play` returns a `Voice`, and a
   looping voice has its volume, pan, and pitch updated as the listener moves. The first user
   is a beacon, which hums. `Options` gains `Pitch` with it.

## Validation

- `go test ./internal/engine/core/audio ./internal/game/client/sound` pass without a
  window, and `CGO_ENABLED=0 go build ./cmd/simulate` still links: nothing under `world`
  or the engine core imports a device.
- `cmd/simulate` output is the same before and after. The simulator builds no `sound`
  system, so any difference is a bug.
- In the game, `./scripts/run.sh`: a charge armed beside a wall is heard when it goes off,
  on the side it is on; a scientist killed far from the player is quieter than one at
  their feet. The frame time in the telemetry does not rise.

## Progress

- [x] 2026-12-03: The vocabulary: `engine/core/audio`.
- [x] 2026-12-03: The cues: `client/sound`, against a `Recorder`.
- [x] 2026-12-04: The device: `engine/window/audio`. The owner confirmed that sound works in
  the real game.
- [x] 2026-12-03: The first sounds, and the document.
- [x] 2026-12-04: A mix that follows the frame: `Voice`, looping, and `Pitch` in the mixer,
  tested against the mixer and the `Recorder`; a beacon object with a `beaconSystem` in
  `client/sound`; pitch used for the thud (by blow), the cries (by scientist), and the hum
  (by distance).
- [x] 2026-12-04: The plan is closed, with `audio.md` describing what was built.

## Decisions

- 2026-12-04: **The owner's: oto v3 under a mixer of our own.** (Proposed on 2026-12-03,
  accepted once sound was confirmed working in the real game.) It needs
  no cgo, adds three small dependencies, and was shown above to open a device, link with
  GLFW, and mix cheaply. malgo is the fallback if oto fails on a player's machine, and the
  `Player` interface is why swapping is cheap. beep adds decoding and effects the game
  does not need.
- 2026-12-03: **The placeholder sounds are synthesized, not found.** A recording needs a
  license, and what is free to use is a hunt that tells us nothing of the system.
  `dev/soundgen` (a module of its own, standard library only) writes `assets/sounds/*.wav`
  from sine waves and seeded noise: `breach`, `explosion`, `fuse_tick`, `hurt`, `death`,
  `thud`, and `hiss`, which loops. All are mono 16-bit at 44.1 kHz, so the engine places a
  sound itself, and 0.6 MB together, which is why they are not committed (the next decision). Run it with
  `./scripts/generate.sh`; the output is the same every time.
- 2026-12-03: The world publishes events it already has, and does not learn of sound. The
  alternative was a `Sounds` topic on the `World` for the world's systems to publish to. It
  would let a cue say more than an event does (a charge's fuse ticking has no event), at
  the cost of the world knowing what the client hears. Start from events, and add a topic
  for a cue that no event carries. Done for both cases that came up: `ChargeDetonated`, and
  `ChargeFuseTicked`, which the cue system first worked out by polling the charges. The
  owner, 2026-12-03: a sound plays because an event was sent, as a rule.
- 2026-12-03: A sound is decided in an update and mixed on the device's thread, and a
  render system plays none. See the context.
- 2026-12-03: The first cut plays a sound once, with a volume and pan fixed when it
  starts. A sound that follows its source is milestone 5.
- 2026-12-04: **`Play` returns a `Voice`, and looping is an option of `Play`.** A voice has
  `Update(Options)` and `Stop()`; the one-shot sounds ignore it, so no caller changed. The
  alternative was a second method for looping sounds, which would have made every
  `Player` and `Recorder` answer two questions. A voice whose sound ended, or that was never
  played (a missing file, a full mixer, no device), ignores both calls, so a game holds on to
  one without asking if it is there. `Update` moves the gains in a ramp across the next read,
  not a step, because a volume that follows a moving thing crackles otherwise.
- 2026-12-04: **The hum is decided in an update, by a poll of the beacons, and that is the one
  exception to "a sound is played because an event was sent".** A hum is not what an event
  announces: it is a state (the beacon lies there, the listener is this near) that lasts, and
  its volume has to follow a view that moves on every update. The `beaconSystem` looks at the
  objects each update and starts, updates, or stops a voice for each beacon. The world still
  announces nothing and knows nothing of sound. It is in an update and not a render
  because the view is moved by an update, and the mixer smooths between two.
- 2026-12-04: **The beacon is an object kind (`ObjectBeacon`), placed in the default map and
  not in the editor.** An object already lies, is pushed, can be carried (silent in a pocket,
  heard again when set down), and is created last so that no other entity changes its id; the
  simulator's output is the same with it on the map. It has no editor tool: the palette
  already has ten tools and a tool is selected by a number key (`TestEveryToolIsComplete`),
  so an eleventh wants a decision about the palette, which is the owner's. The default map
  has one, in the west end of the gallery above the hub.
- 2026-12-03: **The sounds are generated in CI and not committed.** The owner,
  2026-12-03: a file that code makes is built where it is needed and not stored in git.
  `scripts/generate.sh` makes `assets/sounds`, `check.sh` (so CI), `run.sh`, and
  `release-build.sh` run it, `.gitignore` ignores the directory, and `harness-lint --check
  generated` holds all three. The general rule is in
  [conventions.md](../../reference/conventions.md#generated-files). The cost: a bare `go test` before
  generating fails `TestEveryCueHasAFileThatCanBePlayed`, which says to run the script.
  A real recording will need a committed directory beside `sounds` (audio.md).
- 2026-12-03: **The mixer is in the engine core, not beside the device.** It needs no
  device, and there it is tested without one and kept from the window's cgo.
- 2026-12-03: **One `audio.Context`, and a `MixingPlayer` in the core.** The owner asked for
  one abstraction, not an `Audio` and a device beside it on the window's context. The
  window's `Context` is made like the rendering and input ones, is a `Player`, and is
  silent in its zero value, which removed a nil check from the cue system. Loading and
  mixing moved into the core's `MixingPlayer`, leaving oto alone in `output.go`.
- 2026-12-03: **No pitch, at first.** The plan began with a pitch in `Options`. A sound with
  another pitch is resampled, which the first cut did not need. Add it if the same sound
  heard often is tiring.
- 2026-12-04: **Pitch is in, as a multiple of how a sound was recorded** (zero is one, held
  between a quarter and four), resampled by the mixer with a line between the two samples
  either side. Where it is used: the thud is lower the harder the blow; a scientist's cries
  are in a pitch of their own by entity id, a little under to a little over one; a hum rises
  from 0.85 at the edge of its range to 1.2 at the middle of the view. None uses a random
  source, so a test knows what to expect.
- 2026-12-03: **The listener is the middle of the camera**, not the player. What is on
  screen is heard from where it is seen, including when the player is in the rover or the
  camera is moved away with the arrow keys.
- 2026-12-03: **Only the rover's collisions thud.** `EntitiesCollided` is announced on every
  step that two bodies overlap, and a scientist walking at a wall closes at its walking speed
  (0.35) on each, which would be a footstep that never stops. The rover is the one thing
  whose blow is news.

## Discoveries

- 2026-12-03: **Backends tried**, each in a scratch module with the game's flags (cgo on,
  `-linkmode=external`), on this Mac:

  | | `ebitengine/oto/v3` 3.5.1 | `gen2brain/malgo` 0.11.28 (miniaudio) | `gopxl/beep/v2` 2.1.1 |
  | --- | --- | --- | --- |
  | needs cgo | no (purego on macOS, Windows) | yes | no, it plays through oto |
  | links with the game's flags | yes, with and without cgo | yes, and fails with `CGO_ENABLED=0` | not tried, same as oto |
  | opened a device and played | yes, in 100 ms | listed 4 playback devices | not tried |
  | pan per sound | no, volume only | a data callback, so whatever is mixed | yes, `effects.Pan` |
  | extra dependencies | `purego`, `x/sys`, `jfreymuth/pulse` | none | oto, `go-mp3`, and more |

  oto and malgo both hand us a stream and mix nothing for us beyond volume, so pan and
  distance need a mixer of our own either way, which is a screenful of code (below).
  `CGO_ENABLED=0` matters for the tests and the simulator, which import no device, so it
  is not what decides.
- 2026-12-03: **A mixer of our own over oto works.** One stereo `oto.Player` reads from a
  mixer that sums its live voices with an equal-power pan and a soft clip. A scratch
  program playing seven overlapping, panned sounds mixed in 21 µs per read of 40 ms, and
  linked with GLFW in one binary (`-linkmode=external`). A voice is queued from the game's
  thread under a lock held for an append, and the device's thread holds it for a mix.
- 2026-12-03: oto's player is `Stopped` once its reader is exhausted while the device
  still holds buffered audio, so a program that exits right after its last sound can
  cut it off. A mixer that never runs dry avoids it. Reported by another project
  moving from malgo to oto ([claudio#54](https://github.com/ctoth/claudio/pull/54)).
- 2026-12-03: `go.mod` has no audio library and `GLFW` has no audio. A device is the first
  new dependency since the engine began, and the build links GLFW externally on macOS
  (`AGENTS.md`), so one that needs cgo or a framework of its own has to be tried with
  that flag before it is chosen.

## Outcome

Built as planned, on `main`, with the sound confirmed by the owner in the real game on
2026-12-04. The six cues, the device, and `hum` for a beacon that lies in the gallery of the
default map. A sound has a `Voice` to update or stop, the mixer loops and resamples, and the
pitch is used for the thud, the cries, and the hum.

Not done: the hiss of air through a breach (`hiss.wav` is made, no cue plays it); a beacon
tool in the editor (the palette is full, see the decisions); a hum that stops under the pause
menu (the update does not run beneath a menu, so a hum goes on at the volume it had). Nothing
here was heard by the agent that wrote the last part, only tested against a recorder and the
mixer; how the hum sounds, and how the pitch of the thud and the cries sounds, is the
owner's to say.
