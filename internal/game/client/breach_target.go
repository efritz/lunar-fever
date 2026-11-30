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

	candidates := [...]struct {
		target   breachTarget
		distance float32
	}{
		{breachTarget{Row: row - 1, Col: col, Edge: maps.SouthEdge}, dy},
		{breachTarget{Row: row, Col: col, Edge: maps.SouthEdge}, constants.TileSize - dy},
		{breachTarget{Row: row, Col: col - 1, Edge: maps.EastEdge}, dx},
		{breachTarget{Row: row, Col: col, Edge: maps.EastEdge}, constants.TileSize - dx},
	}

	var (
		best         breachTarget
		bestDistance = breachPickDistance
		found        bool
	)
	for _, candidate := range candidates {
		if candidate.distance > bestDistance || (found && candidate.distance == bestDistance) {
			continue
		}
		if !tileMap.HasBarrier(candidate.target.Row, candidate.target.Col, candidate.target.Edge.Side()) {
			continue
		}

		best, bestDistance, found = candidate.target, candidate.distance, true
	}

	return best, found
}
