package npc

import (
	stdmath "math"
	"math/rand"
	"slices"
	"strconv"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func TestTimeToCollision(t *testing.T) {
	inf := float32(stdmath.Inf(1))

	for _, tc := range []struct {
		name      string
		velocity  math.Vector
		neighbor  avoidanceNeighbor
		expected  float32
		tolerance float32
	}{
		{
			name:      "head on",
			velocity:  v(0.5, 0),
			neighbor:  avoidanceNeighbor{Position: v(200, 0), Velocity: v(-0.5, 0)},
			expected:  (200 - avoidanceRadius) / 1,
			tolerance: 0.01,
		},
		{
			name:      "toward a standing body",
			velocity:  v(0.5, 0),
			neighbor:  avoidanceNeighbor{Position: v(200, 0)},
			expected:  (200 - avoidanceRadius) / 0.5,
			tolerance: 0.01,
		},
		{
			name:     "moving apart",
			velocity: v(-0.5, 0),
			neighbor: avoidanceNeighbor{Position: v(200, 0)},
			expected: inf,
		},
		{
			name:     "passing wide",
			velocity: v(0.5, 0),
			neighbor: avoidanceNeighbor{Position: v(200, 2*avoidanceRadius)},
			expected: inf,
		},
		{
			name:     "same velocity",
			velocity: v(0.5, 0),
			neighbor: avoidanceNeighbor{Position: v(200, 0), Velocity: v(0.5, 0)},
			expected: inf,
		},
		{
			name:     "next to no relative speed",
			velocity: v(avoidanceMinRelativeSpeed/2, 0),
			neighbor: avoidanceNeighbor{Position: v(200, 0)},
			expected: inf,
		},
		{
			name:      "already close and closing",
			velocity:  v(0.5, 0),
			neighbor:  avoidanceNeighbor{Position: v(avoidanceRadius-2, 0)},
			expected:  (avoidanceRadius - 2 - avoidanceContactRadius) / 0.5,
			tolerance: 0.01,
		},
		{
			name:     "already close and opening",
			velocity: v(-0.5, 0),
			neighbor: avoidanceNeighbor{Position: v(avoidanceRadius-2, 0)},
			expected: inf,
		},
		{
			name:     "touching and closing",
			velocity: v(0.5, 0),
			neighbor: avoidanceNeighbor{Position: v(avoidanceContactRadius-1, 0)},
			expected: 0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			actual := timeToCollision(v(0, 0), tc.velocity, []avoidanceNeighbor{tc.neighbor})
			if stdmath.IsInf(float64(tc.expected), 1) {
				assert.True(t, stdmath.IsInf(float64(actual), 1), "expected no collision, got %v", actual)
			} else {
				assert.InDelta(t, tc.expected, actual, float64(tc.tolerance))
			}
		})
	}
}

func TestFirstCollisionPicksEarliest(t *testing.T) {
	neighbors := []avoidanceNeighbor{
		{Entity: entity.Entity{ID: 1}, Position: v(400, 0)},
		{Entity: entity.Entity{ID: 2}, Position: v(-400, 0)},
		{Entity: entity.Entity{ID: 3}, Position: v(200, 0)},
	}

	tm, index := collisionWith(v(0, 0), v(0.5, 0), neighbors)
	assert.Equal(t, 2, index)
	assert.InDelta(t, (200-avoidanceRadius)/0.5, tm, 0.01)

	tm, index = collisionWith(v(0, 0), v(0.5, 0), nil)
	assert.Equal(t, -1, index)
	assert.True(t, stdmath.IsInf(float64(tm), 1))
}

func TestAvoid(t *testing.T) {
	avoidance := world.DefaultAvoidanceTuning()
	const speed, cruise = float32(0.3), float32(0.8)
	everywhere := func(math.Vector) bool { return true }
	nowhere := func(math.Vector) bool { return false }
	preferred := v(speed, 0)

	t.Run("clear way keeps preferred velocity", func(t *testing.T) {
		far := []avoidanceNeighbor{{Position: v(0, 500)}}
		assert.Equal(t, preferred, avoid(&avoidance, v(0, 0), v(0, 0), preferred, approachesTo(nil, v(0, 0), nil), everywhere, true, speed, cruise))
		assert.Equal(t, preferred, avoid(&avoidance, v(0, 0), v(0, 0), preferred, approachesTo(nil, v(0, 0), far), everywhere, true, speed, cruise))
	})

	// A body standing directly ahead, close enough to matter
	ahead := []avoidanceNeighbor{{Position: v(100, 0)}}

	t.Run("sidesteps to the right", func(t *testing.T) {
		result := avoid(&avoidance, v(0, 0), preferred.Muls(cruise), preferred, approachesTo(nil, v(0, 0), ahead), everywhere, true, speed, cruise)
		assert.Greater(t, result.Len(), float32(0), "keeps moving")
		assert.Greater(t, result.Y, float32(0), "with y pointing down, the right is +y")
		assert.GreaterOrEqual(t, timeToCollision(v(0, 0), result.Muls(cruise), ahead), avoidance.MinTimeMs)
	})

	t.Run("without room to sidestep only slows", func(t *testing.T) {
		result := avoid(&avoidance, v(0, 0), preferred.Muls(cruise), preferred, approachesTo(nil, v(0, 0), ahead), nowhere, true, speed, cruise)
		assert.Equal(t, float32(0), result.Y)
		assert.GreaterOrEqual(t, result.X, float32(0))
		assert.Less(t, result.Len(), preferred.Len())
	})

	t.Run("not allowed to sidestep only slows", func(t *testing.T) {
		result := avoid(&avoidance, v(0, 0), preferred.Muls(cruise), preferred, approachesTo(nil, v(0, 0), ahead), everywhere, false, speed, cruise)
		assert.Equal(t, float32(0), result.Y)
		assert.Less(t, result.Len(), preferred.Len())
	})

	t.Run("stops for a body it is touching", func(t *testing.T) {
		touching := []avoidanceNeighbor{{Position: v(avoidanceContactRadius+1, 0)}}
		result := avoid(&avoidance, v(0, 0), v(0, 0), preferred, approachesTo(nil, v(0, 0), touching), nowhere, false, speed, cruise)
		assert.Equal(t, math.Vector{}, result)
	})
}

// Leaving out the neighbors that are out of reach changes no answer that is used: whenever
// a collision comes inside the horizon it is the same one, with the same neighbor, as
// asking of every neighbor finds, and otherwise neither finds one inside the horizon.
func TestNeighborsWithinReachGiveTheCollisionsThatAllOfThemGive(t *testing.T) {
	random := rand.New(rand.NewSource(7))
	s := &npcMovementSystem{World: &world.World{Tuning: world.DefaultTuning()}}
	avoidance := s.Tuning.Avoidance
	npc := entity.Entity{ID: 1000}

	point := func(spread float32) math.Vector {
		return v((random.Float32()*2-1)*spread, (random.Float32()*2-1)*spread)
	}

	kept, left := 0, 0
	for range 2000 {
		position := point(600)
		speed := random.Float32() * 0.2

		neighbors := make([]avoidanceNeighbor, 1+random.Intn(30))
		for i := range neighbors {
			neighbors[i] = avoidanceNeighbor{Entity: entity.Entity{ID: int64(i)}, Position: point(1200), Velocity: point(0.4)}
			if random.Intn(3) == 0 {
				neighbors[i].Velocity = math.Vector{}
			}
		}

		// The npc itself is in the crowd, as it is in the game, on top of where it asks from.
		s.crowd = crowdOf(append(slices.Clone(neighbors), avoidanceNeighbor{Entity: npc, Position: position})...)

		reach := s.withinReach(npc, position, speed)
		kept, left = kept+len(reach), left+len(neighbors)-len(reach)

		for i, neighbor := range reach {
			assert.Equal(t, neighbors[neighbor.Entity.ID], neighbor)
			if i > 0 {
				assert.Less(t, reach[i-1].Entity.ID, neighbor.Entity.ID, "in the order of their ids")
			}
		}

		// Velocities no faster than the speed, the fastest among them, and standing still
		for j := range 8 {
			velocity := math.UnitVector(random.Float32() * 2 * stdmath.Pi).Muls(speed * float32(j) / 7)

			all, allIndex := collisionWith(position, velocity, neighbors)
			near, nearIndex := collisionWith(position, velocity, reach)

			if all < avoidance.HorizonMs {
				assert.Equal(t, all, near)
				assert.Equal(t, neighbors[allIndex], reach[nearIndex])
			} else {
				assert.GreaterOrEqual(t, near, avoidance.HorizonMs)
			}
		}
	}

	assert.NotZero(t, kept, "some neighbors are in reach")
	assert.Greater(t, left, kept, "and most of them, scattered this far, are not")
}

// BenchmarkAvoid is an npc with a few bodies in reach, one of them in its way, so that every
// velocity it weighs is asked of every body.
func BenchmarkAvoid(b *testing.B) {
	avoidance := world.DefaultAvoidanceTuning()
	const speed, cruise = float32(0.3), float32(0.8)
	everywhere := func(math.Vector) bool { return true }
	preferred := v(speed, 0)

	for _, count := range []int{2, 6, 12} {
		neighbors := make([]avoidanceNeighbor, count)
		for i := range neighbors {
			neighbors[i] = avoidanceNeighbor{
				Entity:   entity.Entity{ID: int64(i)},
				Position: v(90+float32(i)*40, float32(i%5-2)*45),
				Velocity: v(-0.1*float32(i%3), 0.05*float32(i%4-1)),
			}
		}

		approaches := approachesTo(nil, v(0, 0), neighbors)

		b.Run(strconv.Itoa(count), func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				avoid(&avoidance, v(0, 0), preferred.Muls(cruise), preferred, approaches, everywhere, true, speed, cruise)
			}
		})
	}
}

// collisionWith is when a body moving at a velocity from a position first meets one of the
// neighbors, and which: firstApproach, with the approaches worked out in the same breath.
func collisionWith(position, velocity math.Vector, neighbors []avoidanceNeighbor) (float32, int) {
	return firstApproach(approachesTo(nil, position, neighbors), velocity)
}

func timeToCollision(position, velocity math.Vector, neighbors []avoidanceNeighbor) float32 {
	t, _ := collisionWith(position, velocity, neighbors)
	return t
}
