package maps

// WithAestheticBits returns a copy of the given tile map with the bits that exist only to be
// drawn: the exterior faces of walls, their corners, and the ends of interior walls. These are
// derived from the floor and wall bits and are never stored.
func WithAestheticBits(tileMap *TileMap) *TileMap {
	m2 := NewTileMap(tileMap.Width(), tileMap.Height(), tileMap.GridSize())
	for col := 0; col < tileMap.Width(); col++ {
		for row := 0; row < tileMap.Height(); row++ {
			m2.SetBits(row, col, tileMap.GetBits(row, col))
		}
	}

	setExternalWallTiles(m2)
	setCornerTiles(m2)
	return m2
}

func setExternalWallTiles(tileMap *TileMap) {
	for col := 0; col < tileMap.Width(); col++ {
		for row := 0; row < tileMap.Height(); row++ {
			if tileMap.GetBit(row, col, INTERIOR_WALL_N_BIT) && !tileMap.GetBit(row-1, col, FLOOR_BIT) {
				tileMap.SetBit(row-1, col, EXTERIOR_WALL_S_BIT)
			}

			if tileMap.GetBit(row, col, INTERIOR_WALL_S_BIT) && !tileMap.GetBit(row+1, col, FLOOR_BIT) {
				tileMap.SetBit(row+1, col, EXTERIOR_WALL_N_BIT)
			}

			if tileMap.GetBit(row, col, INTERIOR_WALL_E_BIT) && !tileMap.GetBit(row, col+1, FLOOR_BIT) {
				tileMap.SetBit(row, col+1, EXTERIOR_WALL_W_BIT)
			}

			if tileMap.GetBit(row, col, INTERIOR_WALL_W_BIT) && !tileMap.GetBit(row, col-1, FLOOR_BIT) {
				tileMap.SetBit(row, col-1, EXTERIOR_WALL_E_BIT)
			}
		}
	}
}

func setCornerTiles(tileMap *TileMap) {
	for col := 0; col < tileMap.Width(); col++ {
		for row := 0; row < tileMap.Height(); row++ {
			if tileMap.GetBit(row-1, col, EXTERIOR_WALL_S_BIT) && tileMap.GetBit(row, col+1, EXTERIOR_WALL_W_BIT) && !tileMap.GetBit(row, col+1, FLOOR_BIT) {
				tileMap.SetBit(row-1, col+1, EXTERIOR_CORNER_CONCAVE_SW_BIT)
			}

			if tileMap.GetBit(row-1, col, EXTERIOR_WALL_S_BIT) && tileMap.GetBit(row, col-1, EXTERIOR_WALL_E_BIT) && !tileMap.GetBit(row, col-1, FLOOR_BIT) {
				tileMap.SetBit(row-1, col-1, EXTERIOR_CORNER_CONCAVE_SE_BIT)
			}

			if tileMap.GetBit(row+1, col, EXTERIOR_WALL_N_BIT) && tileMap.GetBit(row, col+1, EXTERIOR_WALL_W_BIT) && !tileMap.GetBit(row, col+1, FLOOR_BIT) {
				tileMap.SetBit(row+1, col+1, EXTERIOR_CORNER_CONCAVE_NW_BIT)
			}

			if tileMap.GetBit(row+1, col, EXTERIOR_WALL_N_BIT) && tileMap.GetBit(row, col-1, EXTERIOR_WALL_E_BIT) && !tileMap.GetBit(row, col-1, FLOOR_BIT) {
				tileMap.SetBit(row+1, col-1, EXTERIOR_CORNER_CONCAVE_NE_BIT)
			}

			if tileMap.GetBit(row, col, FLOOR_BIT) && tileMap.GetBit(row-1, col+1, EXTERIOR_WALL_W_BIT) && tileMap.GetBit(row-1, col+1, EXTERIOR_WALL_S_BIT) {
				tileMap.SetBit(row-1, col+1, EXTERIOR_CORNER_CONVEX_SW_BIT)
			}

			if tileMap.GetBit(row, col, FLOOR_BIT) && tileMap.GetBit(row-1, col-1, EXTERIOR_WALL_E_BIT) && tileMap.GetBit(row-1, col-1, EXTERIOR_WALL_S_BIT) {
				tileMap.SetBit(row-1, col-1, EXTERIOR_CORNER_CONVEX_SE_BIT)
			}

			if tileMap.GetBit(row, col, FLOOR_BIT) && tileMap.GetBit(row+1, col+1, EXTERIOR_WALL_W_BIT) && tileMap.GetBit(row+1, col+1, EXTERIOR_WALL_N_BIT) {
				tileMap.SetBit(row+1, col+1, EXTERIOR_CORNER_CONVEX_NW_BIT)
			}

			if tileMap.GetBit(row, col, FLOOR_BIT) && tileMap.GetBit(row+1, col-1, EXTERIOR_WALL_E_BIT) && tileMap.GetBit(row+1, col-1, EXTERIOR_WALL_N_BIT) {
				tileMap.SetBit(row+1, col-1, EXTERIOR_CORNER_CONVEX_NE_BIT)
			}
		}
	}

	for col := 0; col < tileMap.Width(); col++ {
		for row := 0; row < tileMap.Height(); row++ {
			if tileMap.GetBit(row, col, INTERIOR_WALL_N_BIT) && !tileMap.GetBit(row, col+1, INTERIOR_WALL_N_BIT) {
				setTerminus(tileMap, row, col)
			}
			if tileMap.GetBit(row, col, INTERIOR_WALL_N_BIT) && !tileMap.GetBit(row, col-1, INTERIOR_WALL_N_BIT) {
				setTerminus(tileMap, row, col-1)
			}

			if tileMap.GetBit(row, col, INTERIOR_WALL_S_BIT) && !tileMap.GetBit(row, col+1, INTERIOR_WALL_S_BIT) {
				setTerminus(tileMap, row+1, col)
			}
			if tileMap.GetBit(row, col, INTERIOR_WALL_S_BIT) && !tileMap.GetBit(row, col-1, INTERIOR_WALL_S_BIT) {
				setTerminus(tileMap, row+1, col-1)
			}

			if tileMap.GetBit(row, col, INTERIOR_WALL_E_BIT) && !tileMap.GetBit(row+1, col, INTERIOR_WALL_E_BIT) {
				setTerminus(tileMap, row+1, col)
			}
			if tileMap.GetBit(row, col, INTERIOR_WALL_E_BIT) && !tileMap.GetBit(row-1, col, INTERIOR_WALL_E_BIT) {
				setTerminus(tileMap, row, col)
			}

			if tileMap.GetBit(row, col, INTERIOR_WALL_W_BIT) && !tileMap.GetBit(row+1, col, INTERIOR_WALL_W_BIT) {
				setTerminus(tileMap, row+1, col-1)
			}
			if tileMap.GetBit(row, col, INTERIOR_WALL_W_BIT) && !tileMap.GetBit(row-1, col, INTERIOR_WALL_W_BIT) {
				setTerminus(tileMap, row, col-1)
			}
		}
	}
}

func setTerminus(tileMap *TileMap, row, col int) {
	tileMap.SetBit(row, col, TERMINUS_NE_BIT)
	tileMap.SetBit(row, col+1, TERMINUS_NW_BIT)
	tileMap.SetBit(row-1, col, TERMINUS_SE_BIT)
	tileMap.SetBit(row-1, col+1, TERMINUS_SW_BIT)
}
