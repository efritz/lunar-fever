package gameplay

import (
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/gameplay/world"
	"github.com/go-gl/glfw/v3.2/glfw"
)

// damageKeySystem hurts the player when a key is pressed. It stands in for whatever will
// hurt the player in the game.
type damageKeySystem struct {
	*GameContext
}

func NewDamageKeySystem(ctx *GameContext) system.System {
	return &damageKeySystem{GameContext: ctx}
}

func (s *damageKeySystem) Init() {}
func (s *damageKeySystem) Exit() {}

func (s *damageKeySystem) Process(elapsedMs int64) {
	if !s.Keyboard.IsKeyNewlyDown(glfw.KeyB) {
		return
	}

	for _, entity := range s.PlayerCollection.Entities() {
		world.Damage(s.World, entity, 15)
	}
}
