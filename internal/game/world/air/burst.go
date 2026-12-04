package air

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

const (
	// burstForce is the force on a body standing at a hole that has the whole pressure of
	// a sealed room behind it. It gives a scientist, braking, about its walking speed, so
	// that one near the hole is carried to it and one across the room can walk against it.
	burstForce = float32(2.0)

	// burstFalloffTiles is how many tiles from the hole the force is down to a half.
	burstFalloffTiles = float32(4)

	// ventMsPerTile is how long each tile of a room adds to the time its air takes to fall
	// to about a third through one hole.
	ventMsPerTile = float32(60)

	// burstClearance is how far past a hole in the hull a body is pushed: far enough to be
	// out of the way of the next (more than AgentRadius), and no further, so that what it
	// has of its speed when the push ends carries it on without reaching the next tile,
	// which may be off the map.
	burstClearance = float32(constants.TileSize / 2)

	// minBurstStrength is the difference in pressure below which a burst is over.
	minBurstStrength = float32(0.02)
)

// Burst is a rush of air through a hole, from the tiles on the side with more pressure. It
// pushes every body on those tiles toward the hole, and lasts until the pressures on the
// two sides are even.
type Burst struct {
	// Room is the room that the tiles being emptied are in.
	Room rooms.ID

	// Tile is the tile that the air leaves from, and Side the side of it that the hole is on.
	Tile maps.Tile
	Side maps.TileSide

	// Strength is the difference in pressure across the hole that is still to even out.
	Strength float32

	// outside is true if the hole is in the hull. The air is lost, and the pressure of the
	// room falls with the strength of the burst.
	outside bool

	// door is true if the hole is a door that is open between two rooms. Its strength is
	// the difference in pressure across the door, which Equalize sets on every update for as
	// long as the door is open, and it empties only the tiles of its own room.
	door bool

	// steps holds, for each tile of the map, how many tiles a body on it walks to reach
	// the tile at the hole, or -1 for a tile the burst does not reach. toward holds which
	// of maps.TileSides is the way there.
	steps  []int32
	toward []int8
	tiles  int
	width  int
}

// flow fills in how a body on each tile gets to the hole. Air goes over a fixture and a
// body goes round it, so the way is one that can be walked. The tile across the hole is
// not reached: what is there is not being emptied. A tile for which keep is false is not
// reached either, and every tile is if keep is nil.
func (b *Burst) flow(tileMap *maps.TileMap, keep func(row, col int) bool) {
	b.width = tileMap.Width()
	b.steps = make([]int32, tileMap.Width()*tileMap.Height())
	b.toward = make([]int8, len(b.steps))
	for i := range b.steps {
		b.steps[i] = -1
	}

	farRow, farCol := b.Side.Neighbor(b.Tile.Row, b.Tile.Col)

	queue := []maps.Tile{b.Tile}
	b.steps[b.Tile.Row*b.width+b.Tile.Col] = 0
	b.tiles = 1

	for head := 0; head < len(queue); head++ {
		tile := queue[head]

		for i, side := range maps.TileSides {
			row, col := side.Neighbor(tile.Row, tile.Col)
			if !tileMap.CanStep(tile.Row, tile.Col, side) || (row == farRow && col == farCol) {
				continue
			}

			if keep != nil && !keep(row, col) {
				continue
			}

			if index := row*b.width + col; b.steps[index] < 0 {
				b.steps[index] = b.steps[tile.Row*b.width+tile.Col] + 1
				b.toward[index] = int8(i ^ 1) // north and south are a pair, as are west and east
				b.tiles++
				queue = append(queue, maps.Tile{Row: row, Col: col})
			}
		}
	}
}

// Force returns the force of the burst on a body at a point, which is zero off the tiles it
// empties.
func (b *Burst) Force(point math.Vector) math.Vector {
	// The tile across a hole in the hull may be off the top or the left of the map
	tile := maps.TileAt(point)
	farRow, farCol := b.Side.Neighbor(b.Tile.Row, b.Tile.Col)
	out := b.Side.Direction()

	// A body that has gone out through the hull is pushed on until it is clear of the
	// hole. One left standing in it would stop it up for the bodies behind.
	if b.outside && tile.Row == farRow && tile.Col == farCol {
		if past := point.Sub(maps.TileCenter(farRow, farCol)).Dot(out) + constants.TileSize/2; past > burstClearance {
			return math.Vector{}
		}

		return out.Muls(burstForce * b.Strength)
	}

	if tile.Row < 0 || tile.Col < 0 || tile.Col >= b.width || tile.Row*b.width+tile.Col >= len(b.steps) {
		return math.Vector{}
	}

	steps := b.steps[tile.Row*b.width+tile.Col]
	if steps < 0 {
		return math.Vector{}
	}

	// A body makes for the middle of the next tile on the way, which takes it round
	// corners. From the tile at the hole that is the tile across it, so that a body which
	// came in from the side is drawn to the middle of the hole, where it fits through,
	// and not straight into the wall beside it.
	row, col := farRow, farCol
	if steps > 0 {
		row, col = maps.TileSides[b.toward[tile.Row*b.width+tile.Col]].Neighbor(tile.Row, tile.Col)
	}

	direction := out
	if aim := maps.TileCenter(row, col).Sub(point); aim.Len() > 0 {
		direction = aim.Normalize()
	}

	return direction.Muls(burstForce * b.Strength / (1 + float32(steps)/burstFalloffTiles))
}
