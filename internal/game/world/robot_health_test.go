package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testRobot makes the parts of a robot that the world sees, as npc.CreateRobot does: the group, the
// body, the robot component, and the health of the tuning.
func testRobot(ctx *World) entity.Entity {
	robot := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(robot, constants.KindRobot)
	ctx.GroupManager.AddGroup(robot, constants.GroupNpc)

	body := NewRobotBody()
	body.Position = v(200, 100)
	ctx.PhysicsComponentManager.AddComponent(robot, &physics.PhysicsComponent{Body: body})
	ctx.RobotComponentManager.AddComponent(robot, &RobotComponent{Fleeing: true})
	ctx.HealthComponentManager.AddComponent(robot, &HealthComponent{Health: ctx.Tuning.Robot.MaxHealth, MaxHealth: ctx.Tuning.Robot.MaxHealth})

	return robot
}

// The rover hurts a robot as it does a scientist, and two blows of it flat out wreck it: its body
// is a wreck where it was, turned as it was, and it flees nothing. A further blow does nothing.
func TestTheRoverWrecksARobot(t *testing.T) {
	ctx, _ := testWorld(t)
	system.Init(NewHealthSystem(ctx))
	s := newRoverImpactSystem(ctx)
	rover := CreateRover(ctx, v(300, 300))
	robot := testRobot(ctx)

	body, ok := ctx.PhysicsComponentManager.GetComponent(robot)
	require.True(t, ok)
	body.Body.SetOrient(1)

	deaths := &deathRecorder{}
	ctx.EntityDied.Subscribe(deaths.onEntityDeath)

	flatOut := ctx.Tuning.Rover.Speed / 3
	blow := func() {
		s.onEntitiesCollided(physics.EntitiesCollidedEvent{Entity1: rover, Entity2: robot, Normal: v(1, 0), Velocity1: v(flatOut, 0)})
		s.Process(roverImpactGapMs + 1) // apart for long enough to be hit again
	}

	blow()
	health, _ := ctx.HealthComponentManager.GetComponent(robot)
	assert.InDelta(t, ctx.Tuning.Robot.MaxHealth-flatOut*roverImpactDamagePerSpeed, health.Health, 1e-3, "a blow hurts it")
	assert.False(t, ctx.Wrecked(robot))
	assert.Equal(t, constants.KindRobot, body.Body.Name)

	blow()
	assert.True(t, ctx.Wrecked(robot), "and two wreck it")
	assert.Equal(t, []entity.Entity{robot}, deaths.deaths)
	assert.Equal(t, constants.BodyRobotWreck, body.Body.Name)
	assert.Equal(t, v(200, 100), body.Body.Position, "where it was")
	assert.InDelta(t, 1, body.Body.Orient, 1e-6)

	_, fleeing := Fleeing(ctx, robot)
	assert.False(t, fleeing, "a wreck flees nothing")

	before := health.Health
	blow()
	assert.Equal(t, before, health.Health, "a wreck is not hurt again")
	assert.Len(t, deaths.deaths, 1)

	// Revive puts the robot back as it was
	Revive(ctx, robot)
	assert.False(t, ctx.Wrecked(robot))
	assert.Equal(t, constants.KindRobot, body.Body.Name)
	assert.Equal(t, ctx.Tuning.Robot.MaxHealth, health.Health)
}

// Nothing but the rover and Damage hurts a robot: it is not suffocated, infected, or reached by
// poison, since it is a machine, and it is no host of the objective, wrecked or not.
func TestARobotIsNoHostWreckedOrNot(t *testing.T) {
	ctx, player := testWorld(t)
	system.Init(NewHealthSystem(ctx))
	Infect(ctx, player)
	robot := testRobot(ctx)

	// The map has no floor, so a scientist there would have no air
	NewSuffocationSystem(ctx).Process(1000)
	health, _ := ctx.HealthComponentManager.GetComponent(robot)
	assert.Equal(t, ctx.Tuning.Robot.MaxHealth, health.Health, "it breathes nothing")
	assert.False(t, CanInfect(ctx, robot))
	assert.Equal(t, 1, ctx.Hosts().Total())

	Damage(ctx, robot, ctx.Tuning.Robot.MaxHealth)
	require.True(t, ctx.Wrecked(robot))
	assert.Equal(t, 1, ctx.Hosts().Total(), "a wreck is no host")
	assert.Zero(t, ctx.Hosts().Dead, "and no death of a scientist")
	assert.Equal(t, Won, ctx.Outcome())
}
