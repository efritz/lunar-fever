package editor

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client/savedmap"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// placePlayer puts the player on a tile directly, as a map that was opened with one has it.
func placePlayer(e *Editor, row, col int) {
	e.items.Place(maps.Item{Kind: maps.ItemPlayer, Tile: maps.Tile{Row: row, Col: col}})
}

// paintFloor draws a block of floor, with the floor tool.
func paintFloor(e *Editor, fromRow, toRow, fromCol, toCol int) {
	for row := fromRow; row <= toRow; row++ {
		for col := fromCol; col <= toCol; col++ {
			pointAt(e, row, col)
			click(e)
		}
	}
}

// idle runs updates of the editor for a number of milliseconds that nothing is edited in.
func idle(e *Editor, ms int64) {
	for elapsed := int64(0); elapsed < ms; elapsed += 16 {
		step(e)
	}
}

// A surface item in a room with no hole, which the game says as it starts, is said by the
// editor once the edits pause and not on every edit, and goes when the surface is taken away.
func TestEditorChecksTheMapOnceEditsPause(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)
	require.Len(t, e.Problems(), 1, "a map with nothing on it has no player")
	assert.Contains(t, e.Problems()[0], "no player is placed")

	// Floor with walls round it is a room with no hole in its hull
	paintFloor(e, 3, 5, 3, 5)
	for i := 3; i <= 5; i++ {
		e.tileMap.SetEdge(2, i, maps.SouthEdge, maps.EdgeWall)
		e.tileMap.SetEdge(5, i, maps.SouthEdge, maps.EdgeWall)
		e.tileMap.SetEdge(i, 2, maps.EastEdge, maps.EdgeWall)
		e.tileMap.SetEdge(i, 5, maps.EastEdge, maps.EdgeWall)
	}

	placePlayer(e, 3, 3)

	selectNamed(t, e, "Surface")
	pointAt(e, 4, 4)
	click(e)
	require.Len(t, e.items.All(), 2)

	require.True(t, e.checkPending)
	assert.Len(t, e.Problems(), 1, "the check does not run with the edit: it is the one of the map as it was")

	idle(e, checkDelayMs/2)
	assert.Contains(t, e.Problems()[0], "no player is placed", "nor before the edits have paused")

	idle(e, checkDelayMs)
	require.False(t, e.checkPending)
	require.Len(t, e.Problems(), 1)
	assert.Contains(t, e.Problems()[0], "no hole in its hull")
	assert.Equal(t, "1 problem with the map: Cmd+K lists it", e.problemNotice())

	// Taking the surface away takes the problem with it, once the edits pause again
	pointAt(e, 4, 4)
	click(e)
	assert.Len(t, e.items.All(), 1)
	idle(e, 2*checkDelayMs)
	assert.Empty(t, e.Problems())
	assert.Empty(t, e.problemNotice())
}

// Cmd+K checks at once and opens the panel, which lists each problem, and closes it again.
func TestEditorListsTheProblemsOnRequest(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	paintFloor(e, 3, 3, 3, 4)
	placePlayer(e, 3, 4)
	selectNamed(t, e, "Vent")
	pointAt(e, 3, 3)
	click(e)
	require.Empty(t, e.problemLines(1000), "the panel is closed")

	command(e, glfw.KeyK)
	require.Len(t, e.Problems(), 1)
	assert.Contains(t, e.Problems()[0], "the vent end at row 3 and column 3")

	lines := e.problemLines(1000)
	require.Len(t, lines, 2)
	assert.Equal(t, "1 problem with the map (saving is still allowed)", lines[0])
	assert.Equal(t, e.Problems()[0], lines[1])

	command(e, glfw.KeyK)
	assert.Empty(t, e.problemLines(1000))
}

// The panel lists a few problems and says how many more there are.
func TestEditorCutsALongListOfProblems(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	paintFloor(e, 3, 3, 3, 3+2*maxProblemLines)
	// Each end is placed on its own, so none is joined
	for col := 3; col <= 3+2*maxProblemLines; col += 2 {
		e.items.Place(maps.Item{Kind: maps.ItemVent, Tile: maps.Tile{Row: 3, Col: col}})
	}
	e.showProblems = true
	e.Check()
	require.Greater(t, len(e.Problems()), maxProblemLines)

	lines := e.problemLines(1000)
	assert.Len(t, lines, 1+maxProblemLines+1)
	assert.Contains(t, lines[len(lines)-1], "more")
}

// A map with problems is saved all the same: the check warns and does not refuse.
func TestEditorSavesAMapWithProblems(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	paintFloor(e, 3, 3, 3, 4)
	placePlayer(e, 3, 4)
	selectNamed(t, e, "Vent")
	pointAt(e, 3, 3)
	click(e)
	require.True(t, e.HasUnsavedChanges())

	command(e, glfw.KeyS)
	assert.False(t, e.HasUnsavedChanges())
	assert.NoError(t, e.saveErr)
	assert.Len(t, e.Problems(), 1, "saving checks the map")
	assert.False(t, e.checkPending)

	_, items, found, err := savedmap.Read()
	require.NoError(t, err)
	require.True(t, found)
	assert.Len(t, items.All(), 2)
}

// A map that is opened is checked, so that the problems of one drawn before are there to see.
func TestEditorChecksTheMapItOpens(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	paintFloor(e, 3, 3, 3, 4)
	placePlayer(e, 3, 4)
	selectNamed(t, e, "Vent")
	pointAt(e, 3, 3)
	click(e)
	require.NoError(t, e.Save())

	reopened := openEditor(t)
	assert.Len(t, reopened.Problems(), 1)
}

// A rover is refused where its body of 3.4 tiles by 3.8 would not be clear, and the status bar
// says why where the mouse is. Where it fits it is parked, and a bench in its body refuses it.
func TestEditorRefusesARoverWithNoRoomForItAndSaysWhy(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	paintFloor(e, 3, 9, 3, 9)
	selectNamed(t, e, "Rover")
	pointAt(e, 4, 6)
	step(e)
	assert.Contains(t, e.refusalNotice(), "the edge of the floor is in it")

	click(e)
	assert.Empty(t, e.items.All(), "a rover is not parked on a floor it does not fit")

	pointAt(e, 6, 6)
	step(e)
	assert.Empty(t, e.refusalNotice())
	click(e)
	require.Len(t, e.items.All(), 1)

	// Where a rover is already, the click takes it away, and says nothing of room
	click(e)
	assert.Empty(t, e.items.All())
	assert.Empty(t, e.refusalNotice())

	// A bench two tiles off, in the way of its body
	selectNamed(t, e, "Bench")
	pointAt(e, 7, 7)
	click(e)
	selectNamed(t, e, "Rover")
	pointAt(e, 6, 6)
	step(e)
	assert.Contains(t, e.refusalNotice(), "a fixture is in it")
	click(e)
	assert.Empty(t, e.items.All())

	// The check of the level says the same of a rover that is in a map anyway
	e.items.Place(maps.Item{Kind: maps.ItemRover, Tile: maps.Tile{Row: 6, Col: 6}})
	placePlayer(e, 3, 3)
	e.Check()
	require.Len(t, e.Problems(), 1)
	assert.Contains(t, e.Problems()[0], "the rover at row 6 and column 6 is cramped")
}
