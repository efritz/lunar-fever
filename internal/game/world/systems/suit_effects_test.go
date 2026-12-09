package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// suitHealth is the health an entity has left.
func suitHealth(t *testing.T, ctx *world.World, e entity.Entity) float32 {
	t.Helper()

	healthComponent, ok := ctx.HealthComponentManager.GetComponent(e)
	require.True(t, ok)

	return healthComponent.Health
}

// suitedNpc puts a suit on a scientist, open, and seals it if sealed is true, in the air of the
// room they stand in.
func suitedNpc(t *testing.T, ctx *world.World, scientist entity.Entity, sealed bool) {
	t.Helper()

	suit, ok := world.CreateCarriedObject(ctx, world.ObjectSuit, scientist)
	require.True(t, ok)
	require.True(t, world.PutOn(ctx, scientist, suit))

	if sealed {
		require.True(t, world.SealHelmet(ctx, scientist))
	}
}

func TestASealedScientistKeepsTheirHealthWhereThereIsNoAir(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	sealed := scene.AddNpc(maps.TileCenter(3, 2))
	open := scene.AddNpc(maps.TileCenter(3, 3))
	bare := scene.AddNpc(maps.TileCenter(3, 4))
	suitedNpc(t, ctx, sealed.Entity, true)
	suitedNpc(t, ctx, open.Entity, false)

	require.True(t, ctx.SetRoomPressure(sealed.Body().Position, 0))
	scene.Run(3000)

	assert.Equal(t, float32(100), suitHealth(t, ctx, sealed.Entity))
	assert.Less(t, suitHealth(t, ctx, open.Entity), float32(100))
	assert.InDelta(t, suitHealth(t, ctx, open.Entity), suitHealth(t, ctx, bare.Entity), 0.01, "an open suit is no protection")

	// Opening the helmet costs health from then on
	require.True(t, world.OpenHelmet(ctx, sealed.Entity))
	scene.Run(1000)
	assert.Less(t, suitHealth(t, ctx, sealed.Entity), float32(100))
}

func TestPoisonDoesNotInfectASealedScientistAndInfectsThemOnceTheHelmetIsOpen(t *testing.T) {
	scene := newPoisonScene()
	ctx := scene.World
	actor := scene.AddNpc(maps.TileCenter(3, 3))
	suitedNpc(t, ctx, actor.Entity, true)

	scene.release(actor.Body().Position, 1)
	assert.False(t, ctx.Infected(actor.Entity))
	assert.Equal(t, 1, ctx.Motes.Count(motes.Poison), "the mote is not spent on a sealed suit")

	require.True(t, world.OpenHelmet(ctx, actor.Entity))
	scene.Run(100)
	assert.True(t, ctx.Infected(actor.Entity), "the mote that was spared reaches them")
}

func TestASealedCarrierInfectsNobodyAndAnOpenOneDoes(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	player := world.CreatePlayer(ctx, maps.TileCenter(3, 2))
	require.True(t, world.Infect(ctx, player))
	target := scene.AddNpc(maps.TileCenter(3, 3))
	suitedNpc(t, ctx, player, true)

	assert.False(t, world.StartInfection(ctx, player, target.Entity), "sealed, the carrier cannot begin")
	scene.Run(ctx.Tuning.Body.InfectionMs + 1500)
	assert.False(t, ctx.Infected(target.Entity), "sealed, the carrier infects nobody")

	require.True(t, world.OpenHelmet(ctx, player))
	require.True(t, world.StartInfection(ctx, player, target.Entity))
	scene.Run(ctx.Tuning.Body.InfectionMs + 1500)
	assert.True(t, ctx.Infected(target.Entity), "with the helmet open it does")
}

func TestASealedScientistCannotBeInfectedByACarrierBesideThem(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	player := world.CreatePlayer(ctx, maps.TileCenter(3, 2))
	require.True(t, world.Infect(ctx, player))
	target := scene.AddNpc(maps.TileCenter(3, 3))
	suitedNpc(t, ctx, target.Entity, true)

	assert.False(t, world.StartInfection(ctx, player, target.Entity), "a sealed scientist cannot be begun on")
	scene.Run(ctx.Tuning.Body.InfectionMs + 1500)
	assert.False(t, ctx.Infected(target.Entity))

	require.True(t, world.OpenHelmet(ctx, target.Entity))
	require.True(t, world.StartInfection(ctx, player, target.Entity))
	scene.Run(ctx.Tuning.Body.InfectionMs + 1500)
	assert.True(t, ctx.Infected(target.Entity))
}
