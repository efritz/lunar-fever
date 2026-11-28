package gameplay

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/stretchr/testify/assert"
)

func TestSteerBodySettlesAtWalkingVelocity(t *testing.T) {
	body := newScientistBody()
	direction := v(0.6, -0.8)

	previous := float32(0)
	for i := 0; i < 2000; i++ {
		steerBody(body, direction, SimulationStepMs)

		speed := body.LinearVelocity.Len()
		assert.GreaterOrEqual(t, speed, previous-1e-6, "the body only speeds up from rest")
		previous = speed
	}

	assertVectorNear(t, direction.Muls(walkSpeed), body.LinearVelocity, 1e-4)
}

func TestSteerBodyWalksFasterInALongerDirection(t *testing.T) {
	body := newScientistBody()
	for i := 0; i < 2000; i++ {
		steerBody(body, v(1.5, 0), SimulationStepMs)
	}

	assertVectorNear(t, v(1.5*walkSpeed, 0), body.LinearVelocity, 1e-4)
}

func TestSteerBodyTurnsAMovingBody(t *testing.T) {
	body := newScientistBody()
	body.LinearVelocity = v(walkSpeed, 0)

	steerBody(body, v(0, 1), SimulationStepMs)
	assert.Less(t, body.LinearVelocity.X, walkSpeed)
	assert.Greater(t, body.LinearVelocity.Y, float32(0))
}

func TestBrakeBodyComesToAStandstill(t *testing.T) {
	body := newScientistBody()
	body.LinearVelocity = v(walkSpeed, -walkSpeed)
	body.AngularVelocity = 1

	brakeBody(body, SimulationStepMs)
	assert.Less(t, body.LinearVelocity.Len(), v(walkSpeed, -walkSpeed).Len())
	assert.Less(t, body.AngularVelocity, float32(1))
	assert.Greater(t, body.AngularVelocity, float32(0))

	for i := 0; i < 2000; i++ {
		brakeBody(body, SimulationStepMs)
	}
	assertVectorNear(t, math.Vector{}, body.LinearVelocity, 1e-6)
	assert.InDelta(t, 0, body.AngularVelocity, 1e-6)
}
