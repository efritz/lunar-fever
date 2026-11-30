// Package savedmap reads and writes the one map the editor saves and the game plays. It is
// the only place that knows where that file is, and the only rule for what a file that
// cannot be read means.
package savedmap

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/efritz/lunar-fever/internal/game/maps"
)

// Path is the file the map is saved to, in the directory the game is run from.
const Path = "map.dat"

// Read returns the saved map. found is false, with no error, only when no map has been
// saved. A file that is there and cannot be opened or decoded is an error that names it:
// the caller must stop, not carry on with another map, since a save would then replace
// whatever the file holds.
func Read() (tileMap *maps.TileMap, found bool, err error) {
	f, err := os.Open(Path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}

		return nil, false, fmt.Errorf("read saved map: %w", err)
	}
	defer f.Close()

	tileMap, err = maps.ReadTileMap(f)
	if err != nil {
		return nil, false, fmt.Errorf("read saved map %s: %w", Path, err)
	}

	return tileMap, true, nil
}

// Write saves the map in place of the one saved before.
func Write(tileMap *maps.TileMap) error {
	f, err := os.OpenFile(Path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := maps.WriteTileMap(tileMap, f); err != nil {
		return err
	}

	return nil
}
