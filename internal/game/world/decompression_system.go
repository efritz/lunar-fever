package world

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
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
	// out of the way of the next, and short of the next tile, which may be off the map.
	burstClearance = float32(constants.TileSize * 3 / 4)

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
	Tile rooms.Tile
	Side maps.TileSide

	// Strength is the difference in pressure across the hole that is still to even out.
	Strength float32

	// outside is true if the hole is in the hull. The air is lost, and the pressure of the
	// room falls with the strength of the burst.
	outside bool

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
// not reached: what is there is not being emptied.
func (b *Burst) flow(tileMap *maps.TileMap) {
	b.width = tileMap.Width()
	b.steps = make([]int32, tileMap.Width()*tileMap.Height())
	b.toward = make([]int8, len(b.steps))
	for i := range b.steps {
		b.steps[i] = -1
	}

	farRow, farCol := b.Side.Neighbor(b.Tile.Row, b.Tile.Col)

	queue := []rooms.Tile{b.Tile}
	b.steps[b.Tile.Row*b.width+b.Tile.Col] = 0
	b.tiles = 1

	for head := 0; head < len(queue); head++ {
		tile := queue[head]

		for i, side := range maps.TileSides {
			row, col := side.Neighbor(tile.Row, tile.Col)
			if !tileMap.CanStep(tile.Row, tile.Col, side) || (row == farRow && col == farCol) {
				continue
			}

			if index := row*b.width + col; b.steps[index] < 0 {
				b.steps[index] = b.steps[tile.Row*b.width+tile.Col] + 1
				b.toward[index] = int8(i ^ 1) // north and south are a pair, as are west and east
				b.tiles++
				queue = append(queue, rooms.Tile{Row: row, Col: col})
			}
		}
	}
}

// Force returns the force of the burst on a body at a point, which is zero off the tiles it
// empties.
func (b *Burst) Force(point math.Vector) math.Vector {
	// The tile across a hole in the hull may be off the top or the left of the map, where
	// a point is negative, so the tile of a point is found by rounding down and not toward
	// zero.
	tile := rooms.Tile{
		Row: int(stdmath.Floor(float64(point.Y) / constants.TileSize)),
		Col: int(stdmath.Floor(float64(point.X) / constants.TileSize)),
	}
	farRow, farCol := b.Side.Neighbor(b.Tile.Row, b.Tile.Col)
	dRow, dCol := b.Side.Neighbor(0, 0)
	out := math.Vector{X: float32(dCol), Y: float32(dRow)}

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

// PressureForce returns the force on a body at a point from every burst under way.
func (w *World) PressureForce(point math.Vector) math.Vector {
	var force math.Vector
	for _, burst := range w.Bursts {
		force = force.Add(burst.Force(point))
	}

	return force
}

// Swept returns true if a burst is pushing on a body at a point. What walks a body leaves
// one that is swept its velocity, where it would otherwise stop it dead.
func (w *World) Swept(point math.Vector) bool {
	return len(w.Bursts) > 0 && w.PressureForce(point) != math.Vector{}
}

// decompressionSystem lets the air out of a room that a hole has opened to less pressure,
// and pushes the bodies in it toward the hole until the two sides are even.
//
// A door holds air whether it is open or shut. Letting the air of a room out through an
// open door into a room that has none is still to be done: it wants a burst through the
// portal, for as long as the door is open.
type decompressionSystem struct {
	*World
}

func NewDecompressionSystem(ctx *World) system.System {
	return &decompressionSystem{World: ctx}
}

func (s *decompressionSystem) Init() {
	s.WallBreached.Subscribe(s.onWallBreached)

	// A map may come with a hole in its hull already.
	s.ventOpenings()
}

func (s *decompressionSystem) onWallBreached(e WallBreachedEvent) {
	// Whatever a burst was emptying may be part of a larger room now.
	for _, burst := range s.Bursts {
		burst.Room = s.Rooms.At(burst.Tile.Row, burst.Tile.Col)
	}

	// A hole between two rooms: the air of the one with more goes to the one with less.
	high, low := e.Sides[0], e.Sides[1]
	tile, side := rooms.Tile{Row: e.Row, Col: e.Col}, e.Edge.Side()
	if low.Pressure > high.Pressure {
		high, low = low, high
		tile.Row, tile.Col = side.Neighbor(e.Row, e.Col)
		side = side.Opposite()
	}

	if low.Room != rooms.Outside && high.Room != low.Room && high.Pressure-low.Pressure >= minBurstStrength {
		burst := &Burst{Room: s.Rooms.At(tile.Row, tile.Col), Tile: tile, Side: side, Strength: high.Pressure - low.Pressure}
		burst.flow(s.TileMap)
		s.Bursts = append(s.Bursts, burst)
	}

	s.ventOpenings()
}

// ventOpenings starts a burst through every hole in the hull of a room that has air, whether
// the hole is new or the air is: a room that had none may just have been joined to one that
// has. What little air a room has that is not worth a burst is gone at once, so that no room
// open to the outside is left with any.
func (s *decompressionSystem) ventOpenings() {
	for _, opening := range s.Rooms.Openings() {
		state := s.roomState(opening.Room)
		if state.Pressure < minBurstStrength {
			state.Pressure = 0
			continue
		}

		if !s.venting(opening) {
			s.Bursts = append(s.Bursts, &Burst{Room: opening.Room, Tile: opening.Tile, Side: opening.Side, Strength: state.Pressure, outside: true})
		}
	}

	// A burst through the hull empties the whole of its room, which may have grown.
	for _, burst := range s.Bursts {
		if burst.outside {
			burst.flow(s.TileMap)
		}
	}
}

func (s *decompressionSystem) venting(opening rooms.Opening) bool {
	for _, burst := range s.Bursts {
		if burst.outside && burst.Tile == opening.Tile && burst.Side == opening.Side {
			return true
		}
	}

	return false
}

func (s *decompressionSystem) Process(elapsedMs int64) {
	if len(s.Bursts) == 0 {
		return
	}

	s.vent(elapsedMs)

	for _, entity := range s.PhysicsCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok || physicsComponent.Body.Static() {
			continue
		}

		if force := s.PressureForce(physicsComponent.Body.Position); force != (math.Vector{}) {
			physicsComponent.Body.ApplyForce(force)
		}
	}
}

// vent lets the difference in pressure behind each burst fall, and ends the ones that have
// none left. The more tiles a burst empties, the longer it lasts. Two holes in the hull of
// one room each take their share, so the room empties twice as fast.
func (s *decompressionSystem) vent(elapsedMs int64) {
	live := s.Bursts[:0]
	for _, burst := range s.Bursts {
		kept := float32(stdmath.Exp(-float64(elapsedMs) / float64(ventMsPerTile*float32(burst.tiles))))

		if burst.outside {
			state := s.roomState(burst.Room)
			state.Pressure *= kept
			burst.Strength = state.Pressure

			if burst.Strength < minBurstStrength {
				state.Pressure = 0
				continue
			}
		} else if burst.Strength *= kept; burst.Strength < minBurstStrength {
			continue
		}

		live = append(live, burst)
	}

	for i := len(live); i < len(s.Bursts); i++ {
		s.Bursts[i] = nil
	}
	s.Bursts = live
}
