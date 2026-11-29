package maps

import "github.com/efritz/lunar-fever/internal/common/math"

// The sizes below are shared by the navigation mesh, the physical bodies made for the map
// and the things that walk on it. The mesh is inset from walls by an amount worked out from
// them, so a body built with a literal of its own would quietly stop fitting the mesh.
const (
	// TileSize is the width and height of a tile in world units.
	TileSize = 64

	// AgentApothem is the distance from the center of a scientist's collider, which is an
	// octagon, to the middle of each of its sides.
	AgentApothem = 24

	// AgentRadius is the furthest a scientist's collider reaches from its center. The
	// vertices of the octagon sit AgentApothem / cos(π/8), just under 26 units, out. It is
	// rounded up to a whole number because the mesh is built on a grid of half units.
	AgentRadius = float32(26)

	// WallHalfThickness is half the thickness of the physical body of a wall or door.
	WallHalfThickness = 2

	// WallInset is how far the middle of a wall's body sits from the tile edge the wall is
	// on, toward the inside of the tile that owns it.
	WallInset = 1
)

// TileCenter returns the world position of the center of a tile.
func TileCenter(row, col int) math.Vector {
	return math.Vector{X: float32(col*TileSize + TileSize/2), Y: float32(row*TileSize + TileSize/2)}
}
