package walking_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/common/math/mathtest"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
)

func TestSteerBodySettlesAtWalkingVelocity(t *testing.T) {
	body := world.NewScientistBody()
	direction := worldtest.V(0.6, -0.8)

	previous := float32(0)
	for range 2000 {
		walking.SteerBody(body, direction, constants.StepMs)

		speed := body.LinearVelocity.Len()
		assert.GreaterOrEqual(t, speed, previous-1e-6, "the body only speeds up from rest")
		previous = speed
	}

	mathtest.AssertVectorNear(t, direction.Muls(constants.WalkSpeed), body.LinearVelocity, 1e-4)
}

func TestSteerBodyWalksFasterInALongerDirection(t *testing.T) {
	body := world.NewScientistBody()
	for range 2000 {
		walking.SteerBody(body, worldtest.V(1.5, 0), constants.StepMs)
	}

	mathtest.AssertVectorNear(t, worldtest.V(1.5*constants.WalkSpeed, 0), body.LinearVelocity, 1e-4)
}

func TestSteerBodyTurnsAMovingBody(t *testing.T) {
	body := world.NewScientistBody()
	body.LinearVelocity = worldtest.V(constants.WalkSpeed, 0)

	walking.SteerBody(body, worldtest.V(0, 1), constants.StepMs)
	assert.Less(t, body.LinearVelocity.X, constants.WalkSpeed)
	assert.Greater(t, body.LinearVelocity.Y, float32(0))
}

func TestBrakeBodyComesToAStandstill(t *testing.T) {
	body := world.NewScientistBody()
	body.LinearVelocity = worldtest.V(constants.WalkSpeed, -constants.WalkSpeed)
	body.AngularVelocity = 1

	walking.BrakeBody(body, constants.StepMs)
	assert.Less(t, body.LinearVelocity.Len(), worldtest.V(constants.WalkSpeed, -constants.WalkSpeed).Len())
	assert.Less(t, body.AngularVelocity, float32(1))
	assert.Greater(t, body.AngularVelocity, float32(0))

	for range 2000 {
		walking.BrakeBody(body, constants.StepMs)
	}
	mathtest.AssertVectorNear(t, math.Vector{}, body.LinearVelocity, 1e-6)
	assert.InDelta(t, 0, body.AngularVelocity, 1e-6)
}
