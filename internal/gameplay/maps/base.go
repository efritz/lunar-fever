package maps

type Base struct {
	Rooms           []Room
	NavigationGraph *NavigationGraph
}

func ConstructBase(tileMap *TileMap) *Base {
	rooms, walls, doors := partitionRooms(tileMap)

	// The bounds made along the way take ids from a counter shared by every map built by the
	// process. Number the triangles that are left from one, in the order they were built, so
	// that the same tile map always produces the same mesh. Doorways are numbered after them.
	nextID := 1
	for _, room := range rooms {
		for i := range room.Bounds {
			room.Bounds[i].ID = nextID
			nextID++
		}
	}

	navigationGraph := constructNavigationGraph(rooms, walls, doors, nextID)

	return &Base{
		Rooms:           rooms,
		NavigationGraph: navigationGraph,
	}
}
