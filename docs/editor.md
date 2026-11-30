# The map editor

How the editor is put together and what adding to it involves. The editor itself
(`internal/game/client/editor`) is part of the windowed game. Its commands
(`internal/game/maps/edits`) and the edits they apply (`internal/game/maps`)
are headless ([layering.md](./layering.md)).

- The keys: a number selects a tool, the left button uses it, the arrows and the wheel move the camera, and escape opens the editor's menu (Save, Cancel, Main menu). With the left command key held, `z` undoes, `y` redoes, and `s` saves.
- Every tool is one entry of the `tools` list in `internal/game/client/editor/tools.go`: its name and hint, the pair of `edits.Edit`s it makes (an `edits.Toggle`: one to add and one to take it back), the tile edge it acts on if it is a wall or door tool, and how its button is drawn. Adding a tool is adding an entry there and nothing else. Its place in the list is its place on the toolbar and the number key that selects it, so a tenth tool would have no key. `toolbar.go` draws the toolbar and the status bar from the list.
- The tools today are floor, a wall and a door for each of the two ways an edge can run, and the bench. A door tool turns a wall into a door and back: it puts no door where there is no wall.
- `edits.Executor` makes a tool's edits on the map and keeps the undo and redo history, a hundred deep. A drag does what it did where it began: one that began by removing goes on removing. Each tile a drag changes is undone by itself.
- What an edit does to the map is a method on `TileMap` in `maps/edits.go`: `AddFloor` and `RemoveFloor`, `PlaceFixture` and `RemoveFixture`, and `SetEdge`, which is told what to leave on an edge (a wall, a door, or nothing). An `Edit` (`edits.AddFloor`, `edits.AddWall(edge)`, and so on) says where a change applies and makes the command for it. Every command is the same snapshot around one of the `TileMap` methods: it keeps the bits of the tiles the edit can touch and puts them back to undo it. Maps built in code call the `TileMap` methods directly.
- An edge is named by the tile it is the south or east edge of, and what stands on it is recorded on the tiles on both sides ([world.md](./world.md#the-tile-map)). The wall and door tools act on the edge nearest the mouse (`tool.target` in `tools.go`).
- The editor grows the map when the mouse nears its edge. That drops the undo history, since its commands hold the map that was.
- Saving writes `map.dat` in the directory the game was run from, trimmed to what was drawn with a tile to spare around it. The game then plays that map ([world.md](./world.md#placing-a-level)). With no file that it can read the editor starts on an empty map of fifty tiles by fifty. A save that fails from the menu is shown there, and one that fails from the key stops the game.
- An update of the editor needs the keyboard, the mouse, and the view manager, and nothing that draws: the renderer of the map is made by `Render`, and made again after the map grows. `editor_test.go` runs the editor that way, without a window, from a temporary directory that the map is saved to.
