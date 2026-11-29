package editor

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/camera"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/efritz/lunar-fever/internal/engine/view"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/editor/commands"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/loader"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/maprender"
	"github.com/go-gl/glfw/v3.2/glfw"
)

const tileSize = float32(constants.TileSize)

type Editor struct {
	*engine.Context
	texture      rendering.Texture
	tileMap      *maps.TileMap // No need to store
	baseRenderer *maprender.BaseRenderer
	executor     *MapCommandExecutor

	// camera is the editor's own view of the map, moved by cameraController.
	camera           *camera.Camera
	cameraController *camera.Controller

	x, y                int
	selected            Palette
	performingAction    bool
	affectedTileIndexes []commands.TileIndex
	isRemoveAction      bool
	overUI              bool

	offsetRow int
	offsetCol int

	menuFactory MenuFactory
	dirty       bool
}

// MenuFactory creates the view shown over the editor when escape is pressed.
type MenuFactory func(e *Editor) view.View

func NewEditor(engineCtx *engine.Context, menuFactory MenuFactory) view.View {
	return &Editor{
		Context:     engineCtx,
		menuFactory: menuFactory,
	}
}

func (e *Editor) HasUnsavedChanges() bool {
	return e.dirty
}

func (e *Editor) Save() error {
	if err := loader.Write(e.tileMap.Trim()); err != nil {
		return err
	}

	e.dirty = false
	return nil
}

func (e *Editor) Init() {
	tm, err := loader.ReadTileMap()
	if err != nil {
		tm = maps.NewTileMap(50, 50)
	}
	e.tileMap = tm

	e.texture = e.TextureLoader.White()
	e.baseRenderer = maprender.NewBaseRenderer(e.SpriteBatch, e.TextureLoader, e.tileMap, true)
	e.executor = NewMapCommandExecutor(e.tileMap)
	e.selected = FLOOR_TOOL
	e.camera = camera.NewCamera(e.Width, e.Height)
	e.cameraController = camera.NewController(e.camera, e.Keyboard, e.Mouse)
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

	e.baseRenderer = maprender.NewBaseRenderer(e.SpriteBatch, e.TextureLoader, e.tileMap, true)
	e.executor.SetTileMap(e.tileMap)
	return true
}

// targetTile returns the tile that the selected tool acts on for a mouse at the given world
// position. A wall or door sits on the east or south edge of its tile, so those tools pick
// the tile whose edge is nearest to the mouse rather than the tile under it.
func (e *Editor) targetTile(mx, my float32) (x, y int) {
	switch e.selected {
	case VWALL_TOOL, VDOOR_TOOL:
		mx -= tileSize / 2
	case HWALL_TOOL, HDOOR_TOOL:
		my -= tileSize / 2
	}

	return int(stdmath.Floor(float64(mx / tileSize))), int(stdmath.Floor(float64(my / tileSize)))
}

// highlight returns the bounds, in map coordinates, of what the selected tool acts on in
// the given tile: the edge for a wall or door, and the whole tile otherwise.
func (e *Editor) highlight(row, col int) (x, y, w, h float32) {
	const edgeSize = float32(16)
	x, y = float32(col)*tileSize, float32(row)*tileSize

	switch e.selected {
	case VWALL_TOOL, VDOOR_TOOL:
		return x + tileSize - edgeSize/2, y, edgeSize, tileSize
	case HWALL_TOOL, HDOOR_TOOL:
		return x, y + tileSize - edgeSize/2, tileSize, edgeSize
	}

	return x, y, tileSize, tileSize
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
	for _, t := range tools {
		if e.Keyboard.IsKeyNewlyDown(t.key) {
			e.selected = t.palette
		}
	}

	screenX, screenY := e.mouseOnScreen()
	e.overUI = isOverUI(screenX, screenY)

	if e.overUI && e.Mouse.LeftButtonNewlyDown() {
		if i, ok := toolAt(screenX, screenY); ok {
			e.selected = tools[i].palette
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
	screenX, screenY := e.mouseOnScreen()
	e.x, e.y = e.targetTile(e.camera.Unprojectx(screenX), e.camera.UnprojectY(screenY))

	// Growing the map shifts its rows and columns, which targetOnMap accounts for
	e.ensureMapAccommodates(e.targetOnMap())

	row, col := e.targetOnMap()
	e.affectedTileIndexes, e.isRemoveAction = e.executor.HasAction(e.selected, row, col)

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
		e.executor.PrepareAction(e.selected, row, col)
		e.performingAction = true
	}

	if e.performingAction && (pressed || moved) && e.executor.ExecuteAction(row, col) {
		e.dirty = true
	}
}

// undoOrRedo takes back the last edit on command-Z and makes it again on command-Y.
func (e *Editor) undoOrRedo() {
	if !e.Keyboard.IsKeyDown(glfw.KeyLeftSuper) {
		return
	}

	if e.Keyboard.IsKeyNewlyDown(glfw.KeyZ) && e.executor.Undo() {
		e.dirty = true
	}
	if e.Keyboard.IsKeyNewlyDown(glfw.KeyY) && e.executor.Redo() {
		e.dirty = true
	}
}

// saveOnRequest writes the map on command-S.
func (e *Editor) saveOnRequest() {
	if e.Keyboard.IsKeyDown(glfw.KeyLeftSuper) && e.Keyboard.IsKeyNewlyDown(glfw.KeyS) {
		if err := e.Save(); err != nil {
			panic(err.Error())
		}
	}
}

func (e *Editor) Render(elapsedMs int64) {
	offsetX := -float32(e.offsetCol) * tileSize
	offsetY := -float32(e.offsetRow) * tileSize

	offsetMatrix := math.IdentityMatrix.Translate(offsetX, offsetY)
	combinedMatrix := e.camera.ViewMatrix().Multiply(offsetMatrix)
	e.SpriteBatch.SetViewMatrix(combinedMatrix)

	x1, y1, x2, y2 := e.camera.Bounds()
	e.baseRenderer.Render(x1-offsetX, y1-offsetY, x2-offsetX, y2-offsetY, nil, nil, false)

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
	for _, tileIndex := range e.affectedTileIndexes {
		x, y, w, h := e.highlight(tileIndex.Row, tileIndex.Col)
		e.SpriteBatch.Draw(e.texture, x, y, w, h, rendering.WithColor(color))
	}
	if len(e.affectedTileIndexes) == 0 && !e.overUI {
		x, y, w, h := e.highlight(e.y+e.offsetRow, e.x+e.offsetCol)
		e.SpriteBatch.Draw(e.texture, x, y, w, h, rendering.WithColor(color))
	}
	e.SpriteBatch.End()
	e.SpriteBatch.SetViewMatrix(math.IdentityMatrix)

	e.renderUI()
}

func (e *Editor) IsOverlay() bool {
	return false
}
