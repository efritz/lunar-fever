package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/stretchr/testify/assert"
)

func TestSwitchMarkerIsARingAroundTheBodyClearOfIt(t *testing.T) {
	center := math.Vector{X: 100, Y: 200}

	for _, corner := range switchMarker(center) {
		assert.InDelta(t, switchMarkerRadius, corner.Sub(center).Len(), 0.01)
		assert.Greater(t, corner.Sub(center).Len(), float32(constants.AgentApothem), "the body is inside it")
	}
}
