# Audio

**Kind:** explanation

How the game makes sound: what a game asks for, how it is mixed, and which events make which
noise. Read this before adding a sound, changing when one is played, or touching the sound
device. The packages are in [layering.md](../reference/layering.md), and the events the sounds follow
are announced by the world ([world.md](./world.md), [engine.md](./engine.md#events)).

## How a sound gets to the speakers

```
world event ──▶ client/sound ──▶ window.Context.Play ──▶ MixingPlayer ──▶ oto ──▶ device
                (cue, placed)     (audio.Context)         (core: loads,    (window/audio,
                                                           mixes)           output.go)
beacon on the floor ─▶ client/sound ──▶ the same, and a Voice that is updated every update
```

- **`engine/core/audio` is everything but the device.** `Sound` is a name, `Player` is the
  interface a game asks (`Play(sound, Options) Voice`), and `Options` are a volume from 0 to 1, a
  pan from -1 to 1, a pitch, and whether to loop. `Voice` is what `Play` returns, to change
  (`Update`) or end (`Stop`) a sound that is still playing; a game that does not need it
  ignores it. `Discard` plays nothing and `Recorder` remembers what it was asked, which
  is what a test looks at (with the updates and the stop of each voice). `Listener.Place` turns where a sound happened into those options.
  `MixingPlayer` is the player that does the work: it loads a sound from the game's `Assets`
  the first time it is asked for it (`DecodeWAV`), keeps it, and mixes what is playing in a
  `Mixer` into one stream. A sound that cannot be loaded is said on stderr once and dropped
  on every request after. None of it needs a device, so all of it is tested without one.
- **`engine/window/audio.Context` is the one thing a game holds.** It is made by
  `audio.InitContext`, embedded in `window.Context` as `AudioContext` beside the rendering and
  input contexts, and is a `Player`: the game calls `ctx.AudioContext.Play`. It owns what
  sound depends on the machine for: the volume, the device, and what to do without one.
  Only `output.go` of that package touches [oto](https://github.com/ebitengine/oto) (no cgo on
  macOS or Windows): it opens the device and plays the `MixingPlayer`'s stream.
- **A context that cannot play is silent, never an error.** Its zero value, which a context
  made by hand has, plays nothing. `InitContext` leaves it that way where `window.Config` has
  no `Audio.Assets`, where the volume is zero, and where the machine has no device to open (the
  failure is printed once). A machine that cannot make noise is no reason to refuse to run.
  The only error is a volume that is not understood.
- **`audio.NewContext(player)`** is a context over any player and opens no device. The tests
  of the game use it through `clienttest.RecordAudio`.
- **The volume is `LUNAR_FEVER_VOLUME`** ([environment variables](../reference/environment-variables.md#the-game)).
  Zero opens no device at all, which is what a profiling run wants.

## The mixer

`audio.Mixer` adds the sounds that are playing into one stream, and the device reads it from
a thread of its own, while the game asks for sounds from its thread. It holds a lock for as
long as an append or a read takes.

- **It never runs dry.** Nothing playing reads as silence. oto reports a player stopped once
  its source is exhausted, with sound still in the device's buffer, so a source that ended
  would cut the last sound short.
- **A sound is placed with an equal-power pan**, the cosine and sine of a quarter turn, so
  that it is as loud on its way across as in either speaker.
- **Sounds that pile up are squeezed, not cut**: the sum is bent by `tanh`, so eight
  explosions at once are loud and not a buzz.
- **At most 32 sounds play at once.** The ones asked for after that are dropped.
- **A read allocates nothing** once its buffer has grown to the size the device asks for.
- **A pitch resamples.** `Options.Pitch` is a multiple of how the sound was recorded: two is
  an octave up and half as long. Zero means one, and it is held between 0.25 and 4. A voice
  steps through its clip by that much a sample and takes the line between the two samples
  either side.
- **A voice that loops starts its clip again when it ends**, until it is stopped, at any pitch.
  A loop has to join up with itself, which the file's end and start are made to do (`hiss`,
  `hum`). It is read when the sound is played, and an `Update` does not change it.
- **`Voice.Update` is a ramp and not a step.** The gains a read starts with are those the last
  one ended with, and they move in a straight line to the new ones across the read, so a
  volume that follows a moving thing is smooth. `Update` and `Stop` on a voice whose sound
  ended, or that was never played (a missing sound, a full mixer, no device), do nothing.
- Every sound is mono, 16-bit, at 44.1 kHz. A file of another rate or with two channels is
  refused, rather than resampled or folded, so that a recording is fixed before it is added.

## What makes which noise

`internal/game/client/sound/cue_system.go`. The cue system subscribes to the topics of the
world in `Init` and asks the player for a sound when one is announced. It is in the game's
update manager only, last, so the simulator, which has nobody to hear it, does not run it.
It stands still beneath a menu with the rest of the game.

| Heard                              | When                                                            | Sound       |
| ---------------------------------- | --------------------------------------------------------------- | ----------- |
| a wall or door going                | `WallBreached`, at the middle of the edge                        | `breach`    |
| a charge going off                  | `ChargeDetonated`, where it lay, before the breach it makes      | `explosion` |
| an armed charge counting down       | `ChargeFuseTicked`, as it is armed and every half second of its fuse | `fuse_tick` |
| a scientist hurt                    | `EntityDamaged`, if they are still alive, at most every 400 ms   | `hurt`      |
| a scientist dying                   | `EntityDied`                                                     | `death`     |
| the rover hitting something         | `EntitiesCollided` with the rover, closing at 0.1 or faster      | `thud`      |
| a door opening                      | `DoorOpened`, at the middle of the door's edge                   | `door_open` |
| a door shutting                     | `DoorShut`, at the middle of the door's edge                     | `door_shut` |
| a door of an air lock refusing      | `DoorRefused`, at most every 600 ms for a door                   | `door_refused` |
| a suit put on, taken off, or its helmet opened | `SuitChanged`, at the scientist, with the helmet open | `suit_rustle` |
| a helmet shut                       | `SuitChanged`, at the scientist, with the helmet sealed          | `suit_seal` |
| a beacon on the floor, in earshot   | not an event: the beacons, each update (below)                   | `hum`       |

- **A sound is placed by where it happened, as heard from the middle of the camera**
  (`Listener`): twenty tiles away it is gone, it is quieter by the square of how much of
  that distance is left, and a sound at the side of the window is heard from that speaker
  alone. A sound that would be below 1% is not asked for, so that it takes no voice.
- **A thing that happens on every update is heard once in a while.** Being outside costs
  health on every update, so a scientist cries out at most once in 400 ms; the rover pressed
  against a wall meets it on every step, so a body it hit is quiet for 250 ms. The thud is as
  loud as the blow is fast, and a speed under 0.1 is not a blow.
- **A refusal is heard when it is asked for, not when it is shown.** The world announces
  `DoorRefused` when anyone asks an air lock door for what it refuses (the player's letting go on a
  grey choice reaches the world for this), and an npc waiting at a door asks on every update, so
  a door is quiet for 600 ms after it refused.
- **A blow that kills is a death and not a hurt.** The health system announces a death from
  inside the damage that caused it, so the cue system asks whether the scientist has any
  health left and does not depend on which of the two heard it first.
- **The same sound is not the same each time.** The thud is lower the harder the blow (a
  pitch of 1.2 down to 0.8), and a scientist cries out in a pitch of their own, by entity id,
  from 0.9 to 1.1: the same every run, so a test knows it, and no random source.
- A sound that follows its source on a breach (the `hiss`, which is in `assets/sounds` and
  not played) is not made.

## A sound that lasts: the beacon

`internal/game/client/sound/beacon_system.go`, and `world.ObjectBeacon`
([world.md](./world.md#objects)). A beacon is an object that lies on the floor, is pushed and
carried as a charge is, and does nothing the world can tell. It hums, which only the client
knows.

- **This is the one sound that is not played because of an event.** A hum is a state that
  lasts, and its volume follows a view that moves on every update. The `beaconSystem` is in
  the update manager after the cue system, and each update walks the objects: a beacon on
  the floor within eight tiles of the middle of the view gets a looping `Play` of `hum` the
  first time and an `Update` after, and one that is carried, gone, or out of range has its
  voice stopped. A beacon that is carried is silent, and heard again where it is set down.
- **It is louder and higher the nearer the view is**: the volume falls with the square of
  what is left of the eight tiles (`Listener.Place`), and the pitch goes from 0.85 at the edge
  to 1.2 at the middle (`Listener.Closeness`). It is panned by where it lies.
- **It is in the update and not in a render**, because the view is moved by an update, and
  the mixer smooths from one update to the next. Nothing follows the frame faster than that.
- The default map has one, in the west end of the gallery. **The editor has no tool for it**:
  a tool for one is a decision about the palette.
  A hum goes on at its last volume beneath the pause menu, since no update runs there.
- Tested against a `Recorder` (`beacon_system_test.go`) and, for the voice, against the
  mixer (`voice_test.go`), with no device.

## Where the sounds come from

Every file in `assets/sounds` is made by `dev/soundgen`, from sine waves and seeded noise, so
that none carries a license and the files are the same on every run. **They are not
committed**: `./scripts/generate.sh` writes them, and `check.sh`, `run.sh`, and
`release-build.sh`, and so CI and a release, run that first
([conventions.md](../reference/conventions.md#generated-files)). A bare `go build` or
`go test` with no sounds made builds a game that is silent, and
`TestEveryCueHasAFileThatCanBePlayed` fails and says so. `dev/soundgen` is a module of its
own with only the standard library, so that no build of the game compiles it.

They are stand-ins, and the format is fixed (mono, 16-bit, 44.1 kHz). A real recording needs
somewhere that is committed, as `assets/sounds` is ignored whole. When the first one exists,
`assets.Source.LoadSound` looks there before `sounds`, and `soundgen` drops that name from
its list. How to add one is [how to add a sound](../how-to/add-a-sound.md).

## Decisions

- **A sound is played because an event was announced, and for no other reason but a state
  that lasts** (the beacon's hum, above). The world announces what happened on its topics, which the game's cue system subscribes to, and the
  cue system looks at no state to find something to play. The world must run without a
  device and without a clock, and a sound would be neither. When something should be heard
  and nothing is announced, the world gains the event (`ChargeDetonated`,
  `ChargeFuseTicked`) and does not get a poll in the client: an event is also what another
  subscriber (a particle, a screen shake) would want. What the cue system does decide is
  presentation: where a sound is heard from, how loud, and how often (the throttles).
- **A test says which sounds the world asked for.** A cue is a pure function of an event and
  the listener's position, so it is tested against a `Recorder` with no device and no
  window, and the simulator, which builds no cue system, hears nothing.
- **Only the rover's collisions thud.** `EntitiesCollided` is announced on every step that
  two bodies overlap, and a scientist walking at a wall closes at its walking speed on it,
  which would be a footstep that never stops. The rover is the one thing whose blow is news.
- **A sound that lasts is a voice that the game updates, and looping is an option of
  `Play`.** The alternative was a method for looping sounds beside `Play`, which every
  player would have to answer twice.
- **A sound is decided in an update and mixed on the device's thread.** Events are
  announced in the middle of an update, so that is where a sound is asked for. A render
  system plays none: renders are not repeatable, and a sound asked for in one would be asked
  for on every frame of an update.
- **oto under a mixer of our own, not beep or malgo.** oto needs no cgo and was shown to
  link with GLFW under `-linkmode=external`. It mixes nothing but volume, so pan and
  distance are the mixer's. malgo (miniaudio) needs cgo, and beep adds decoders and effects
  that nothing here uses. The `Player` interface makes a second device a package, not a
  change to the game.
- **A game without a device plays on in silence.** Failing to start is for what the game
  cannot do without.
- **Everything that needs no device is in the engine core, behind one context.** The loading,
  the cache, and the mixing are one `MixingPlayer` there, so that what a game gets from a
  sound it asks for is tested whole and a second device is only a second `output`. What is
  left in `window/audio` is what depends on the machine, and the game sees one `Context`.
