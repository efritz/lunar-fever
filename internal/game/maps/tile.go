package maps

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
)

// Where tiles and the edges between them are in the world. Everything that goes from a
// point of the world to a tile, or from a tile or an edge to where it is drawn, goes through
// here, so that there is one answer to which tile a point on a boundary is in.

// Tile is the place of a tile on the map. It need not be on the map: the tile across a
// hole in the hull of the top row is in row -1.
type Tile struct {
	Row, Col int
}

// TileAt returns the tile that a point of the world is in. A point above or to the left of
// the map is in a tile of negative row or column, so the tile is found by rounding down and
// not toward zero: the walls on the top and left of the hull are reached that way.
func TileAt(point math.Vector) Tile {
	return Tile{
		Row: int(stdmath.Floor(float64(point.Y) / constants.TileSize)),
		Col: int(stdmath.Floor(float64(point.X) / constants.TileSize)),
	}
}

// TileOrigin returns the world position of the top left corner of a tile.
func TileOrigin(row, col int) math.Vector {
	return math.Vector{X: float32(col * constants.TileSize), Y: float32(row * constants.TileSize)}
}

// TileCenter returns the world position of the center of a tile.
func TileCenter(row, col int) math.Vector {
	return math.Vector{X: float32(col*constants.TileSize + constants.TileSize/2), Y: float32(row*constants.TileSize + constants.TileSize/2)}
}

// TileRange is a block of tiles: the rows from StartRow up to EndRow and the columns from
// StartCol up to EndCol, each without its end.
type TileRange struct {
	StartRow, EndRow int
	StartCol, EndCol int
}

// TilesIn returns the tiles of a map of the given size that an area of the world touches,
// which is none when the area lies off the map.
func TilesIn(area math.Rect, width, height int) TileRange {
	return TileRange{
		StartRow: max(0, int(stdmath.Floor(float64(area.Min.Y)/constants.TileSize))),
		EndRow:   min(height, int(stdmath.Ceil(float64(area.Max.Y)/constants.TileSize))),
		StartCol: max(0, int(stdmath.Floor(float64(area.Min.X)/constants.TileSize))),
		EndCol:   min(width, int(stdmath.Ceil(float64(area.Max.X)/constants.TileSize))),
	}
}

// EdgeRef names an edge of the map the way TileMap.SetEdge is told of one: the south or
// east edge of a tile. That tile need not be floor, or on the map at all. The wall on the
// north side of a tile in the top row is the south edge of a tile in row -1.
type EdgeRef struct {
	Row, Col int
	Edge     TileEdge
}

// EdgeOnSide returns the edge on one side of a tile. The edge on the north of a tile is the
// south edge of the tile above it, and the edge on its west the east edge of the tile to its
// left.
func EdgeOnSide(tile Tile, side TileSide) EdgeRef {
	switch {
	case side.dRow < 0:
		return EdgeRef{Row: tile.Row - 1, Col: tile.Col, Edge: SouthEdge}
	case side.dRow > 0:
		return EdgeRef{Row: tile.Row, Col: tile.Col, Edge: SouthEdge}
	case side.dCol < 0:
		return EdgeRef{Row: tile.Row, Col: tile.Col - 1, Edge: EastEdge}
	default:
		return EdgeRef{Row: tile.Row, Col: tile.Col, Edge: EastEdge}
	}
}

// Ends returns the two ends of the edge in the world: left then right for a south edge, and
// top then bottom for an east.
func (e EdgeRef) Ends() (from, to math.Vector) {
	if e.Edge == EastEdge {
		return TileOrigin(e.Row, e.Col+1), TileOrigin(e.Row+1, e.Col+1)
	}

	return TileOrigin(e.Row+1, e.Col), TileOrigin(e.Row+1, e.Col+1)
}

// Direction returns the unit vector that points from a tile to its neighbor on this side.
func (s TileSide) Direction() math.Vector {
	return math.Vector{X: float32(s.dCol), Y: float32(s.dRow)}
}
