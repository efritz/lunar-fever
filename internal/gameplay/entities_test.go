package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The navigation mesh is inset for a body no larger than maps.AgentRadius.
func TestScientistBodyFitsTheAgentRadius(t *testing.T) {
	body := newScientistBody()
	require.Len(t, body.Fixtures, 1)

	furthest := float32(0)
	for i := range body.Fixtures[0].Vertices {
		furthest = max(furthest, body.Fixtures[0].VertexInWorldSpace(body, i).Sub(body.Position).Len())
	}

	assert.LessOrEqual(t, furthest, maps.AgentRadius)
	assert.Greater(t, furthest, float32(maps.AgentApothem))

	x1, y1, x2, y2 := body.NonorientedBound()
	assert.InDelta(t, 2*maps.AgentApothem, x2-x1, 1e-3)
	assert.InDelta(t, 2*maps.AgentApothem, y2-y1, 1e-3)
}

// The mesh is also inset for how far a wall's body reaches past the tile edge it is on.
func TestWallBodiesStayWithinTheirProtrusion(t *testing.T) {
	sim := NewSimulation(NewSimulationTestMap())
	reach := float32(maps.WallInset + maps.WallHalfThickness)

	walls := 0
	for _, entity := range sim.ctx.PhysicsCollection.Entities() {
		component, ok := sim.ctx.PhysicsComponentManager.GetComponent(entity)
		require.True(t, ok)
		if component.Body.Name != "wall" && component.Body.Name != "door" {
			continue
		}
		walls++

		// A wall runs along one tile edge. Across its thickness it reaches the same distance
		// to either side of the middle of its body, and one side of it lies on that edge's
		// far side by no more than the protrusion.
		x1, y1, x2, y2 := component.Body.CoverBound()
		thin1, thin2 := x1, x2
		if x2-x1 > y2-y1 {
			thin1, thin2 = y1, y2
		}

		assert.InDelta(t, 2*maps.WallHalfThickness, thin2-thin1, 1e-3)

		edge := float32(int((thin1+thin2)/2/maps.TileSize+0.5)) * maps.TileSize
		assert.LessOrEqual(t, edge-thin1, reach+1e-3, "%s at %v", component.Body.Name, component.Body.Position)
		assert.LessOrEqual(t, thin2-edge, reach+1e-3, "%s at %v", component.Body.Name, component.Body.Position)
	}

	assert.NotZero(t, walls)
}
