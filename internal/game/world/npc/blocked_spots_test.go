package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPathfindingComponentBlockedSpots(t *testing.T) {
	tuning := world.DefaultPatienceTuning()
	component := &PathfindingComponent{}
	assert.Empty(t, component.BlockedSpots())

	blockSpot(component, v(100, 100), &tuning)
	require.Len(t, component.blockedSpots, 1)
	assert.Equal(t, blockedSpotReach, component.blockedSpots[0].Reach)
	assert.Equal(t, tuning.SpotGraceMs, component.blockedSpots[0].remainingMs)

	// Blocked again near the same place widens the spot and follows the body
	blockSpot(component, v(110, 100), &tuning)
	require.Len(t, component.blockedSpots, 1)
	assert.Equal(t, blockedSpotReach+tuning.SpotReachStep, component.blockedSpots[0].Reach)
	assert.Equal(t, v(110, 100), component.blockedSpots[0].Position)

	// The reach stops growing
	for range 20 {
		blockSpot(component, v(110, 100), &tuning)
	}
	assert.Equal(t, tuning.SpotMaxReach, component.blockedSpots[0].Reach)

	// Somewhere else is a spot of its own
	blockSpot(component, v(300, 100), &tuning)
	assert.Equal(t, []math.Vector{v(110, 100), v(300, 100)}, component.BlockedSpots())
}

func TestReleaseSpots(t *testing.T) {
	tuning := world.DefaultPatienceTuning()
	component := &PathfindingComponent{}
	blockSpot(component, v(100, 100), &tuning)
	blockSpot(component, v(300, 100), &tuning)

	// A body standing at the first spot keeps it while the other runs out
	occupied := crowdOf(avoidanceNeighbor{Position: v(105, 100)}, avoidanceNeighbor{Position: v(5000, 100)})
	releaseSpots(component, occupied, nobody, tuning.SpotGraceMs/2, &tuning)
	assert.Len(t, component.blockedSpots, 2)

	releaseSpots(component, occupied, nobody, tuning.SpotGraceMs/2, &tuning)
	assert.Equal(t, []math.Vector{v(100, 100)}, component.BlockedSpots())
	assert.Equal(t, tuning.SpotGraceMs, component.blockedSpots[0].remainingMs)

	// Once the body leaves the spot is released after the grace period
	releaseSpots(component, crowdOf(), nobody, tuning.SpotGraceMs-1, &tuning)
	assert.Len(t, component.blockedSpots, 1)
	releaseSpots(component, crowdOf(), nobody, 1, &tuning)
	assert.Empty(t, component.blockedSpots)
}

func TestBlockedSpotsFollowTheTuning(t *testing.T) {
	tuning := world.DefaultPatienceTuning()
	tuning.SpotMaxReach, tuning.SpotGraceMs = blockedSpotReach+1, 100

	component := &PathfindingComponent{}
	blockSpot(component, v(100, 100), &tuning)
	blockSpot(component, v(100, 100), &tuning)
	assert.Equal(t, tuning.SpotMaxReach, component.blockedSpots[0].Reach, "the reach is held to the number of the tuning")

	releaseSpots(component, crowdOf(), nobody, 100, &tuning)
	assert.Empty(t, component.blockedSpots, "and so is how long a spot is kept")
}
