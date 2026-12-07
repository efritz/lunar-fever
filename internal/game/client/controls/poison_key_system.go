package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// poisonKey releases a puff of poison where the mouse is.
const poisonKey = glfw.KeyV

// poisonPuff is how many motes of poison one press of the key releases.
const poisonPuff = 40

// poisonKeySystem releases a puff of poison at the point of the world under the mouse when a
// key is pressed while the cheats display is up, so that poison and what it does can be tried
// out. It stands in for whatever will make poison in the game.
type poisonKeySystem struct {
	*client.GameContext
}

func NewPoisonKeySystem(ctx *client.GameContext) system.System {
	return &poisonKeySystem{GameContext: ctx}
}

func (s *poisonKeySystem) Process(elapsedMs int64) {
	if !s.Debug.Shows(client.DebugCheats) || !s.Keyboard.IsKeyNewlyDown(poisonKey) {
		return
	}

	world.Emit(s.World, motes.Poison, s.Camera.Unproject(s.Mouse.Position()), poisonPuff)
}
