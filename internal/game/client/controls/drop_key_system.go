package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

const dropKey = glfw.KeyQ

// dropKeySystem has the player set down the object they picked up last when a key is
// pressed. Whether there is anything to set down, and room for it, is the world's to say.
type dropKeySystem struct {
	*client.GameContext
}

func NewDropKeySystem(ctx *client.GameContext) system.System {
	return &dropKeySystem{GameContext: ctx}
}

func (s *dropKeySystem) Process(elapsedMs int64) {
	// While the menu is open the keys are choosing from it.
	if s.InteractionMenu.Open() || !s.Keyboard.IsKeyNewlyDown(dropKey) {
		return
	}

	for _, entity := range s.PlayerCollection.Entities() {
		world.Drop(s.World, entity)
	}
}
