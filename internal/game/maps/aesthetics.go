package maps

// WithAestheticBits returns a copy of the given tile map with the bits that exist only to be
// drawn: the exterior faces of walls, their corners, and the ends of interior walls. These are
// derived from the floor and wall bits and are never stored.
func WithAestheticBits(tileMap *TileMap) *TileMap {
	m2 := NewTileMap(tileMap.Width(), tileMap.Height())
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
			if tileMap.GetBit(row, col, InteriorWallNBit) && !tileMap.GetBit(row-1, col, FloorBit) {
				tileMap.SetBit(row-1, col, ExteriorWallSBit)
			}

			if tileMap.GetBit(row, col, InteriorWallSBit) && !tileMap.GetBit(row+1, col, FloorBit) {
				tileMap.SetBit(row+1, col, ExteriorWallNBit)
			}

			if tileMap.GetBit(row, col, InteriorWallEBit) && !tileMap.GetBit(row, col+1, FloorBit) {
				tileMap.SetBit(row, col+1, ExteriorWallWBit)
			}

			if tileMap.GetBit(row, col, InteriorWallWBit) && !tileMap.GetBit(row, col-1, FloorBit) {
				tileMap.SetBit(row, col-1, ExteriorWallEBit)
			}
		}
	}
}

func setCornerTiles(tileMap *TileMap) {
	for col := 0; col < tileMap.Width(); col++ {
		for row := 0; row < tileMap.Height(); row++ {
			if tileMap.GetBit(row-1, col, ExteriorWallSBit) && tileMap.GetBit(row, col+1, ExteriorWallWBit) && !tileMap.GetBit(row, col+1, FloorBit) {
				tileMap.SetBit(row-1, col+1, ExteriorCornerConcaveSWBit)
			}

			if tileMap.GetBit(row-1, col, ExteriorWallSBit) && tileMap.GetBit(row, col-1, ExteriorWallEBit) && !tileMap.GetBit(row, col-1, FloorBit) {
				tileMap.SetBit(row-1, col-1, ExteriorCornerConcaveSEBit)
			}

			if tileMap.GetBit(row+1, col, ExteriorWallNBit) && tileMap.GetBit(row, col+1, ExteriorWallWBit) && !tileMap.GetBit(row, col+1, FloorBit) {
				tileMap.SetBit(row+1, col+1, ExteriorCornerConcaveNWBit)
			}

			if tileMap.GetBit(row+1, col, ExteriorWallNBit) && tileMap.GetBit(row, col-1, ExteriorWallEBit) && !tileMap.GetBit(row, col-1, FloorBit) {
				tileMap.SetBit(row+1, col-1, ExteriorCornerConcaveNEBit)
			}

			if tileMap.GetBit(row, col, FloorBit) && tileMap.GetBit(row-1, col+1, ExteriorWallWBit) && tileMap.GetBit(row-1, col+1, ExteriorWallSBit) {
				tileMap.SetBit(row-1, col+1, ExteriorCornerConvexSWBit)
			}

			if tileMap.GetBit(row, col, FloorBit) && tileMap.GetBit(row-1, col-1, ExteriorWallEBit) && tileMap.GetBit(row-1, col-1, ExteriorWallSBit) {
				tileMap.SetBit(row-1, col-1, ExteriorCornerConvexSEBit)
			}

			if tileMap.GetBit(row, col, FloorBit) && tileMap.GetBit(row+1, col+1, ExteriorWallWBit) && tileMap.GetBit(row+1, col+1, ExteriorWallNBit) {
				tileMap.SetBit(row+1, col+1, ExteriorCornerConvexNWBit)
			}

			if tileMap.GetBit(row, col, FloorBit) && tileMap.GetBit(row+1, col-1, ExteriorWallEBit) && tileMap.GetBit(row+1, col-1, ExteriorWallNBit) {
				tileMap.SetBit(row+1, col-1, ExteriorCornerConvexNEBit)
			}
		}
	}

	for col := 0; col < tileMap.Width(); col++ {
		for row := 0; row < tileMap.Height(); row++ {
			if tileMap.GetBit(row, col, InteriorWallNBit) && !tileMap.GetBit(row, col+1, InteriorWallNBit) {
				setTerminus(tileMap, row, col)
			}
			if tileMap.GetBit(row, col, InteriorWallNBit) && !tileMap.GetBit(row, col-1, InteriorWallNBit) {
				setTerminus(tileMap, row, col-1)
			}

			if tileMap.GetBit(row, col, InteriorWallSBit) && !tileMap.GetBit(row, col+1, InteriorWallSBit) {
				setTerminus(tileMap, row+1, col)
			}
			if tileMap.GetBit(row, col, InteriorWallSBit) && !tileMap.GetBit(row, col-1, InteriorWallSBit) {
				setTerminus(tileMap, row+1, col-1)
			}

			if tileMap.GetBit(row, col, InteriorWallEBit) && !tileMap.GetBit(row+1, col, InteriorWallEBit) {
				setTerminus(tileMap, row+1, col)
			}
			if tileMap.GetBit(row, col, InteriorWallEBit) && !tileMap.GetBit(row-1, col, InteriorWallEBit) {
				setTerminus(tileMap, row, col)
			}

			if tileMap.GetBit(row, col, InteriorWallWBit) && !tileMap.GetBit(row+1, col, InteriorWallWBit) {
				setTerminus(tileMap, row+1, col-1)
			}
			if tileMap.GetBit(row, col, InteriorWallWBit) && !tileMap.GetBit(row-1, col, InteriorWallWBit) {
				setTerminus(tileMap, row, col-1)
			}
		}
	}
}

func setTerminus(tileMap *TileMap, row, col int) {
	tileMap.SetBit(row, col, TerminusNEBit)
	tileMap.SetBit(row, col+1, TerminusNWBit)
	tileMap.SetBit(row-1, col, TerminusSEBit)
	tileMap.SetBit(row-1, col+1, TerminusSWBit)
}
