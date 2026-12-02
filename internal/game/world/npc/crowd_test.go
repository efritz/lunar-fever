package npc

import (
	"math/rand"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// What a crowd gives for a place holds every body within the distance of it, in the order
// of their ids, and never the one that asks: whatever is asked of those is what asking of
// every body would have answered.
func TestCrowdAroundHoldsEveryBodyWithinTheDistance(t *testing.T) {
	random := rand.New(rand.NewSource(11))

	for round := range 300 {
		// A crowd in one place, one spread over a base, and one over a base far larger
		// than anything asked about.
		spread := []float32{60, 1500, 20000}[round%3]
		point := func() math.Vector {
			return v((random.Float32()*2-1)*spread, (random.Float32()*2-1)*spread)
		}

		neighbors := make([]avoidanceNeighbor, random.Intn(60))
		for i := range neighbors {
			neighbors[i] = avoidanceNeighbor{Entity: entity.Entity{ID: int64(10 + 2*i)}, Position: point(), Velocity: v(random.Float32(), 0)}
		}
		c := crowdOf(neighbors...)

		for range 20 {
			center, distance := point(), random.Float32()*600
			except := entity.Entity{ID: int64(10 + 2*random.Intn(61))}

			around := c.around(except, center, distance)
			for i, neighbor := range around {
				require.NotEqual(t, except, neighbor.Entity)
				require.Equal(t, neighbors[(neighbor.Entity.ID-10)/2], neighbor, "as the body is")
				if i > 0 {
					require.Less(t, around[i-1].Entity.ID, neighbor.Entity.ID, "in the order of their ids")
				}
			}

			for _, neighbor := range neighbors {
				if neighbor.Entity != except && neighbor.Position.Sub(center).Len() <= distance {
					require.Contains(t, around, neighbor)
				}
			}
		}
	}
}

func TestCrowdAroundLeavesOutBodiesFarFromThePlace(t *testing.T) {
	near, far := neighborAt(3, v(100, 100)), neighborAt(5, v(9000, 100))
	c := crowdOf(near, far, neighborAt(7, v(4000, 4000)), neighborAt(9, v(100, 9000)))

	assert.Equal(t, []avoidanceNeighbor{near}, c.around(nobody, v(120, 100), 50))
	assert.Equal(t, []avoidanceNeighbor{far}, c.around(nobody, v(9000, 90), 50))
	assert.Empty(t, c.around(near.Entity, v(120, 100), 50))
}

func TestCrowdFind(t *testing.T) {
	c := crowdOf(neighborAt(3, v(100, 100)), neighborAt(9, v(9000, 100)), neighborAt(5, v(300, 100)))

	found, ok := c.find(9)
	require.True(t, ok)
	assert.Equal(t, neighborAt(9, v(9000, 100)), found)

	_, ok = c.find(4)
	assert.False(t, ok)

	_, ok = crowdOf().find(9)
	assert.False(t, ok)
}

// The crowd knows a speed that none of its bodies passes, as each is filed and as each is
// steered afterward.
func TestCrowdFastest(t *testing.T) {
	slow, fast := neighborAt(3, v(100, 100)), neighborAt(5, v(300, 100))
	slow.Velocity, fast.Velocity = v(0.1, 0), v(0, -0.3)

	c := crowdOf(slow, fast)
	assert.InDelta(t, 0.3, c.fastest, 1e-6)

	c.sped(v(0.2, 0))
	assert.InDelta(t, 0.3, c.fastest, 1e-6)
	c.sped(v(0.4, 0))
	assert.InDelta(t, 0.4, c.fastest, 1e-6)

	c.reset()
	c.file()
	assert.Zero(t, c.fastest)
	assert.Empty(t, c.around(nobody, v(100, 100), 1000))
}
