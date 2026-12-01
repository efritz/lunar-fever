// Package savedmap reads and writes the one map the editor saves and the game plays. It is
// the only place that knows where that file is, and the only rule for what a file that
// cannot be read means.
package savedmap

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/efritz/lunar-fever/internal/game/maps"
)

// Path is the file the map is saved to, in the directory the game is run from.
const Path = "map.dat"

// Read returns the saved map and the items placed on it. found is false, with no error, only when no map has been
// saved. A file that is there and cannot be opened or decoded is an error that names it:
// the caller must stop, not carry on with another map, since a save would then replace
// whatever the file holds.
func Read() (tileMap *maps.TileMap, items *maps.Items, found bool, err error) {
	f, err := os.Open(Path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil, false, nil
		}

		return nil, nil, false, fmt.Errorf("read saved map: %w", err)
	}
	defer f.Close()

	tileMap, items, err = maps.ReadMap(f)
	if err != nil {
		return nil, nil, false, fmt.Errorf("read saved map %s: %w", Path, err)
	}

	return tileMap, items, true, nil
}

// tempPath is the file a save is written to before it takes the place of the map. It is
// beside the map so that the rename stays on one file system, which is what lets it replace
// the map in one step.
const tempPath = Path + ".tmp"

// Write saves the map and the items placed on it in place of the one saved before. A save
// that fails leaves the map that was there as it was.
func Write(tileMap *maps.TileMap, items *maps.Items) error {
	return write(func(w io.Writer) error {
		return maps.WriteMap(tileMap, items, w)
	})
}

// write saves what encode writes. The file is written whole beside the map and then renamed
// over it, as writing to the map itself would empty it before anything was known to be
// written.
func write(encode func(w io.Writer) error) (err error) {
	f, err := os.OpenFile(tempPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("write saved map: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tempPath)
		}
	}()

	if err := encode(f); err != nil {
		_ = f.Close()
		return fmt.Errorf("write saved map: %w", err)
	}

	// What was written reaches the disk before the rename does, so that a crash between the
	// two cannot leave the map's name on a file with nothing in it.
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("write saved map: %w", err)
	}

	// The file is closed before it is renamed, which Windows requires.
	if err := f.Close(); err != nil {
		return fmt.Errorf("write saved map: %w", err)
	}

	if err := os.Rename(tempPath, Path); err != nil {
		return fmt.Errorf("write saved map: %w", err)
	}

	return nil
}
