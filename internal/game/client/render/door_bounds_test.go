package render

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
)

// An air lock door is drawn thicker than its bodies, across the edge it stands on and not across
// either body, so that both bodies of the door draw the one strip.
func TestAnAirLockDoorIsDrawnThickerAcrossItsEdge(t *testing.T) {
	// The two bodies of the door on the south edge of the tile at row 2 and column 3, whose line
	// is y = 192: one reaches from 189 to 193, the other from 191 to 195
	south := maps.EdgeRef{Row: 2, Col: 3, Edge: maps.SouthEdge}
	for _, body := range []math.Rect{
		{Min: math.Vector{X: 192, Y: 189}, Max: math.Vector{X: 256, Y: 193}},
		{Min: math.Vector{X: 192, Y: 191}, Max: math.Vector{X: 256, Y: 195}},
	} {
		assert.Equal(t, math.Rect{Min: math.Vector{X: 192, Y: 187}, Max: math.Vector{X: 256, Y: 197}}, airLockDoorBounds(body, south))
	}

	// And on an east edge, whose line is x = 256
	east := maps.EdgeRef{Row: 2, Col: 3, Edge: maps.EastEdge}
	body := math.Rect{Min: math.Vector{X: 253, Y: 128}, Max: math.Vector{X: 257, Y: 192}}
	assert.Equal(t, math.Rect{Min: math.Vector{X: 251, Y: 128}, Max: math.Vector{X: 261, Y: 192}}, airLockDoorBounds(body, east))
}
