package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func TestADoorIsDrawnInTheColorOfWhatKeepsItShut(t *testing.T) {
	assert.Equal(t, rendering.White, doorColor(&world.DoorComponent{}))
	assert.Equal(t, refusedDoorColor, doorColor(&world.DoorComponent{Refused: true}))
	assert.Equal(t, lockedDoorColor, doorColor(&world.DoorComponent{Locked: true}))
	assert.Equal(t, lockedDoorColor, doorColor(&world.DoorComponent{Locked: true, Refused: true}), "a lock is shown before a refusal")
	assert.NotEqual(t, lockedDoorColor, refusedDoorColor)
}
