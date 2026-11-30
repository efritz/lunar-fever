package navmesh

import (
	"github.com/efritz/lunar-fever/internal/constants"
)

// The mesh is inset from walls by an amount worked out from the sizes of the bodies in
// internal/constants, so that a body built from the same sizes fits it.
const (
	// wallProtrusion is how far a wall's physical body extends past the tile edge it sits on.
	wallProtrusion = float32(constants.WallInset + constants.WallHalfThickness)

	// obstacleExtents is how far the navigation mesh is kept from the tile edge of every wall,
	// so that an agent whose center is anywhere on the mesh does not touch a wall. A one-tile
	// corridor is TileSize wide, which leaves a navigable strip 4 units wide down its middle.
	obstacleExtents = constants.AgentRadius + wallProtrusion + 1
)
