package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func TestObjectiveIsInTheTopLeftCornerClearOfTheInventory(t *testing.T) {
	plate, title, progress := objectiveHud()

	assert.Equal(t, healthHudMargin, plate.Min.X)
	assert.Equal(t, healthHudMargin, plate.Min.Y)
	assert.Less(t, plate.Max.X, float32(constants.DisplayWidth))
	assert.Less(t, plate.Max.Y, inventorySlot(0).Min.Y, "above what the player carries")

	for name, line := range map[string]float32{"title": title.Y, "progress": progress.Y} {
		assert.Greater(t, line, plate.Min.Y, "the %s is on the plate", name)
		assert.Less(t, line, plate.Max.Y, "the %s is on the plate", name)
	}

	assert.Less(t, title.Y, progress.Y, "the progress is under what is asked")
	assert.Equal(t, title.X, progress.X)
	assert.Greater(t, title.X, plate.Min.X)
	assert.NotEmpty(t, world.ObjectiveText)
}
