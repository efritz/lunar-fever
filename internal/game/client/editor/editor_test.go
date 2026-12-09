package editor

import (
	"os"
	"reflect"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/savedmap"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The tools the tests select, by their place in tools.
const (
	floorTool        = 0
	verticalWallTool = 1
	benchTool        = 5
	chargeTool       = 6
	playerTool       = 7
	npcTool          = 8
	roverTool        = 9
)

// menuView stands in for the menu the editor opens on escape.
type menuView struct{ editor *Editor }

func (*menuView) Init()              {}
func (*menuView) Exit()              {}
func (*menuView) Update(int64, bool) {}
func (*menuView) Render(int64)       {}
func (*menuView) IsOverlay() bool    { return true }

// inMapDir runs the test from an empty temporary directory, as the map is read from and
// saved to the working directory.
func inMapDir(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

// openEditor returns an editor over the map in the working directory. No window is opened:
// an editor needs one only to draw, and the tests drive its keyboard and mouse directly.
func openEditor(t *testing.T) *Editor {
	t.Helper()

	engineCtx := &window.Context{
		RenderingContext: rendering.Context{Width: constants.DisplayWidth, Height: constants.DisplayHeight},
		InputContext:     input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
		ViewManager:      view.NewManager(),
	}

	e, ok := NewEditor(engineCtx, func(e *Editor) view.View { return &menuView{editor: e} }).(*Editor)
	require.True(t, ok)
	e.Init()

	return e
}

// step runs one update of the editor over the input given since the last, as the game's
// loop does.
func step(e *Editor) {
	e.Keyboard.Update()
	e.Mouse.Update()
	e.Update(16, true)
}

// pointAt moves the mouse to the middle of the tile drawn at a row and column of the
// window. With the camera where it starts, that is the same row and column of the map
// until the map grows up or to the left.
func pointAt(e *Editor, row, col int) {
	e.Mouse.OnPositionChange(float64(col)*constants.TileSize+constants.TileSize/2, float64(row)*constants.TileSize+constants.TileSize/2)
}

// pointAtRightOf points at the right edge of a tile, which is clear of the toolbar for a tile
// of the second column of the map when the toolbar has grown a column.
func pointAtRightOf(e *Editor, row, col int) {
	e.Mouse.OnPositionChange(float64(col+1)*constants.TileSize-2, float64(row)*constants.TileSize+constants.TileSize/2)
}

func holdMouse(e *Editor)    { e.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Press) }
func releaseMouse(e *Editor) { e.Mouse.OnButtonChange(glfw.MouseButtonLeft, glfw.Release) }

// click presses and releases the mouse where it is, with an update for each.
func click(e *Editor) {
	holdMouse(e)
	step(e)
	releaseMouse(e)
	step(e)
}

// tap presses and releases a key, with an update for each.
func tap(e *Editor, key glfw.Key) {
	e.Keyboard.OnKeyChange(key, glfw.Press)
	step(e)
	e.Keyboard.OnKeyChange(key, glfw.Release)
	step(e)
}

// command taps a key with the command key held.
func command(e *Editor, key glfw.Key) {
	e.Keyboard.OnKeyChange(glfw.KeyLeftSuper, glfw.Press)
	tap(e, key)
	e.Keyboard.OnKeyChange(glfw.KeyLeftSuper, glfw.Release)
	step(e)
}

// isEmpty reports whether nothing has been drawn on the map.
func isEmpty(e *Editor) bool {
	return e.tileMap.Trim().Width() == 0
}

// sameMap reports whether two maps are the same size and hold the same tiles. A failed
// assertion over the maps themselves prints every tile of both.
func sameMap(a, b *maps.TileMap) bool {
	return reflect.DeepEqual(a, b)
}

func hasFloor(e *Editor, row, col int) bool {
	return e.tileMap.GetBit(row, col, maps.FloorBit)
}

func TestEditorOpensAnEmptyMapWhenNoneIsSaved(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	assert.Equal(t, [2]int{50, 50}, [2]int{e.tileMap.Width(), e.tileMap.Height()})
	assert.True(t, isEmpty(e))
	assert.Same(t, tools[floorTool], e.selected)
	assert.False(t, e.HasUnsavedChanges())
	assert.False(t, e.IsOverlay())
}

func TestEditorDragPaintsFloor(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	pointAt(e, 3, 3)
	step(e)
	assert.Equal(t, [2]int{3, 3}, [2]int{e.y, e.x})
	assert.Len(t, e.affectedTileIndexes, 1, "the tile the tool would change is highlighted")
	assert.False(t, e.isRemoveAction)
	assert.False(t, hasFloor(e, 3, 3), "pointing changes nothing")
	assert.False(t, e.HasUnsavedChanges())

	holdMouse(e)
	step(e)
	assert.True(t, hasFloor(e, 3, 3))
	assert.True(t, e.HasUnsavedChanges())

	pointAt(e, 3, 4)
	step(e)
	pointAt(e, 4, 4)
	step(e)
	assert.True(t, hasFloor(e, 3, 4), "the drag paints each tile it reaches")
	assert.True(t, hasFloor(e, 4, 4))

	releaseMouse(e)
	pointAt(e, 5, 4)
	step(e)
	assert.False(t, hasFloor(e, 5, 4), "the drag ended when the button was released")
	assert.False(t, e.performingAction)

	// A drag that begins on floor removes it, and goes on removing
	pointAt(e, 3, 3)
	step(e)
	assert.True(t, e.isRemoveAction)
	holdMouse(e)
	step(e)
	pointAt(e, 3, 4)
	step(e)
	pointAt(e, 3, 5)
	step(e)
	releaseMouse(e)
	step(e)
	assert.False(t, hasFloor(e, 3, 3))
	assert.False(t, hasFloor(e, 3, 4))
	assert.False(t, hasFloor(e, 3, 5), "there was nothing to remove, and nothing was added")
	assert.True(t, hasFloor(e, 4, 4))
}

func TestEditorHeldMouseEditsEachTileOnce(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	pointAt(e, 3, 3)
	holdMouse(e)
	step(e)
	require.True(t, hasFloor(e, 3, 3))

	// Holding still does not toggle the tile back
	step(e)
	step(e)
	assert.True(t, hasFloor(e, 3, 3))

	releaseMouse(e)
	step(e)
	command(e, glfw.KeyZ)
	assert.False(t, hasFloor(e, 3, 3), "one edit was made, so one undo takes it back")
}

func TestEditorSelectsAToolByKeyOrButton(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	tap(e, toolKey(verticalWallTool))
	assert.Same(t, tools[verticalWallTool], e.selected)

	for i, tool := range tools {
		x, y := buttonPosition(i)
		e.Mouse.OnPositionChange(float64(x+buttonSize/2), float64(y+buttonSize/2))
		click(e)
		assert.Same(t, tool, e.selected, "the button of the %s tool", tool.name)
		assert.True(t, e.overUI)
		assert.Empty(t, e.affectedTileIndexes, "nothing on the map is highlighted beneath the toolbar")
	}

	// The gap between two buttons is toolbar that selects nothing
	x, y := buttonPosition(1)
	e.Mouse.OnPositionChange(float64(x), float64(y-buttonGap/2))
	click(e)
	assert.Same(t, tools[len(tools)-1], e.selected)

	assert.True(t, isEmpty(e), "a click on the toolbar does not reach the map beneath it")
	assert.False(t, e.HasUnsavedChanges())
}

func TestEditorDragPausesOverTheToolbar(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	// The tile at row 2, column 1 is beside the toolbar, and the one left of it beneath it
	pointAt(e, 2, 2)
	holdMouse(e)
	step(e)
	pointAt(e, 2, 0)
	step(e)
	require.True(t, e.overUI)
	assert.Same(t, tools[floorTool], e.selected, "a drag onto a button does not press it")

	pointAt(e, 2, 3)
	step(e)
	assert.True(t, hasFloor(e, 2+e.offsetRow, 2+e.offsetCol))
	assert.True(t, hasFloor(e, 2+e.offsetRow, 3+e.offsetCol), "the drag picks up again when it leaves the toolbar")
	assert.False(t, hasFloor(e, 2+e.offsetRow, 0+e.offsetCol))

	// The status bar along the bottom of the window is not the map either
	releaseMouse(e)
	e.Mouse.OnPositionChange(400, float64(statusBarY+1))
	click(e)
	assert.True(t, e.overUI)
}

func TestEditorUndoAndRedo(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	pointAt(e, 3, 3)
	click(e)
	pointAt(e, 3, 5)
	click(e)
	require.True(t, hasFloor(e, 3, 3))
	require.True(t, hasFloor(e, 3, 5))

	tap(e, glfw.KeyZ)
	assert.True(t, hasFloor(e, 3, 5), "the key alone does nothing")

	command(e, glfw.KeyS)
	require.False(t, e.HasUnsavedChanges())

	command(e, glfw.KeyZ)
	assert.False(t, hasFloor(e, 3, 5))
	assert.True(t, hasFloor(e, 3, 3))
	assert.True(t, e.HasUnsavedChanges(), "taking an edit back changes the map that was saved")

	command(e, glfw.KeyY)
	assert.True(t, hasFloor(e, 3, 5))

	command(e, glfw.KeyZ)
	command(e, glfw.KeyZ)
	assert.True(t, isEmpty(e))

	// With nothing left to take back, the map is not marked as changed again
	command(e, glfw.KeyS)
	require.False(t, e.HasUnsavedChanges())
	command(e, glfw.KeyZ)
	assert.False(t, e.HasUnsavedChanges())

	command(e, glfw.KeyY)
	assert.True(t, hasFloor(e, 3, 3))
	assert.True(t, e.HasUnsavedChanges(), "the saved map no longer matches")
}

func TestEditorGrowsTheMapUpAndLeft(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	pointAt(e, 3, 3)
	click(e)
	require.True(t, hasFloor(e, 3, 3))

	// Two tiles from the edge is as near as the mouse gets without the map growing
	pointAt(e, 2, 2)
	step(e)
	require.Equal(t, 50, e.tileMap.Width())
	require.Equal(t, [2]int{0, 0}, [2]int{e.offsetRow, e.offsetCol})

	pointAtRightOf(e, 3, 1)
	step(e)
	assert.Equal(t, [2]int{50 + 1 + mapGrowth, 50}, [2]int{e.tileMap.Width(), e.tileMap.Height()})
	assert.Equal(t, [2]int{0, 1 + mapGrowth}, [2]int{e.offsetRow, e.offsetCol})
	assert.True(t, hasFloor(e, 3, 3+e.offsetCol), "what was drawn moves with the map")
	assert.False(t, hasFloor(e, 3, 3))

	row, col := e.targetOnMap()
	assert.Equal(t, [2]int{3, 1 + e.offsetCol}, [2]int{row, col}, "the mouse is over the same tile as before")
	assert.True(t, e.HasUnsavedChanges())

	// The edits made before the map grew are of the old map, and cannot be taken back
	command(e, glfw.KeyZ)
	assert.True(t, hasFloor(e, 3, 3+e.offsetCol))

	click(e)
	assert.True(t, hasFloor(e, 3, 1+e.offsetCol), "the tool acts where the mouse is")

	pointAt(e, 1, 3)
	step(e)
	assert.Equal(t, [2]int{50 + 1 + mapGrowth, 50 + 1 + mapGrowth}, [2]int{e.tileMap.Width(), e.tileMap.Height()})
	assert.Equal(t, [2]int{1 + mapGrowth, 1 + mapGrowth}, [2]int{e.offsetRow, e.offsetCol})
	assert.True(t, hasFloor(e, 3+e.offsetRow, 3+e.offsetCol))
	assert.True(t, hasFloor(e, 3+e.offsetRow, 1+e.offsetCol))

	// Having grown, the map has room around the mouse and stays as it is
	width, height := e.tileMap.Width(), e.tileMap.Height()
	pointAt(e, 0, 3)
	step(e)
	assert.Equal(t, [2]int{width, height}, [2]int{e.tileMap.Width(), e.tileMap.Height()})
}

func TestEditorDragCarriesOnAsTheMapGrows(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	pointAt(e, 3, 3)
	holdMouse(e)
	step(e)
	for col := 2; col >= 1; col-- {
		pointAtRightOf(e, 3, col)
		step(e)
	}
	releaseMouse(e)
	step(e)

	require.NotZero(t, e.offsetCol, "the drag reached the edge of the map")
	for col := 1; col <= 3; col++ {
		assert.True(t, hasFloor(e, 3, col+e.offsetCol), "column %d", col)
	}

	// The edit made after the map grew is of the new map
	command(e, glfw.KeyZ)
	assert.False(t, hasFloor(e, 3, 1+e.offsetCol))
	assert.True(t, hasFloor(e, 3, 2+e.offsetCol))
}

func TestEditorStartsBlankWithoutASavedMap(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	require.NoError(t, e.Err())
	require.NotNil(t, e.tileMap)
	assert.Equal(t, [2]int{50, 50}, [2]int{e.tileMap.Width(), e.tileMap.Height()})
}

// A saved map that cannot be read ends the game with an error that names the file, and the
// editor it leaves behind cannot save over it.
func TestEditorFailsOnASavedMapItCannotRead(t *testing.T) {
	inMapDir(t)
	corrupt := []byte{0x04}
	require.NoError(t, os.WriteFile(savedmap.Path, corrupt, 0o644))

	e := openEditor(t)

	require.Error(t, e.Err())
	assert.Contains(t, e.Err().Error(), savedmap.Path)
	assert.Contains(t, e.Err().Error(), "EOF")
	assert.Nil(t, e.tileMap, "no blank map stands in for the one that could not be read")

	assert.ErrorIs(t, e.Save(), errNoMap)
	contents, err := os.ReadFile(savedmap.Path)
	require.NoError(t, err)
	assert.Equal(t, corrupt, contents, "the file is as it was")
}

func TestEditorSavesAndReopensTheMap(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	for _, col := range []int{3, 4, 5} {
		pointAt(e, 3, col)
		click(e)
	}

	// A wall on the edge between the second and third tiles
	tap(e, toolKey(verticalWallTool))
	e.Mouse.OnPositionChange(5*constants.TileSize, 3*constants.TileSize+constants.TileSize/2)
	click(e)
	require.True(t, e.tileMap.GetBit(3, 4, maps.InteriorWallEBit))
	require.True(t, e.HasUnsavedChanges())

	_, _, found, err := savedmap.Read()
	require.NoError(t, err)
	require.False(t, found, "nothing is written until the map is saved")

	command(e, glfw.KeyS)
	assert.False(t, e.HasUnsavedChanges())

	saved, _, found, err := savedmap.Read()
	require.NoError(t, err)
	require.True(t, found)
	assert.True(t, sameMap(e.tileMap.Trim(), saved))
	assert.Equal(t, [2]int{5, 3}, [2]int{saved.Width(), saved.Height()}, "three tiles of floor with a border of one")

	tap(e, toolKey(floorTool))
	pointAt(e, 4, 3)
	click(e)
	require.True(t, e.HasUnsavedChanges())
	require.NoError(t, e.Save())
	assert.False(t, e.HasUnsavedChanges())

	// The saved map is smaller than the window, so it grows down and right, and not up or
	// left, as soon as the mouse is over it
	reopened := openEditor(t)
	assert.Equal(t, [2]int{5, 4}, [2]int{reopened.tileMap.Width(), reopened.tileMap.Height()})
	assert.False(t, reopened.HasUnsavedChanges())

	pointAt(reopened, 3, 4)
	step(reopened)
	assert.Equal(t, [2]int{0, 0}, [2]int{reopened.offsetRow, reopened.offsetCol})
	assert.Equal(t, [2]int{4 + mapPadding + 1 + mapGrowth, 3 + mapPadding + 1 + mapGrowth}, [2]int{reopened.tileMap.Width(), reopened.tileMap.Height()})
	assert.True(t, sameMap(e.tileMap.Trim(), reopened.tileMap.Trim()), "growing keeps what was saved")
	assert.False(t, reopened.HasUnsavedChanges(), "growing the map changes nothing that is saved")
}

// A charge is placed with its tool on the floor, saved with the map, and there when the
// map is opened again, on the tile it was placed on however the map was trimmed and grew.
func TestEditorPlacesItemsAndSavesThemWithTheMap(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	for _, col := range []int{3, 4, 5} {
		pointAt(e, 3, col)
		click(e)
	}

	tap(e, toolKey(chargeTool))
	require.Same(t, tools[chargeTool], e.selected)

	pointAt(e, 6, 6)
	click(e)
	assert.Empty(t, e.items.All(), "no charge is placed where there is no floor")
	assert.False(t, isEmpty(e), "and the tool changes no tile")

	pointAt(e, 3, 5)
	click(e)
	pointAt(e, 3, 3)
	click(e)
	charge := func(row, col int) maps.Item {
		return maps.Item{Kind: maps.ItemCharge, Tile: maps.Tile{Row: row, Col: col}}
	}
	require.Equal(t, []maps.Item{charge(3, 5), charge(3, 3)}, e.items.All())
	require.True(t, e.HasUnsavedChanges())

	// A click on a charge takes it away, and that is undone like any edit
	click(e)
	require.Equal(t, []maps.Item{charge(3, 5)}, e.items.All())
	command(e, glfw.KeyZ)
	require.ElementsMatch(t, []maps.Item{charge(3, 5), charge(3, 3)}, e.items.All())

	// The floor is not taken from under a charge, and the charge at (3, 3) is taken away
	// with its own tool before the floor is
	tap(e, toolKey(floorTool))
	pointAt(e, 3, 3)
	click(e)
	require.True(t, hasFloor(e, 3, 3), "the floor under a charge stays")
	require.Len(t, e.items.All(), 2)

	tap(e, toolKey(chargeTool))
	click(e)
	tap(e, toolKey(floorTool))
	click(e)
	require.False(t, hasFloor(e, 3, 3))
	require.Equal(t, []maps.Item{charge(3, 5)}, e.items.All())

	command(e, glfw.KeyS)
	saved, items, found, err := savedmap.Read()
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, [2]int{4, 3}, [2]int{saved.Width(), saved.Height()}, "two tiles of floor with a border of one")
	assert.Equal(t, []maps.Item{charge(1, 2)}, items.All(), "on its tile of the map as it was trimmed")
	assert.True(t, saved.GetBit(1, 2, maps.FloorBit))

	// The map grows up and to the left when the mouse nears those sides, and the charge
	// stays on its tile
	reopened := openEditor(t)
	require.Equal(t, []maps.Item{charge(1, 2)}, reopened.items.All())
	pointAtRightOf(reopened, 0, 1)
	step(reopened)
	require.NotZero(t, reopened.offsetRow)
	require.NotZero(t, reopened.offsetCol)
	moved := charge(1+reopened.offsetRow, 2+reopened.offsetCol)
	assert.Equal(t, []maps.Item{moved}, reopened.items.All())
	assert.True(t, hasFloor(reopened, moved.Tile.Row, moved.Tile.Col))
	assert.Equal(t, []maps.Item{moved}, reopened.items.On(reopened.tileMap))
}

// The player, the npcs, and the rover are placed with their tools. There is one player and
// one rover, so placing either again moves it, and nothing is placed on a tile that is
// taken or put where it would cover what is placed.
func TestEditorPlacesThePlayerTheNpcsAndTheRover(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	for row := 3; row <= 9; row++ {
		for col := 3; col <= 9; col++ {
			pointAt(e, row, col)
			click(e)
		}
	}

	at := func(kind maps.ItemKind, row, col int) maps.Item {
		return maps.Item{Kind: kind, Tile: maps.Tile{Row: row, Col: col}}
	}
	place := func(tool, row, col int) {
		tap(e, toolKey(tool))
		require.Same(t, tools[tool], e.selected)
		pointAt(e, row, col)
		click(e)
	}

	place(playerTool, 3, 3)
	place(npcTool, 3, 4)
	place(npcTool, 3, 5)
	place(roverTool, 6, 6)
	require.Equal(t, []maps.Item{at(maps.ItemPlayer, 3, 3), at(maps.ItemNpc, 3, 4), at(maps.ItemNpc, 3, 5), at(maps.ItemRover, 6, 6)}, e.items.All())

	// Placing the player again moves them, and undoing that puts them back
	place(playerTool, 5, 3)
	player, ok := e.items.Of(maps.ItemPlayer)
	require.True(t, ok)
	require.Equal(t, maps.Tile{Row: 5, Col: 3}, player.Tile)
	require.Len(t, e.items.All(), 4)
	command(e, glfw.KeyZ)
	player, _ = e.items.Of(maps.ItemPlayer)
	require.Equal(t, maps.Tile{Row: 3, Col: 3}, player.Tile)
	require.Len(t, e.items.All(), 4)

	// A tile holds one thing, and a tool takes away only what it places
	place(npcTool, 3, 3)
	place(roverTool, 3, 4)
	place(chargeTool, 3, 5)
	require.Len(t, e.items.All(), 4, "nothing is placed on a tile that is taken, or taken away by another tool")
	rover, _ := e.items.Of(maps.ItemRover)
	require.Equal(t, maps.Tile{Row: 6, Col: 6}, rover.Tile, "the rover is not moved onto a tile that is taken")

	// No bench goes over anybody, and no floor comes from under them
	place(benchTool, 3, 4)
	_, covered := e.tileMap.FixtureCovering(3, 4)
	require.False(t, covered, "a bench is not put over an npc")
	place(benchTool, 5, 6)
	_, covered = e.tileMap.FixtureCovering(5, 6)
	require.False(t, covered, "nor with its far tile over the rover")
	place(floorTool, 3, 3)
	require.True(t, hasFloor(e, 3, 3), "the floor under the player stays")

	// A click on an npc with its tool takes it away
	place(npcTool, 3, 5)
	require.Len(t, e.items.All(), 3)

	require.NoError(t, e.Save())
	_, items, found, err := savedmap.Read()
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, []maps.Item{at(maps.ItemNpc, 1, 2), at(maps.ItemRover, 4, 4), at(maps.ItemPlayer, 1, 1)}, items.All(),
		"on their tiles of the map as it was trimmed, the player last as the undo put them back")
}

// selectNamed chooses the tool of a name by clicking its button, as a tool past the tenth has
// no key, and returns it.
func selectNamed(t *testing.T, e *Editor, name string) *tool {
	t.Helper()

	for i, candidate := range tools {
		if candidate.name == name {
			x, y := buttonPosition(i)
			e.Mouse.OnPositionChange(float64(x+buttonSize/2), float64(y+buttonSize/2))
			click(e)
			require.Same(t, candidate, e.selected)

			return candidate
		}
	}

	require.Failf(t, "no such tool", "there is no tool named %q", name)

	return nil
}

// Every fixture has a tool, each tool takes away only its own, and what is placed and the
// surface are saved with the map and there when it is opened again.
func TestEditorPlacesEveryFixtureAndTheSurface(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	for row := 3; row <= 7; row++ {
		for col := 3; col <= 9; col++ {
			pointAt(e, row, col)
			click(e)
		}
	}

	type placement struct {
		tool     string
		bit      maps.FixtureBit
		row, col int
	}
	placements := []placement{
		{"Bench", maps.FixtureBench, 3, 3},
		{"Chair", maps.FixtureChair, 3, 4},
		{"Crate", maps.FixtureCrate, 3, 5},
		{"Locker", maps.FixtureLocker, 3, 6},
		{"Console", maps.FixtureConsole, 3, 7},
		{"Table", maps.FixtureTable, 3, 8},
		{"Giant thing", maps.FixtureGiantThing, 5, 3},
	}

	for _, p := range placements {
		selectNamed(t, e, p.tool)
		pointAt(e, p.row, p.col)
		click(e)

		fixture, ok := e.tileMap.GetFixture(p.row, p.col)
		require.True(t, ok, "the %s tool places a fixture", p.tool)
		require.Equal(t, p.bit, fixture.Bit, "the %s tool places a %s", p.tool, p.tool)
	}

	// A tool leaves the fixtures of the others where they are
	selectNamed(t, e, "Chair")
	pointAt(e, 3, 3)
	click(e)
	fixture, ok := e.tileMap.GetFixture(3, 3)
	require.True(t, ok)
	require.Equal(t, maps.FixtureBench, fixture.Bit, "the chair tool does not take away a bench")

	selectNamed(t, e, "Crate")
	pointAt(e, 3, 5)
	click(e)
	_, ok = e.tileMap.GetFixture(3, 5)
	require.False(t, ok, "and takes away a crate")
	command(e, glfw.KeyZ)
	_, ok = e.tileMap.GetFixture(3, 5)
	require.True(t, ok, "which is put back by undo")

	// The surface is placed on floor, one to a tile, and taken away by its tool
	selectNamed(t, e, "Surface")
	pointAt(e, 7, 9)
	click(e)
	pointAt(e, 6, 9)
	click(e)
	pointAt(e, 6, 9)
	click(e)
	require.Equal(t, []maps.Item{{Kind: maps.ItemSurface, Tile: maps.Tile{Row: 7, Col: 9}}}, e.items.All())

	require.NoError(t, e.Save())
	saved, items, found, err := savedmap.Read()
	require.NoError(t, err)
	require.True(t, found)

	kinds := map[maps.FixtureBit]int{}
	for row := 0; row < saved.Height(); row++ {
		for col := 0; col < saved.Width(); col++ {
			if fixture, ok := saved.GetFixture(row, col); ok {
				kinds[fixture.Bit]++
			}
		}
	}
	assert.Equal(t, map[maps.FixtureBit]int{
		maps.FixtureBench: 1, maps.FixtureChair: 1, maps.FixtureCrate: 1, maps.FixtureLocker: 1,
		maps.FixtureConsole: 1, maps.FixtureTable: 1, maps.FixtureGiantThing: 1,
	}, kinds)

	require.Len(t, items.All(), 1)
	assert.Equal(t, maps.ItemSurface, items.All()[0].Kind)
	assert.True(t, saved.GetBit(items.All()[0].Tile.Row, items.All()[0].Tile.Col, maps.FloorBit))
}

// The case, the badge, and the keycard are placed on floor with a tool each, which is undone
// and done again, and they are saved with the map and there when it is opened again.
func TestEditorPlacesCasesBadgesAndKeycards(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	for _, col := range []int{3, 4, 5, 6} {
		pointAt(e, 3, col)
		click(e)
	}

	at := func(kind maps.ItemKind, col int) maps.Item {
		return maps.Item{Kind: kind, Tile: maps.Tile{Row: 3, Col: col}}
	}
	for col, named := range map[int]struct {
		tool string
		kind maps.ItemKind
	}{
		3: {"Case", maps.ItemCase},
		4: {"Badge", maps.ItemBadge},
		5: {"Keycard", maps.ItemKeycard},
		6: {"Freight crate", maps.ItemCrate},
	} {
		selectNamed(t, e, named.tool)
		pointAt(e, 3, col)
		click(e)
		require.Contains(t, e.items.All(), at(named.kind, col))
	}
	require.Len(t, e.items.All(), 4)

	command(e, glfw.KeyZ)
	require.Len(t, e.items.All(), 3, "the last placing is undone")
	command(e, glfw.KeyY)
	require.Len(t, e.items.All(), 4, "and done again")

	require.NoError(t, e.Save())
	_, items, found, err := savedmap.Read()
	require.NoError(t, err)
	require.True(t, found)

	var kinds []maps.ItemKind
	for _, item := range items.All() {
		kinds = append(kinds, item.Kind)
	}
	assert.ElementsMatch(t, []maps.ItemKind{maps.ItemCase, maps.ItemBadge, maps.ItemKeycard, maps.ItemCrate}, kinds)
}

// The receiving locker and the terminal are placed on floor with a tool each, which is undone
// and done again, and they are saved with the map and there when it is opened again.
func TestEditorPlacesLockersAndTerminals(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	for _, col := range []int{3, 4} {
		pointAt(e, 3, col)
		click(e)
	}

	for col, named := range map[int]struct {
		tool string
		kind maps.ItemKind
	}{
		3: {"Receiving locker", maps.ItemLocker},
		4: {"Terminal", maps.ItemTerminal},
	} {
		selectNamed(t, e, named.tool)
		pointAt(e, 3, col)
		click(e)
		require.Contains(t, e.items.All(), maps.Item{Kind: named.kind, Tile: maps.Tile{Row: 3, Col: col}})
	}
	require.Len(t, e.items.All(), 2)

	command(e, glfw.KeyZ)
	require.Len(t, e.items.All(), 1, "the last placing is undone")
	command(e, glfw.KeyY)
	require.Len(t, e.items.All(), 2, "and done again")

	require.NoError(t, e.Save())
	_, items, found, err := savedmap.Read()
	require.NoError(t, err)
	require.True(t, found)

	var kinds []maps.ItemKind
	for _, item := range items.All() {
		kinds = append(kinds, item.Kind)
	}
	assert.ElementsMatch(t, []maps.ItemKind{maps.ItemLocker, maps.ItemTerminal}, kinds)
}

func TestEditorSaveFailure(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	pointAt(e, 3, 3)
	click(e)

	// A directory where the map file goes cannot be written over
	require.NoError(t, os.Mkdir("map.dat", 0o755))
	assert.Error(t, e.Save())
	assert.True(t, e.HasUnsavedChanges(), "what could not be saved is still unsaved")
}

func TestEditorEscapeOpensTheMenu(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	pointAt(e, 3, 3)
	holdMouse(e)
	step(e)
	require.True(t, e.performingAction)

	e.Keyboard.OnKeyChange(glfw.KeyEscape, glfw.Press)
	pointAt(e, 3, 4)
	step(e)
	require.Equal(t, 1, e.ViewManager.NumViews())
	assert.False(t, hasFloor(e, 3, 4), "the update that opens the menu does nothing else")

	// The drag ended with the menu, though the button is still held when it closes
	e.Keyboard.OnKeyChange(glfw.KeyEscape, glfw.Release)
	pointAt(e, 3, 5)
	step(e)
	assert.False(t, hasFloor(e, 3, 5))
	assert.Equal(t, 1, e.ViewManager.NumViews())
}

func TestEditorWithoutFocusIgnoresInput(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	pointAt(e, 3, 3)
	holdMouse(e)
	e.Keyboard.OnKeyChange(glfw.KeyEscape, glfw.Press)
	e.Keyboard.OnKeyChange(toolKey(verticalWallTool), glfw.Press)
	e.Keyboard.Update()
	e.Mouse.Update()
	e.Update(16, false)

	assert.True(t, isEmpty(e))
	assert.Equal(t, 50, e.tileMap.Width(), "the map did not grow around the mouse")
	assert.Same(t, tools[floorTool], e.selected)
	assert.Zero(t, e.ViewManager.NumViews())
}

func TestEditorShowsAFailedSaveFromTheKeyAndKeepsGoing(t *testing.T) {
	inMapDir(t)
	e := openEditor(t)

	pointAt(e, 3, 3)
	click(e)
	require.True(t, e.HasUnsavedChanges())

	// A directory where the save writes its temporary file makes the save fail.
	require.NoError(t, os.Mkdir("map.dat.tmp", 0o755))

	require.NotPanics(t, func() { command(e, glfw.KeyS) })
	assert.True(t, e.HasUnsavedChanges(), "a failed save leaves the map unsaved")
	assert.Contains(t, e.saveFailure(), "Save failed: ")

	// The editor is still there to be used, and a save that works clears the message.
	pointAt(e, 3, 5)
	click(e)
	assert.True(t, hasFloor(e, 3, 5))

	require.NoError(t, os.Remove("map.dat.tmp"))
	command(e, glfw.KeyS)
	assert.False(t, e.HasUnsavedChanges())
	assert.Empty(t, e.saveFailure())
}

func TestJoinsAreDrawnOnceAndLooseEndsAreReported(t *testing.T) {
	end := func(row, col int) maps.Item {
		return maps.Item{Kind: maps.ItemVent, Tile: maps.Tile{Row: row, Col: col}}
	}
	items := maps.NewItems(end(1, 1), end(2, 2), end(3, 3), maps.Item{Kind: maps.ItemCharge, Tile: maps.Tile{Row: 0, Col: 0}})
	require.True(t, items.Join(maps.Tile{Row: 1, Col: 1}, maps.Tile{Row: 2, Col: 2}))

	placed := items.All()
	pairs := joinedPairs(placed)
	require.Len(t, pairs, 1)
	assert.Equal(t, maps.Tile{Row: 1, Col: 1}, pairs[0][0].Tile)
	assert.Equal(t, maps.Tile{Row: 2, Col: 2}, pairs[0][1].Tile)

	assert.Equal(t, []maps.Item{end(3, 3)}, looseItems(placed), "a charge links to nothing, so it is never loose")
	assert.Equal(t, "1 vent end has no other end: place another", looseNotice(placed))

	items.Place(end(4, 4))
	assert.Equal(t, "2 vent ends have no other end: place another", looseNotice(items.All()))

	pair := maps.NewItems(end(1, 1), end(1, 2))
	require.True(t, pair.Join(maps.Tile{Row: 1, Col: 1}, maps.Tile{Row: 1, Col: 2}))
	assert.Empty(t, looseNotice(pair.All()), "nothing is said of ends that are joined")
}
