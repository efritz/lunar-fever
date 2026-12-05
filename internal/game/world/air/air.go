// Package air is the air of a base: how much of it each room holds, and the bursts that
// carry it, and whatever stands in it, through a hole. It knows the tile map and its rooms
// and nothing of entities. The world holds one Air, makes the holes, and applies the force
// of the bursts to its bodies.
package air

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// Air is the air of every room of a base and the bursts under way in it.
type Air struct {
	// Bursts are the rushes of air under way through holes that walls have left.
	Bursts []*Burst

	// roomStates holds what is recorded of each room, at the index that is its id.
	roomStates []RoomState

	// ducts are the vents, which join two rooms that no door or hole does.
	ducts []Duct
}

// New returns the air of a sealed base: every room full, and nothing moving.
func New(partition *rooms.Partition) *Air {
	return &Air{roomStates: newRoomStates(partition)}
}

// PressureForce returns the force on a body at a point from every burst under way.
func (a *Air) PressureForce(point math.Vector) math.Vector {
	var force math.Vector
	for _, burst := range a.Bursts {
		force = force.Add(burst.Force(point))
	}

	return force
}

// Swept returns true if a burst is pushing on a body at a point. What walks a body leaves
// one that is swept its velocity, where it would otherwise stop it dead.
func (a *Air) Swept(point math.Vector) bool {
	return len(a.Bursts) > 0 && a.PressureForce(point) != math.Vector{}
}

// Side is the room on one side of an edge, and the pressure it was at.
type Side struct {
	Room     rooms.ID
	Pressure float32
}

// SideAt returns the room that a tile is in and the pressure it is at.
func (a *Air) SideAt(partition *rooms.Partition, row, col int) Side {
	room := partition.At(row, col)
	return Side{Room: room, Pressure: a.RoomState(room).Pressure}
}

// EdgeOpened starts what a hole on an edge of the map starts, once the rooms have been
// worked out again: sides are the rooms on its two sides as they were before it opened,
// first that of the tile at the row and column of the edge.
func (a *Air) EdgeOpened(partition *rooms.Partition, tileMap *maps.TileMap, edge maps.EdgeRef, sides [2]Side) {
	// The rooms of the bursts through doors may be others now. Equalize starts them again.
	a.dropDoorBursts()

	// Whatever a burst was emptying may be part of a larger room now.
	for _, burst := range a.Bursts {
		burst.Room = partition.At(burst.Tile.Row, burst.Tile.Col)
	}

	// A hole between two rooms: the air of the one with more goes to the one with less.
	high, low := sides[0], sides[1]
	tile, side := maps.Tile{Row: edge.Row, Col: edge.Col}, edge.Edge.Side()
	if low.Pressure > high.Pressure {
		high, low = low, high
		tile.Row, tile.Col = side.Neighbor(edge.Row, edge.Col)
		side = side.Opposite()
	}

	if low.Room != rooms.Outside && high.Room != low.Room && high.Pressure-low.Pressure >= minBurstStrength {
		burst := &Burst{Room: partition.At(tile.Row, tile.Col), Tile: tile, Side: side, Strength: high.Pressure - low.Pressure}
		burst.flow(tileMap, nil)
		a.Bursts = append(a.Bursts, burst)
	}

	a.VentOpenings(partition, tileMap)
}

// EdgeClosed ends what a hole on an edge of the map started, once the wall is back and the
// rooms have been worked out again. The burst through the hole is over, and the others go
// on through a base that has a wall where it had none. The air that is left stays where it
// is.
func (a *Air) EdgeClosed(partition *rooms.Partition, tileMap *maps.TileMap, edge maps.EdgeRef) {
	a.dropDoorBursts()

	live := a.Bursts[:0]
	for _, burst := range a.Bursts {
		if maps.EdgeOnSide(burst.Tile, burst.Side) == edge {
			continue
		}

		// What a burst was emptying may be a smaller room now, or a room of another id.
		burst.Room = partition.At(burst.Tile.Row, burst.Tile.Col)
		burst.flow(tileMap, nil)
		live = append(live, burst)
	}

	for i := len(live); i < len(a.Bursts); i++ {
		a.Bursts[i] = nil
	}
	a.Bursts = live
}

// VentOpenings starts a burst through every hole in the hull of a room that has air, whether
// the hole is new or the air is: a room that had none may just have been joined to one that
// has. What little air a room has that is not worth a burst is gone at once, so that no room
// open to the outside is left with any. It works out the way to each hole again, since the
// room that it is in may have grown.
func (a *Air) VentOpenings(partition *rooms.Partition, tileMap *maps.TileMap) {
	a.ventOpenings(partition, tileMap, true)
}

// ventOpenings is VentOpenings, and where the rooms are as they were it is told not to work
// out the way to each hole again, which is what the bursts that are already under way have.
func (a *Air) ventOpenings(partition *rooms.Partition, tileMap *maps.TileMap, reflow bool) {
	started := len(a.Bursts)

	for _, opening := range partition.Openings() {
		state := a.roomState(opening.Room)
		if state.Pressure < minBurstStrength {
			state.Pressure = 0
			continue
		}

		if !a.venting(opening) {
			a.Bursts = append(a.Bursts, &Burst{Room: opening.Room, Tile: opening.Tile, Side: opening.Side, Strength: state.Pressure, outside: true})
		}
	}

	// A burst through the hull empties the whole of its room, which may have grown. The ones
	// that this began have nothing yet.
	for i, burst := range a.Bursts {
		if burst.outside && (reflow || i >= started) {
			burst.flow(tileMap, nil)
		}
	}
}

func (a *Air) venting(opening rooms.Opening) bool {
	for _, burst := range a.Bursts {
		if burst.outside && burst.Tile == opening.Tile && burst.Side == opening.Side {
			return true
		}
	}

	return false
}

// Vent lets the difference in pressure behind each burst fall, and ends the ones that have
// none left. The more tiles a burst empties, the longer it lasts. Two holes in the hull of
// one room each take their share, so the room empties twice as fast.
func (a *Air) Vent(elapsedMs int64) {
	live := a.Bursts[:0]
	for _, burst := range a.Bursts {
		// A burst through a door is Equalize's, and falls as the pressures do.
		if burst.door {
			live = append(live, burst)
			continue
		}

		kept := float32(stdmath.Exp(-float64(elapsedMs) / float64(ventMsPerTile*float32(burst.tiles))))

		if burst.outside {
			state := a.roomState(burst.Room)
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

	for i := len(live); i < len(a.Bursts); i++ {
		a.Bursts[i] = nil
	}
	a.Bursts = live
}

// refillPerSecond is how much pressure a sealed room that is short of air gains each second,
// so one that was emptied can be breathed in ten seconds after it is sealed and is full in
// twenty.
const refillPerSecond = float32(0.05)

// Refill puts air back into every room that is short of it and has no hole in its hull, a
// little for each update, until the room is full. A room that is open to the outside gains
// nothing: what was put in would only leave again. It returns true if any room gained.
func (a *Air) Refill(partition *rooms.Partition, elapsedMs int64) bool {
	gained := false

	for id := 1; id < len(a.roomStates); id++ {
		state := &a.roomStates[id]
		if state.Pressure >= 1 {
			continue
		}

		// A state with no room behind it is that of a room that has been taken into
		// another, and holds nothing to fill.
		if _, ok := partition.Room(rooms.ID(id)); !ok || open(partition, rooms.ID(id)) {
			continue
		}

		state.Pressure = min(1, state.Pressure+refillPerSecond*float32(elapsedMs)/1000)
		gained = true
	}

	return gained
}

// open returns true if a room has a hole in its hull.
func open(partition *rooms.Partition, id rooms.ID) bool {
	for _, opening := range partition.Openings() {
		if opening.Room == id {
			return true
		}
	}

	return false
}

// doorMsPerTile is how long each tile of the smaller of two rooms adds to the time that the
// difference in pressure between them takes to fall to about a third through an open door.
// It is the same as through a hole: a door is no narrower than the hole of a charge.
const doorMsPerTile = ventMsPerTile

// doorEven is the difference in pressure under which the rooms either side of an open door
// are taken to have shared their air, and are given the same pressure.
const doorEven = float32(0.001)

// Equalize lets the air of two rooms that an open door joins even out, a little for each
// update, and keeps a burst through the door for as long as the difference is worth one.
// open says whether the door on an edge of the map is open. The rooms keep their ids and
// their sizes, and the air between them is conserved: what one loses the other gains.
//
// A sealed base is at one pressure everywhere, and there this does nothing.
func (a *Air) Equalize(partition *rooms.Partition, tileMap *maps.TileMap, open func(maps.EdgeRef) bool, elapsedMs int64) {
	for _, burst := range a.Bursts {
		if burst.door {
			burst.Strength = 0
		}
	}

	exchanged := false
	for _, portal := range partition.Portals() {
		if portal.A == portal.B || portal.A == rooms.Outside || portal.B == rooms.Outside {
			continue
		}

		// Both are asked for before either is used: asking may move the states.
		a.roomState(max(portal.A, portal.B))
		first, second := a.roomState(portal.A), a.roomState(portal.B)
		if abs(first.Pressure-second.Pressure) < doorEven || !open(portal.EdgeRef) {
			continue
		}

		exchanged = true
		a.share(partition, tileMap, portal, elapsedMs)
	}

	a.endDoorBursts()
	if exchanged {
		// What a room that is open to the outside took in has to go out again. No room has
		// changed, so the bursts that there are keep the way that they had.
		a.ventOpenings(partition, tileMap, false)
	}
}

// share moves air through an open door from the room with more of it, for an update.
func (a *Air) share(partition *rooms.Partition, tileMap *maps.TileMap, portal rooms.Portal, elapsedMs int64) {
	difference, ok := a.mix(partition, portal.A, portal.B, doorMsPerTile, elapsedMs)
	if ok {
		a.pushThrough(partition, tileMap, portal, difference)
	}
}

// mix moves air between two rooms from the one with more of it, for an update: the difference
// falls to about a third in msPerTile for each tile of their reduced size. It returns the
// difference that is left, from the first room to the second, and false if a room has no
// tiles.
func (a *Air) mix(partition *rooms.Partition, first, second rooms.ID, msPerTile float32, elapsedMs int64) (float32, bool) {
	from, into := a.roomState(first), a.roomState(second)
	roomFrom, _ := partition.Room(first)
	roomInto, _ := partition.Room(second)
	sizeFrom, sizeInto := float32(roomFrom.Tiles), float32(roomInto.Tiles)
	if sizeFrom == 0 || sizeInto == 0 {
		return 0, false
	}

	// The air moved is the difference that is to go, and it leaves the two at that much
	// less apart: it is weighted by sizes so that a small room takes up a large one's air
	// quickly, and a large one barely feels it.
	both := sizeFrom * sizeInto / (sizeFrom + sizeInto)
	fall := 1 - float32(stdmath.Exp(-float64(elapsedMs)/float64(msPerTile*both)))
	moved := (from.Pressure - into.Pressure) * fall * both
	from.Pressure -= moved / sizeFrom
	into.Pressure += moved / sizeInto

	if abs(from.Pressure-into.Pressure) < doorEven {
		shared := (from.Pressure*sizeFrom + into.Pressure*sizeInto) / (sizeFrom + sizeInto)
		from.Pressure, into.Pressure = shared, shared
	}

	return from.Pressure - into.Pressure, true
}

// pushThrough sets the strength of the burst through an open door to the difference in
// pressure across it, which is from the room of the door's tile if it is positive. It starts
// the burst if there is none.
func (a *Air) pushThrough(partition *rooms.Partition, tileMap *maps.TileMap, portal rooms.Portal, difference float32) {
	tile, side := maps.Tile{Row: portal.Row, Col: portal.Col}, portal.Edge.Side()
	room := portal.A
	if difference < 0 {
		tile.Row, tile.Col = side.Neighbor(portal.Row, portal.Col)
		side, room, difference = side.Opposite(), portal.B, -difference
	}

	for _, burst := range a.Bursts {
		if !burst.door || maps.EdgeOnSide(burst.Tile, burst.Side) != portal.EdgeRef {
			continue
		}

		// The air may have turned round to go the other way, which is a burst from the
		// other room.
		if burst.Tile == tile {
			burst.Strength = difference
			return
		}
	}

	if difference < minBurstStrength {
		return
	}

	burst := &Burst{Room: room, Tile: tile, Side: side, Strength: difference, door: true}
	burst.flow(tileMap, func(row, col int) bool { return partition.At(row, col) == room })
	a.Bursts = append(a.Bursts, burst)
}

// endDoorBursts ends the bursts through doors that nothing has kept up on this update: the
// door has shut, or the rooms have come to the same pressure.
func (a *Air) endDoorBursts() {
	a.dropBursts(func(burst *Burst) bool { return burst.door && burst.Strength < minBurstStrength })
}

// dropDoorBursts ends every burst through a door.
func (a *Air) dropDoorBursts() {
	a.dropBursts(func(burst *Burst) bool { return burst.door })
}

func (a *Air) dropBursts(drop func(*Burst) bool) {
	live := a.Bursts[:0]
	for _, burst := range a.Bursts {
		if !drop(burst) {
			live = append(live, burst)
		}
	}

	for i := len(live); i < len(a.Bursts); i++ {
		a.Bursts[i] = nil
	}
	a.Bursts = live
}

func abs(x float32) float32 {
	if x < 0 {
		return -x
	}

	return x
}
