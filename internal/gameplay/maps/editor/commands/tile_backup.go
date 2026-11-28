package commands

import "github.com/efritz/lunar-fever/internal/gameplay/maps"

// tileBackup records the bits of a block of tiles so that a command can restore them.
type tileBackup map[TileIndex]int64

// backupFixtureTiles records the tiles that placing or removing the given fixture at
// (row, col) can change: the fixture's own tiles and the tiles bordering them.
func backupFixtureTiles(m *maps.TileMap, row, col int, fixture maps.Fixture) tileBackup {
	backup := tileBackup{}
	for r := row - 1; r <= row+fixture.TileHeight; r++ {
		for c := col - 1; c <= col+fixture.TileWidth; c++ {
			if r >= 0 && r < m.Height() && c >= 0 && c < m.Width() {
				backup[TileIndex{r, c}] = m.GetBits(r, c)
			}
		}
	}

	return backup
}

func (b tileBackup) restore(m *maps.TileMap) {
	for tileIndex, bits := range b {
		m.SetBits(tileIndex.Row, tileIndex.Col, bits)
	}
}
