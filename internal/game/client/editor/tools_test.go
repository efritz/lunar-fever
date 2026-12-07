package editor

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Everything the editor does with a tool comes from its entry in tools, so an entry that is
// missing a part is a tool that half works.
func TestEveryToolIsComplete(t *testing.T) {
	require.NotEmpty(t, tools)
	assert.Positive(t, toolsPerColumn())
	assert.LessOrEqual(t, toolbarX+toolbarWidth(), float32(constants.DisplayWidth)/4, "the toolbar must leave the map to the mouse")
	for i := range tools {
		x, y := buttonPosition(i)
		assert.LessOrEqual(t, y+buttonSize, statusBarY, "the button of tool %d must be above the status bar", i)
		assert.LessOrEqual(t, x+buttonSize, toolbarX+toolbarWidth())
	}

	names := map[string]bool{}
	for _, tool := range tools {
		t.Run(tool.name, func(t *testing.T) {
			assert.NotEmpty(t, tool.name)
			assert.NotEmpty(t, tool.hint)
			assert.False(t, names[tool.name], "two tools share a name")
			names[tool.name] = true

			// A tool adds where there is nothing of its kind. On an empty map that is
			// somewhere for the floor tool and nowhere for the rest, and neither panics.
			m := maps.NewTileMap(4, 4)
			toggle := tool.edits(maps.NewItems())
			assert.NotPanics(t, func() {
				toggle.Add.Affected(m, 1, 1)
				toggle.Remove.Affected(m, 1, 1)
			})

			drawn := 0
			require.NotNil(t, tool.icon)
			tool.icon(func(x, y, w, h float32, color rendering.Color) {
				drawn++
				assert.GreaterOrEqual(t, x, float32(10))
				assert.GreaterOrEqual(t, y, float32(20))
				assert.LessOrEqual(t, x+w, float32(10+24))
				assert.LessOrEqual(t, y+h, float32(20+24))
			}, 10, 20, 24)
			assert.NotZero(t, drawn, "the icon draws within its square")
		})
	}
}

func TestToolTargetsTheNearestEdge(t *testing.T) {
	whole := &tool{}
	east := &tool{edge: on(maps.EastEdge)}
	south := &tool{edge: on(maps.SouthEdge)}

	// A point just inside the left and top of the tile at column 3, row 2
	mx, my := 3*tileSize+4, 2*tileSize+4

	x, y := whole.target(mx, my)
	assert.Equal(t, [2]int{3, 2}, [2]int{x, y}, "the tile under the mouse")

	x, y = east.target(mx, my)
	assert.Equal(t, [2]int{2, 2}, [2]int{x, y}, "the nearest vertical edge is the east edge of the tile to the left")

	x, y = south.target(mx, my)
	assert.Equal(t, [2]int{3, 1}, [2]int{x, y}, "the nearest horizontal edge is the south edge of the tile above")

	// Left of and above the map's origin, tiles count down from minus one
	x, y = whole.target(-1, -1)
	assert.Equal(t, [2]int{-1, -1}, [2]int{x, y})
}

func TestToolHighlightsWhatItActsOn(t *testing.T) {
	x, y, w, h := (&tool{}).highlight(2, 3)
	assert.Equal(t, [4]float32{3 * tileSize, 2 * tileSize, tileSize, tileSize}, [4]float32{x, y, w, h})

	x, y, w, h = (&tool{edge: on(maps.EastEdge)}).highlight(2, 3)
	assert.Equal(t, 4*tileSize, x+w/2, "centered on the east edge")
	assert.Equal(t, [2]float32{2 * tileSize, tileSize}, [2]float32{y, h})

	x, y, w, h = (&tool{edge: on(maps.SouthEdge)}).highlight(2, 3)
	assert.Equal(t, 3*tileSize, y+h/2, "centered on the south edge")
	assert.Equal(t, [2]float32{3 * tileSize, tileSize}, [2]float32{x, w})
}
