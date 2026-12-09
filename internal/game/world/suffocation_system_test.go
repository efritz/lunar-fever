package world_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// healthOf returns the health an entity has left.
func healthOf(t *testing.T, ctx *world.World, e entity.Entity) float32 {
	t.Helper()

	healthComponent, ok := ctx.HealthComponentManager.GetComponent(e)
	require.True(t, ok)

	return healthComponent.Health
}

func TestAScientistInASealedRoomLosesNoHealth(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	actor := scene.AddNpc(maps.TileCenter(5, 4))

	scene.Run(2000)

	assert.Zero(t, world.SuffocationRate(scene.World, actor.Entity))
	assert.Equal(t, float32(100), healthOf(t, scene.World, actor.Entity))
}

func TestAScientistOutsideLosesHealthUntilTheyDie(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	// Row 0 of the test map is not floor.
	actor := scene.AddNpc(maps.TileCenter(0, 1))
	require.Equal(t, rooms.Outside, ctx.Rooms.AtPoint(actor.Body().Position))

	var deaths []entity.Entity
	ctx.EntityDied.Subscribe(func(e world.EntityDeathEvent) { deaths = append(deaths, e.Entity) })

	scene.Run(1000)
	assert.InDelta(t, 90, healthOf(t, ctx, actor.Entity), 0.01, "ten health for each second with no air")
	assert.Empty(t, deaths)

	scene.Run(9500)
	assert.Equal(t, []entity.Entity{actor.Entity}, deaths, "it dies of it, once")
	assert.True(t, ctx.Fallen(actor.Entity))

	left := healthOf(t, ctx, actor.Entity)
	scene.Run(1000)
	assert.Equal(t, left, healthOf(t, ctx, actor.Entity), "the dead lose nothing more")
}

func TestARoomThatHasLostItsAirTakesHealthAndTheRoomNextDoorDoesNot(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	inside := scene.AddNpc(maps.TileCenter(5, 5))
	nextDoor := scene.AddNpc(maps.TileCenter(3, 8))

	breachHullOfRoomA(t, ctx)
	scene.Run(5000)

	require.Less(t, ctx.RoomState(ctx.Rooms.AtPoint(inside.Body().Position)).Pressure, world.BreathablePressure)
	assert.Less(t, healthOf(t, ctx, inside.Entity), float32(90))
	assert.Greater(t, healthOf(t, ctx, inside.Entity), float32(0))
	assert.Equal(t, float32(100), healthOf(t, ctx, nextDoor.Entity))
}

func TestThinAirTakesLessThanNone(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World
	actor := scene.AddNpc(maps.TileCenter(5, 5))

	breachHullOfRoomA(t, ctx)

	// The room empties over many updates. The rate follows its pressure down: nothing while
	// the air can still be breathed, and then more as it thins.
	last := float32(0)
	scene.Run(10000, func() {
		if ctx.Fallen(actor.Entity) {
			return
		}

		pressure := ctx.RoomState(ctx.Rooms.AtPoint(actor.Body().Position)).Pressure
		rate := world.SuffocationRate(ctx, actor.Entity)

		if pressure >= world.BreathablePressure {
			assert.Zero(t, rate)
		} else {
			assert.GreaterOrEqual(t, rate, last)
		}
		last = rate
	})

	assert.InDelta(t, 10, last, 0.001, "all of it once the air is gone")
}

func TestTheDriverOfARoverBreathesItsAir(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	outside := maps.TileCenter(0, 1)
	player := world.CreatePlayer(ctx, outside)
	rover := world.CreateRover(ctx, outside)

	require.Greater(t, world.SuffocationRate(ctx, player), float32(0))
	require.True(t, world.EnterRover(ctx, player, rover))

	scene.Run(1000)
	assert.Zero(t, world.SuffocationRate(ctx, player))
	assert.Equal(t, float32(100), healthOf(t, ctx, player))
}

func TestASealedRoomCanBeBreathedInAgain(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	// The room is emptied with nobody in it, and sealed.
	breachHullOfRoomA(t, ctx)
	scene.Run(15000)
	require.Zero(t, ctx.RoomState(1).Pressure)
	require.True(t, world.Seal(ctx, maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}))

	// Someone who is in it from then on is hurt less and less, and then not at all.
	actor := scene.AddNpc(maps.TileCenter(5, 4))
	require.InDelta(t, 10, world.SuffocationRate(ctx, actor.Entity), 0.1)

	scene.Run(5000)
	assert.InDelta(t, 5, world.SuffocationRate(ctx, actor.Entity), 0.1, "half way to air that can be breathed")

	scene.Run(5100)
	assert.Zero(t, world.SuffocationRate(ctx, actor.Entity))
	left := healthOf(t, ctx, actor.Entity)
	assert.Greater(t, left, float32(0), "ten seconds in a room that is filling is survived")

	scene.Run(10000)
	assert.Equal(t, left, healthOf(t, ctx, actor.Entity))
	assert.Equal(t, float32(1), ctx.RoomState(1).Pressure)
}

func TestAScientistIsLowOnAirOutsideAndNotInARoomOrWhenDead(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	inside := scene.AddNpc(maps.TileCenter(5, 4))
	outside := scene.AddNpc(maps.TileCenter(0, 1))

	assert.False(t, world.LowOnAir(ctx, inside.Entity))
	assert.True(t, world.LowOnAir(ctx, outside.Entity))

	scene.Run(11000)
	require.True(t, ctx.Fallen(outside.Entity))
	assert.False(t, world.LowOnAir(ctx, outside.Entity), "the dead are not gasping")
}
