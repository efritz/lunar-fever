package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// poisonScene is the test map with the infections of the world recorded.
type poisonScene struct {
	*worldtest.Scene
	infected []entity.Entity
}

func newPoisonScene() *poisonScene {
	scene := &poisonScene{Scene: worldtest.NewTestMapScene()}
	scene.World.EntityInfected.Subscribe(func(e world.EntityInfectedEvent) {
		scene.infected = append(scene.infected, e.Entity)
	})

	return scene
}

// release puts poison on a point and runs one update, which is as long as it takes to infect.
func (s *poisonScene) release(point math.Vector, count int) {
	world.Emit(s.World, motes.Poison, point, count)
	s.Run(constants.StepMs)
}

func TestPoisonInfectsAScientistItReachesAndIsUsedUp(t *testing.T) {
	scene := newPoisonScene()
	ctx := scene.World
	actor := scene.AddNpc(maps.TileCenter(3, 3))

	scene.release(actor.Body().Position, 1)

	assert.True(t, ctx.Infected(actor.Entity))
	assert.Equal(t, []entity.Entity{actor.Entity}, scene.infected)
	assert.Zero(t, ctx.Motes.Count(motes.Poison), "the mote that did it is spent")
}

func TestPoisonInfectsTheScientistAtItsEdgeAndNotOneOutOfReach(t *testing.T) {
	scene := newPoisonScene()
	ctx := scene.World
	near := scene.AddNpc(maps.TileCenter(3, 2))
	far := scene.AddNpc(maps.TileCenter(3, 4))

	// Just inside the reach of the first, and well away from the second
	scene.release(near.Body().Position.Add(worldtest.V(world.PoisonReach-4, 0)), 1)
	assert.True(t, ctx.Infected(near.Entity))
	assert.False(t, ctx.Infected(far.Entity))

	// Just outside the reach of the second
	scene.release(far.Body().Position.Add(worldtest.V(0, world.PoisonReach+6)), 1)
	assert.False(t, ctx.Infected(far.Entity))
	assert.Equal(t, 1, ctx.Motes.Count(motes.Poison), "and the mote is still there")
}

func TestPoisonDoesNotInfectTheDeadOrTheInfectedAndIsNotUsedUpOnThem(t *testing.T) {
	scene := newPoisonScene()
	ctx := scene.World
	dead := scene.AddNpc(maps.TileCenter(3, 2))
	infected := scene.AddNpc(maps.TileCenter(3, 4))

	world.Damage(ctx, dead.Entity, 1000)
	require.True(t, ctx.Fallen(dead.Entity))
	require.True(t, world.Infect(ctx, infected.Entity))
	scene.infected = nil

	scene.release(dead.Body().Position, 3)
	scene.release(infected.Body().Position, 3)

	assert.False(t, ctx.Infected(dead.Entity))
	assert.Empty(t, scene.infected, "nothing is announced")
	assert.Equal(t, 6, ctx.Motes.Count(motes.Poison), "and no mote is spent")
}

func TestDustInfectsNobody(t *testing.T) {
	scene := newPoisonScene()
	ctx := scene.World
	actor := scene.AddNpc(maps.TileCenter(3, 3))

	ctx.Motes.Emit(motes.Dust, actor.Body().Position, 10)
	scene.Run(1000)

	assert.False(t, ctx.Infected(actor.Entity))
}

func TestOneMoteInfectsOneScientistAndTheNextIsLeftForTheNextMote(t *testing.T) {
	scene := newPoisonScene()
	ctx := scene.World

	// Two scientists in reach of the same single mote, as near as bodies are
	first := scene.AddNpc(maps.TileCenter(3, 3))
	second := scene.AddNpc(maps.TileCenter(3, 3).Add(worldtest.V(30, 0)))
	point := first.Body().Position.Add(worldtest.V(15, 0))

	scene.release(point, 1)
	assert.Len(t, scene.infected, 1, "one mote, one scientist")
	assert.Zero(t, ctx.Motes.Count(motes.Poison))

	scene.release(second.Body().Position, 1)
	assert.Len(t, scene.infected, 2)
	assert.True(t, ctx.Infected(first.Entity))
	assert.True(t, ctx.Infected(second.Entity))
}

func TestPoisonThatDriftsOntoAScientistInfectsThem(t *testing.T) {
	scene := newPoisonScene()
	ctx := scene.World
	actor := scene.AddNpc(maps.TileCenter(3, 3))
	scene.Run(100)

	// A puff just out of reach, which spreads of itself, and does the same way for the same seed
	puff := actor.Body().Position.Add(worldtest.V(world.PoisonReach+16, 0))
	world.Emit(ctx, motes.Poison, puff, 40)
	require.Empty(t, scene.infected)

	scene.Run(2000)
	assert.True(t, ctx.Infected(actor.Entity), "it got there on its own")
	assert.Less(t, ctx.Motes.Count(motes.Poison), 40, "and a mote of it is spent")
}

func TestEmitMakesPoisonAtThePointUpToTheCap(t *testing.T) {
	scene := newPoisonScene()
	ctx := scene.World

	assert.Equal(t, 5, world.Emit(ctx, motes.Poison, maps.TileCenter(2, 2), 5))
	assert.Equal(t, 5, ctx.Motes.Count(motes.Poison))
	assert.Equal(t, ctx.Tuning.Motes.PoisonCap-5, world.Emit(ctx, motes.Poison, maps.TileCenter(2, 2), ctx.Tuning.Motes.PoisonCap))
}

// Poison released in one room turns up in another that only a vent joins, and a shut door and
// a wall between are not passed on the way.
func TestPoisonGoesThroughAVentToTheRoomAtItsOtherEnd(t *testing.T) {
	scene := newPoisonScene()
	ctx := scene.World
	require.NoError(t, ctx.AddVent(maps.Tile{Row: 2, Col: 4}, maps.Tile{Row: 2, Col: 7}))

	roomB := ctx.Rooms.At(2, 7)
	require.NotEqual(t, ctx.Rooms.At(2, 4), roomB)

	inB := func() int {
		n := 0
		for _, mote := range ctx.Motes.All() {
			if mote.Kind == motes.Poison && ctx.Rooms.AtPoint(mote.Pos) == roomB {
				n++
			}
		}

		return n
	}

	world.Emit(ctx, motes.Poison, maps.TileCenter(2, 4), 40)
	require.Zero(t, inB())

	scene.Run(6000)
	assert.Positive(t, inB(), "poison is in room B, with the door between the rooms shut")
}
