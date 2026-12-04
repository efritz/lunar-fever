package scale

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/world/systems"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLayoutRejectsNoRooms(t *testing.T) {
	_, err := NewLayout(0)
	assert.Error(t, err)
}

// TestLayoutIsOnePiece holds that a walk from the first tile of floor to the last has a way,
// whatever the number of rooms is, including the ones that leave the last row of the grid
// partly empty.
func TestLayoutIsOnePiece(t *testing.T) {
	for _, rooms := range []int{1, 2, 3, 5, 9, 12} {
		layout, err := NewLayout(rooms)
		require.NoError(t, err)
		assert.Equal(t, rooms*roomCols*roomRows, len(layout.Floors), "%d rooms", rooms)

		ctx, _ := systems.NewWorld(layout.TileMap)

		_, ok := ctx.Mesh().Walk(layout.Floors[0], layout.Floors[len(layout.Floors)-1], nil)
		assert.True(t, ok, "%d rooms: there is a way from the first tile to the last", rooms)
	}
}

func newWorkload(t *testing.T, rooms, npcs int, seed int64) *Workload {
	t.Helper()

	layout, err := NewLayout(rooms)
	require.NoError(t, err)

	ctx, manager := systems.NewWorld(layout.TileMap)
	w, err := NewWorkload(ctx, manager, layout, npcs, seed)
	require.NoError(t, err)

	return w
}

func TestWorkloadRejectsACrowdThatFillsTheFloor(t *testing.T) {
	layout, err := NewLayout(1)
	require.NoError(t, err)

	ctx, manager := systems.NewWorld(layout.TileMap)

	_, err = NewWorkload(ctx, manager, layout, len(layout.Floors), 1)
	assert.Error(t, err)
}

func TestWorkloadShape(t *testing.T) {
	w := newWorkload(t, 4, 12, 1)
	shape := w.Shape()

	assert.Equal(t, 4, shape.Rooms)
	assert.Equal(t, 4*roomCols*roomRows, shape.Tiles)
	assert.Equal(t, 12, shape.Npcs)
	assert.Positive(t, shape.StaticBodies)
	assert.Positive(t, shape.Nodes)
}

// TestWorkloadKeepsNpcsWalking holds that a run does not run out of work: npcs that arrive
// are sent somewhere else, and the crowd goes on moving.
func TestWorkloadKeepsNpcsWalking(t *testing.T) {
	w := newWorkload(t, 4, 12, 1)
	before := w.Digest()

	for range 2000 {
		w.Step()
	}

	assert.NotEqual(t, before, w.Digest())
	assert.Greater(t, w.Retargets(), int64(12), "an npc was sent somewhere after the first walk")
}

func TestWorkloadIsDeterministic(t *testing.T) {
	run := func(seed int64) (uint64, int64) {
		w := newWorkload(t, 4, 12, seed)
		for range 800 {
			w.Step()
		}

		return w.Digest(), w.Retargets()
	}

	digest, retargets := run(1)
	again, againRetargets := run(1)
	assert.Equal(t, digest, again)
	assert.Equal(t, retargets, againRetargets)

	other, _ := run(2)
	assert.NotEqual(t, digest, other, "another seed is another crowd")
}
