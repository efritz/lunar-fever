package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// npcCommandSystem sends every npc to the point in the world that the player clicks on, while
// the cheats display is up: it is there to try out how the npcs move, not to play with. It
// runs before the npc movement system so that an npc sets off in the update it is told to.
type npcCommandSystem struct {
	*client.GameContext
}

func NewNpcCommandSystem(ctx *client.GameContext) system.System {
	return &npcCommandSystem{GameContext: ctx}
}

func (s *npcCommandSystem) Process(elapsedMs int64) {
	// A click while the panel of a locker's slots is open is the panel's
	if !s.Debug.Shows(client.DebugCheats) || !s.Mouse.LeftButtonNewlyDown() || s.SlotPanel.Open() || s.Drag.Active {
		return
	}

	npc.SendTo(s.World, s.Camera.Unproject(s.Mouse.Position()))
}
