package world

import "github.com/efritz/lunar-fever/internal/game/maps/rooms"

// RoomState is what the world records of a room, beyond where it is. It is kept under the
// id of the room, which a room keeps for as long as it has a tile, and mergeRoomStates says
// what becomes of each field when rooms become one. Who may enter a room belongs here.
type RoomState struct {
	// Pressure is how much air the room holds for its size: one in a sealed base, and
	// zero in the vacuum outside.
	Pressure float32
}

func newRoomStates(partition *rooms.Partition) []RoomState {
	states := []RoomState{{}}
	for range partition.Rooms() {
		states = append(states, RoomState{Pressure: 1})
	}

	return states
}

// RoomState returns what is recorded of a room. The outside has no air.
func (w *World) RoomState(id rooms.ID) RoomState {
	if id <= rooms.Outside {
		return RoomState{}
	}

	return *w.roomState(id)
}

// roomState returns the state of a room for changing. A room that the partition has come to
// since the states were made, which is one that new floor or a new wall has made, is sealed
// until something says otherwise.
func (w *World) roomState(id rooms.ID) *RoomState {
	for int(id) >= len(w.roomStates) {
		w.roomStates = append(w.roomStates, RoomState{Pressure: 1})
	}

	return &w.roomStates[id]
}

// mergeRoomStates gives each room that has taken another in the state of the two together,
// given the rooms as they were before. The air of both fills the room that is left, so its
// pressure is theirs weighted by their sizes.
func (w *World) mergeRoomStates(before []rooms.Room, merges []rooms.Merge) {
	tiles := map[rooms.ID]int{}
	for _, room := range before {
		tiles[room.ID] = room.Tiles
	}

	for _, merge := range merges {
		// Both are asked for before either is used: asking may move the states.
		w.roomState(max(merge.From, merge.Into))
		from, into := w.roomState(merge.From), w.roomState(merge.Into)
		total := tiles[merge.From] + tiles[merge.Into]
		if total == 0 {
			continue
		}

		into.Pressure = (from.Pressure*float32(tiles[merge.From]) + into.Pressure*float32(tiles[merge.Into])) / float32(total)
		tiles[merge.Into] = total
		*from = RoomState{}
	}
}
