package maps

// NewTestMap constructs a small base exercising the awkward cases for npc movement:
//
//	Room A (rows 1-5, cols 1-5) with a wall stub, joined by a door to
//	Room B (rows 1-5, cols 6-10). A straight one-tile corridor leads from a door in
//	Room B down to Room C (rows 9-12, cols 3-10), and a one-tile corridor with a bend
//	leads from a door in Room A down to Room C. Room C has a wall stub of its own.
//	A sealed closet (rows 11-12, col 1) is disconnected from the rest of the base.
func NewTestMap() *TileMap {
	m := NewTileMap(12, 14)

	floor := func(row1, col1, row2, col2 int) {
		for row := row1; row <= row2; row++ {
			for col := col1; col <= col2; col++ {
				m.AddFloor(row, col)
			}
		}
	}

	floor(1, 1, 5, 10)  // rooms A and B
	floor(9, 3, 12, 10) // room C
	floor(6, 8, 8, 8)   // straight corridor from B to C
	floor(6, 2, 8, 2)   // corridor from A ...
	floor(8, 3, 8, 3)   // ... bending into C
	floor(11, 1, 12, 1) // sealed closet, unreachable from everywhere else

	// Split rooms A and B, joined by a door
	for row := 1; row <= 5; row++ {
		m.SetEdge(row, 5, EastEdge, EdgeWall)
	}
	m.SetEdge(3, 5, EastEdge, EdgeDoor)

	// Doors from rooms A and B into their corridors
	for _, col := range []int{2, 8} {
		m.SetEdge(5, col, SouthEdge, EdgeDoor)
	}

	// Wall stubs to walk around
	for col := 1; col <= 3; col++ {
		m.SetEdge(2, col, SouthEdge, EdgeWall)
	}
	for row := 9; row <= 10; row++ {
		m.SetEdge(row, 6, EastEdge, EdgeWall)
	}

	return m
}

// AirLockTestChamber is a tile of the chamber of the map NewAirLockTestMap makes.
var AirLockTestChamber = Tile{Row: 2, Col: 4}

// NewAirLockTestMap constructs a map for the tests of air locks, a row of three rooms:
//
//	Room A (rows 1-3, cols 1-3), a door at the east edge of (2, 3), the chamber (row 2,
//	cols 4-5), a door at the east edge of (2, 5), and Room B (rows 1-3, cols 6-8).
//
// The rooms are closed to the outside, and the doors are the only way from one to the next.
func NewAirLockTestMap() *TileMap {
	m := NewTileMap(10, 5)

	for row := 1; row <= 3; row++ {
		for col := 1; col <= 3; col++ {
			m.AddFloor(row, col)
		}
		for col := 6; col <= 8; col++ {
			m.AddFloor(row, col)
		}
	}
	m.AddFloor(2, 4)
	m.AddFloor(2, 5)

	m.SetEdge(2, 3, EastEdge, EdgeDoor)
	m.SetEdge(2, 5, EastEdge, EdgeDoor)

	return m
}
