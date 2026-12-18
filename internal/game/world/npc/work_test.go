package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A locker in room A, with a doorway to the corridor south of it, which is nearer to an npc that
// stands west of the locker than the locker is.
func lockerBesideADoorway(t *testing.T, sim *testScene) world.Interactable {
	t.Helper()

	tile := maps.Tile{Row: 5, Col: 3}
	require.NoError(t, sim.ctx.AddLocker(tile))
	require.True(t, sim.ctx.Stock(tile, world.ObjectCase))

	return world.Interactable{Kind: world.InteractableLocker, Position: maps.TileCenter(tile.Row, tile.Col), Tile: tile}
}

func TestAnNpcBesideADoorwayStillFindsTheLocker(t *testing.T) {
	sim, s := testMovementSystem(t)
	target := lockerBesideADoorway(t, sim)

	placeNpc(sim.npc, maps.TileCenter(5, 2))
	nearest, ok := world.InteractableInReachOf(sim.ctx, sim.npc.entity)
	require.True(t, ok)
	require.Equal(t, world.InteractableDoorway, nearest.Kind, "the doorway is nearer")
	assert.True(t, world.InReachOf(sim.ctx, sim.npc.entity, target), "the locker is in reach all the same")

	// Told to work at it, the npc asks as soon as it has stopped there, and does not walk back
	// to the place it was sent to, which is the nearest thing to the locker and may be taken
	require.True(t, Tell(sim.ctx, sim.npc.entity, target, world.ActionRetrieve))
	sim.npc.path.Target = &sim.npc.path.Work.anchor
	s.work(sim.npc.entity, sim.npc.path, 8)

	assert.Equal(t, WorkDone, sim.npc.path.Work.State)
	assert.Nil(t, sim.npc.path.Target)
	assert.Empty(t, sim.ctx.LockerHolds(target.Tile))
}

func TestAnNpcOutOfReachOfTheLockerKeepsWalking(t *testing.T) {
	sim, s := testMovementSystem(t)
	target := lockerBesideADoorway(t, sim)

	placeNpc(sim.npc, maps.TileCenter(2, 3))
	require.True(t, Tell(sim.ctx, sim.npc.entity, target, world.ActionRetrieve))
	require.NotNil(t, sim.npc.path.Target)

	s.work(sim.npc.entity, sim.npc.path, 8)
	assert.Equal(t, WorkWalking, sim.npc.path.Work.State)
	assert.NotNil(t, sim.npc.path.Target)
	assert.False(t, world.InReachOf(sim.ctx, sim.npc.entity, target))
}
