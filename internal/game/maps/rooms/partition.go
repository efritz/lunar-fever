// Package rooms divides the floor of a tile map into rooms: the spaces that walls and doors
// close off from each other. It knows nothing of what is in a room. What the game records
// of one (its pressure, who may enter) is kept by the world under the room's id.
package rooms

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// ID names a room of one partition. Ids start at one and are not reused.
type ID int

// Outside is the id of every tile that is not floor: the surface of the moon.
const Outside ID = 0

// Tile is the place of a tile on the map.
type Tile struct {
	Row, Col int
}

// Room is a set of floor tiles that can be reached from each other without passing a wall
// or a door. A corridor is a room, and so is the floor under a fixture, which belongs to the
// room around it.
type Room struct {
	ID ID

	// Tiles is how many tiles the room has, which stands for how much air it holds.
	Tiles int

	// Anchor is the tile of the room nearest its middle. The middle itself may lie outside
	// a room that bends.
	Anchor Tile
}

// Portal is a door between two floor tiles, which is the only way from one room to another.
// Doors side by side are a portal each.
type Portal struct {
	// Row, Col, and Edge say where the door is, as maps.TileMap.SetEdge is told.
	Row, Col int
	Edge     maps.TileEdge

	// A is the room of the tile at (Row, Col), and B the room on the far side of the edge.
	A, B ID
}

// Partition is the rooms of a tile map and the portals between them.
type Partition struct {
	width, height int

	// board holds the room of each tile, row by row.
	board []ID

	// rooms holds the room with id i at index i-1.
	rooms    []Room
	portals  []Portal
	openings []Opening
}

// Opening is a side of a floor tile that faces a tile that is not floor with no wall between
// them: a hole in the hull, through which a room is open to the outside.
type Opening struct {
	Room ID

	// Tile is the floor tile, and Side the side of it that is open.
	Tile Tile
	Side maps.TileSide
}

// Merge says that a room is gone, and which room its tiles are part of now.
type Merge struct {
	From, Into ID
}

// Build finds the rooms of a tile map. They are numbered in the order that a scan down each
// column, from the left, first comes to a tile of them, so the same map always gives the
// same rooms the same ids.
func Build(tileMap *maps.TileMap) *Partition {
	p := &Partition{
		width:  tileMap.Width(),
		height: tileMap.Height(),
		board:  make([]ID, tileMap.Width()*tileMap.Height()),
	}
	p.Update(tileMap)

	return p
}

// Update finds the rooms again after the map has changed, and returns the rooms that are
// gone because a wall or door between them and another room is. A room keeps its id for as
// long as it has a tile, so what is recorded under an id stays with the room: where rooms
// have become one, the room has the lowest of their ids. The map must be the size of the
// one the partition was built from.
func (p *Partition) Update(tileMap *maps.TileMap) []Merge {
	before := p.board
	p.board = make([]ID, len(before))

	// Number the rooms as they are found, and then give each the id it is to be known by.
	// A found room takes the lowest id that any of its tiles had and that no room found
	// before it has taken, which is a room that a new wall has split. One whose tiles had
	// no id that is still free is new.
	var (
		found int
		queue []Tile
		names = []ID{Outside}
		taken = make([]bool, len(p.rooms)+1)
	)

	for col := 0; col < p.width; col++ {
		for row := 0; row < p.height; row++ {
			if !tileMap.GetBit(row, col, maps.FloorBit) || p.board[p.index(row, col)] != Outside {
				continue
			}

			found++
			queue = p.fill(tileMap, queue[:0], Tile{Row: row, Col: col}, ID(found))

			lowest := Outside
			for _, tile := range queue {
				if id := before[p.index(tile.Row, tile.Col)]; id != Outside && !taken[id] && (lowest == Outside || id < lowest) {
					lowest = id
				}
			}

			if lowest == Outside {
				p.rooms = append(p.rooms, Room{})
				lowest = ID(len(p.rooms))
				taken = append(taken, false)
			}

			taken[lowest] = true
			names = append(names, lowest)
		}
	}

	for i, id := range p.board {
		p.board[i] = names[id]
	}

	// A room that no found room took the id of has had all its tiles taken into another.
	var merges []Merge
	reported := make([]bool, len(taken))
	for i, id := range before {
		if id != Outside && !taken[id] && !reported[id] && p.board[i] != Outside {
			reported[id] = true
			merges = append(merges, Merge{From: id, Into: p.board[i]})
		}
	}
	slices.SortFunc(merges, func(a, b Merge) int { return int(a.From - b.From) })

	p.measure()
	p.portals, p.openings = findEdges(tileMap, p)

	return merges
}

// fill gives the id to every tile that can be reached from the start without passing a wall
// or a door. The queue is handed in so that one is shared by every room of a build.
func (p *Partition) fill(tileMap *maps.TileMap, queue []Tile, start Tile, id ID) []Tile {
	queue = append(queue, start)
	p.board[p.index(start.Row, start.Col)] = id

	for head := 0; head < len(queue); head++ {
		tile := queue[head]

		for _, side := range maps.TileSides {
			row, col := side.Neighbor(tile.Row, tile.Col)
			if !tileMap.GetBit(row, col, maps.FloorBit) || tileMap.HasBarrier(tile.Row, tile.Col, side) {
				continue
			}

			if i := p.index(row, col); p.board[i] == Outside {
				p.board[i] = id
				queue = append(queue, Tile{Row: row, Col: col})
			}
		}
	}

	return queue
}

// measure counts the tiles of every room and finds its anchor.
func (p *Partition) measure() {
	rowSums := make([]int, len(p.rooms))
	colSums := make([]int, len(p.rooms))

	for i := range p.rooms {
		p.rooms[i] = Room{ID: ID(i + 1)}
	}

	for row := 0; row < p.height; row++ {
		for col := 0; col < p.width; col++ {
			if id := p.board[p.index(row, col)]; id != Outside {
				p.rooms[id-1].Tiles++
				rowSums[id-1] += row
				colSums[id-1] += col
			}
		}
	}

	// Distances are compared in units of one tile over the size of the room, which keeps
	// them whole numbers. The first of two tiles equally near the middle is kept, so the
	// order of this scan decides between them.
	nearest := make([]int, len(p.rooms))
	for i := range nearest {
		nearest[i] = -1
	}

	for row := 0; row < p.height; row++ {
		for col := 0; col < p.width; col++ {
			id := p.board[p.index(row, col)]
			if id == Outside {
				continue
			}

			room := &p.rooms[id-1]
			dRow := row*room.Tiles - rowSums[id-1]
			dCol := col*room.Tiles - colSums[id-1]

			if distance := dRow*dRow + dCol*dCol; nearest[id-1] < 0 || distance < nearest[id-1] {
				nearest[id-1] = distance
				room.Anchor = Tile{Row: row, Col: col}
			}
		}
	}
}

// findEdges returns the doors between rooms and the openings to the outside, each in the
// order of a scan down each column.
func findEdges(tileMap *maps.TileMap, p *Partition) (portals []Portal, openings []Opening) {
	for col := 0; col < p.width; col++ {
		for row := 0; row < p.height; row++ {
			for _, edge := range []maps.TileEdge{maps.SouthEdge, maps.EastEdge} {
				if !tileMap.EdgeIs(row, col, edge, maps.EdgeDoor) {
					continue
				}

				nRow, nCol := edge.Neighbor(row, col)
				portals = append(portals, Portal{
					Row:  row,
					Col:  col,
					Edge: edge,
					A:    p.At(row, col),
					B:    p.At(nRow, nCol),
				})
			}

			room := p.At(row, col)
			if room == Outside {
				continue
			}

			for _, side := range maps.TileSides {
				nRow, nCol := side.Neighbor(row, col)
				if p.At(nRow, nCol) == Outside && !tileMap.HasBarrier(row, col, side) {
					openings = append(openings, Opening{Room: room, Tile: Tile{Row: row, Col: col}, Side: side})
				}
			}
		}
	}

	return portals, openings
}

func (p *Partition) index(row, col int) int {
	return row*p.width + col
}

// At returns the room of the tile at (row, col), which is Outside for a tile that is not
// floor or not on the map.
func (p *Partition) At(row, col int) ID {
	if row < 0 || row >= p.height || col < 0 || col >= p.width {
		return Outside
	}

	return p.board[p.index(row, col)]
}

// AtPoint returns the room that a point of the world is in.
func (p *Partition) AtPoint(point math.Vector) ID {
	if point.X < 0 || point.Y < 0 {
		return Outside
	}

	return p.At(int(point.Y)/constants.TileSize, int(point.X)/constants.TileSize)
}

// Room returns the room with the given id.
func (p *Partition) Room(id ID) (Room, bool) {
	if id <= Outside || int(id) > len(p.rooms) || p.rooms[id-1].Tiles == 0 {
		return Room{}, false
	}

	return p.rooms[id-1], true
}

// Rooms returns every room in the order of their ids.
func (p *Partition) Rooms() []Room {
	rooms := make([]Room, 0, len(p.rooms))
	for _, room := range p.rooms {
		if room.Tiles > 0 {
			rooms = append(rooms, room)
		}
	}

	return rooms
}

// Portals returns every door between two floor tiles, in the order of a scan down each
// column. The slice is the partition's own and is not to be changed.
func (p *Partition) Portals() []Portal {
	return p.portals
}

// Openings returns every hole in the hull, in the order of a scan down each column. The
// slice is the partition's own and is not to be changed.
func (p *Partition) Openings() []Opening {
	return p.openings
}

// Width and Height are the size of the map the partition was built from, in tiles.
func (p *Partition) Width() int  { return p.width }
func (p *Partition) Height() int { return p.height }
