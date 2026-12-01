package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestControlsLegendIsUnderTheObjectiveClearOfTheInventory(t *testing.T) {
	lines := controls()
	require.NotEmpty(t, lines)

	objective, _, _ := objectiveHud()
	plate := controlsHud(len(lines))

	assert.Equal(t, objective.Min.X, plate.Min.X, "as far from the left as the objective")
	assert.Greater(t, plate.Min.Y, objective.Max.Y, "under the objective")
	assert.Less(t, plate.Max.X, float32(constants.DisplayWidth))
	assert.Less(t, plate.Max.Y, inventorySlot(0).Min.Y, "above what the player carries")

	last := plate.Min.Y
	for i := range lines {
		key, does := controlsHudLineAt(plate, i)

		assert.Greater(t, key.Y, last, "line %d is under the one before", i)
		assert.Less(t, key.Y, plate.Max.Y, "line %d is on the plate", i)
		assert.Equal(t, key.Y, does.Y, "line %d is one line", i)
		assert.Greater(t, key.X, plate.Min.X)
		assert.Greater(t, does.X, key.X)
		assert.Less(t, does.X, plate.Max.X)
		last = key.Y
	}
}

func TestEveryControlOfTheLegendSaysWhatItDoes(t *testing.T) {
	keys := map[string]bool{}
	for _, control := range controls() {
		assert.NotEmpty(t, control.key)
		assert.NotEmpty(t, control.does, control.key)
		assert.False(t, keys[control.key], "%s is there twice", control.key)
		keys[control.key] = true
	}
}
