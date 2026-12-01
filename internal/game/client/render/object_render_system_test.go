package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func TestAnArmedChargeBlinksFasterAsItsFuseRunsOut(t *testing.T) {
	// How many times the charge goes from one state to the other over a stretch of its fuse
	changes := func(fromMs, toMs int64) int {
		n := 0
		for fuseMs := fromMs; fuseMs > toMs; fuseMs-- {
			if armedLit(fuseMs) != armedLit(fuseMs-1) {
				n++
			}
		}

		return n
	}

	assert.True(t, armedLit(world.ChargeFuseMs-1), "it is lit as soon as it is armed")
	assert.Equal(t, 4, changes(world.ChargeFuseMs-1, world.ChargeFuseMs-1001), "twice in its first second")
	assert.Equal(t, 16, changes(armedLastMs, 0), "and eight times in its last")
}

func TestOnlyAnArmedChargeIsLit(t *testing.T) {
	plain := objectColor(world.ObjectCharge)

	assert.Equal(t, plain, objectFill(&world.ObjectComponent{Kind: world.ObjectCharge}))
	assert.Equal(t, plain, objectFill(&world.ObjectComponent{Kind: world.ObjectCharge, FuseMs: world.ChargeFuseMs - 1}), "a fuse means nothing until it is armed")
	assert.Equal(t, armedColor, objectFill(&world.ObjectComponent{Kind: world.ObjectCharge, Armed: true, FuseMs: world.ChargeFuseMs - 1}))
	assert.Equal(t, plain, objectFill(&world.ObjectComponent{Kind: world.ObjectCharge, Armed: true, FuseMs: world.ChargeFuseMs - armedBlinkMs/2 - 1}), "between blinks")
}
