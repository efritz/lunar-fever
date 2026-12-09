package world

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTuningTakesTheNumbersOfTheBody(t *testing.T) {
	parsed, err := ParseTuning([]byte(`{"body": {"interaction_reach": 100, "infection_ms": 1000, "inventory_capacity": 6, "interaction_cooldown_ms": 250}}`))
	require.NoError(t, err)

	assert.Equal(t, BodyTuning{InteractionReach: 100, InfectionMs: 1000, InventoryCapacity: 6, InteractionCooldownMs: 250}, parsed.Body)
	assert.Equal(t, DefaultTuning().Motes, parsed.Motes, "what is left out is the default")

	_, err = ParseTuning([]byte(`{"body": {"reach": 1}}`))
	assert.ErrorContains(t, err, "body.reach")
}

func TestParseTuningTakesTheNumbersOfTheRover(t *testing.T) {
	parsed, err := ParseTuning([]byte(`{"rover": {"speed": 2, "reverse_speed": 1, "max_steering": 0.5, "throttle_gain": 3, "brake_gain": 4, "grip": 5, "steer_rate": 6, "straighten_rate": 7, "cargo_slots": 3, "load_reach": 50}}`))
	require.NoError(t, err)

	assert.Equal(t, RoverTuning{Speed: 2, ReverseSpeed: 1, MaxSteering: 0.5, ThrottleGain: 3, BrakeGain: 4, Grip: 5, SteerRate: 6, StraightenRate: 7, CargoSlots: 3, LoadReach: 50}, parsed.Rover)
	assert.Equal(t, DefaultTuning().Body, parsed.Body, "what is left out is the default")

	_, err = ParseTuning([]byte(`{"rover": {"wheelbase": 1}}`))
	assert.ErrorContains(t, err, "rover.wheelbase")
}

func TestRoverSpeedFollowsTheTuning(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	ctx.Tuning.Rover.Speed = 0.5

	rover := CreateRover(ctx, v(400, 400))
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(rover)
	require.True(t, ok)
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	require.True(t, ok)

	roverComponent.Throttle = 1
	driveRover(physicsComponent.Body, roverComponent, &ctx.Tuning.Rover, 20000)
	assert.InDelta(t, 0.5, -physicsComponent.Body.LinearVelocity.Y, 1e-3)
}

func TestParseTuningTakesTheNumbersOfTheAir(t *testing.T) {
	parsed, err := ParseTuning([]byte(`{"air": {"refill_per_second": 0.1, "door_even": 0.01}}`))
	require.NoError(t, err)

	want := DefaultTuning().Air
	want.RefillPerSecond, want.DoorEven = 0.1, 0.01
	assert.Equal(t, want, parsed.Air)
	assert.Equal(t, DefaultTuning().Body, parsed.Body, "what is left out is the default")
}

func TestParseTuningTakesTheSporesAndVentsOfTheMotes(t *testing.T) {
	parsed, err := ParseTuning([]byte(`{"motes": {"spore_speed": 100, "vent_reach": 10}}`))
	require.NoError(t, err)

	want := DefaultTuning().Motes
	want.SporeSpeed, want.VentReach = 100, 10
	assert.Equal(t, want, parsed.Motes)
	assert.Equal(t, DefaultTuning().Air, parsed.Air, "what is left out is the default")
}

func TestParseTuningTakesTheNumbersOfNpcMovement(t *testing.T) {
	parsed, err := ParseTuning([]byte(`{
		"steering": {"desired_speed": 0.1, "route_refresh_ms": 250},
		"avoidance": {"horizon_ms": 900, "shove_lean_delay_ms": 100},
		"patience": {"default_ms": 800, "spot_grace_ms": 1000},
		"lanes": {"standoff": 64},
		"step_aside": {"delay_ms": 200, "max_length": 320},
		"destinations": {"detour_factor": 2}
	}`))
	require.NoError(t, err)

	want := DefaultTuning()
	want.Steering.DesiredSpeed, want.Steering.RouteRefreshMs = 0.1, 250
	want.Avoidance.HorizonMs, want.Avoidance.ShoveLeanDelayMs = 900, 100
	want.Patience.DefaultMs, want.Patience.SpotGraceMs = 800, 1000
	want.Lanes.Standoff = 64
	want.StepAside.DelayMs, want.StepAside.MaxLength = 200, 320
	want.Destinations.DetourFactor = 2
	assert.Equal(t, want, parsed)

	_, err = ParseTuning([]byte(`{"steering": {"speed": 1}}`))
	assert.ErrorContains(t, err, "steering.speed")
}

func TestParseTuningTakesTheNumbersOfTheFixtures(t *testing.T) {
	parsed, err := ParseTuning([]byte(`{"fixtures": {"locker_capacity": 2}}`))
	require.NoError(t, err)

	assert.Equal(t, FixtureTuning{LockerCapacity: 2, RackCapacity: 4}, parsed.Fixtures)
	assert.Equal(t, DefaultTuning().Body, parsed.Body, "what is left out is the default")
}

func TestInventoryFullFollowsTheCapacityOfTheTuning(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)

	_, ok := CreateCarriedObject(ctx, ObjectCharge, player)
	require.True(t, ok)
	assert.False(t, ctx.InventoryFull(inventory))

	ctx.Tuning.Body.InventoryCapacity = 1
	assert.True(t, ctx.InventoryFull(inventory), "a change is seen at once")
}

func TestTheMarginOfTheBoundaryIsTuned(t *testing.T) {
	assert.Equal(t, BoundaryTuning{MarginUnits: 0}, DefaultTuning().Boundary)

	parsed, err := ParseTuning([]byte(`{"boundary": {"margin_units": 128}}`))
	require.NoError(t, err)
	assert.Equal(t, BoundaryTuning{MarginUnits: 128}, parsed.Boundary)
}

func TestTheTimesOfARoverDoorAreTuned(t *testing.T) {
	assert.Equal(t, RoverDoorTuning{OpeningMs: 1000, ClosingMs: 1000}, DefaultTuning().RoverDoor)

	parsed, err := ParseTuning([]byte(`{"rover_door": {"opening_ms": 250}}`))
	require.NoError(t, err)
	assert.Equal(t, RoverDoorTuning{OpeningMs: 250, ClosingMs: 1000}, parsed.RoverDoor)
}
