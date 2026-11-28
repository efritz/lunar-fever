package gameplay

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/stretchr/testify/assert"
)

func TestNpcBehaviorBadges(t *testing.T) {
	for _, tc := range []struct {
		behavior  NpcBehavior
		letter    string
		stepAside bool
		giveWay   bool
	}{
		{NpcBehaviorReroute, "R", true, true},
		{NpcBehaviorWait, "W", true, true},
		{NpcBehaviorHold, "H", false, false},
		{NpcBehaviorShove, "S", false, false},
	} {
		t.Run(tc.letter, func(t *testing.T) {
			assert.Equal(t, tc.letter, tc.behavior.Letter())
			assert.Equal(t, tc.stepAside, tc.behavior.stepsAside())
			assert.Equal(t, tc.giveWay, tc.behavior.givesWay())
			assert.Equal(t, float32(1), tc.behavior.Color().A)
		})
	}

	// Every behavior has a badge color of its own
	colors := map[[3]float32]NpcBehavior{}
	for _, behavior := range []NpcBehavior{NpcBehaviorReroute, NpcBehaviorWait, NpcBehaviorHold, NpcBehaviorShove} {
		c := behavior.Color()
		key := [3]float32{c.R, c.G, c.B}
		_, dup := colors[key]
		assert.False(t, dup, "behavior %d shares a color", behavior)
		colors[key] = behavior
	}

	// An unknown behavior is drawn as the default
	assert.Equal(t, "R", NpcBehavior(42).Letter())
	assert.Equal(t, NpcBehaviorReroute.Color(), NpcBehavior(42).Color())
}

func TestBehaviorBadgePosition(t *testing.T) {
	x, y := behaviorBadgePosition(v(100, 200))
	assert.Equal(t, float32(110), x)
	assert.Equal(t, float32(176), y)
}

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

	tm, index := firstCollision(v(0, 0), v(0.5, 0), neighbors)
	assert.Equal(t, 2, index)
	assert.InDelta(t, (200-avoidanceRadius)/0.5, tm, 0.01)

	tm, index = firstCollision(v(0, 0), v(0.5, 0), nil)
	assert.Equal(t, -1, index)
	assert.True(t, stdmath.IsInf(float64(tm), 1))
}

func TestAvoid(t *testing.T) {
	const speed, cruise = float32(0.3), float32(0.8)
	everywhere := func(math.Vector) bool { return true }
	nowhere := func(math.Vector) bool { return false }
	preferred := v(speed, 0)

	t.Run("clear way keeps preferred velocity", func(t *testing.T) {
		far := []avoidanceNeighbor{{Position: v(0, 500)}}
		assert.Equal(t, preferred, avoid(v(0, 0), v(0, 0), preferred, nil, everywhere, true, speed, cruise))
		assert.Equal(t, preferred, avoid(v(0, 0), v(0, 0), preferred, far, everywhere, true, speed, cruise))
	})

	// A body standing directly ahead, close enough to matter
	ahead := []avoidanceNeighbor{{Position: v(100, 0)}}

	t.Run("sidesteps to the right", func(t *testing.T) {
		result := avoid(v(0, 0), preferred.Muls(cruise), preferred, ahead, everywhere, true, speed, cruise)
		assert.Greater(t, result.Len(), float32(0), "keeps moving")
		assert.Greater(t, result.Y, float32(0), "with y pointing down, the right is +y")
		assert.GreaterOrEqual(t, timeToCollision(v(0, 0), result.Muls(cruise), ahead), avoidanceMinTimeMs)
	})

	t.Run("without room to sidestep only slows", func(t *testing.T) {
		result := avoid(v(0, 0), preferred.Muls(cruise), preferred, ahead, nowhere, true, speed, cruise)
		assert.Equal(t, float32(0), result.Y)
		assert.GreaterOrEqual(t, result.X, float32(0))
		assert.Less(t, result.Len(), preferred.Len())
	})

	t.Run("not allowed to sidestep only slows", func(t *testing.T) {
		result := avoid(v(0, 0), preferred.Muls(cruise), preferred, ahead, everywhere, false, speed, cruise)
		assert.Equal(t, float32(0), result.Y)
		assert.Less(t, result.Len(), preferred.Len())
	})

	t.Run("stops for a body it is touching", func(t *testing.T) {
		touching := []avoidanceNeighbor{{Position: v(avoidanceContactRadius+1, 0)}}
		result := avoid(v(0, 0), v(0, 0), preferred, touching, nowhere, false, speed, cruise)
		assert.Equal(t, math.Vector{}, result)
	})
}
