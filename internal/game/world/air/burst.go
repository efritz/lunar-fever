package air

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

const (
	// burstClearance is how far past a hole in the hull a body is pushed: far enough to be
	// out of the way of the next (more than AgentRadius), and no further, so that what it
	// has of its speed when the push ends carries it on without reaching the next tile,
	// which may be off the map.
	burstClearance = float32(constants.TileSize / 2)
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

	// AgeMs is how long the burst has been under way, in milliseconds. The force it puts on a
	// body is greatest when it begins and falls away with its age (Blast), whatever is left of
	// its Strength.
	AgeMs float32

	// outside is true if the hole is in the hull. The air is lost, and the pressure of the
	// room falls with the strength of the burst.
	outside bool

	// door is true if the hole is a door that is open between two rooms. Its strength is
	// the difference in pressure across the door, which Equalize sets on every update for as
	// long as the door is open, and it empties only the tiles of its own room.
	door bool

	// tuning is the numbers of the air that the burst was started under.
	tuning *Tuning

	// steps holds, for each tile of the map, how many tiles a body walks to reach the tile at
	// the hole, or -1 for a tile the burst does not reach. It says which tiles are reached
	// and in what order. way holds, for each tile that is reached, the point that a body on
	// it makes for, which is the farthest point on its way that it can see and not merely
	// the next tile, and wayTo how far it is from that point on to the hole along the way.
	steps []int32
	way   []math.Vector
	wayTo []float32
	tiles int
	width int
}

// Blast returns how much of its force the burst has at its age: BurstSpike when it begins,
// falling exponentially, to a third of that in BurstDecayMs, so that the force is a blast
// and not a wind that goes on for as long as air is left. It is the factor on BurstForce.
func (b *Burst) Blast() float32 {
	return Blast(b.tuning, b.AgeMs)
}

// Blast returns the factor on BurstForce that a burst of the given age in milliseconds has
// under the tuning: BurstSpike * exp(-age / BurstDecayMs).
func Blast(tuning *Tuning, ageMs float32) float32 {
	if tuning.BurstDecayMs <= 0 {
		return 0
	}

	return tuning.BurstSpike * float32(stdmath.Exp(-float64(max(0, ageMs))/float64(tuning.BurstDecayMs)))
}

// flow fills in how a body on each tile gets to the hole. Air goes over a fixture and a body
// goes round it, so the way is one that can be walked. The tile across the hole is not
// reached: what is there is not being emptied. A tile for which keep is false is not reached
// either, and every tile is if keep is nil.
//
// The tiles reached are found a ring at a time from the hole, which says how they are joined
// but not which way a body goes: that is every step on the way to be taken to the middle of
// the next tile, which is a right angle at every bend and in an empty room. So each tile is
// then given the farthest point on its way that it can see (any-angle path planning, after
// Theta*): its neighbor's own point if the neighbor's is in sight of it, and the neighbor
// itself if not. A body in sight of the hole goes straight to it, and one round a corner goes
// straight to the corner.
func (b *Burst) flow(tileMap *maps.TileMap, keep func(row, col int) bool) {
	b.width = tileMap.Width()
	b.steps = make([]int32, tileMap.Width()*tileMap.Height())
	b.way = make([]math.Vector, len(b.steps))
	b.wayTo = make([]float32, len(b.steps))
	for i := range b.steps {
		b.steps[i] = -1
	}

	farRow, farCol := b.Side.Neighbor(b.Tile.Row, b.Tile.Col)
	trace := &flowTrace{tileMap: tileMap, keep: keep, hole: b.Tile, far: maps.Tile{Row: farRow, Col: farCol}}

	// parents holds the tile that each is reached from, which is the one to its way to the hole
	parents := make([]int32, len(b.steps))

	queue := []maps.Tile{b.Tile}
	root := b.Tile.Row*b.width + b.Tile.Col
	b.steps[root] = 0
	parents[root] = -1
	b.tiles = 1

	for head := 0; head < len(queue); head++ {
		tile := queue[head]

		for _, side := range maps.TileSides {
			row, col := side.Neighbor(tile.Row, tile.Col)
			if !tileMap.CanStep(tile.Row, tile.Col, side) || (row == farRow && col == farCol) {
				continue
			}

			if index := row*b.width + col; b.steps[index] < 0 {
				b.steps[index] = b.steps[tile.Row*b.width+tile.Col] + 1
				parents[index] = int32(tile.Row*b.width + tile.Col)
				b.tiles++
				queue = append(queue, maps.Tile{Row: row, Col: col})
			}
		}
	}

	// The middle of the hole: the middle of the edge that the air leaves the tile through. A
	// body makes for it and not for the tile across, so that it goes through the opening and
	// is not drawn into the wall at the side of it.
	hole := maps.TileCenter(b.Tile.Row, b.Tile.Col).Add(b.Side.Direction().Muls(constants.TileSize / 2))
	b.way[root], b.wayTo[root] = hole, 0

	// The queue is in the order of their distance, so the way on from each tile is worked out
	// before the tile is
	for _, tile := range queue[1:] {
		index := tile.Row*b.width + tile.Col
		parent := int(parents[index])
		parentTile := maps.Tile{Row: parent / b.width, Col: parent % b.width}

		from, parentAt := maps.TileCenter(tile.Row, tile.Col), maps.TileCenter(parentTile.Row, parentTile.Col)

		if trace.sees(from, b.way[parent]) {
			b.way[index], b.wayTo[index] = b.way[parent], b.wayTo[parent]
			continue
		}

		b.way[index], b.wayTo[index] = parentAt, parentAt.Sub(b.way[parent]).Len()+b.wayTo[parent]
	}
}

const (
	// flowClearance is how far to each side of the line from a tile to a point on its way is
	// held to be free: about half the radius of a scientist, so that the line a body is given
	// does not graze a corner that it would catch on, and not so much that a line along the
	// side of a room, or at a slant to the wall that a hole is in, is turned away.
	flowClearance = float32(constants.AgentRadius * 0.45)

	// flowRayStep is how far apart the points are that a line of sight is tested at, which is
	// far less than a tile so that a line cannot cross the corner of one unseen.
	flowRayStep = float32(8)
)

// flowTrace tests whether a body can see from one point to another across the tiles of a
// map, as a body walks them.
type flowTrace struct {
	tileMap *maps.TileMap
	keep    func(row, col int) bool

	// hole is the tile that the air leaves from, and far the tile across the hole, which the
	// edge between them lets a line through and nothing else does.
	hole, far maps.Tile
}

// sees returns true if a body can go straight from one point to another: along the line
// between them, with some room to each side of it. The line is walked a little at a time, and
// at each point the tiles at the two sides must be ones that can be walked to from the tile at
// the line, as well as every edge crossed along each of the three lines being one that can
// be walked: a wall between the line and its side, or the end of a wall that is nearer the
// line than the room it is given, is in the way though the line never crosses it.
//
// The room narrows to nothing over the last tile of the way. The end is the middle of a tile,
// or the hole, which is in a wall: a line to it from any slant has a side on the far side of
// that wall for the last of the way, and it is a hole that the air is making for.
func (t *flowTrace) sees(from, to math.Vector) bool {
	along := to.Sub(from)
	length := along.Len()
	if length < 1 {
		return true
	}

	direction := along.Muls(1 / length)
	across := math.Vector{X: -direction.Y, Y: direction.X}
	steps := int((length-1)/flowRayStep) + 1

	var previous [3]maps.Tile
	for i := 0; i <= steps; i++ {
		// The last point is a unit short of the end, which may be on an edge
		walked := (length - 1) * float32(i) / float32(steps)
		middle := from.Add(direction.Muls(walked))
		side := across.Muls(flowClearance * min(1, (length-walked)/constants.TileSize))

		current := [3]maps.Tile{maps.TileAt(middle), maps.TileAt(middle.Add(side)), maps.TileAt(middle.Sub(side))}

		for j := range current {
			if j > 0 && current[j] != current[0] && !t.passable(current[0], current[j]) {
				return false
			}

			if i > 0 && current[j] != previous[j] && !t.passable(previous[j], current[j]) {
				return false
			}
		}

		previous = current
	}

	return true
}

// passable returns true if a body can go from a tile to one beside it, or past the corner to
// one that is across it, which it can if it can go by both ways.
func (t *flowTrace) passable(from, to maps.Tile) bool {
	dRow, dCol := to.Row-from.Row, to.Col-from.Col

	switch {
	case dRow == 0 && dCol == 0:
		return true

	case dRow < -1 || dRow > 1 || dCol < -1 || dCol > 1:
		return false

	case dRow != 0 && dCol != 0:
		a, b := maps.Tile{Row: from.Row, Col: to.Col}, maps.Tile{Row: to.Row, Col: from.Col}
		return t.passable(from, a) && t.passable(a, to) && t.passable(from, b) && t.passable(b, to)

	case to == t.far:
		return from == t.hole

	case from == t.far:
		return false
	}

	for _, side := range maps.TileSides {
		if row, col := side.Neighbor(from.Row, from.Col); row == to.Row && col == to.Col {
			return t.tileMap.CanStep(from.Row, from.Col, side) && (t.keep == nil || t.keep(to.Row, to.Col))
		}
	}

	return false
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

		return out.Muls(b.tuning.BurstForce * b.Strength * b.Blast())
	}

	if tile.Row < 0 || tile.Col < 0 || tile.Col >= b.width || tile.Row*b.width+tile.Col >= len(b.steps) {
		return math.Vector{}
	}

	index := tile.Row*b.width + tile.Col
	if b.steps[index] < 0 {
		return math.Vector{}
	}

	// A body makes for the point on its way that it can see, which takes it round corners
	// and, where it can see the hole, straight to the middle of it, where it fits through and
	// not into the wall beside it.
	aim := b.way[index].Sub(point)
	distance := aim.Len()

	direction := out
	if distance > 0.5 {
		direction = aim.Muls(1 / distance)
	}

	// How far it has to go, less the half tile from the middle of the tile at the hole to the
	// hole, which is nothing
	along := max(0, distance+b.wayTo[index]-constants.TileSize/2)

	return direction.Muls(b.tuning.BurstForce * b.Strength * b.Blast() / (1 + along/(constants.TileSize*b.tuning.BurstFalloffTiles)))
}
