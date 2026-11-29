package commands

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var floorTool = Toggle{Add: AddFloor(), Remove: RemoveFloor()}

// drag makes the edit of a tool at each of the tiles in turn, as a mouse held down over
// them does, and returns how many of them it changed.
func drag(e *Executor, tool Toggle, tiles ...TileIndex) int {
	e.PrepareAction(tool, tiles[0].Row, tiles[0].Col)

	changed := 0
	for _, tile := range tiles {
		if e.ExecuteAction(tile.Row, tile.Col) {
			changed++
		}
	}

	return changed
}

func TestExecutorAddsWhereThereIsNothingAndRemovesWhereThereIs(t *testing.T) {
	m := floorMap(5, 5, 2, 2, 2, 2)
	e := NewExecutor(m)

	affected, isRemove := e.HasAction(floorTool, 2, 3)
	assert.NotEmpty(t, affected)
	assert.False(t, isRemove, "open ground gets floor")

	affected, isRemove = e.HasAction(floorTool, 2, 2)
	assert.NotEmpty(t, affected)
	assert.True(t, isRemove, "floor is taken up")
}

func TestExecutorWithoutADragDoesNothing(t *testing.T) {
	m := maps.NewTileMap(5, 5)
	e := NewExecutor(m)

	assert.False(t, e.ExecuteAction(2, 2))
	assert.False(t, e.Undo())
	assert.False(t, e.Redo())
}

// A drag does what it did where it began. One that began on floor takes up floor and leaves
// open ground alone, where a fresh click on that ground would have laid floor on it.
func TestExecutorDragKeepsDoingWhatItBeganWith(t *testing.T) {
	m := floorMap(6, 5, 2, 1, 2, 2)
	e := NewExecutor(m)

	changed := drag(e, floorTool, TileIndex{2, 1}, TileIndex{2, 2}, TileIndex{2, 3})

	assert.Equal(t, 2, changed)
	for col := 1; col <= 3; col++ {
		assert.False(t, m.GetBit(2, col, maps.FLOOR_BIT), "col %d", col)
	}
}

func TestExecutorUndoAndRedo(t *testing.T) {
	m := maps.NewTileMap(6, 5)
	e := NewExecutor(m)

	empty := snapshot(m)
	require.Equal(t, 1, drag(e, floorTool, TileIndex{2, 1}))
	one := snapshot(m)
	require.Equal(t, 1, drag(e, floorTool, TileIndex{2, 2}))
	two := snapshot(m)

	require.True(t, e.Undo())
	assert.Equal(t, one, snapshot(m))
	require.True(t, e.Undo())
	assert.Equal(t, empty, snapshot(m))
	assert.False(t, e.Undo(), "nothing is left to take back")

	require.True(t, e.Redo())
	assert.Equal(t, one, snapshot(m))
	require.True(t, e.Redo())
	assert.Equal(t, two, snapshot(m))
	assert.False(t, e.Redo(), "nothing is left to make again")
}

func TestExecutorNewEditForgetsWhatWasUndone(t *testing.T) {
	m := maps.NewTileMap(6, 5)
	e := NewExecutor(m)

	drag(e, floorTool, TileIndex{2, 1})
	require.True(t, e.Undo())
	drag(e, floorTool, TileIndex{2, 3})

	assert.False(t, e.Redo())
	assert.False(t, m.GetBit(2, 1, maps.FLOOR_BIT))
	assert.True(t, m.GetBit(2, 3, maps.FLOOR_BIT))
}

func TestExecutorKeepsOnlySoManyEdits(t *testing.T) {
	m := maps.NewTileMap(4, 4)
	e := NewExecutor(m)

	// Each click on the same tile lays floor or takes it up
	for range MaxUndoStack + 10 {
		require.Equal(t, 1, drag(e, floorTool, TileIndex{1, 1}))
	}

	undone := 0
	for e.Undo() {
		undone++
	}
	assert.Equal(t, MaxUndoStack, undone)
}

func TestExecutorSetTileMapDropsTheHistory(t *testing.T) {
	m := maps.NewTileMap(4, 4)
	e := NewExecutor(m)
	drag(e, floorTool, TileIndex{1, 1})

	grown := maps.NewTileMap(8, 8)
	e.SetTileMap(grown)
	assert.False(t, e.Undo(), "the commands were made for the old map")

	require.Equal(t, 1, drag(e, floorTool, TileIndex{6, 6}))
	assert.True(t, grown.GetBit(6, 6, maps.FLOOR_BIT), "edits go to the new map")
}
