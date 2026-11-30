package client

import (
	stdmath "math"
	"strconv"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// roomTintAlpha is how strongly a room's color lies over its floor. It is low so that the
// sprites, the mesh, and the paths drawn above the tint stay readable.
const roomTintAlpha = float32(0.22)

// roomTint returns the color laid over the floor of a room. It is the hue the navigation
// mesh of a room is outlined in, taken by the room's place in the order of ids, so the two
// agree wherever the mesh and the partition number the rooms alike.
func roomTint(id rooms.ID) rendering.Color {
	c := maprender.RoomColor(int(id) - 1)
	c.A = roomTintAlpha
	return c
}

// roomLabelFields is everything the label of a room is built from. A label is kept for as
// long as these compare equal, so whatever the label comes to show has to be a field here.
type roomLabelFields struct {
	ID    rooms.ID
	Tiles int
}

// roomLabel returns the text drawn on a room: its id, and its size in tiles in parentheses.
func roomLabel(fields roomLabelFields) string {
	buf := make([]byte, 0, 16)
	buf = strconv.AppendInt(buf, int64(fields.ID), 10)
	buf = append(buf, " ("...)
	buf = strconv.AppendInt(buf, int64(fields.Tiles), 10)
	buf = append(buf, ')')

	return string(buf)
}

const (
	// portalThickness is how wide the mark of a portal is across the edge its door is on.
	portalThickness = float32(6)

	// portalInset is how far the mark stops short of each end of the edge, which keeps the
	// marks of doors side by side apart.
	portalInset = float32(4)
)

// portalRect returns the mark of a portal: a bar centered on the edge of the tile its door
// is on, which is the bottom of the tile for a south edge and its right side for an east.
func portalRect(portal rooms.Portal) math.Rect {
	x := float32(portal.Col * constants.TileSize)
	y := float32(portal.Row * constants.TileSize)

	if portal.Edge == maps.EastEdge {
		x += constants.TileSize
		return math.Rect{
			Min: math.Vector{X: x - portalThickness/2, Y: y + portalInset},
			Max: math.Vector{X: x + portalThickness/2, Y: y + constants.TileSize - portalInset},
		}
	}

	y += constants.TileSize
	return math.Rect{
		Min: math.Vector{X: x + portalInset, Y: y - portalThickness/2},
		Max: math.Vector{X: x + constants.TileSize - portalInset, Y: y + portalThickness/2},
	}
}

// tileRange is a block of tiles: the rows from startRow up to endRow and the columns from
// startCol up to endCol, each without its end.
type tileRange struct {
	startRow, endRow int
	startCol, endCol int
}

// visibleTiles returns the tiles of a map of the given size that a view of the world
// touches, which is none when the view lies off the map.
func visibleTiles(view math.Rect, width, height int) tileRange {
	return tileRange{
		startRow: max(0, int(stdmath.Floor(float64(view.Min.Y)/constants.TileSize))),
		endRow:   min(height, int(stdmath.Ceil(float64(view.Max.Y)/constants.TileSize))),
		startCol: max(0, int(stdmath.Floor(float64(view.Min.X)/constants.TileSize))),
		endCol:   min(width, int(stdmath.Ceil(float64(view.Max.X)/constants.TileSize))),
	}
}
