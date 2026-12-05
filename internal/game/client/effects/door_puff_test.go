package effects

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

// A door that opens or shuts stirs the dust beside it, and one that is far from it is left.
func TestADoorMovingPuffsTheDustBesideIt(t *testing.T) {
	ctx, _ := clienttest.GameContext(t)

	door := maps.EdgeRef{Row: 2, Col: 3, Edge: maps.EastEdge}
	middle := math.Vector{X: 4 * 64, Y: 2*64 + 32}

	d := &Dust{GameContext: ctx, model: stillDust(middle.Add(math.Vector{X: 20}), middle.Add(math.Vector{X: 400}))}
	d.Init()

	ctx.DoorOpened.Publish(world.DoorOpenedEvent{EdgeRef: door})
	assert.Greater(t, d.model.motes[0].vel.X, float32(20), "pushed from the door")
	assert.Zero(t, d.model.motes[1].vel, "and the dust far from it is left")

	d.model.motes[0].vel = math.Vector{}
	ctx.DoorShut.Publish(world.DoorShutEvent{EdgeRef: door})
	assert.Greater(t, d.model.motes[0].vel.X, float32(20))
}
