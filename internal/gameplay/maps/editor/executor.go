package editor

import (
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/editor/commands"
)

type Palette int

const (
	FLOOR_TOOL Palette = iota
	HWALL_TOOL
	VWALL_TOOL
	HDOOR_TOOL
	VDOOR_TOOL
	FIXTURE_TOOL
)

const MaxUndoStack = 100

// edits are what each tool does: the edit it makes where there is nothing of its kind, and
// the edit that takes that back where there is.
var edits = map[Palette]struct{ add, remove commands.Edit }{
	FLOOR_TOOL:   {commands.AddFloor(), commands.RemoveFloor()},
	HWALL_TOOL:   {commands.AddWall(maps.SouthEdge), commands.RemoveWall(maps.SouthEdge)},
	VWALL_TOOL:   {commands.AddWall(maps.EastEdge), commands.RemoveWall(maps.EastEdge)},
	HDOOR_TOOL:   {commands.AddDoor(maps.SouthEdge), commands.RemoveDoor(maps.SouthEdge)},
	VDOOR_TOOL:   {commands.AddDoor(maps.EastEdge), commands.RemoveDoor(maps.EastEdge)},
	FIXTURE_TOOL: {commands.AddFixture(maps.Fixtures[maps.FIXTURE_BENCH]), commands.RemoveFixture()},
}

type MapCommandExecutor struct {
	tileMap *maps.TileMap
	undoLog []commands.Command
	redoLog []commands.Command

	// edit is what a drag in progress does, settled where the drag began. A drag that began
	// by removing goes on removing, whatever it passes over.
	edit *commands.Edit
}

func NewMapCommandExecutor(tileMap *maps.TileMap) *MapCommandExecutor {
	return &MapCommandExecutor{
		tileMap: tileMap,
	}
}

// SetTileMap makes the executor act on a map that replaces the one it was created with. The
// undo history is dropped, as its commands refer to the old map. An action in progress
// carries on.
func (e *MapCommandExecutor) SetTileMap(tileMap *maps.TileMap) {
	e.tileMap = tileMap
	e.ClearUndoState()
}

// HasAction returns the tiles that the tool would change at a tile, and whether it would do
// so by removing what is there.
func (e *MapCommandExecutor) HasAction(tool Palette, row, col int) (_ []commands.TileIndex, isRemoveAction bool) {
	edit, isRemoveAction := e.editFor(tool, row, col)
	return edit.Affected(e.tileMap, row, col), isRemoveAction
}

// PrepareAction begins a drag with the tool at a tile.
func (e *MapCommandExecutor) PrepareAction(tool Palette, row, col int) {
	edit, _ := e.editFor(tool, row, col)
	e.edit = &edit
}

// ExecuteAction makes the edit of the drag in progress at a tile, if it applies there, and
// returns whether it did.
func (e *MapCommandExecutor) ExecuteAction(row, col int) bool {
	if e.edit == nil || len(e.edit.Affected(e.tileMap, row, col)) == 0 {
		return false
	}

	command := e.edit.Command(e.tileMap, row, col)
	command.Execute()

	e.redoLog = nil
	e.undoLog = append(e.undoLog, command)
	if len(e.undoLog) > MaxUndoStack {
		e.undoLog = e.undoLog[1:]
	}

	return true
}

func (e *MapCommandExecutor) Undo() bool {
	if len(e.undoLog) == 0 {
		return false
	}

	e.redoLog = append(e.redoLog, e.undoLog[len(e.undoLog)-1])
	if len(e.redoLog) > MaxUndoStack {
		e.redoLog = e.redoLog[1:]
	}

	e.undoLog[len(e.undoLog)-1].Unexecute()
	e.undoLog = e.undoLog[:len(e.undoLog)-1]
	return true
}

func (e *MapCommandExecutor) Redo() bool {
	if len(e.redoLog) == 0 {
		return false
	}

	e.undoLog = append(e.undoLog, e.redoLog[len(e.redoLog)-1])
	if len(e.undoLog) > MaxUndoStack {
		e.undoLog = e.undoLog[1:]
	}

	e.redoLog[len(e.redoLog)-1].Execute()
	e.redoLog = e.redoLog[:len(e.redoLog)-1]
	return true
}

func (e *MapCommandExecutor) ClearUndoState() {
	e.undoLog = nil
	e.redoLog = nil
}

// editFor returns the edit a tool makes at a tile: the one that removes if there is
// something of the tool's kind there, and the one that adds if not.
func (e *MapCommandExecutor) editFor(tool Palette, row, col int) (_ commands.Edit, isRemoveAction bool) {
	if remove := edits[tool].remove; len(remove.Affected(e.tileMap, row, col)) > 0 {
		return remove, true
	}

	return edits[tool].add, false
}
