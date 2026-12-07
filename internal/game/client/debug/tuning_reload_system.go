package debug

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// tuningReloadIntervalMs is how often, in milliseconds of the game, the file is looked at.
const tuningReloadIntervalMs = 1000

// tuningReloadSystem lays a file of numbers over the tuning of the world whenever the file
// changes, so that a number can be tuned by playing: save the file, and the next update runs
// on it. It is for development, and is added only to a game that was asked for it
// (gameplay.tuningEnvVar), so a release never reads a file.
//
// What the file leaves out is the default, so a number taken out of it is put back. A file that
// cannot be read, or names what is no number, leaves the tuning as it was and says so in the
// console, once for each change of the file. A file that goes puts the defaults back. A number
// set in the console stays until the file next changes.
//
// It runs after the systems of the world, so the numbers change between one update and the next
// and never under a system that is reading them. A world that changes its numbers as it runs is not the same twice, which the
// windowed game is not asked to be: a run that has to be (the simulator) is handed its numbers
// when it is made (world.WithTuning).
type tuningReloadSystem struct {
	*client.GameContext
	console *Console
	path    string

	// sinceMs is how long since the file was last looked at, and looked says that it has been.
	sinceMs int64
	looked  bool

	// seen is what the file was when it was last read: whether it was there, and when it was
	// last written and how long it was. Both are of the file, so a change that leaves the time
	// as it was (a coarse clock of the disk) still shows if it changes the length.
	seen     bool
	modified time.Time
	size     int64
}

func NewTuningReloadSystem(ctx *client.GameContext, console *Console, path string) system.System {
	return &tuningReloadSystem{GameContext: ctx, console: console, path: path}
}

// Init reads the file that is there when the game starts, before the first update, which is
// when the motes fill the base: dust that was made at the defaults would be there for
// seconds after a file that has none.
func (s *tuningReloadSystem) Init() {
	s.look()
}

func (s *tuningReloadSystem) Process(elapsedMs int64) {
	s.sinceMs += elapsedMs
	if s.looked && s.sinceMs < tuningReloadIntervalMs {
		return
	}

	s.look()
}

// look reads the file if it is other than it was when it was last looked at.
func (s *tuningReloadSystem) look() {
	s.sinceMs, s.looked = 0, true

	info, err := os.Stat(s.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if s.seen {
			s.seen = false
			s.World.Tuning = world.DefaultTuning()
			s.say("%s is gone: the defaults are back", s.path)
		}

		return
	case err != nil:
		s.fail(err)
		return
	}

	if s.seen && info.ModTime().Equal(s.modified) && info.Size() == s.size {
		return
	}

	s.seen, s.modified, s.size = true, info.ModTime(), info.Size()

	data, err := os.ReadFile(s.path)
	if err != nil {
		s.fail(err)
		return
	}

	numbers, err := world.ParseTuning(data)
	if err != nil {
		s.fail(fmt.Errorf("%s: %w", s.path, err))
		return
	}

	// Assigned in place: the motes hold a pointer to the numbers inside this struct
	s.World.Tuning = numbers
	s.say("read %s", s.path)
}

// say writes a line to the console, which has it in its log whether or not it is open.
func (s *tuningReloadSystem) say(format string, args ...any) {
	s.console.Answer("tuning: " + fmt.Sprintf(format, args...))
}

// fail writes why the file was not used to the console, and to stderr for a game that has no
// console in view, and leaves the numbers as they were.
func (s *tuningReloadSystem) fail(err error) {
	s.say("%v: left as it was", err)
	fmt.Fprintln(os.Stderr, "lunar-fever: tuning:", err)
}
