package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
)

// addTestNpc adds what the objective asks of an npc: its groups and its health.
func addTestNpc(ctx *World) entity.Entity {
	npc := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(npc, constants.KindScientist)
	ctx.GroupManager.AddGroup(npc, constants.GroupNpc)
	ctx.HealthComponentManager.AddComponent(npc, &HealthComponent{Health: 100, MaxHealth: 100})

	return npc
}

func TestHostsCountsTheScientistsByInfectionAndDeath(t *testing.T) {
	ctx, player := testWorld(t)
	newHealthSystem(ctx).Init()

	assert.Equal(t, Hosts{Uninfected: 1}, ctx.Hosts(), "the player is a scientist")

	first, second := addTestNpc(ctx), addTestNpc(ctx)
	assert.Equal(t, Hosts{Uninfected: 3}, ctx.Hosts())
	assert.Equal(t, 3, ctx.Hosts().Total())
	assert.Equal(t, "0 infected, 3 uninfected, 0 dead", ctx.Hosts().Progress())

	Damage(ctx, first, 40)
	assert.Equal(t, Hosts{Uninfected: 3}, ctx.Hosts(), "one that is hurt is up")

	assert.True(t, Infect(ctx, first))
	assert.Equal(t, Hosts{Infected: 1, Uninfected: 2}, ctx.Hosts())

	Damage(ctx, first, 60)
	assert.Equal(t, Hosts{Uninfected: 2, Dead: 1}, ctx.Hosts(), "an infected one that has died is dead, and no longer infected")

	Damage(ctx, second, 100)
	assert.Equal(t, Hosts{Uninfected: 1, Dead: 2}, ctx.Hosts())
	assert.Equal(t, 3, ctx.Hosts().Total(), "the dead stay in the total")

	Infect(ctx, player)
	assert.Equal(t, Hosts{Infected: 1, Dead: 2}, ctx.Hosts())
	assert.Equal(t, "1 infected, 0 uninfected, 2 dead", ctx.Hosts().Progress())
}

// The count is of scientists, not of the npc group: a switch changes which body is an npc
// and not how many hosts there are.
func TestHostsAreTheSameBeforeAndAfterASwitch(t *testing.T) {
	ctx, player := testWorld(t)
	Infect(ctx, player)
	other := addTestNpc(ctx)
	Infect(ctx, other)

	before := ctx.Hosts()
	assert.True(t, Possess(ctx, player, other))
	assert.Equal(t, before, ctx.Hosts())
	assert.Equal(t, Hosts{Infected: 2}, ctx.Hosts())
}
