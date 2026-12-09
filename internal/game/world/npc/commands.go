package npc

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// SendTo gives every npc the given target, infected or not. Each npc then picks a place of its
// own near it. It is how a test and the console herd a crowd: the click of the player is OrderTo.
func SendTo(ctx *world.World, target math.Vector) {
	send(ctx, target, false)
}

// OrderTo gives the given target to every infected npc, which are the bodies the fever commands, and
// to no other: a human that is not infected keeps to its routine. Each then picks a place of its
// own near it.
func OrderTo(ctx *world.World, target math.Vector) {
	send(ctx, target, true)
}

func send(ctx *world.World, target math.Vector, infectedOnly bool) {
	components := NewComponents(ctx)
	for _, entity := range ctx.NpcCollection.Entities() {
		if infectedOnly && !ctx.Infected(entity) {
			continue
		}

		if component, ok := components.GetComponent(entity); ok {
			target := target
			component.Target = &target
		}
	}
}
