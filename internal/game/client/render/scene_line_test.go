package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/stretchr/testify/assert"
)

// Each letter is ten wide, and a space too.
func tenEach(text string) float32 { return float32(10 * len(text)) }

func TestWrapTextBreaksAtSpacesWithinTheWidth(t *testing.T) {
	assert.Equal(t, []string{"Med bay.", "Again."}, wrapText("Med bay. Again.", 100, tenEach))
	assert.Equal(t, []string{"Med bay. Again."}, wrapText("Med bay.   Again.", 150, tenEach), "runs of spaces are one")
	assert.Equal(t, []string{"a", "enormously", "b"}, wrapText("a enormously b", 50, tenEach), "a word too wide has a row of its own")
	assert.Equal(t, []string{""}, wrapText("", 50, tenEach), "nothing is one empty row")
}

func TestScenePlateIsCenteredInTheWindow(t *testing.T) {
	plate := scenePlate(200, 2, scenePromptTop)

	assert.InDelta(t, constants.DisplayWidth/2, plate.Center().X, 0.001)
	assert.Equal(t, scenePromptTop, plate.Min.Y)
	assert.Equal(t, scenePromptTop+2*scenePromptLineHeight+2*healthHudPadding, plate.Max.Y)
	assert.Greater(t, plate.Width(), float32(200))
}
