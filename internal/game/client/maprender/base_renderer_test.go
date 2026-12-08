package maprender

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
)

func TestDecoratedTileMapIsKeptUntilTheMapIsEdited(t *testing.T) {
	tileMap := maps.NewTileMap(5, 5)
	tileMap.SetBit(2, 2, maps.FloorBit)
	tileMap.SetBit(2, 2, maps.InteriorWallNBit)
	r := &BaseRenderer{tileMap: tileMap}

	first := r.decoratedTileMap()
	assert.True(t, first.GetBit(1, 2, maps.ExteriorWallSBit))
	assert.Same(t, first, r.decoratedTileMap(), "nothing was edited")

	// A write that changes nothing leaves the map what it was
	tileMap.SetBit(2, 2, maps.FloorBit)
	assert.Same(t, first, r.decoratedTileMap())

	tileMap.SetBit(2, 2, maps.InteriorWallSBit)
	second := r.decoratedTileMap()
	assert.NotSame(t, first, second)
	assert.True(t, second.GetBit(3, 2, maps.ExteriorWallNBit))
}

// A fixture that is kept at its top left tile and reaches down and to the right still shows when
// only its far part is in view.
func TestFixtureScanReachesBackByTheLargestFixture(t *testing.T) {
	scan := fixtureScan(maps.TileRange{StartRow: 10, EndRow: 20, StartCol: 5, EndCol: 15})
	assert.Equal(t, maps.TileRange{StartRow: 9, EndRow: 20, StartCol: 4, EndCol: 15}, scan, "a fixture of two tiles reaches one back")

	edge := fixtureScan(maps.TileRange{StartRow: 0, EndRow: 4, StartCol: 0, EndCol: 4})
	assert.Equal(t, 0, edge.StartRow, "and not off the map")
	assert.Equal(t, 0, edge.StartCol)
}
