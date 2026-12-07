package air

import "github.com/efritz/lunar-fever/internal/game/maps/rooms"

// RoomState is what the world records of a room, beyond where it is. It is kept under the
// id of the room, which a room keeps for as long as it has a tile, and MergeRooms says
// what becomes of each field when rooms become one. Who may enter a room belongs here.
type RoomState struct {
	// Pressure is how much air the room holds for its size: one in a sealed base, and
	// zero in the vacuum outside.
	Pressure float32

	// Drift is how much the pressure changed each second over the last update, which says
	// whether it is steady (Steady). It is worked out by Track.
	Drift float32

	// Held is true while the room is being brought to Target, and after, until Release: Refill
	// leaves it alone. It is a chamber of an air lock that has been pressurized or depressurized.
	Held   bool
	Target float32

	// last is the pressure at the end of the update before.
	last float32
}

func newRoomStates(partition *rooms.Partition) []RoomState {
	states := []RoomState{{}}
	for range partition.Rooms() {
		states = append(states, RoomState{Pressure: 1, last: 1})
	}

	return states
}

// Empty takes all the air from the room of a tile, before anything has been let out of it, and
// returns false for a tile that is not floor. A room with a hole in its hull that is not
// emptied this way starts full and empties through the hole, which for a large room takes
// minutes and pushes what stands in it the whole time.
func (a *Air) Empty(partition *rooms.Partition, row, col int) bool {
	id := partition.At(row, col)
	if id <= rooms.Outside {
		return false
	}

	state := a.roomState(id)
	state.Pressure, state.last = 0, 0
	return true
}

// SetPressure sets the air a room holds, from none (0) to full (1), and returns false for the
// outside, which holds none. A room that is not sealed goes on filling or emptying through its
// holes from there, as it would from any pressure.
func (a *Air) SetPressure(id rooms.ID, pressure float32) bool {
	if id <= rooms.Outside {
		return false
	}

	state := a.roomState(id)
	state.Pressure = min(1, max(0, pressure))
	state.last = state.Pressure
	return true
}

// RoomState returns what is recorded of a room. The outside has no air.
func (a *Air) RoomState(id rooms.ID) RoomState {
	if id <= rooms.Outside {
		return RoomState{}
	}

	return *a.roomState(id)
}

// roomState returns the state of a room for changing. A room that the partition has come to
// since the states were made, which is one that new floor or a new wall has made, is sealed
// until something says otherwise.
func (a *Air) roomState(id rooms.ID) *RoomState {
	for int(id) >= len(a.roomStates) {
		a.roomStates = append(a.roomStates, RoomState{Pressure: 1, last: 1})
	}

	return &a.roomStates[id]
}

// MergeRooms gives each room that has taken another in the state of the two together,
// given the rooms as they were before. The air of both fills the room that is left, so its
// pressure is theirs weighted by their sizes.
func (a *Air) MergeRooms(before []rooms.Room, merges []rooms.Merge) {
	tiles := map[rooms.ID]int{}
	for _, room := range before {
		tiles[room.ID] = room.Tiles
	}

	for _, merge := range merges {
		// Both are asked for before either is used: asking may move the states.
		a.roomState(max(merge.From, merge.Into))
		from, into := a.roomState(merge.From), a.roomState(merge.Into)
		total := tiles[merge.From] + tiles[merge.Into]
		if total == 0 {
			continue
		}

		into.Pressure = (from.Pressure*float32(tiles[merge.From]) + into.Pressure*float32(tiles[merge.Into])) / float32(total)
		tiles[merge.Into] = total
		*from = RoomState{}
	}
}

// SplitRoom gives a room that a new wall has cut from another what was recorded of that
// one. The air of the one is in both, at the pressure it was at.
func (a *Air) SplitRoom(from, into rooms.ID) {
	// Both are asked for before either is used: asking may move the states.
	a.roomState(max(from, into))
	*a.roomState(into) = *a.roomState(from)
}
