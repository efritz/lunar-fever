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

func TestObjectiveCountsTheNpcsThatAreAlive(t *testing.T) {
	ctx, player := testWorld(t)
	newHealthSystem(ctx).Init()

	assert.Equal(t, Objective{}, ctx.Objective(), "the player is not counted")
	assert.True(t, ctx.Objective().Complete(), "nobody is left to kill where nobody was")

	first, second := addTestNpc(ctx), addTestNpc(ctx)
	assert.Equal(t, Objective{Alive: 2, Total: 2}, ctx.Objective())
	assert.Equal(t, "2 of 2 alive", ctx.Objective().Progress())

	Damage(ctx, first, 40)
	assert.Equal(t, Objective{Alive: 2, Total: 2}, ctx.Objective(), "one that is hurt is alive")

	Damage(ctx, first, 60)
	assert.Equal(t, Objective{Alive: 1, Total: 2}, ctx.Objective())
	assert.False(t, ctx.Objective().Complete())

	Damage(ctx, player, 100)
	assert.Equal(t, Objective{Alive: 1, Total: 2}, ctx.Objective(), "the death of the player is not counted")

	Damage(ctx, second, 100)
	assert.Equal(t, Objective{Alive: 0, Total: 2}, ctx.Objective())
	assert.True(t, ctx.Objective().Complete())
	assert.Equal(t, "Complete", ctx.Objective().Progress())
}
