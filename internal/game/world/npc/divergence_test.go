package npc_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An npc follows the nodes it searched for until they are half a second old, and nothing
// tells it that a search would now give it others. This runs a crowd with every way that
// was followed also searched for afresh, and holds how seldom the two differ: the nodes
// are kept because they nearly always are the ones a search would find.
func TestFollowedWaysAreNearlyAlwaysTheWaysASearchWouldGive(t *testing.T) {
	scene := worldtest.NewTestMapScene()

	// Places in every room and corridor of the test map. Each npc starts at one and walks
	// from place to place, a different number of places on each time, so that they keep
	// meeting in the doorways.
	places := []maps.Tile{
		{Row: 4, Col: 2}, {Row: 4, Col: 9}, {Row: 1, Col: 1}, {Row: 2, Col: 9}, {Row: 4, Col: 4}, {Row: 7, Col: 8},
		{Row: 4, Col: 8}, {Row: 1, Col: 10}, {Row: 3, Col: 5}, {Row: 2, Col: 2}, {Row: 2, Col: 4}, {Row: 3, Col: 10},
	}

	type walker struct {
		actor *worldtest.Actor
		place int
		step  int
	}

	var walkers []*walker
	for i, place := range places {
		walkers = append(walkers, &walker{
			actor: scene.AddNpc(maps.TileCenter(place.Row, place.Col)),
			place: i,
			step:  1 + i%5,
		})
	}

	var given, followed, otherNodes, longer int
	oldest := int64(0)

	scene.Run(60000, func() {
		for _, w := range walkers {
			// One that has arrived, or has given its target up, is sent on to the next
			if w.actor.Path.Target == nil {
				w.place = (w.place + w.step) % len(places)
				target := maps.TileCenter(places[w.place].Row, places[w.place].Col)
				w.actor.Path.Target = &target

				continue
			}

			way, ok := npc.CompareHeldWay(scene.World, w.actor.Path)
			if !ok {
				continue
			}

			given++
			if !way.Followed {
				assert.True(t, way.SameNodes, "a way that was just searched for is the way a search gives")
				continue
			}

			followed++
			oldest = max(oldest, way.AgeMs)

			if !way.SameNodes {
				otherNodes++
			}
			if way.Length > way.FreshLength*1.02+1 {
				longer++
			}
		}
	})

	// The crowd is one that walks, and most of its ways are followed and not searched for
	require.Greater(t, given, 20000)
	assert.Greater(t, followed*10, given*8, "%d of %d ways were followed", followed, given)
	assert.Less(t, oldest, scene.World.Tuning.Steering.RouteRefreshMs, "no nodes are followed for longer than they are kept")

	// Measured at 0.45% and 0.05% when this was written. A change that takes these past the
	// bounds has made the nodes an npc holds go stale, and it walks ways that are no
	// longer the ones it would choose.
	assert.Less(t, otherNodes*100, followed, "%d of %d followed ways pass through other nodes than a search gives", otherNodes, followed)
	assert.Less(t, longer*200, followed, "%d of %d followed ways are more than 2%% longer than a search gives", longer, followed)

	t.Logf("%d ways, %d followed, %d through other nodes, %d longer", given, followed, otherNodes, longer)
}
