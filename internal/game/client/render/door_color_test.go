package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func TestAShutAirLockDoorIsDrawnInTheColorOfItsAir(t *testing.T) {
	colors := map[rendering.Color]world.DoorAir{}
	for _, air := range []world.DoorAir{world.DoorAirMatched, world.DoorAirDiffers, world.DoorAirCycling, world.DoorAirUnsteady} {
		color := airLockDoorColor(operatedDoorColor, air)
		assert.NotEqual(t, operatedDoorColor, color)
		assert.NotEqual(t, refusedDoorColor, color, "amber is for a refusal alone")
		assert.NotContains(t, colors, color, "each state has a color of its own")
		colors[color] = air
	}

	assert.Equal(t, refusedDoorColor, airLockDoorColor(refusedDoorColor, world.DoorAirDiffers), "a refusal is kept")
	assert.Equal(t, lockedDoorColor, airLockDoorColor(lockedDoorColor, world.DoorAirMatched), "a lock is kept")
}

func TestADoorIsDrawnInTheColorOfWhatKeepsItShut(t *testing.T) {
	assert.Equal(t, rendering.White, doorColor(&world.DoorComponent{}))
	assert.Equal(t, refusedDoorColor, doorColor(&world.DoorComponent{Refused: true}))
	assert.Equal(t, lockedDoorColor, doorColor(&world.DoorComponent{Locked: true}))
	assert.Equal(t, lockedDoorColor, doorColor(&world.DoorComponent{Locked: true, Refused: true}), "a lock is shown before a refusal")
	assert.Equal(t, operatedDoorColor, doorColor(&world.DoorComponent{Operated: true}))
	assert.Equal(t, refusedDoorColor, doorColor(&world.DoorComponent{Operated: true, Refused: true}), "a refusal is shown before a switch")
	assert.Equal(t, lockedDoorColor, doorColor(&world.DoorComponent{Operated: true, Locked: true}))
	assert.NotEqual(t, lockedDoorColor, refusedDoorColor)
	assert.NotEqual(t, operatedDoorColor, rendering.White)
	assert.NotEqual(t, operatedDoorColor, refusedDoorColor)
}

func TestADoorOfARoverDoorIsDrawnInTheColorOfItsState(t *testing.T) {
	operated := &world.DoorComponent{Operated: true}

	assert.Equal(t, operatedDoorColor, roverDoorColor(operated, world.RoverDoorShut))
	assert.Equal(t, roverDoorOpeningColor, roverDoorColor(operated, world.RoverDoorOpening))
	assert.NotEqual(t, roverDoorOpeningColor, operatedDoorColor)
	assert.Equal(t, lockedDoorColor, roverDoorColor(&world.DoorComponent{Operated: true, Locked: true}, world.RoverDoorOpening), "a lock is shown first")
	assert.Equal(t, rendering.White, roverDoorColor(&world.DoorComponent{}, world.RoverDoorDestroyed), "what is left of a destroyed one is a door like any other")
}
