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
}

// Player plays sounds. Play returns at once and never waits for the sound to end, and a
// sound that cannot be played, because it does not exist or there is nothing to play it on,
// is dropped: a game is not worse for a missing sound.
type Player interface {
	Play(sound Sound, options Options)
}

// Discard is a Player that plays nothing. It is what a game without a sound device holds.
type Discard struct{}

func (Discard) Play(Sound, Options) {}

// Played is one request that a Recorder was given.
type Played struct {
	Sound Sound
	Options
}

// Recorder is a Player that remembers what it was asked to play, in order, for a test to
// look at. It is not safe to use from more than one goroutine.
type Recorder struct {
	Played []Played
}

func (r *Recorder) Play(sound Sound, options Options) {
	r.Played = append(r.Played, Played{Sound: sound, Options: options})
}

// Sounds returns the names of what was played, in order.
func (r *Recorder) Sounds() []Sound {
	sounds := make([]Sound, len(r.Played))
	for i, played := range r.Played {
		sounds[i] = played.Sound
	}
	return sounds
}

// Reset forgets what was played.
func (r *Recorder) Reset() {
	r.Played = nil
}
