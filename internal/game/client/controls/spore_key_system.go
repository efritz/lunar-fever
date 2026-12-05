package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

const sporeKey = glfw.KeyF

// sporeKeySystem has the player launch a spore the way they face when a key is pressed.
// Whether they can, and whether the last launch has been waited out, is the world's to say.
type sporeKeySystem struct {
	*client.GameContext
}

func NewSporeKeySystem(ctx *client.GameContext) system.System {
	return &sporeKeySystem{GameContext: ctx}
}

func (s *sporeKeySystem) Process(elapsedMs int64) {
	// While the menu is open the keys are choosing from it.
	if s.InteractionMenu.Open() || !s.Keyboard.IsKeyNewlyDown(sporeKey) {
		return
	}

	for _, entity := range s.PlayerCollection.Entities() {
		world.Launch(s.World, entity)
	}
}
