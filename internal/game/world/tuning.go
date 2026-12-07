package world

import (
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/tuning"
)

// Tuning is the numbers that tune the game, in groups. It is handed to the world when it is
// made (WithTuning), so two worlds made with the same one, the same seed, and the same updates
// are the same. What changes one while the world runs is the windowed game's, which is not run
// twice: a file it reloads and the debug console. The paths of the numbers, which those and
// the simulator's -tuning name them by, are those of package tuning over this struct.
//
// Only the numbers of the motes are here so far, and the rest of the world's are constants.
type Tuning struct {
	Motes motes.Tuning
}

// DefaultTuning returns the numbers the game was tuned to by hand, and so what a world has
// unless it is given others.
func DefaultTuning() Tuning {
	return Tuning{Motes: motes.DefaultTuning()}
}

// ParseTuning returns the default tuning with the numbers that a JSON object names laid over
// it, by their paths: {"motes": {"dust_density": 3}}. A number it leaves out is the default,
// so what is left out of a file that was changed is put back. It is an error for a name that is
// no number or a value that is not one the number can have, and then no tuning is returned
// (package tuning says what is refused).
func ParseTuning(data []byte) (Tuning, error) {
	result := DefaultTuning()
	if err := tuning.Overlay(&result, data); err != nil {
		return Tuning{}, err
	}

	return result, nil
}
