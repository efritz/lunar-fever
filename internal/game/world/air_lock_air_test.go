package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// chamberRig is an air lock of the test map between room A and room B, with the systems that open
// its doors and let its air be.
type chamberRig struct {
	ctx     *World
	opener  system.System
	air     *decompressionSystem
	player  entity.Entity
	chamber rooms.ID
	roomA   rooms.ID
	roomB   rooms.ID
}

func newChamberRig(t *testing.T) *chamberRig {
	t.Helper()

	ctx := newOperatedAirLock(t)
	rig := &chamberRig{
		ctx:     ctx,
		opener:  NewDoorOpenerSystem(ctx),
		air:     NewDecompressionSystem(ctx).(*decompressionSystem),
		player:  CreatePlayer(ctx, maps.TileCenter(2, 5)),
		chamber: ctx.AirLocks()[0].Room,
		roomA:   ctx.Rooms.At(2, 1),
		roomB:   ctx.Rooms.At(2, 8),
	}
	rig.air.Init()

	return rig
}

func (r *chamberRig) step(ms int64) {
	for elapsed := int64(0); elapsed < ms; elapsed += 16 {
		r.opener.Process(16)
		r.air.Process(16)
	}
}

func (r *chamberRig) pressure(room rooms.ID) float32 {
	return r.ctx.RoomState(room).Pressure
}

// set gives a room a pressure that it keeps, as the surface does, where a sealed room that is
// short of air would fill by itself.
func (r *chamberRig) set(t *testing.T, room rooms.ID, pressure float32) {
	t.Helper()

	require.True(t, r.ctx.SetPressure(room, pressure))
	require.True(t, r.ctx.Hold(room, pressure))
}

func (r *chamberRig) first(door maps.EdgeRef) Choice {
	return doorChoice(r.ctx, r.player, door, r.ctx.AirLockFirstAction(door))
}

func (r *chamberRig) hold(door maps.EdgeRef, held bool) bool {
	return SetDoorHeld(r.ctx, door, held)
}

// A door of an air lock reads what its chamber would have to do to open it: Open while the air is
// the same as that of its room, Pressurize while it is below it, and Depressurize while it is above.
func TestTheFirstPlaceOfADoorOfAnAirLockFollowsTheAir(t *testing.T) {
	r := newChamberRig(t)
	assert.Equal(t, Choice{Action: ActionOpenDoor, Enabled: true}, r.first(doorIn))
	assert.Equal(t, Choice{Action: ActionOpenDoor, Enabled: true}, r.first(doorOut))

	// Room B is the surface
	r.set(t, r.roomB, 0)
	r.step(100)
	assert.Equal(t, Choice{Action: ActionDepressurizeDoor, Enabled: true}, r.first(doorOut))
	assert.Equal(t, Choice{Action: ActionOpenDoor, Enabled: true}, r.first(doorIn))

	r.set(t, r.chamber, 0)
	r.step(100)
	assert.Equal(t, Choice{Action: ActionOpenDoor, Enabled: true}, r.first(doorOut))
	assert.Equal(t, Choice{Action: ActionPressurizeDoor, Enabled: true}, r.first(doorIn))

	assert.Len(t, Choices(r.ctx, r.player, Interactable{Kind: InteractableDoorway, Edge: doorIn}), 5, "the ring keeps its length")
	assert.Equal(t, "Pressurize", ActionPressurizeDoor.Label())
	assert.Equal(t, "Depressurize", ActionDepressurizeDoor.Label())
}

// Pressurize and Depressurize bring the chamber to the pressure of the door's room over a few
// seconds, and while they run neither door can open.
func TestADepressurizeBringsTheChamberToTheAirOfTheSurfaceAndHoldsIt(t *testing.T) {
	r := newChamberRig(t)
	r.set(t, r.roomB, 0)
	r.step(100)

	target := Interactable{Kind: InteractableDoorway, Edge: doorOut}
	require.True(t, Interact(r.ctx, r.player, target, ActionDepressurizeDoor))

	r.step(1000)
	assert.InDelta(t, 0.75, r.pressure(r.chamber), 0.03)
	assert.False(t, r.first(doorOut).Enabled, "no door opens while the chamber is brought to a pressure")
	assert.False(t, r.first(doorIn).Enabled)
	assert.False(t, r.hold(doorIn, true))
	assert.False(t, r.ctx.CycleChamber(doorOut), "and it is not asked again")

	r.step(4000)
	assert.Zero(t, r.pressure(r.chamber))
	assert.Equal(t, Choice{Action: ActionOpenDoor, Enabled: true}, r.first(doorOut))

	// Refill does not put the air back while nobody has opened a door
	r.step(30000)
	assert.Zero(t, r.pressure(r.chamber))
	assert.Equal(t, Choice{Action: ActionOpenDoor, Enabled: true}, r.first(doorOut))
	assert.Equal(t, Choice{Action: ActionPressurizeDoor, Enabled: true}, r.first(doorIn))
}

// Out through the chamber and back in leaves the room with air as it was, and whatever the player
// chooses, the air of that room does not follow through.
func TestTheRoundTripOutAndInLeavesTheRoomWithAirAsItWas(t *testing.T) {
	r := newChamberRig(t)
	r.set(t, r.roomB, 0)
	r.step(100)

	// The inner door opens and shuts behind the traveler
	require.True(t, r.hold(doorIn, true))
	r.step(100)
	require.True(t, r.ctx.doorOpen(doorIn))
	assert.False(t, r.ctx.CycleChamber(doorOut), "the chamber is not cycled with a door open")
	assert.False(t, r.hold(doorOut, true), "and the other side does not open")
	require.True(t, r.hold(doorIn, false))
	r.step(100)
	require.False(t, r.ctx.doorOpen(doorIn))

	// The outer door is not asked for until the chamber has the air of the surface
	assert.False(t, r.hold(doorOut, true))
	require.True(t, r.ctx.CycleChamber(doorOut))
	r.step(5000)
	require.True(t, r.hold(doorOut, true))
	r.step(100)
	require.True(t, r.ctx.doorOpen(doorOut))
	assert.Equal(t, float32(1), r.pressure(r.roomA))

	// And back in: the chamber has the air of the surface, so the inner door waits for it
	require.True(t, r.hold(doorOut, false))
	r.step(100)
	assert.Equal(t, ActionPressurizeDoor, r.ctx.AirLockFirstAction(doorIn))
	assert.False(t, r.hold(doorIn, true), "the vacuum of the chamber is not let into room A")
	require.True(t, r.ctx.CycleChamber(doorIn))
	r.step(5000)
	require.True(t, r.hold(doorIn, true))
	r.step(5000)

	assert.True(t, r.ctx.doorOpen(doorIn))
	assert.Equal(t, float32(1), r.pressure(r.roomA))
	assert.Equal(t, float32(1), r.pressure(r.chamber))
}

// A door whose room is emptying through a breach offers nothing until the room is empty, and then
// it asks for the chamber to be brought down to it.
func TestADoorOfAnEmptyingRoomOffersNothingUntilTheRoomIsEmpty(t *testing.T) {
	r := newChamberRig(t)
	require.True(t, Breach(r.ctx, 0, 7, maps.SouthEdge), "the hull above room B")

	r.step(160)
	require.Greater(t, r.pressure(r.roomB), float32(0.02))
	assert.False(t, r.first(doorOut).Enabled)
	assert.False(t, r.ctx.CycleChamber(doorOut))
	assert.False(t, r.hold(doorOut, true))

	for elapsed := 0; elapsed < 20000 && r.pressure(r.roomB) > 0; elapsed += 160 {
		assert.False(t, r.first(doorOut).Enabled, "it offers nothing while the room is emptying, at %d ms", elapsed)
		r.step(160)
	}

	require.Zero(t, r.pressure(r.roomB))
	r.step(100)
	assert.Equal(t, Choice{Action: ActionDepressurizeDoor, Enabled: true}, r.first(doorOut))
	assert.Equal(t, float32(1), r.pressure(r.roomA))
}

// A chamber that is only filling by itself, as one that a breach emptied and was sealed, does not
// have its door open, but can be pressurized without waiting for it.
func TestAChamberThatIsRefillingCanBePressurized(t *testing.T) {
	r := newChamberRig(t)
	require.True(t, r.ctx.SetPressure(r.chamber, 0))
	r.step(100)
	r.step(500)
	assert.False(t, r.ctx.Air.Steady(r.chamber))
	require.Equal(t, ActionPressurizeDoor, r.ctx.AirLockFirstAction(doorIn))
	assert.True(t, r.ctx.CycleChamber(doorIn))
}
