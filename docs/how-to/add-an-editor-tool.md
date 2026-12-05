# How to add an editor tool

**Kind:** how-to guide

This guide shows you how to add a tool to the map editor, such as a new thing to place on a
tile. How the editor works is in [the map editor](../explanation/editor.md).

1. **Find the edit.** What a tool does to the map is a pair of `edits.Edit`s in
   `internal/game/maps/edits`: one to add and one to take it back, as an `edits.Toggle`.
   If one exists for what you want (`edits.AddFloor`, `edits.AddWall(edge)`,
   `edits.AddItem`, and so on), use it. If not, write it there, as a snapshot around one
   of the `TileMap` methods in `internal/game/maps/edits.go`.
2. **If it places something that is not part of the tile map** (the charge, the player, the
   npc, the rover are items), the edit changes the editor's `maps.Items` and no tile, and
   the game must start with it: see [placing a level](../explanation/world.md#placing-a-level)
   and [items on a map](../explanation/world.md#items-on-a-map).
3. **Add one entry to `tools`** in `internal/game/client/editor/tools.go`: its `name` and
   `hint`, `edits`, the `edge` it acts on if it is a wall or door tool (otherwise nil), and
   an `icon`. Nothing else is needed: the toolbar and the status bar are drawn from the list.
   A tool that places an item (`itemTool`) is drawn in the color of its kind, which is a row of
   `itemColors` in `internal/game/client/maprender/item_colors.go`.
4. **Mind the number key.** A tool's place in the list is its place on the toolbar and its
   key, counted from one, and the tenth has `0`. A tool after the tenth has no key and is
   selected by its button; the toolbar fits thirteen.
5. **Test it** the way `editor_test.go` does: the editor runs without a window, from a
   temporary directory that the map is saved to.
6. **Run `./scripts/check.sh --short`.**
