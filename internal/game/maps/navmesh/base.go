package navmesh

import "github.com/efritz/lunar-fever/internal/game/maps"

// Base is the navigation mesh of a tile map: its rooms, each a set of triangles a body can
// stand in, and the graph that says which triangles and doorways are next to which.
type Base struct {
	Rooms           []Room
	NavigationGraph *NavigationGraph

	// cut is true if the map had a wall or a door on it to be taken out of the floor of
	// its rooms, which is what lets a base built after this one keep them (partitionRooms).
	cut bool
}

// Construct builds the rooms and the navigation graph of a tile map.
func Construct(tileMap *maps.TileMap) *Base {
	return construct(tileMap, nil, nil)
}

// Rebuild returns the base of a tile map that this is the base of but for one edge: a wall
// or a door has been taken from the edge, or put on it, since this base was built. It is
// the base that Construct builds from the map, to the last number, and costs what the
// rooms beside the edge cost and not what the whole map does: every other room keeps the
// triangles it has. This base is left as it was.
func (b *Base) Rebuild(tileMap *maps.TileMap, edge maps.EdgeRef) *Base {
	return construct(tileMap, b, touchedBy(edge))
}

// touchedBy returns what says whether a tile is one of those that a change to what stands
// on an edge can reach: the two tiles the edge is between, and the two at each end of it.
//
// The triangles of a room are what is left of its tiles once every wall and door has been
// taken out of them, each made wider by obstacleExtents, which is less than half a tile.
// A wall is taken out past its ends unless a door starts there, and walls in a line are
// taken out as one, so what changes with an edge is the strip along it and the corners
// at its two ends, and no more: a wall that carried on past the edge now ends at it, and
// a door that it stood beside is a doorway of another width. All of that lies in the six
// tiles that touch the edge. A room with none of them has the tiles it had, as no way
// between two tiles has changed but the one across the edge, and so the triangles it had.
func touchedBy(edge maps.EdgeRef) func(tile maps.Tile) bool {
	nRow, nCol := edge.Edge.Neighbor(edge.Row, edge.Col)

	// The tiles at the ends of the edge lie a row above and below a vertical edge, and a
	// column either side of a horizontal one
	reachRows, reachCols := 1, 0
	if edge.Edge == maps.SouthEdge {
		reachRows, reachCols = 0, 1
	}

	return func(tile maps.Tile) bool {
		return edge.Row-reachRows <= tile.Row && tile.Row <= nRow+reachRows &&
			edge.Col-reachCols <= tile.Col && tile.Col <= nCol+reachCols
	}
}

// construct builds the rooms and the navigation graph of a tile map, keeping the rooms of
// a base built before that the change since cannot have reached (partitionRooms).
func construct(tileMap *maps.TileMap, prior *Base, touched func(tile maps.Tile) bool) *Base {
	rooms, walls, doors, cut := partitionRooms(tileMap, prior, touched)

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
		cut:             cut,
	}
}
