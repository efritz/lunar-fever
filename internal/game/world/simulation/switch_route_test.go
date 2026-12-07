package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A switch placed by a scenario beside the doorway between rooms A and B of the test map shuts
// that doorway to the plan of the npc, which goes round through room C and does not wait at it.
func TestAScenarioWithASwitchBesideADoorwayHasTheNpcGoRound(t *testing.T) {
	sim := OnMap(maps.NewTestMap())

	doorway := maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}
	nearest, lowest := float32(1e9), float32(0)

	result := sim.Run(Scenario{
		Name:       "round a switch",
		Start:      maps.TileCenter(3, 2),
		Inputs:     []Input{click(0, 3, 9)},
		DurationMs: 40000,
		Base:       level.Level{Switches: []maps.Tile{{Row: 3, Col: 4}}},
		Each: func(ctx *world.World, _ int64) {
			require.False(t, ctx.DoorHeld(doorway))

			center, _ := ctx.DoorwayCenter(doorway)
			for _, entity := range ctx.NpcCollection.Entities() {
				if physics, ok := ctx.PhysicsComponentManager.GetComponent(entity); ok {
					nearest = min(nearest, physics.Body.Position.Sub(center).Len())
					lowest = max(lowest, physics.Body.Position.Y)
				}
			}
		},
	})

	require.Empty(t, result.Problems)
	require.NotEmpty(t, result.Tracks)
	assertArrived(t, result.Tracks[0], 40000)
	assert.Greater(t, lowest, float32(8*64), "it went down into room C")
	assert.Greater(t, nearest, float32(64), "and never walked up to the doorway")
}
