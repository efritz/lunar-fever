package navmesh

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
)

func TestObstacleExtentsKeepAnAgentOffTheWalls(t *testing.T) {
	assert.Equal(t, float32(maps.WallInset+maps.WallHalfThickness), wallProtrusion)
	assert.Greater(t, obstacleExtents, maps.AgentRadius+wallProtrusion)

	// Triangulation compares vertices exactly, which relies on the mesh being on half units
	assert.Equal(t, float64(obstacleExtents*2), stdmath.Round(float64(obstacleExtents*2)))

	// A one-tile corridor must stay navigable
	assert.Equal(t, float32(4), maps.TileSize-2*obstacleExtents)
}
