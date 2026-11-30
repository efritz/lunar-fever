package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The navigation mesh is inset for a body no larger than constants.AgentRadius.
func TestScientistBodyFitsTheAgentRadius(t *testing.T) {
	body := NewScientistBody()
	require.Len(t, body.Fixtures, 1)

	furthest := float32(0)
	for i := range body.Fixtures[0].Vertices {
		furthest = max(furthest, body.Fixtures[0].VertexInWorldSpace(body, i).Sub(body.Position).Len())
	}

	assert.LessOrEqual(t, furthest, constants.AgentRadius)
	assert.Greater(t, furthest, float32(constants.AgentApothem))

	bounds := body.NonorientedBound()
	assert.InDelta(t, 2*constants.AgentApothem, bounds.Width(), 1e-3)
	assert.InDelta(t, 2*constants.AgentApothem, bounds.Height(), 1e-3)
}

// The mesh is also inset for how far a wall's body reaches past the tile edge it is on.
func TestWallBodiesStayWithinTheirProtrusion(t *testing.T) {
	sim := newTestScene()
	reach := float32(constants.WallInset + constants.WallHalfThickness)

	walls := 0
	for _, entity := range sim.ctx.PhysicsCollection.Entities() {
		component, ok := sim.ctx.PhysicsComponentManager.GetComponent(entity)
		require.True(t, ok)
		if component.Body.Name != constants.KindWall && component.Body.Name != constants.KindDoor {
			continue
		}
		walls++

		// A wall runs along one tile edge. Across its thickness it reaches the same distance
		// to either side of the middle of its body, and one side of it lies on that edge's
		// far side by no more than the protrusion.
		bounds := component.Body.CoverBound()
		x1, y1, x2, y2 := bounds.Min.X, bounds.Min.Y, bounds.Max.X, bounds.Max.Y
		thin1, thin2 := x1, x2
		if x2-x1 > y2-y1 {
			thin1, thin2 = y1, y2
		}

		assert.InDelta(t, 2*constants.WallHalfThickness, thin2-thin1, 1e-3)

		edge := float32(int((thin1+thin2)/2/constants.TileSize+0.5)) * constants.TileSize
		assert.LessOrEqual(t, edge-thin1, reach+1e-3, "%s at %v", component.Body.Name, component.Body.Position)
		assert.LessOrEqual(t, thin2-edge, reach+1e-3, "%s at %v", component.Body.Name, component.Body.Position)
	}

	assert.NotZero(t, walls)
}

func TestCreateEntitiesJoinTheirCollections(t *testing.T) {
	ctx, player := testWorld(t)
	rover := CreateRover(ctx, v(10, 20))

	assert.Equal(t, []entity.Entity{player}, ctx.ScientistCollection.Entities())
	assert.Equal(t, []entity.Entity{rover}, ctx.RoverCollection.Entities())
	assert.ElementsMatch(t, []entity.Entity{player, rover}, ctx.PhysicsCollection.Entities())
	assert.Empty(t, ctx.NpcCollection.Entities(), "the player is not steered")
}
