package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// SendTo gives every npc the given target. Each npc then picks a place of its own near it.
func SendTo(ctx *world.World, target math.Vector) {
	components := NewComponents(ctx)
	for _, entity := range ctx.NpcCollection.Entities() {
		if component, ok := components.GetComponent(entity); ok {
			target := target
			component.Target = &target
		}
	}
}
