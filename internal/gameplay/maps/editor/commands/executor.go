package commands

import "github.com/efritz/lunar-fever/internal/gameplay/maps"

// MaxUndoStack is how many edits can be taken back, and how many of those made again.
const MaxUndoStack = 100

// Toggle is the pair of edits one tool of the editor makes: the edit it makes where there is
// nothing of its kind, and the edit that takes that back where there is.
type Toggle struct {
	Add    Edit
	Remove Edit
}

// Executor makes the edits of the editor's tools on a map and keeps what it takes to undo
// and redo them.
type Executor struct {
	tileMap *maps.TileMap
	undoLog []Command
	redoLog []Command

	// edit is what a drag in progress does, settled where the drag began. A drag that began
	// by removing goes on removing, whatever it passes over.
	edit *Edit
}

func NewExecutor(tileMap *maps.TileMap) *Executor {
	return &Executor{
		tileMap: tileMap,
	}
}

// SetTileMap makes the executor act on a map that replaces the one it was created with. The
// undo history is dropped, as its commands refer to the old map. An action in progress
// carries on.
func (e *Executor) SetTileMap(tileMap *maps.TileMap) {
	e.tileMap = tileMap
	e.ClearUndoState()
}

// HasAction returns the tiles that the tool would change at a tile, and whether it would do
// so by removing what is there.
func (e *Executor) HasAction(tool Toggle, row, col int) (_ []TileIndex, isRemoveAction bool) {
	edit, isRemoveAction := e.editFor(tool, row, col)
	return edit.Affected(e.tileMap, row, col), isRemoveAction
}

// PrepareAction begins a drag with the tool at a tile.
func (e *Executor) PrepareAction(tool Toggle, row, col int) {
	edit, _ := e.editFor(tool, row, col)
	e.edit = &edit
}

// ExecuteAction makes the edit of the drag in progress at a tile, if it applies there, and
// returns whether it did.
func (e *Executor) ExecuteAction(row, col int) bool {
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

func (e *Executor) Undo() bool {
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

func (e *Executor) Redo() bool {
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

func (e *Executor) ClearUndoState() {
	e.undoLog = nil
	e.redoLog = nil
}

// editFor returns the edit a tool makes at a tile: the one that removes if there is
// something of the tool's kind there, and the one that adds if not.
func (e *Executor) editFor(tool Toggle, row, col int) (_ Edit, isRemoveAction bool) {
	if len(tool.Remove.Affected(e.tileMap, row, col)) > 0 {
		return tool.Remove, true
	}

	return tool.Add, false
}
