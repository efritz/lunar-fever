package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

const suitKey = glfw.KeyH

// suitKeySystem steps the suit of the body the player holds when a key is pressed: it puts on
// the first suit that the body carries, and then shuts the helmet and opens it again. Whether
// it can is the world's to say: a helmet does not shut where there is no air. A suit is taken off
// by the console, or by setting it down after the rack of the suits is built.
type suitKeySystem struct {
	*client.GameContext
}

func NewSuitKeySystem(ctx *client.GameContext) system.System {
	return &suitKeySystem{GameContext: ctx}
}

func (s *suitKeySystem) Process(elapsedMs int64) {
	// While the menu is open the keys are choosing from it.
	if s.InteractionMenu.Open() || !s.Keyboard.IsKeyNewlyDown(suitKey) {
		return
	}

	for _, player := range s.PlayerCollection.Entities() {
		s.step(player)
	}
}

// step does the next thing to the suit of a scientist.
func (s *suitKeySystem) step(player entity.Entity) {
	if _, wearing := world.WearsSuit(s.World, player); !wearing {
		for _, item := range client.CarriedBy(s.World, player) {
			if world.PutOn(s.World, player, item) {
				return
			}
		}

		return
	}

	if world.Sealed(s.World, player) {
		world.OpenHelmet(s.World, player)
		return
	}

	world.SealHelmet(s.World, player)
}
