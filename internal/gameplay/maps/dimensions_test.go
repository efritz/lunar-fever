package maps

import (
	stdmath "math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAgentRadiusCoversTheCollider(t *testing.T) {
	// The vertices of an octagon are further out than the middles of its sides
	circumradius := AgentApothem / stdmath.Cos(stdmath.Pi/8)

	assert.GreaterOrEqual(t, float64(AgentRadius), circumradius)
	assert.Less(t, float64(AgentRadius), circumradius+0.5, "the radius is rounded up to the mesh's grid, and no more")
}

func TestObstacleExtentsKeepAnAgentOffTheWalls(t *testing.T) {
	assert.Equal(t, float32(WallInset+WallHalfThickness), wallProtrusion)
	assert.Greater(t, obstacleExtents, AgentRadius+wallProtrusion)

	// Triangulation compares vertices exactly, which relies on the mesh being on half units
	assert.Equal(t, float64(obstacleExtents*2), stdmath.Round(float64(obstacleExtents*2)))

	// A one-tile corridor must stay navigable
	assert.Equal(t, float32(4), TileSize-2*obstacleExtents)
}
