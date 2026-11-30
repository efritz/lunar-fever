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

// vacuumTintAlpha is how strongly the tint lies over the floor of a room with no air. It is
// more than roomTintAlpha so that such a room is darker than its neighbors as well as
// bluer, and still under a half so that what stands on the floor shows through.
const vacuumTintAlpha = float32(0.45)

// vacuumTint returns the color laid over the floor of a room that has no air, whichever
// room it is. No hue that RoomColor gives is this dark, so an empty room is not taken for a
// full one.
func vacuumTint() rendering.Color {
	return rendering.Color{R: 0.02, G: 0.05, B: 0.25, A: vacuumTintAlpha}
}

// roomTint returns the color laid over the floor of a room that holds the given pressure.
// A room at full pressure has the hue the navigation mesh of the room is outlined in, taken
// by the room's place in the order of ids, so the two agree wherever the mesh and the
// partition number the rooms alike. As the air goes the color moves toward that of vacuumTint,
// which a room with none is drawn in.
func roomTint(id rooms.ID, pressure float32) rendering.Color {
	c := maprender.RoomColor(int(id) - 1)
	c.A = roomTintAlpha

	// Weighing the two colors, and not adding a part of their difference to the first, gives
	// each of them exactly at its end: a full room is the color of its mesh, and every empty
	// room is the same color.
	empty := vacuumTint()
	lost := 1 - min(max(pressure, 0), 1)

	return rendering.Color{
		R: c.R*(1-lost) + empty.R*lost,
		G: c.G*(1-lost) + empty.G*lost,
		B: c.B*(1-lost) + empty.B*lost,
		A: c.A*(1-lost) + empty.A*lost,
	}
}

// pressurePercent returns a pressure, or a difference between two, as a whole percent.
func pressurePercent(pressure float32) int {
	return int(stdmath.Round(float64(min(max(pressure, 0), 1)) * 100))
}

// roomLabelFields is everything the label of a room is built from. A label is kept for as
// long as these compare equal, so whatever the label comes to show has to be a field here.
//
// The pressure is held as a whole percent and not as the pressure itself: a room that is
// venting has a new pressure on every frame, and a new label only when the percent turns.
type roomLabelFields struct {
	ID      rooms.ID
	Tiles   int
	Percent int
}

// roomLabel returns the text drawn on a room: its id, its size in tiles in parentheses, and
// its pressure as a percent.
func roomLabel(fields roomLabelFields) string {
	buf := make([]byte, 0, 16)
	buf = strconv.AppendInt(buf, int64(fields.ID), 10)
	buf = append(buf, " ("...)
	buf = strconv.AppendInt(buf, int64(fields.Tiles), 10)
	buf = append(buf, ") "...)
	buf = strconv.AppendInt(buf, int64(fields.Percent), 10)
	buf = append(buf, '%')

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
