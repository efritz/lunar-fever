package editor

import (
	"errors"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/camera"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/client/savedmap"
	"github.com/efritz/lunar-fever/internal/game/client/sprites"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/edits"
	"github.com/go-gl/glfw/v3.3/glfw"
)

const tileSize = float32(constants.TileSize)

type Editor struct {
	*window.Context
	tileMap  *maps.TileMap
	executor *edits.Executor

	// items are the items placed on the map, by its rows and columns. They are not part of
	// the tile map, so they are moved with it when it grows and when it is trimmed to be
	// saved, and only those that lie where an item can are drawn and saved (Items.On).
	items *maps.Items

	// baseRenderer draws tileMap. It is made by the first Render after the map is loaded or
	// replaced and not by the update that did so, so that an update needs nothing of the
	// window but its keyboard and mouse.
	baseRenderer *maprender.BaseRenderer

	// sprites are what the map and its items are drawn with, found in the atlas by the first Render.
	sprites *sprites.Set

	// camera is the editor's own view of the map, moved by cameraController.
	camera           *camera.Camera
	cameraController *camera.Controller

	x, y                int
	selected            *tool
	performingAction    bool
	affectedTileIndexes []maps.Tile
	isRemoveAction      bool
	overUI              bool

	// saveErr is why the last save failed, and nil if it did not. The status bar says it, so
	// that a save from the key, which has no menu to say it in, is not silent.
	saveErr error

	// problems are what the last check of the map found (Check), and showProblems says whether
	// the panel lists them. checkPending is true from an edit until the check that follows it,
	// which is made once sinceEditMs reaches checkDelayMs.
	problems     []error
	showProblems bool
	checkPending bool
	sinceEditMs  int64

	offsetRow int
	offsetCol int

	menuFactory MenuFactory
	dirty       bool
}

// MenuFactory creates the view shown over the editor when escape is pressed.
type MenuFactory func(e *Editor) view.View

func NewEditor(engineCtx *window.Context, menuFactory MenuFactory) view.View {
	return &Editor{
		Context:     engineCtx,
		menuFactory: menuFactory,
	}
}

func (e *Editor) HasUnsavedChanges() bool {
	return e.dirty
}

// Save writes the map over the one saved before. An editor whose map could not be read has
// none to write, and leaves the file as it is.
func (e *Editor) Save() error {
	// The problems are listed and the map is saved all the same.
	e.Check()
	e.saveErr = e.save()
	return e.saveErr
}

func (e *Editor) save() error {
	if e.tileMap == nil {
		return errNoMap
	}

	trimmed, dRow, dCol := e.tileMap.TrimShift()
	items := maps.NewItems(e.items.On(e.tileMap)...)
	items.Shift(dRow, dCol)

	if err := savedmap.Write(trimmed, items); err != nil {
		return err
	}

	e.dirty = false
	return nil
}

// errNoMap is what Save returns when the saved map could not be read.
var errNoMap = errors.New("the saved map could not be read, so there is nothing to save over it")

// Init opens the saved map, or a blank one when none has been saved. A map that is there
// and cannot be read ends the game: starting blank in its place would let the next save
// replace it. The editor is then left without a map, and is not updated or drawn again.
func (e *Editor) Init() {
	tm, items, found, err := savedmap.Read()
	if err != nil {
		e.Fail(err)
		return
	}
	if !found {
		tm, items = maps.NewTileMap(50, 50), maps.NewItems()
	}
	e.tileMap = tm
	e.items = items
	e.baseRenderer = nil
	e.executor = edits.NewExecutor(e.tileMap)
	e.selected = tools[0]
	e.camera = camera.NewCamera(e.Width, e.Height)
	e.cameraController = camera.NewController(e.camera, e.Keyboard, e.Mouse)
	e.Check()
}

func (e *Editor) Exit() {}

const (
	// mapPadding is the number of empty tiles kept between the mouse and the edge of the map.
	mapPadding = 2

	// mapGrowth is the number of tiles added past the padding when the map has to grow, so
	// that it grows rarely. Growing drops the undo history.
	mapGrowth = 16
)

// ensureMapAccommodates grows the map so that the given tile is at least mapPadding tiles
// from its edges. It reports whether the map grew, after which map rows and columns have
// shifted by the change to offsetRow and offsetCol.
func (e *Editor) ensureMapAccommodates(row, col int) bool {
	expandLeft := 0
	if minCol := col - mapPadding; minCol < 0 {
		expandLeft = -minCol + mapGrowth
	}

	expandTop := 0
	if minRow := row - mapPadding; minRow < 0 {
		expandTop = -minRow + mapGrowth
	}

	expandRight := 0
	if maxCol := col + mapPadding; maxCol >= e.tileMap.Width() {
		expandRight = maxCol - e.tileMap.Width() + 1 + mapGrowth
	}

	expandBottom := 0
	if maxRow := row + mapPadding; maxRow >= e.tileMap.Height() {
		expandBottom = maxRow - e.tileMap.Height() + 1 + mapGrowth
	}

	if expandLeft == 0 && expandTop == 0 && expandRight == 0 && expandBottom == 0 {
		return false
	}

	oldMap := e.tileMap
	newMap := maps.NewTileMap(oldMap.Width()+expandLeft+expandRight, oldMap.Height()+expandTop+expandBottom)

	for col := 0; col < oldMap.Width(); col++ {
		for row := 0; row < oldMap.Height(); row++ {
			newMap.SetBits(row+expandTop, col+expandLeft, oldMap.GetBits(row, col))
		}
	}

	e.tileMap = newMap
	e.offsetRow += expandTop
	e.offsetCol += expandLeft

	e.items.Shift(expandTop, expandLeft)

	e.baseRenderer = nil
	e.executor.SetTileMap(e.tileMap)
	return true
}

// Update runs one step of the editor. Each part of it is a method below, in the order they
// run: a key or click chooses a tool before the mouse is tracked, and the mouse is tracked
// before the tool is used where it points.
func (e *Editor) Update(elapsedMs int64, hasFocus bool) {
	if !hasFocus {
		return
	}

	if e.openMenu() {
		return
	}

	e.selectTool()
	e.cameraController.Update(elapsedMs)
	e.useTool(e.trackMouse())
	e.undoOrRedo()
	e.saveOnRequest()
	e.checkOnRequest()
	e.checkWhenIdle(elapsedMs)
}

// openMenu shows the editor's menu when escape is pressed, and reports whether it did. A
// drag in progress ends there.
func (e *Editor) openMenu() bool {
	if !e.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) {
		return false
	}

	e.performingAction = false
	e.ViewManager.Add(e.menuFactory(e))
	return true
}

// selectTool picks the tool whose key was pressed or whose button on the toolbar was clicked.
func (e *Editor) selectTool() {
	for i, t := range tools[:min(len(tools), keyedTools)] {
		if e.Keyboard.IsKeyNewlyDown(toolKey(i)) {
			e.selected = t
		}
	}

	screenX, screenY := e.mouseOnScreen()
	e.overUI = isOverUI(screenX, screenY)

	if e.overUI && e.Mouse.LeftButtonNewlyDown() {
		if i, ok := toolAt(screenX, screenY); ok {
			e.selected = tools[i]
		}
	}
}

func (e *Editor) mouseOnScreen() (x, y float32) {
	return float32(e.Mouse.X()), float32(e.Mouse.Y())
}

// trackMouse works out which tile the mouse is over, grows the map if that is near its edge,
// and finds what the selected tool would change there. It reports whether the mouse is over
// a different tile than it was. Over the toolbar it tracks nothing: a drag that began on the
// map picks up again when the mouse comes back.
func (e *Editor) trackMouse() (moved bool) {
	if !e.Mouse.LeftButton() {
		e.performingAction = false
	}

	if e.overUI {
		e.affectedTileIndexes = nil
		return false
	}

	oldX, oldY := e.x, e.y
	onMap := e.camera.Unproject(e.Mouse.Position())
	e.x, e.y = e.selected.target(onMap.X, onMap.Y)

	// Growing the map shifts its rows and columns, which targetOnMap accounts for
	e.ensureMapAccommodates(e.targetOnMap())

	row, col := e.targetOnMap()
	e.affectedTileIndexes, e.isRemoveAction = e.executor.HasAction(e.selected.edits(e.items), row, col)

	return e.x != oldX || e.y != oldY
}

// targetOnMap returns the row and column of the map that the mouse is over.
func (e *Editor) targetOnMap() (row, col int) {
	return e.y + e.offsetRow, e.x + e.offsetCol
}

// useTool begins a drag when the mouse is pressed on the map, and applies the tool to each
// tile the drag reaches.
func (e *Editor) useTool(moved bool) {
	if e.overUI {
		return
	}

	row, col := e.targetOnMap()
	pressed := e.Mouse.LeftButtonNewlyDown()

	if pressed {
		e.executor.PrepareAction(e.selected.edits(e.items), row, col)
		e.performingAction = true
	}

	if e.performingAction && (pressed || moved) && e.executor.ExecuteAction(row, col) {
		e.edited()
	}
}

// undoOrRedo takes back the last edit on command-Z and makes it again on command-Y.
func (e *Editor) undoOrRedo() {
	if !e.Keyboard.IsKeyDown(glfw.KeyLeftSuper) {
		return
	}

	if e.Keyboard.IsKeyNewlyDown(glfw.KeyZ) && e.executor.Undo() {
		e.edited()
	}
	if e.Keyboard.IsKeyNewlyDown(glfw.KeyY) && e.executor.Redo() {
		e.edited()
	}
}

// saveOnRequest writes the map on command-S.
func (e *Editor) saveOnRequest() {
	if e.Keyboard.IsKeyDown(glfw.KeyLeftSuper) && e.Keyboard.IsKeyNewlyDown(glfw.KeyS) {
		// A failure is shown in the status bar, and the map stays as it was, unsaved.
		_ = e.Save()
	}
}

func (e *Editor) Render(elapsedMs int64) {
	offsetX := -float32(e.offsetCol) * tileSize
	offsetY := -float32(e.offsetRow) * tileSize

	offsetMatrix := math.IdentityMatrix.Translate(offsetX, offsetY)
	combinedMatrix := e.camera.ViewMatrix().Multiply(offsetMatrix)
	e.SpriteBatch.SetViewMatrix(combinedMatrix)

	if e.sprites == nil {
		e.sprites = sprites.Load(e.Atlas)
	}
	if e.baseRenderer == nil {
		e.baseRenderer = maprender.NewBaseRenderer(e.SpriteBatch, e.sprites, e.tileMap, true)
	}
	e.baseRenderer.Render(e.camera.Bounds().Translate(math.Vector{X: -offsetX, Y: -offsetY}), nil, nil, false)

	var color rendering.Color
	if len(e.affectedTileIndexes) > 0 {
		if e.performingAction {
			color = rendering.Color{0, 0, 0, 0.5}
		} else if e.isRemoveAction {
			color = rendering.Color{1, 0, 0, 0.5}
		} else {
			color = rendering.Color{0, 1, 0, 0.5}
		}
	} else {
		color = rendering.Color{1, 1, 1, 0.5}
	}

	e.SpriteBatch.Begin()
	placed := e.items.On(e.tileMap)
	e.drawJoins(placed)
	for _, item := range placed {
		center := maps.TileCenter(item.Tile.Row, item.Tile.Col)
		size := itemSize(item.Kind)
		if texture, ok := e.sprites.Item(item.Kind); ok {
			e.SpriteBatch.Draw(texture, center.X-size/2, center.Y-size/2, size, size)
		} else {
			e.SpriteBatch.FillRect(center.X-size/2, center.Y-size/2, size, size, maprender.ItemColor(item.Kind))
		}
	}
	e.drawLooseMarks(placed)
	for _, tileIndex := range e.affectedTileIndexes {
		x, y, w, h := e.selected.highlight(tileIndex.Row, tileIndex.Col)
		e.SpriteBatch.FillRect(x, y, w, h, color)
	}
	if len(e.affectedTileIndexes) == 0 && !e.overUI {
		row, col := e.targetOnMap()
		x, y, w, h := e.selected.highlight(row, col)
		e.SpriteBatch.FillRect(x, y, w, h, color)
	}
	e.SpriteBatch.End()
	e.SpriteBatch.SetViewMatrix(math.IdentityMatrix)

	e.renderUI()
}

func (e *Editor) IsOverlay() bool {
	return false
}
