// Package audio is how the game asks for a sound to be played, without a device to play it
// on. A game holds a Player and asks it for sounds by name; which player it is decides
// whether anyone hears them. The device that does is in the window half of the engine, and
// the Mixer that it plays through is here, so that what is mixed can be tested without one.
package audio

// Sound is the name of a sound that a game has: the file it is loaded from, without its
// extension.
type Sound string

// Options say how loud a sound is played and where it is heard from.
type Options struct {
	// Volume is how loud, from zero, which is silent, to one, which is the sound as it was
	// recorded. Sounds that are played together add up, so a game keeps most of them
	// well under one.
	Volume float32

	// Pan is where it is heard from, from -1, the left speaker, to 1, the right.
	Pan float32

	// Pitch is how fast it is played, as a multiple of how it was recorded: two is an octave
	// higher and half as long, and a half an octave lower and twice as long. The zero value is
	// the sound as it was recorded, so a game that does not mind leaves it out. It is held
	// between MinPitch and MaxPitch.
	Pitch float32

	// Loop makes the sound start again whenever it ends, until the Voice is stopped. It
	// is read when the sound is played, and a later Update does not change it.
	Loop bool
}

// The slowest and the fastest a sound is played, as a multiple of how it was recorded.
const (
	MinPitch = 0.25
	MaxPitch = 4
)

// Voice is a sound that was asked for, which a game can go on to change or stop while it is
// playing. It is how a sound that lasts, such as a hum, follows what it is the sound of: the
// game updates its volume and pan as the listener or the source moves.
//
// A voice whose sound has ended, or that was never played, ignores both calls, so a game
// holds on to one without asking whether it is still there.
type Voice interface {
	// Update changes how loud the sound is, where it is heard from, and its pitch. The change
	// is made over the next few milliseconds and not at once, so that a volume that follows
	// a moving thing is smooth and not a crackle.
	Update(options Options)

	// Stop ends the sound at once.
	Stop()
}

// Player plays sounds. Play returns at once and never waits for the sound to end, and a
// sound that cannot be played, because it does not exist or there is nothing to play it on,
// is dropped: a game is not worse for a missing sound. The Voice it returns is for a sound
// that is changed or stopped, and is ignored by one that is not.
type Player interface {
	Play(sound Sound, options Options) Voice
}

// Discard is a Player that plays nothing. It is what a game without a sound device holds.
type Discard struct{}

func (Discard) Play(Sound, Options) Voice { return noVoice{} }

// noVoice is the Voice of a sound that is not playing.
type noVoice struct{}

func (noVoice) Update(Options) {}
func (noVoice) Stop()          {}

// Played is one request that a Recorder was given, and what became of it.
type Played struct {
	Sound Sound
	Options

	// Updates are the options the game changed it to, in order, and Stopped is true once it
	// was stopped.
	Updates []Options
	Stopped bool
}

// recorded is the Voice of a request to a Recorder.
type recorded struct {
	recorder   *Recorder
	index      int
	generation int
}

func (v recorded) played() *Played {
	if v.generation != v.recorder.generation {
		return &Played{} // forgotten by Reset
	}
	return &v.recorder.Played[v.index]
}

func (v recorded) Update(options Options) {
	played := v.played()
	played.Updates = append(played.Updates, options)
}

func (v recorded) Stop() {
	v.played().Stopped = true
}

// Recorder is a Player that remembers what it was asked to play, in order, for a test to
// look at. It is not safe to use from more than one goroutine.
type Recorder struct {
	Played []Played

	generation int
}

func (r *Recorder) Play(sound Sound, options Options) Voice {
	r.Played = append(r.Played, Played{Sound: sound, Options: options})
	return recorded{recorder: r, index: len(r.Played) - 1, generation: r.generation}
}

// Sounds returns the names of what was played, in order.
func (r *Recorder) Sounds() []Sound {
	sounds := make([]Sound, len(r.Played))
	for i, played := range r.Played {
		sounds[i] = played.Sound
	}
	return sounds
}

// Reset forgets what was played. A voice from before it is no longer heard of.
func (r *Recorder) Reset() {
	r.generation++
	r.Played = nil
}
