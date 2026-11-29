package navmesh

import "github.com/efritz/lunar-fever/internal/gameplay/maps"

// Base is the navigation mesh of a tile map: its rooms, each a set of triangles a body can
// stand in, and the graph that says which triangles and doorways are next to which.
type Base struct {
	Rooms           []Room
	NavigationGraph *NavigationGraph
}

// Construct builds the rooms and the navigation graph of a tile map.
func Construct(tileMap *maps.TileMap) *Base {
	rooms, walls, doors := partitionRooms(tileMap)

	// This is the one place a triangle is given an id. Number them from zero, in the order
	// they were built, so that the same tile map always produces the same mesh and the id of
	// a triangle is where its node is in the graph. Doorways are numbered after them.
	nextID := 0
	for _, room := range rooms {
		for i := range room.Bounds {
			room.Bounds[i].ID = nextID
			nextID++
		}
	}

	navigationGraph := constructNavigationGraph(rooms, walls, doors)

	return &Base{
		Rooms:           rooms,
		NavigationGraph: navigationGraph,
	}
}
