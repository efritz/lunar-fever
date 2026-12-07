package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func doorAirOf(t *testing.T, r *chamberRig, door maps.EdgeRef) DoorAir {
	t.Helper()

	air, ok := r.ctx.AirLockDoorAir(door)
	require.True(t, ok)

	return air
}

// What is drawn of a shut door of an air lock follows the air: the same, different, being
// brought to the same, or not steady.
func TestADoorOfAnAirLockSaysWhatItsAirIsFor(t *testing.T) {
	r := newChamberRig(t)
	assert.Equal(t, DoorAirMatched, doorAirOf(t, r, doorIn))
	assert.Equal(t, DoorAirMatched, doorAirOf(t, r, doorOut))

	r.set(t, r.roomB, 0)
	r.step(100)
	assert.Equal(t, DoorAirDiffers, doorAirOf(t, r, doorOut))
	assert.Equal(t, DoorAirMatched, doorAirOf(t, r, doorIn))

	require.True(t, Interact(r.ctx, r.player, Interactable{Kind: InteractableDoorway, Edge: doorOut}, ActionDepressurizeDoor))
	r.step(500)
	assert.Equal(t, DoorAirCycling, doorAirOf(t, r, doorOut))
	assert.Equal(t, DoorAirCycling, doorAirOf(t, r, doorIn), "the chamber is what is being brought to a pressure")

	r.step(6000)
	assert.Equal(t, DoorAirMatched, doorAirOf(t, r, doorOut))
	assert.Equal(t, DoorAirDiffers, doorAirOf(t, r, doorIn))

	_, ok := r.ctx.AirLockDoorAir(maps.EdgeRef{Row: 1, Col: 1, Edge: maps.EastEdge})
	assert.False(t, ok, "a door of no air lock has no air to say")
}

func TestADoorOfAnEmptyingRoomIsNotSteady(t *testing.T) {
	r := newChamberRig(t)
	require.True(t, Breach(r.ctx, 0, 7, maps.SouthEdge))
	r.step(160)

	assert.Equal(t, DoorAirUnsteady, doorAirOf(t, r, doorOut))
}
