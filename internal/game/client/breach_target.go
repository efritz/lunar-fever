package client

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// breachPickDistance is how near a point has to be to an edge of the tile it is in for the
// edge to be picked. It is under half a tile so that the middle of every tile picks nothing:
// a press in the open floor of a room should not take away a wall the player is not
// pointing at.
const breachPickDistance = float32(constants.TileSize) / 3

// pickBreachTarget returns the wall or door that a breach at a point of the world takes
// away: the nearest edge of the tile the point is in that has one standing on it and is
// within breachPickDistance. It returns false if there is none.
//
// An edge with nothing on it is passed over rather than picked, so that near a corner where
// only one of the two edges is walled the wall is found from either side of the diagonal.
// Edges that are equally near are taken in the order north, south, west, east, which is the
// order of maps.TileSides, so the same point always picks the same edge.
func pickBreachTarget(tileMap *maps.TileMap, point math.Vector) (maps.EdgeRef, bool) {
	// A point above or to the left of the map is still in a tile, which is how the walls on
	// the top and left of the hull are reached.
	tile := maps.TileAt(point)
	offset := point.Sub(maps.TileOrigin(tile.Row, tile.Col))
	dx, dy := offset.X, offset.Y

	// The distances are in the order of maps.TileSides.
	distances := [len(maps.TileSides)]float32{dy, constants.TileSize - dy, dx, constants.TileSize - dx}

	var (
		best         maps.EdgeRef
		bestDistance = breachPickDistance
		found        bool
	)
	for i, side := range maps.TileSides {
		target, distance := maps.EdgeOnSide(tile, side), distances[i]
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
