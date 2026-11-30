package client

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
)

func TestBehaviorColors(t *testing.T) {
	behaviors := []npc.Behavior{
		npc.BehaviorReroute,
		npc.BehaviorWait,
		npc.BehaviorHold,
		npc.BehaviorShove,
	}

	// Every behavior has an opaque badge color of its own
	colors := map[[3]float32]npc.Behavior{}
	for _, behavior := range behaviors {
		c := behaviorColor(behavior)
		assert.Equal(t, float32(1), c.A)

		key := [3]float32{c.R, c.G, c.B}
		_, dup := colors[key]
		assert.False(t, dup, "behavior %d shares a color", behavior)
		colors[key] = behavior
	}
}

func TestBehaviorColorOfUnknownBehavior(t *testing.T) {
	assert.Equal(t, behaviorColor(npc.BehaviorReroute), behaviorColor(npc.Behavior(42)))
}

func TestBehaviorBadgePosition(t *testing.T) {
	x, y := behaviorBadgePosition(math.Vector{X: 100, Y: 200})
	assert.Equal(t, float32(110), x)
	assert.Equal(t, float32(176), y)
}
