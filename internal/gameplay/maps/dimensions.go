package maps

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

	// wallProtrusion is how far a wall's physical body extends past the tile edge it sits on.
	wallProtrusion = float32(WallInset + WallHalfThickness)

	// obstacleExtents is how far the navigation mesh is kept from the tile edge of every wall,
	// so that an agent whose center is anywhere on the mesh does not touch a wall. A one-tile
	// corridor is TileSize wide, which leaves a navigable strip 4 units wide down its middle.
	obstacleExtents = AgentRadius + wallProtrusion + 1
)
