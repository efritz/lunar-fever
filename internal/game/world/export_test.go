package world

import "github.com/efritz/lunar-fever/internal/game/maps/rooms"

// What the tests of this package that run every system (package world_test, which may import
// world/systems where this package may not) reach into the world for.

const (
	BurstForce       = burstForce
	MinBurstStrength = minBurstStrength
)

func (w *World) SetPressure(id rooms.ID, pressure float32) { w.roomState(id).Pressure = pressure }

func (w *World) MergeRoomStates(before []rooms.Room, merges []rooms.Merge) {
	w.mergeRoomStates(before, merges)
}
