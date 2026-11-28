package world

import "github.com/efritz/lunar-fever/internal/common/math"

// SendNpcsTo gives every npc the given target. Each npc then picks a place of its own near it.
func SendNpcsTo(ctx *World, target math.Vector) {
	for _, entity := range ctx.NpcCollection.Entities() {
		if component, ok := ctx.PathfindingComponentManager.GetComponent(entity); ok {
			target := target
			component.Target = &target
		}
	}
}
