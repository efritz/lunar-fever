package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/common/math/mathtest"
	"github.com/stretchr/testify/assert"
)

type constantBehavior math.Vector

func (b constantBehavior) Calculate() math.Vector { return math.Vector(b) }

func TestSteeringManager(t *testing.T) {
	m := NewSteeringManager(0)
	assert.Equal(t, math.Vector{}, m.Calculate(), "no behaviors")

	m.AddBehavior(constantBehavior(v(1, 0)), 2)
	m.AddBehavior(constantBehavior(v(0, 1)), 0.5)
	assert.Equal(t, v(2, 0.5), m.Calculate(), "weighted sum without a limit")

	m.MaxForce = 1
	result := m.Calculate()
	assert.InDelta(t, 1, result.Len(), 1e-5, "clamped to the max force")
	assert.InDelta(t, 4, result.X/result.Y, 1e-4, "clamping keeps the direction")

	m.MaxForce = 10
	assert.Equal(t, v(2, 0.5), m.Calculate(), "under the limit is left alone")
}

func TestSeekAndFlee(t *testing.T) {
	position, velocity := v(0, 0), v(0, 1)

	seek := &Seek{Position: &position, Velocity: &velocity, Target: v(10, 0), DesiredSpeed: 2}
	mathtest.AssertVectorNear(t, v(2, -1), seek.Calculate(), 1e-5)

	flee := &Flee{Position: &position, Velocity: &velocity, Threat: v(10, 0), DesiredSpeed: 2}
	mathtest.AssertVectorNear(t, v(-2, -1), flee.Calculate(), 1e-5)

	// The behaviors read the position through the pointer
	position = v(20, 0)
	mathtest.AssertVectorNear(t, v(-2, -1), seek.Calculate(), 1e-5)
}

func TestArrival(t *testing.T) {
	position, velocity := v(0, 0), v(0, 0)
	arrival := &Arrival{Position: &position, Velocity: &velocity, Target: v(100, 0), DesiredSpeed: 2, SlowingRadius: 50}

	mathtest.AssertVectorNear(t, v(2, 0), arrival.Calculate(), 1e-5, "full speed outside the slowing radius")

	position = v(75, 0)
	mathtest.AssertVectorNear(t, v(1, 0), arrival.Calculate(), 1e-5, "half speed halfway into the radius")

	position = v(100, 0)
	mathtest.AssertVectorNear(t, v(0, 0), arrival.Calculate(), 1e-5, "at rest on the target")
}

func TestVelocityMatch(t *testing.T) {
	velocity := v(1, 1)
	match := &VelocityMatch{Velocity: &velocity, Desired: v(3, -1)}
	assert.Equal(t, v(2, -2), match.Calculate())
}
