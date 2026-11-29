package navmesh

import "github.com/efritz/lunar-fever/internal/gameplay/maps"

type point struct {
	row int
	col int
}

// traverse assigns the given identifier into the given two-dimensional boolean array representing
// the connected floor tiles reachable from the given starting point. The board is shared across
// all traversals so that the entire tile map can be efficiently processed into connected components.
// If the starting point is not a floor tile or has already been visited, a false-valued flag is
// returned.
func traverse(tileMap *maps.TileMap, board [][]int, p point, id int) bool {
	// Skip the traversal entirely if the source tile is not a floor tile or has been visited
	if !tileMap.GetBit(p.row, p.col, maps.FLOOR_BIT) || board[p.row][p.col] != 0 {
		return false
	}

	queue := []point{p}
	board[p.row][p.col] = id

	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]

		// Go on to each neighbor that is floor with nothing standing between the two tiles
		for _, side := range maps.TileSides {
			if !tileMap.CanStep(p.row, p.col, side) {
				continue
			}

			row, col := side.Neighbor(p.row, p.col)
			if board[row][col] == 0 {
				queue = append(queue, point{row: row, col: col})
				board[row][col] = id
			}
		}
	}

	return true
}
