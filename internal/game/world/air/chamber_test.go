package air

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sealedTestAir(t *testing.T) (*Air, *rooms.Partition, rooms.ID) {
	t.Helper()

	partition := rooms.Build(maps.NewTestMap())
	room := partition.At(1, 1)
	require.NotEqual(t, rooms.Outside, room)

	return New(partition, testTuning()), partition, room
}

func TestAHeldRoomIsBroughtToItsTargetOverTheCycleTimeAndIsLeftAlone(t *testing.T) {
	a, partition, room := sealedTestAir(t)
	require.True(t, a.Hold(room, 0))
	assert.True(t, a.Cycling(room))
	assert.False(t, a.Steady(room), "a room that is being brought to a pressure has none to read")

	// The whole of the range takes CycleMs, in steps
	for elapsed := int64(0); elapsed < 2000; elapsed += 100 {
		a.Cycle(100)
		a.Refill(partition, 100)
		a.Track(100)
	}
	assert.InDelta(t, 0.5, a.RoomState(room).Pressure, 0.001)

	for elapsed := int64(0); elapsed < 2200; elapsed += 100 {
		a.Cycle(100)
		a.Refill(partition, 100)
		a.Track(100)
	}
	assert.Zero(t, a.RoomState(room).Pressure)
	assert.False(t, a.Cycling(room))

	// Refill leaves it at its target for as long as it is held, and puts the air back after
	a.Track(100)
	assert.True(t, a.Steady(room))
	assert.False(t, a.Refill(partition, 10000))
	assert.Zero(t, a.RoomState(room).Pressure)

	a.Release(room)
	assert.True(t, a.Refill(partition, 1000))
	assert.Greater(t, a.RoomState(room).Pressure, float32(0))
}

func TestARoomThatChangesFasterThanTheMarginIsNotSteady(t *testing.T) {
	a, partition, room := sealedTestAir(t)
	require.True(t, a.Steady(room), "a base starts steady")
	require.True(t, a.Steady(rooms.Outside), "and the outside always is")

	a.SetPressure(room, 0)
	a.Track(100)
	assert.True(t, a.Steady(room), "a pressure that was set is not a change")

	a.Refill(partition, 100)
	a.Track(100)
	assert.False(t, a.Steady(room), "a room filling at 0.05 a second is not steady")

	// Full, and so no longer changing
	a.Refill(partition, 60000)
	a.Track(100)
	a.Track(100)
	assert.True(t, a.Steady(room))
}
