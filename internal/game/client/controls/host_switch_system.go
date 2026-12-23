package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// hostSwitchKey moves the player into the next of their hosts.
const hostSwitchKey = glfw.KeyQ

// hostSwitchSystem moves the player from the body they hold into the next host (world.NextHost)
// when the key is pressed, wherever that host is. The body left stands where it was left. The
// console holds the keyboard while it is open, so a q typed there is not read here; a menu of the
// ring or a panel of slots has the keys of its own.
type hostSwitchSystem struct {
	*client.GameContext
}

func NewHostSwitchSystem(ctx *client.GameContext) system.System {
	return &hostSwitchSystem{GameContext: ctx}
}

func (s *hostSwitchSystem) Process(elapsedMs int64) {
	if !s.Keyboard.IsKeyNewlyDown(hostSwitchKey) || s.InteractionMenu.Open() || s.SlotPanel.Open() || s.Drag.Active || !s.SceneAllows(world.SceneInputSwitchBody) {
		return
	}

	from, ok := s.Controlled()
	if !ok {
		return
	}

	if to, ok := world.NextHost(s.World, from); ok {
		world.Possess(s.World, from, to)
	}
}
