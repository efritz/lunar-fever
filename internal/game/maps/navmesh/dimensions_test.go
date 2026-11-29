package navmesh

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/stretchr/testify/assert"
)

func TestObstacleExtentsKeepAnAgentOffTheWalls(t *testing.T) {
	assert.Equal(t, float32(constants.WallInset+constants.WallHalfThickness), wallProtrusion)
	assert.Greater(t, obstacleExtents, constants.AgentRadius+wallProtrusion)

	// Triangulation compares vertices exactly, which relies on the mesh being on half units
	assert.Equal(t, float64(obstacleExtents*2), stdmath.Round(float64(obstacleExtents*2)))

	// A one-tile corridor must stay navigable
	assert.Equal(t, float32(4), constants.TileSize-2*obstacleExtents)
}
