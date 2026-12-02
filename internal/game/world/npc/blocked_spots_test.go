package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPathfindingComponentBlockedSpots(t *testing.T) {
	component := &PathfindingComponent{}
	assert.Empty(t, component.BlockedSpots())

	blockSpot(component, v(100, 100))
	require.Len(t, component.blockedSpots, 1)
	assert.Equal(t, blockedSpotReach, component.blockedSpots[0].Reach)
	assert.Equal(t, blockedSpotGraceMs, component.blockedSpots[0].remainingMs)

	// Blocked again near the same place widens the spot and follows the body
	blockSpot(component, v(110, 100))
	require.Len(t, component.blockedSpots, 1)
	assert.Equal(t, blockedSpotReach+blockedSpotReachStep, component.blockedSpots[0].Reach)
	assert.Equal(t, v(110, 100), component.blockedSpots[0].Position)

	// The reach stops growing
	for range 20 {
		blockSpot(component, v(110, 100))
	}
	assert.Equal(t, maxBlockedSpotReach, component.blockedSpots[0].Reach)

	// Somewhere else is a spot of its own
	blockSpot(component, v(300, 100))
	assert.Equal(t, []math.Vector{v(110, 100), v(300, 100)}, component.BlockedSpots())
}

func TestReleaseSpots(t *testing.T) {
	component := &PathfindingComponent{}
	blockSpot(component, v(100, 100))
	blockSpot(component, v(300, 100))

	// A body standing at the first spot keeps it while the other runs out
	occupied := crowdOf(avoidanceNeighbor{Position: v(105, 100)}, avoidanceNeighbor{Position: v(5000, 100)})
	releaseSpots(component, occupied, nobody, blockedSpotGraceMs/2)
	assert.Len(t, component.blockedSpots, 2)

	releaseSpots(component, occupied, nobody, blockedSpotGraceMs/2)
	assert.Equal(t, []math.Vector{v(100, 100)}, component.BlockedSpots())
	assert.Equal(t, blockedSpotGraceMs, component.blockedSpots[0].remainingMs)

	// Once the body leaves the spot is released after the grace period
	releaseSpots(component, crowdOf(), nobody, blockedSpotGraceMs-1)
	assert.Len(t, component.blockedSpots, 1)
	releaseSpots(component, crowdOf(), nobody, 1)
	assert.Empty(t, component.blockedSpots)
}
