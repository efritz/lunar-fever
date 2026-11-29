package client

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// behaviorColor returns the color of an npc's badge: blue for one that finds another way around a
// body, green for one that waits for it, amber for one that stays on its line, and red for
// one that walks into it.
func behaviorColor(b world.NpcBehavior) rendering.Color {
	switch b {
	case world.NpcBehaviorWait:
		return rendering.Color{R: 0.35, G: 0.9, B: 0.4, A: 1}
	case world.NpcBehaviorHold:
		return rendering.Color{R: 1, G: 0.75, B: 0.1, A: 1}
	case world.NpcBehaviorShove:
		return rendering.Color{R: 1, G: 0.3, B: 0.25, A: 1}
	default:
		return rendering.Color{R: 0.45, G: 0.75, B: 1, A: 1}
	}
}

// behaviorBadgeSize is the width and height of the badge drawn on an npc.
const behaviorBadgeSize = float32(14)

// behaviorBadgePosition returns the top left corner of the badge of an npc at the given
// position. The badge sits on the top right corner of the sprite and does not turn with it.
func behaviorBadgePosition(position math.Vector) (x, y float32) {
	return position.X + 10, position.Y - 24
}
