package controls

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/stretchr/testify/assert"
)

func TestTheSpringBeginsAtTheTargetAndSnapsToAFarOne(t *testing.T) {
	var spring cameraSpring

	assert.Equal(t, math.Vector{X: 500, Y: 700}, spring.follow(math.Vector{X: 500, Y: 700}, 8), "the first target is where it is")

	far := math.Vector{X: 500 + 11*constants.TileSize, Y: 700}
	assert.Equal(t, far, spring.follow(far, 8), "a target past the snap distance is jumped to")
	assert.Zero(t, spring.velocity.Len(), "at rest")

	spring.restart()
	assert.Equal(t, math.Vector{X: 10, Y: 10}, spring.follow(math.Vector{X: 10, Y: 10}, 8), "and after a restart")
}

// A body that walks at its full speed is followed by a little under a half of a tile, which is the
// elastic of it, and a body that stops is overshot a little and settled on.
func TestTheSpringLagsAWalkAndOvershootsAStopAndSettles(t *testing.T) {
	var spring cameraSpring
	target := math.Vector{X: 1000, Y: 1000}
	spring.follow(target, 8)

	// Walking east at the speed of a walk with shift held, 0.35 units a millisecond, for three seconds
	const speed = constants.WalkSpeed
	for range 375 {
		target.X += speed * 8
		spring.follow(target, 8)
	}

	lag := target.X - spring.position.X
	expected := 2 * cameraSpringDamping * speed * 1000 / cameraSpringOmega
	// To within a step of the walk: the target moves before the spring does
	assert.InDelta(t, expected, lag, float64(speed)*8+0.5, "behind by 2 times the damping times the speed over the stiffness")
	assert.Less(t, lag, float32(constants.TileSize)/2, "less than half a tile")
	assert.Greater(t, lag, float32(5), "and enough to be seen")

	// It stops: the middle of the view goes past it a little, once, and comes back
	var furthest float32
	for range 400 {
		spring.follow(target, 8)
		furthest = max(furthest, spring.position.X-target.X)
	}

	assert.Greater(t, furthest, float32(0.5), "it goes a little past")
	assert.Less(t, furthest, lag/4, "but only a little")
	assert.InDelta(t, target.X, spring.position.X, 0.01, "and settles on it")
	assert.InDelta(t, target.Y, spring.position.Y, 0.01)
}

// A frame that is long is worked out as several short ones.
func TestTheSpringWorksALongFrameAsShortOnes(t *testing.T) {
	run := func(steps int, ms int64) math.Vector {
		var spring cameraSpring
		spring.follow(math.Vector{X: 100, Y: 100}, 8)
		target := math.Vector{X: 160, Y: 220}
		for range steps {
			spring.follow(target, ms)
		}

		return spring.position
	}

	short, long := run(8, 8), run(1, 64)
	assert.InDelta(t, short.X, long.X, 1e-3)
	assert.InDelta(t, short.Y, long.Y, 1e-3)
}
