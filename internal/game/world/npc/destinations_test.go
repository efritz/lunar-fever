package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math/mathtest"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
)

func TestDestination(t *testing.T) {
	sim, s := testMovementSystem(t)
	target := maps.TileCenter(11, 8)

	npc, _ := placeNpc(sim.npc, maps.TileCenter(9, 5))
	mathtest.AssertVectorNear(t, target, s.destination(npc, maps.TileCenter(9, 5), target), 1e-3, "a free target is its own destination")

	// Another npc already walking to the target pushes this one to a place of its own
	other := sim.addNpc()
	_, otherPath := placeNpc(other, maps.TileCenter(12, 4))
	otherPath.Target = &target
	otherPath.destination.position = &target

	destination := s.destination(npc, maps.TileCenter(9, 5), target)
	assert.GreaterOrEqual(t, destination.Sub(target).Len(), float32(destinationSpacing)-1e-3)
	assert.LessOrEqual(t, destination.Sub(target).Len(), float32(destinationRings)*destinationSpacing)
	assert.LessOrEqual(t, sim.offMeshDistance(destination), constants.WalkableTolerance)
}

func TestDestinationOccupied(t *testing.T) {
	sim, s := testMovementSystem(t)
	spot := maps.TileCenter(3, 8)

	other := sim.addNpc()
	otherEntity, otherPath := placeNpc(other, spot)

	npc := sim.npc.entity
	idle := crowdOf(avoidanceNeighbor{Entity: otherEntity, Position: spot})

	s.crowd = idle
	assert.True(t, s.destinationOccupied(npc, spot), "an idle npc is standing there")
	assert.False(t, s.destinationOccupied(npc, maps.TileCenter(1, 10)), "nobody is standing over there")
	assert.False(t, s.destinationOccupied(otherEntity, spot), "an npc is not in the way of itself")

	s.crowd = crowdOf(avoidanceNeighbor{Entity: otherEntity, Position: spot, Velocity: v(0.2, 0)})
	assert.False(t, s.destinationOccupied(npc, spot), "a moving body is passing through")

	target := maps.TileCenter(1, 1)
	otherPath.Target = &target
	s.crowd = idle
	assert.False(t, s.destinationOccupied(npc, spot), "an npc on its way somewhere is not standing")

	// A body without pathfinding, such as the player, stands wherever it stops
	assert.True(t, s.standing(avoidanceNeighbor{Entity: entity.Entity{ID: 99999}, Position: spot}))
}

func TestAbs(t *testing.T) {
	assert.Equal(t, 3, abs(-3))
	assert.Equal(t, 3, abs(3))
	assert.Equal(t, 0, abs(0))
}
