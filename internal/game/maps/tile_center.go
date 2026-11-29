package maps

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
)

// TileCenter returns the world position of the center of a tile.
func TileCenter(row, col int) math.Vector {
	return math.Vector{X: float32(col*constants.TileSize + constants.TileSize/2), Y: float32(row*constants.TileSize + constants.TileSize/2)}
}
