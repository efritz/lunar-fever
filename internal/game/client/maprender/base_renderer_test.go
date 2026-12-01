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
