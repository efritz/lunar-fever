# The map editor

How the editor is put together and what adding to it involves. The editor itself
(`internal/gameplay/maps/editor`) is part of the windowed game. Its commands
(`internal/gameplay/maps/editor/commands`) and the edits they apply (`internal/gameplay/maps`)
are headless ([layering.md](./layering.md)).

- Every tool is one entry of the `tools` list in `internal/gameplay/maps/editor/tools.go`: its name and hint, the pair of `commands.Edit`s it makes (one to add and one to take it back), the tile edge it acts on if it is a wall or door tool, and how its button is drawn. Adding a tool is adding an entry there and nothing else. Its place in the list is its place on the toolbar and the number key that selects it. `toolbar.go` draws the toolbar and the status bar from the list.
- `commands.Executor` makes a tool's edits on the map and keeps the undo and redo history. A drag does what it did where it began: one that began by removing goes on removing.
- What an edit does to the map is a method on `TileMap` in `maps/edits.go` (`AddFloor`, `SetEdge`, `PlaceFixture`, and their opposites). An `Edit` (`commands.AddFloor`, `commands.AddWall(edge)`, and so on) says where a change applies and makes the command for it. Every command is the same snapshot around one of the `TileMap` methods: it keeps the bits of the tiles the edit can touch and puts them back to undo it. Maps built in code call the `TileMap` methods directly.
- A wall or door is stored on the east or south edge of a tile. The wall and door tools act on the edge nearest the mouse (`tool.target` in `tools.go`).
- The editor grows the map when the mouse nears its edge, which drops the undo history.
