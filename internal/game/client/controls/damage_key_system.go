package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// damageKeySystem hurts the player when a key is pressed. It stands in for whatever will
// hurt the player in the game.
type damageKeySystem struct {
	*client.GameContext
}

func NewDamageKeySystem(ctx *client.GameContext) system.System {
	return &damageKeySystem{GameContext: ctx}
}

func (s *damageKeySystem) Process(elapsedMs int64) {
	if !s.Keyboard.IsKeyNewlyDown(glfw.KeyB) {
		return
	}

	for _, entity := range s.PlayerCollection.Entities() {
		world.Damage(s.World, entity, 15)
	}
}
