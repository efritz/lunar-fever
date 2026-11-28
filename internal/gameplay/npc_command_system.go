package gameplay

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
)

// npcCommandSystem sends every npc to the point in the world that the player clicks on. It
// runs before the npc movement system so that an npc sets off in the update it is told to.
type npcCommandSystem struct {
	*GameContext
}

func NewNpcCommandSystem(ctx *GameContext) system.System {
	return &npcCommandSystem{GameContext: ctx}
}

func (s *npcCommandSystem) Init() {}
func (s *npcCommandSystem) Exit() {}

func (s *npcCommandSystem) Process(elapsedMs int64) {
	if !s.Mouse.LeftButtonNewlyDown() {
		return
	}

	sendNpcsTo(s.GameContext, math.Vector{
		X: s.Camera.Unprojectx(float32(s.Mouse.X())),
		Y: s.Camera.UnprojectY(float32(s.Mouse.Y())),
	})
}

// sendNpcsTo gives every npc the given target. Each npc then picks a place of its own near it.
func sendNpcsTo(ctx *GameContext, target math.Vector) {
	for _, entity := range ctx.NpcCollection.Entities() {
		if component, ok := ctx.PathfindingComponentManager.GetComponent(entity); ok {
			target := target
			component.Target = &target
		}
	}
}
