package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// patient returns an infected scientist who is not the player.
func patient(t *testing.T, ctx *World) entity.Entity {
	t.Helper()

	scientist := otherScientist(ctx)
	ctx.GroupManager.AddGroup(scientist, constants.GroupNpc)
	require.True(t, Infect(ctx, scientist))

	return scientist
}

func TestPossessMovesThePlayerToAnInfectedScientist(t *testing.T) {
	ctx, player := testWorld(t)
	require.True(t, Infect(ctx, player), "the player of a level is patient zero")
	other := patient(t, ctx)

	interaction, _ := ctx.InteractionComponentManager.GetComponent(player)
	interaction.CooldownTimer = 300

	var heard []EntityPossessedEvent
	ctx.EntityPossessed.Subscribe(func(e EntityPossessedEvent) { heard = append(heard, e) })

	require.True(t, CanPossess(ctx, player, other))
	require.True(t, Possess(ctx, player, other))

	assert.Equal(t, []entity.Entity{other}, ctx.PlayerCollection.Entities())
	controlled, ok := ctx.Controlled()
	require.True(t, ok)
	assert.Equal(t, other, controlled)

	assert.Equal(t, []entity.Entity{player}, ctx.NpcCollection.Entities(), "the body that was left is an npc")
	assert.True(t, ctx.InteractionComponentManager.HasComponent(player), "each body keeps its own")
	left, _ := ctx.InteractionComponentManager.GetComponent(player)
	assert.Equal(t, int64(300), left.CooldownTimer, "the left body waits out its own")
	moved, ok := ctx.InteractionComponentManager.GetComponent(other)
	require.True(t, ok)
	assert.Zero(t, moved.CooldownTimer, "no cooldown to wait out")
	assert.Equal(t, []EntityPossessedEvent{{From: player, To: other}}, heard)

	assert.False(t, CanPossess(ctx, player, other), "the body that was left is not the player's")
	require.True(t, Possess(ctx, other, player), "and the player can go back, as it is infected")
	assert.Equal(t, []entity.Entity{player}, ctx.PlayerCollection.Entities())
	assert.Equal(t, []entity.Entity{other}, ctx.NpcCollection.Entities())
}

func TestPossessRefusesWhatItShould(t *testing.T) {
	ctx, player := testWorld(t)

	heard := 0
	ctx.EntityPossessed.Subscribe(func(EntityPossessedEvent) { heard++ })

	healthy := otherScientist(ctx)
	assert.False(t, Possess(ctx, player, healthy), "not infected")
	assert.False(t, Possess(ctx, player, player), "itself")
	assert.False(t, Possess(ctx, player, ctx.EntityManager.Create()), "not a scientist")
	rover := CreateRover(ctx, v(400, 400))
	assert.False(t, Possess(ctx, player, rover), "a rover")

	fallen := patient(t, ctx)
	newHealthSystem(ctx).Init()
	Damage(ctx, fallen, 1000)
	assert.False(t, Possess(ctx, player, fallen), "dead")

	other := patient(t, ctx)
	assert.False(t, Possess(ctx, other, patient(t, ctx)), "only the player moves")

	require.True(t, EnterRover(ctx, player, rover))
	assert.False(t, Possess(ctx, player, other), "not from the wheel of the rover")

	assert.Zero(t, heard)
	assert.Equal(t, []entity.Entity{player}, ctx.PlayerCollection.Entities())
}

func TestAPlayerWhoHasDiedCanMoveOn(t *testing.T) {
	ctx, player := testWorld(t)
	other := patient(t, ctx)

	newHealthSystem(ctx).Init()
	Damage(ctx, player, 1000)
	require.True(t, ctx.Fallen(player))

	assert.True(t, Possess(ctx, player, other))
}

func TestNextHostWrapsAndSkipsWhatThePlayerCannotEnter(t *testing.T) {
	ctx, player := testWorld(t)
	require.True(t, Infect(ctx, player))

	_, ok := NextHost(ctx, player)
	assert.False(t, ok, "with one host there is none to go to")

	second := patient(t, ctx)
	third := patient(t, ctx)
	otherScientist(ctx)

	next, ok := NextHost(ctx, player)
	require.True(t, ok)
	assert.Equal(t, second, next, "the next of the ids, and not the uninfected scientist between")

	require.True(t, Possess(ctx, player, second))
	next, _ = NextHost(ctx, second)
	assert.Equal(t, third, next)

	require.True(t, Possess(ctx, second, third))
	next, _ = NextHost(ctx, third)
	assert.Equal(t, player, next, "it wraps to the first")

	health, _ := ctx.HealthComponentManager.GetComponent(second)
	health.Health = 0
	require.True(t, Possess(ctx, third, player))
	next, _ = NextHost(ctx, player)
	assert.Equal(t, third, next, "a fallen body is skipped")
}
