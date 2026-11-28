package editor

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/efritz/lunar-fever/internal/engine/view"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/editor/commands"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/loader"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/maprender"
	"github.com/go-gl/glfw/v3.2/glfw"
)

const tileSize = float32(maps.TileSize)

type Editor struct {
	*engine.Context
	texture      rendering.Texture
	tileMap      *maps.TileMap // No need to store
	baseRenderer *maprender.BaseRenderer
	executor     *MapCommandExecutor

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
		tm = maps.NewTileMap(50, 50, maps.TileSize)
	}
	e.tileMap = tm

	e.texture = e.TextureLoader.Load("base").Region(7*32, 1*32, 32, 32)
	e.baseRenderer = maprender.NewBaseRenderer(e.SpriteBatch, e.TextureLoader, e.tileMap, true)
	e.executor = NewMapCommandExecutor(e.tileMap)
	e.selected = FLOOR_TOOL
	initFonts()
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
	newMap := maps.NewTileMap(
		oldMap.Width()+expandLeft+expandRight,
		oldMap.Height()+expandTop+expandBottom,
		oldMap.GridSize(),
	)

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

func (e *Editor) Update(elapsedMs int64, hasFocus bool) {
	if !hasFocus {
		return
	}

	//
	// Menu management

	if e.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) {
		e.performingAction = false
		e.ViewManager.Add(e.menuFactory(e))
		return
	}

	//
	// Tool selection

	for _, t := range tools {
		if e.Keyboard.IsKeyNewlyDown(t.key) {
			e.selected = t.palette
		}
	}

	screenX := float32(e.Mouse.X())
	screenY := float32(e.Mouse.Y())
	e.overUI = isOverUI(screenX, screenY)

	if e.overUI && e.Mouse.LeftButtonNewlyDown() {
		if i, ok := toolAt(screenX, screenY); ok {
			e.selected = tools[i].palette
		}
	}

	//
	// Camera controls

	cameraXDir := int64(0)
	cameraYDir := int64(0)
	if e.Keyboard.IsKeyDown(glfw.KeyUp) {
		cameraYDir++
	}
	if e.Keyboard.IsKeyDown(glfw.KeyDown) {
		cameraYDir--
	}
	if e.Keyboard.IsKeyDown(glfw.KeyLeft) {
		cameraXDir++
	}
	if e.Keyboard.IsKeyDown(glfw.KeyRight) {
		cameraXDir--
	}

	mod := float32(500)
	e.Camera.Translate(float32(cameraXDir*elapsedMs), float32(cameraYDir*elapsedMs))
	e.Camera.Zoom(float32(e.Mouse.ScrollDelta()) / mod)

	//
	// Update position

	if !e.Mouse.LeftButton() {
		e.performingAction = false
	}

	if e.overUI {
		// The mouse acts on the toolbar rather than the map. A drag that began on the map
		// picks up again when it comes back.
		e.affectedTileIndexes = nil
	} else {
		oldX := e.x
		oldY := e.y
		e.x, e.y = e.targetTile(e.Camera.Unprojectx(screenX), e.Camera.UnprojectY(screenY))

		row := e.y + e.offsetRow
		col := e.x + e.offsetCol
		if e.ensureMapAccommodates(row, col) {
			row = e.y + e.offsetRow
			col = e.x + e.offsetCol
		}

		e.affectedTileIndexes, e.isRemoveAction = e.executor.HasAction(e.selected, row, col)

		//
		// Fire actions

		if e.Mouse.LeftButtonNewlyDown() {
			e.executor.PrepareAction(e.selected, row, col)
			e.performingAction = true
		}

		if e.performingAction && (e.Mouse.LeftButtonNewlyDown() || e.x != oldX || e.y != oldY) {
			if e.executor.ExecuteAction(e.selected, row, col) {
				e.dirty = true
			}
		}
	}

	//
	// Fire undo/redo actions

	if e.Keyboard.IsKeyDown(glfw.KeyLeftSuper) && e.Keyboard.IsKeyNewlyDown(glfw.KeyZ) {
		if e.executor.Undo() {
			e.dirty = true
		}
	}
	if e.Keyboard.IsKeyDown(glfw.KeyLeftSuper) && e.Keyboard.IsKeyNewlyDown(glfw.KeyY) {
		if e.executor.Redo() {
			e.dirty = true
		}
	}

	//
	// Save tile map

	if e.Keyboard.IsKeyDown(glfw.KeyLeftSuper) && e.Keyboard.IsKeyNewlyDown(glfw.KeyS) {
		if err := e.Save(); err != nil {
			panic(err.Error())
		}
	}
}

func (e *Editor) Render(elapsedMs int64) {
	gridSize := float32(e.tileMap.GridSize())
	offsetX := -float32(e.offsetCol) * gridSize
	offsetY := -float32(e.offsetRow) * gridSize

	offsetMatrix := math.IdentityMatrix.Translate(offsetX, offsetY)
	combinedMatrix := e.Camera.ViewMatrix().Multiply(offsetMatrix)
	e.SpriteBatch.SetViewMatrix(combinedMatrix)

	x1, y1, x2, y2 := e.Camera.Bounds()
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

var font *rendering.Font

func initFonts() {
	var err error
	if font, err = rendering.LoadFont("Roboto-Light"); err != nil {
		panic(err)
	}
}
