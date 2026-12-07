package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// damageKeySystem hurts the player when a key is pressed while the cheats display is up, so
// that a wound and a death can be tried out without finding a rover or a room with no air.
type damageKeySystem struct {
	*client.GameContext
}

func NewDamageKeySystem(ctx *client.GameContext) system.System {
	return &damageKeySystem{GameContext: ctx}
}

func (s *damageKeySystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugCheats) || !s.Keyboard.IsKeyNewlyDown(glfw.KeyB) {
		return
	}

	for _, entity := range s.PlayerCollection.Entities() {
		world.Damage(s.World, entity, 15)
	}
}
