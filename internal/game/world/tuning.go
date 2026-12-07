package world

import "github.com/efritz/lunar-fever/internal/game/world/motes"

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
