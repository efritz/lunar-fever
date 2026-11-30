package client

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// breachPickDistance is how near a point has to be to an edge of the tile it is in for the
// edge to be picked. It is under half a tile so that the middle of every tile picks nothing:
// a press in the open floor of a room should not take away a wall the player is not
// pointing at.
const breachPickDistance = float32(constants.TileSize) / 3

// breachTarget is an edge of the map, named the way world.Breach is told of one: the south
// or east edge of a tile. That tile need not be floor, or on the map at all. The wall on
// the north side of a tile in the top row is the south edge of a tile in row -1.
type breachTarget struct {
	Row, Col int
	Edge     maps.TileEdge
}

// mark returns where the target is drawn, which is where the portal of a door on the same
// edge would be.
func (t breachTarget) mark() math.Rect {
	return portalRect(rooms.Portal{Row: t.Row, Col: t.Col, Edge: t.Edge})
}

// targetOnSide returns the edge on one side of a tile. The edge on the north of a tile is
// the south edge of the tile above it, and the edge on its west the east edge of the tile
// to its left.
func targetOnSide(tile rooms.Tile, side maps.TileSide) breachTarget {
	dRow, dCol := side.Neighbor(0, 0)

	switch {
	case dRow < 0:
		return breachTarget{Row: tile.Row - 1, Col: tile.Col, Edge: maps.SouthEdge}
	case dRow > 0:
		return breachTarget{Row: tile.Row, Col: tile.Col, Edge: maps.SouthEdge}
	case dCol < 0:
		return breachTarget{Row: tile.Row, Col: tile.Col - 1, Edge: maps.EastEdge}
	default:
		return breachTarget{Row: tile.Row, Col: tile.Col, Edge: maps.EastEdge}
	}
}

// pickBreachTarget returns the wall or door that a breach at a point of the world takes
// away: the nearest edge of the tile the point is in that has one standing on it and is
// within breachPickDistance. It returns false if there is none.
//
// An edge with nothing on it is passed over rather than picked, so that near a corner where
// only one of the two edges is walled the wall is found from either side of the diagonal.
// Edges that are equally near are taken in the order north, south, west, east, which is the
// order of maps.TileSides, so the same point always picks the same edge.
func pickBreachTarget(tileMap *maps.TileMap, point math.Vector) (breachTarget, bool) {
	// Rounding down, and not toward zero, keeps a point above or to the left of the map in
	// the tile it is in, which is how the walls on the top and left of the hull are reached.
	row := int(stdmath.Floor(float64(point.Y) / constants.TileSize))
	col := int(stdmath.Floor(float64(point.X) / constants.TileSize))

	dx := point.X - float32(col*constants.TileSize)
	dy := point.Y - float32(row*constants.TileSize)

	// The distances are in the order of maps.TileSides.
	tile := rooms.Tile{Row: row, Col: col}
	distances := [len(maps.TileSides)]float32{dy, constants.TileSize - dy, dx, constants.TileSize - dx}

	var (
		best         breachTarget
		bestDistance = breachPickDistance
		found        bool
	)
	for i, side := range maps.TileSides {
		target, distance := targetOnSide(tile, side), distances[i]
		if distance > bestDistance || (found && distance == bestDistance) {
			continue
		}
		if !tileMap.HasBarrier(target.Row, target.Col, target.Edge.Side()) {
			continue
		}

		best, bestDistance, found = target, distance, true
	}

	return best, found
}
