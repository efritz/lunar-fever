package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInfectMakesAScientistInfectedAndAnnouncesItOnce(t *testing.T) {
	ctx, player := testWorld(t)

	var heard []entity.Entity
	ctx.EntityInfected.Subscribe(func(e EntityInfectedEvent) { heard = append(heard, e.Entity) })

	require.False(t, ctx.Infected(player))
	require.True(t, CanInfect(ctx, player))

	require.True(t, Infect(ctx, player))
	assert.True(t, ctx.Infected(player))
	assert.Equal(t, []entity.Entity{player}, heard)

	assert.False(t, Infect(ctx, player), "infected already")
	assert.Equal(t, []entity.Entity{player}, heard, "and not announced again")
}

func TestInfectRefusesTheDeadAndWhatIsNotAScientist(t *testing.T) {
	ctx, player := testWorld(t)

	heard := 0
	ctx.EntityInfected.Subscribe(func(EntityInfectedEvent) { heard++ })

	newHealthSystem(ctx).Init()
	Damage(ctx, player, 1000)
	require.True(t, ctx.Fallen(player))

	assert.False(t, Infect(ctx, player), "the dead are not infected")
	assert.False(t, ctx.Infected(player))

	rover := CreateRover(ctx, v(200, 200))
	assert.False(t, Infect(ctx, rover), "a rover is not a scientist")
	assert.False(t, Infect(ctx, ctx.EntityManager.Create()), "nor is a bare entity")
	assert.Zero(t, heard)
}

func TestAnInfectedScientistThatDiesStaysInfected(t *testing.T) {
	ctx, player := testWorld(t)
	newHealthSystem(ctx).Init()

	require.True(t, Infect(ctx, player))
	Damage(ctx, player, 1000)

	assert.True(t, ctx.Fallen(player))
	assert.True(t, ctx.Infected(player))
}
