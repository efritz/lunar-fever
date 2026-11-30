package navmesh

import (
	"cmp"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

type Room struct {
	Bounds []Bound
}

func newRoom(bounds []Bound) Room {
	return Room{
		Bounds: bounds,
	}
}

// partitionRooms takes a tile map and returns a rooms and lists of edges representing
// the bounds of walls and doors. Each room's bounds are triangulated.
func partitionRooms(tileMap *maps.TileMap) (_ []Room, walls []Edge, doors []Edge) {
	// First, we'll traverse the tile map to find connected components. Each group of
	// mutually navigable floor tiles will be given a unique integer ID in the following
	// two-dimensional board.

	board := make([][]int, tileMap.Height())
	for i := range board {
		board[i] = make([]int, tileMap.Width())
	}

	id := 1
	for col := 0; col < tileMap.Width(); col++ {
		for row := 0; row < tileMap.Height(); row++ {
			if traverse(tileMap, board, point{row: row, col: col}, id) {
				id++
			}
		}
	}

	// Tiles underneath a fixture are enclosed by fixture walls, so they form connected
	// components of their own. Nothing can stand on them, so they are left out of the mesh.
	fixtureTiles := map[point]struct{}{}

	for col := 0; col < tileMap.Width(); col++ {
		for row := 0; row < tileMap.Height(); row++ {
			if fixture, ok := tileMap.GetFixture(row, col); ok {
				for dr := 0; dr < fixture.TileHeight; dr++ {
					for dc := 0; dc < fixture.TileWidth; dc++ {
						fixtureTiles[point{row: row + dr, col: col + dc}] = struct{}{}
					}
				}
			}
		}
	}

	// Next, we'll convert each of these connected components into a list of bounds.
	// This creates one bound per tile, which we'll transform in the next steps.

	boundsByID := map[int][]Bound{}
	for row, cols := range board {
		for col, id := range cols {
			if id == 0 {
				continue
			}
			if _, ok := fixtureTiles[point{row: row, col: col}]; ok {
				continue
			}

			boundsByID[id] = append(boundsByID[id], newBound(
				math.Vector{float32(col * constants.TileSize), float32(row * constants.TileSize)},
				math.Vector{float32(col+1) * constants.TileSize, float32(row * constants.TileSize)},
				math.Vector{float32(col+1) * constants.TileSize, float32(row+1) * constants.TileSize},
				math.Vector{float32(col * constants.TileSize), float32(row+1) * constants.TileSize},
			))

			// vec := func(col, row int) math.Vector {
			// 	return math.Vector{
			// 		X: float32(col),
			// 		Y: float32(row),
			// 	}
			// }

			// ul := newBound(vec(col*64+0*32, row*64+0*32), vec(col*64+1*32, row*64+0*32), vec(col*64+1*32, row*64+1*32), vec(col*64+0*32, row*64+1*32))
			// ur := newBound(vec(col*64+1*32, row*64+0*32), vec(col*64+2*32, row*64+0*32), vec(col*64+2*32, row*64+1*32), vec(col*64+1*32, row*64+1*32))
			// ll := newBound(vec(col*64+0*32, row*64+1*32), vec(col*64+1*32, row*64+1*32), vec(col*64+1*32, row*64+2*32), vec(col*64+0*32, row*64+2*32))
			// lr := newBound(vec(col*64+1*32, row*64+1*32), vec(col*64+2*32, row*64+1*32), vec(col*64+2*32, row*64+2*32), vec(col*64+1*32, row*64+2*32))

			// if tileMap.GetBit(row, col, maps.DoorNBit) || tileMap.GetBit(row, col, DoorWBit) ||
			// 	(!tileMap.GetBit(row, col, maps.InteriorWallNBit) && !tileMap.GetBit(row, col, maps.InteriorWallWBit) &&
			// 		!tileMap.GetBit(row, col-1, maps.InteriorWallNBit) && !tileMap.GetBit(row-1, col, maps.InteriorWallWBit)) {
			// 	boundsByID[id] = append(boundsByID[id], ul)
			// }

			// if tileMap.GetBit(row, col, maps.DoorNBit) || tileMap.GetBit(row, col, maps.DoorEBit) ||
			// 	(!tileMap.GetBit(row, col, maps.InteriorWallNBit) && !tileMap.GetBit(row, col, maps.InteriorWallEBit) &&
			// 		!tileMap.GetBit(row, col+1, maps.InteriorWallNBit) && !tileMap.GetBit(row-1, col, maps.InteriorWallEBit)) {
			// 	boundsByID[id] = append(boundsByID[id], ur)
			// }

			// if tileMap.GetBit(row, col, DoorSBit) || tileMap.GetBit(row, col, DoorWBit) ||
			// 	(!tileMap.GetBit(row, col, maps.InteriorWallSBit) && !tileMap.GetBit(row, col, maps.InteriorWallWBit) &&
			// 		!tileMap.GetBit(row, col-1, maps.InteriorWallSBit) && !tileMap.GetBit(row+1, col, maps.InteriorWallWBit)) {
			// 	boundsByID[id] = append(boundsByID[id], ll)
			// }

			// if tileMap.GetBit(row, col, DoorSBit) || tileMap.GetBit(row, col, maps.DoorEBit) ||
			// 	(!tileMap.GetBit(row, col, maps.InteriorWallSBit) && !tileMap.GetBit(row, col, maps.InteriorWallEBit) &&
			// 		!tileMap.GetBit(row, col+1, maps.InteriorWallSBit) && !tileMap.GetBit(row+1, col, maps.InteriorWallEBit)) {
			// 	boundsByID[id] = append(boundsByID[id], lr)
			// }
		}
	}

	walls, doors = extractWallsAndDoors(tileMap)
	obstacles := append(append([]Edge(nil), walls...), doors...)
	runs := wallRuns(walls)

	// Build the rooms in the order their tiles were found so that the mesh comes out the same
	// way every time. A component made up only of tiles underneath a fixture has no bounds.
	var rooms []Room
	for componentID := 1; componentID < id; componentID++ {
		bounds := boundsByID[componentID]
		if len(bounds) == 0 {
			continue
		}

		// Transform the tiles of each connected component into the bounds of a room by:
		//
		// (1) Merging the set of single-tile bounds into more complex polygons (being cautious of holes).
		// (2) Simplifying the vertex list of the merged polygons by removing collinear points.
		// (3) Adding back vertices that denote the extent of overlap with doors and other bounds (to help with triangulation).
		// (4) Triangulating the resulting polygons.

		rooms = append(rooms, newRoom(
			triangulate(
				splitBoundsAtIntersections(
					subtract(
						simplifyBounds(
							mergeBounds(
								bounds,
								obstacles,
							),
						),
						runs,
						doors,
						nil,
					),
					doors,
				),
			),
		))
	}

	return rooms, walls, doors
}

func extractWallsAndDoors(tileMap *maps.TileMap) (walls []Edge, doors []Edge) {
	for col := 0; col < tileMap.Width(); col++ {
		for row := 0; row < tileMap.Height(); row++ {
			if tileMap.GetBit(row, col, maps.InteriorWallNBit) || tileMap.GetBit(row, col, maps.FixtureWallNBit) {
				walls = append(walls, newEdge(vec(col, row), vec(col+1, row)))
			}
			if tileMap.GetBit(row, col, maps.InteriorWallEBit) || tileMap.GetBit(row, col, maps.FixtureWallEBit) {
				walls = append(walls, newEdge(vec(col+1, row), vec(col+1, row+1)))
			}
			if tileMap.GetBit(row, col, maps.InteriorWallSBit) || tileMap.GetBit(row, col, maps.FixtureWallSBit) {
				walls = append(walls, newEdge(vec(col, row+1), vec(col+1, row+1)))
			}
			if tileMap.GetBit(row, col, maps.InteriorWallWBit) || tileMap.GetBit(row, col, maps.FixtureWallWBit) {
				walls = append(walls, newEdge(vec(col, row), vec(col, row+1)))
			}

			if tileMap.GetBit(row, col, maps.DoorNBit) {
				doors = append(doors, newEdge(vec(col, row), vec(col+1, row)))
			}
			if tileMap.GetBit(row, col, maps.DoorEBit) {
				doors = append(doors, newEdge(vec(col+1, row), vec(col+1, row+1)))
			}
		}
	}

	return walls, mergeAdjoiningEdges(doors)
}

// mergeAdjoiningEdges joins edges that continue one another in a straight line into a single
// edge. Doors placed side by side form one wide doorway, which should be crossed through its
// middle rather than through the middle of either half.
func mergeAdjoiningEdges(edges []Edge) []Edge {
outer:
	for {
		for i, a := range edges {
			for j, b := range edges {
				if i != j && a.To.Equal(b.From) && isAxisAlignedColinearLine(a.From, a.To, b.To) {
					edges[i] = newEdge(a.From, b.To)
					edges = append(edges[:j], edges[j+1:]...)
					continue outer
				}
			}
		}

		return edges
	}
}

// wallRuns returns the straight runs that the given walls make up: walls that overlap or
// continue one another along a line become one edge. A wall between two floor tiles is
// recorded on both and so is given twice, and a straight wall is given tile by tile.
//
// The runs are for taking the walls out of the floor, where each obstacle costs a pass over
// the polygons of every room. They cover exactly what the walls cover once both are
// inflated. A wall is inflated past an end unless a door starts there, and an end in the
// middle of a run is covered by the wall that carries on from it either way.
//
// Taking out the same area in fewer and larger pieces leaves the same polygons. Tiles are
// not merged across a wall, so every wall lies along the rim of the polygons it touches
// and a run is cut from their rims as its walls would be, never from the middle of one,
// where the cut would depend on what was cut out (diff). Nor does a cut divide a polygon:
// the inset leaves a strip through every open tile edge. So each polygon ends up as
// polygol lists the floor that is left of it, whatever the pieces were.
func wallRuns(walls []Edge) []Edge {
	// Along a line is the coordinate that changes from one end of a wall to the other, and
	// across is the one that says which line it lies on.
	horizontal := func(e Edge) bool { return e.From.Y == e.To.Y }
	along := func(e Edge, v math.Vector) float32 {
		if horizontal(e) {
			return v.X
		}
		return v.Y
	}
	across := func(e Edge) float32 {
		if horizontal(e) {
			return e.From.Y
		}
		return e.From.X
	}

	// Put the walls of each line side by side, in order along it
	sorted := slices.Clone(walls)
	slices.SortFunc(sorted, func(a, b Edge) int {
		if ha, hb := horizontal(a), horizontal(b); ha != hb {
			if ha {
				return -1
			}
			return 1
		}

		return cmp.Or(
			cmp.Compare(across(a), across(b)),
			cmp.Compare(along(a, a.From), along(b, b.From)),
			cmp.Compare(along(a, a.To), along(b, b.To)),
		)
	})

	var runs []Edge
	for _, wall := range sorted {
		if n := len(runs); n > 0 {
			run := &runs[n-1]

			if horizontal(*run) == horizontal(wall) && across(*run) == across(wall) && along(wall, wall.From) <= along(*run, run.To) {
				if along(wall, wall.To) > along(*run, run.To) {
					run.To = wall.To
				}

				continue
			}
		}

		runs = append(runs, wall)
	}

	return runs
}

func vec(col, row int) math.Vector {
	return math.Vector{
		X: float32(col) * constants.TileSize,
		Y: float32(row) * constants.TileSize,
	}
}
