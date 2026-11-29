# The map editor

How the editor is put together and what adding to it involves. The editor itself
(`internal/gameplay/maps/editor`) is part of the windowed game. Its commands
(`internal/gameplay/maps/editor/commands`) and the edits they apply (`internal/gameplay/maps`)
are headless ([layering.md](./layering.md)).

- The tools are listed in `internal/gameplay/maps/editor/toolbar.go`, which also draws the toolbar and the status bar. Adding a tool means a `Palette` value, the pair of `commands.Edit`s it makes in the `edits` table of `executor.go` (one to add and one to take it back), and an entry and icon in `toolbar.go`.
- What an edit does to the map is a method on `TileMap` in `maps/edits.go` (`AddFloor`, `SetEdge`, `PlaceFixture`, and their opposites). An `Edit` (`commands.AddFloor`, `commands.AddWall(edge)`, and so on) says where a change applies and makes the command for it. Every command is the same snapshot around one of the `TileMap` methods: it keeps the bits of the tiles the edit can touch and puts them back to undo it. Maps built in code call the `TileMap` methods directly.
- A wall or door is stored on the east or south edge of a tile. The wall and door tools act on the edge nearest the mouse (`targetTile` in `editor.go`).
- The editor grows the map when the mouse nears its edge, which drops the undo history.
