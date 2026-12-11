package maps

// TileSide is one of the four sides of a tile: which way its neighbor lies, and the bits
// that say what is on that side, on the tile itself and on the neighbor that faces it. A
// wall or door between two tiles is recorded on both.
//
// This is the one description of how tiles sit beside each other. Edits to a map use it to
// keep both tiles of a side in step, and the navigation mesh uses it to find which tiles
// can be walked between.
type TileSide struct {
	dRow, dCol int

	wall, facingWall               TileBitIndex
	door, facingDoor               TileBitIndex
	fixtureWall, facingFixtureWall TileBitIndex
}

var (
	// NorthSide, SouthSide, WestSide, and EastSide are the four sides of a tile.
	NorthSide = TileSide{-1, 0, InteriorWallNBit, InteriorWallSBit, DoorNBit, DoorSBit, FixtureWallNBit, FixtureWallSBit}
	SouthSide = TileSide{+1, 0, InteriorWallSBit, InteriorWallNBit, DoorSBit, DoorNBit, FixtureWallSBit, FixtureWallNBit}
	WestSide  = TileSide{0, -1, InteriorWallWBit, InteriorWallEBit, DoorWBit, DoorEBit, FixtureWallWBit, FixtureWallEBit}
	EastSide  = TileSide{0, +1, InteriorWallEBit, InteriorWallWBit, DoorEBit, DoorWBit, FixtureWallEBit, FixtureWallWBit}

	// TileSides are the sides of a tile in the order north, south, west, east. Whatever
	// walks a map by them, such as the flood fill that finds its rooms, visits tiles in an
	// order that this fixes.
	TileSides = [...]TileSide{NorthSide, SouthSide, WestSide, EastSide}
)

// Neighbor returns the tile on the far side of this side of the tile at (row, col), which may
// lie off the map.
func (s TileSide) Neighbor(row, col int) (int, int) {
	return row + s.dRow, col + s.dCol
}

// Opposite returns the side of the neighboring tile that faces this one.
func (s TileSide) Opposite() TileSide {
	for i, side := range TileSides {
		if side == s {
			return TileSides[i^1]
		}
	}

	return s
}

// CanStep returns true if a body can walk from the tile at (row, col) to its neighbor on the
// given side: the neighbor is floor, and no wall, door, or wall of a fixture stands between
// the two, as recorded on either tile.
func (m *TileMap) CanStep(row, col int, side TileSide) bool {
	nRow, nCol := side.Neighbor(row, col)
	if !m.GetBit(nRow, nCol, FloorBit) {
		return false
	}

	for _, bit := range []TileBitIndex{side.wall, side.door, side.fixtureWall} {
		if m.GetBit(row, col, bit) {
			return false
		}
	}
	for _, bit := range []TileBitIndex{side.facingWall, side.facingDoor, side.facingFixtureWall} {
		if m.GetBit(nRow, nCol, bit) {
			return false
		}
	}

	return true
}

// HasBarrier returns true if a wall or a door stands on the given side of the tile at
// (row, col), as recorded on either tile. A fixture is not a barrier: it stops a body and
// not the air, so the two tiles are still one room.
func (m *TileMap) HasBarrier(row, col int, side TileSide) bool {
	nRow, nCol := side.Neighbor(row, col)

	return m.GetBit(row, col, side.wall) || m.GetBit(row, col, side.door) ||
		m.GetBit(nRow, nCol, side.facingWall) || m.GetBit(nRow, nCol, side.facingDoor)
}

// HasWall returns true if a wall stands on the given side of the tile at (row, col), as recorded
// on either tile: a wall between two rooms, or the wall of the base where the neighbor is not
// floor. A door is not a wall, and neither is a fixture.
func (m *TileMap) HasWall(row, col int, side TileSide) bool {
	nRow, nCol := side.Neighbor(row, col)

	return m.GetBit(row, col, side.wall) || m.GetBit(nRow, nCol, side.facingWall)
}

// TileEdge is one of the two edges of a tile that a wall or door is addressed by. The other
// two edges belong to the tiles above and to the left.
type TileEdge int

const (
	// SouthEdge is the bottom edge of a tile. A wall on it runs horizontally.
	SouthEdge TileEdge = iota

	// EastEdge is the right edge of a tile. A wall on it runs vertically.
	EastEdge
)

// Side returns the side of a tile that the edge is on.
func (e TileEdge) Side() TileSide {
	if e == EastEdge {
		return EastSide
	}

	return SouthSide
}

// Neighbor returns the tile on the far side of this edge of the tile at (row, col).
func (e TileEdge) Neighbor(row, col int) (int, int) {
	return e.Side().Neighbor(row, col)
}

// EdgeKind is what stands on the edge between two tiles.
type EdgeKind int

const (
	EdgeOpen EdgeKind = iota
	EdgeWall
	EdgeDoor
)

// EdgeIs returns true if the tiles on both sides of an edge are floor and the edge between
// them is of the given kind. An edge with a wall recorded on either side is not open.
func (m *TileMap) EdgeIs(row, col int, edge TileEdge, kind EdgeKind) bool {
	side := edge.Side()
	nRow, nCol := edge.Neighbor(row, col)

	if !m.GetBit(row, col, FloorBit) || !m.GetBit(nRow, nCol, FloorBit) {
		return false
	}

	switch kind {
	case EdgeWall:
		return m.GetBit(row, col, side.wall) && m.GetBit(nRow, nCol, side.facingWall)
	case EdgeDoor:
		return m.GetBit(row, col, side.door) && m.GetBit(nRow, nCol, side.facingDoor)
	default:
		return !m.GetBit(row, col, side.wall) && !m.GetBit(nRow, nCol, side.facingWall)
	}
}

// SetEdge puts a wall or a door on an edge of the tile at (row, col), or opens it. Whatever
// was on the edge before is replaced.
func (m *TileMap) SetEdge(row, col int, edge TileEdge, kind EdgeKind) {
	side := edge.Side()
	nRow, nCol := edge.Neighbor(row, col)

	set := func(bit, facingBit TileBitIndex, on bool) {
		if on {
			m.SetBit(row, col, bit)
			m.SetBit(nRow, nCol, facingBit)
		} else {
			m.ClearBit(row, col, bit)
			m.ClearBit(nRow, nCol, facingBit)
		}
	}

	set(side.wall, side.facingWall, kind == EdgeWall)
	set(side.door, side.facingDoor, kind == EdgeDoor)
}

// AddFloor makes the tile at (row, col) floor. It is walled off from the tiles around it
// that are not floor, and opened to those that are.
func (m *TileMap) AddFloor(row, col int) {
	for _, side := range TileSides {
		if nRow, nCol := side.Neighbor(row, col); m.GetBit(nRow, nCol, FloorBit) {
			m.ClearBit(nRow, nCol, side.facingWall)
		} else {
			m.SetBit(row, col, side.wall)
		}
	}

	m.SetBit(row, col, FloorBit)
}

// RemoveFloor takes the floor away from the tile at (row, col), along with its walls and
// doors. The floor tiles around it are walled off from it.
func (m *TileMap) RemoveFloor(row, col int) {
	for _, side := range TileSides {
		nRow, nCol := side.Neighbor(row, col)
		if m.GetBit(nRow, nCol, FloorBit) {
			m.SetBit(nRow, nCol, side.facingWall)
		}

		m.ClearBit(row, col, side.wall)
		m.ClearBit(row, col, side.door)
		m.ClearBit(nRow, nCol, side.facingDoor)
	}

	m.ClearBit(row, col, FloorBit)
}

// PlaceFixture puts a fixture on the map with its top left corner on the tile at (row, col).
// The navigation mesh treats the sides of a fixture that face floor as walls.
func (m *TileMap) PlaceFixture(row, col int, fixture Fixture) {
	m.SetFixture(row, col, fixture)

	for fixtureRow := row; fixtureRow < row+fixture.TileHeight; fixtureRow++ {
		for fixtureCol := col; fixtureCol < col+fixture.TileWidth; fixtureCol++ {
			for _, side := range TileSides {
				if nRow, nCol := side.Neighbor(fixtureRow, fixtureCol); m.GetBit(nRow, nCol, FloorBit) {
					m.SetBit(nRow, nCol, side.facingFixtureWall)
					m.SetBit(fixtureRow, fixtureCol, side.fixtureWall)
				}
			}
		}
	}
}

// RemoveFixture takes away the fixture whose top left corner is on the tile at (row, col),
// along with the walls it put up. It does nothing if there is no fixture there.
func (m *TileMap) RemoveFixture(row, col int) {
	fixture, _ := m.GetFixture(row, col)
	m.SetFixture(row, col, Fixtures[FixtureNone])

	for fixtureRow := row; fixtureRow < row+fixture.TileHeight; fixtureRow++ {
		for fixtureCol := col; fixtureCol < col+fixture.TileWidth; fixtureCol++ {
			for _, side := range TileSides {
				m.ClearBit(fixtureRow, fixtureCol, side.fixtureWall)
				nRow, nCol := side.Neighbor(fixtureRow, fixtureCol)
				m.ClearBit(nRow, nCol, side.facingFixtureWall)
			}
		}
	}
}

// fixtureExtents is the furthest up or to the left of a tile that a fixture covering the
// tile can have its top left corner.
const fixtureExtents = 8

// FixtureCovering returns the tile that the fixture covering the tile at (row, col) has its
// top left corner on, and false if no fixture covers the tile.
func (m *TileMap) FixtureCovering(row, col int) (Tile, bool) {
	for anchorRow := row - fixtureExtents; anchorRow <= row; anchorRow++ {
		for anchorCol := col - fixtureExtents; anchorCol <= col; anchorCol++ {
			if fixture, ok := m.GetFixture(anchorRow, anchorCol); ok {
				if row < anchorRow+fixture.TileHeight && col < anchorCol+fixture.TileWidth {
					return Tile{anchorRow, anchorCol}, true
				}
			}
		}
	}

	return Tile{}, false
}
