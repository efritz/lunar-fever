// Package settings reads and writes the choices a player makes in the menus that outlive the
// run: settings.json, in the directory os.UserConfigDir gives, under lunar-fever. It is the only
// place that knows where that file is, and the only rule for what a file that cannot be read
// means: every default.
package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// dirName is the directory of the game's settings, in the user's configuration directory.
	dirName = "lunar-fever"

	// fileName is the file the settings are in.
	fileName = "settings.json"
)

// Settings are the choices a player made that the game keeps. The zero value is every default.
type Settings struct {
	// SharePlayStats is whether the player chose to send play stats to the release server. It
	// is off until they turn it on.
	SharePlayStats bool `json:"share_play_stats"`
}

// Store is where the settings are kept: a directory, which holds the file.
type Store struct {
	dir string
}

// Default returns the store in the user's configuration directory. Where there is none, as on a
// machine with no home, it is a store that keeps nothing: it reads every default and fails to
// write.
func Default() Store {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Store{}
	}

	return Store{dir: filepath.Join(dir, dirName)}
}

// At returns a store in a directory, for a test.
func At(dir string) Store {
	return Store{dir: dir}
}

// Path returns the file the store keeps the settings in, and empty for a store that keeps none.
func (s Store) Path() string {
	if s.dir == "" {
		return ""
	}

	return filepath.Join(s.dir, fileName)
}

// Read returns the settings. A file that is missing or cannot be read or decoded is every
// default: a setting the game cannot read is one the player did not make, and every one is off
// until it is made.
func (s Store) Read() Settings {
	var settings Settings
	if s.dir == "" {
		return settings
	}

	content, err := os.ReadFile(s.Path())
	if err != nil {
		return Settings{}
	}

	if err := json.Unmarshal(content, &settings); err != nil {
		return Settings{}
	}

	return settings
}

// Write keeps the settings in place of those kept before. The file is written whole beside
// itself and renamed over it, so a write that fails leaves what was there.
func (s Store) Write(settings Settings) (err error) {
	if s.dir == "" {
		return fmt.Errorf("write settings: there is no configuration directory")
	}

	content, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("write settings: %w", err)
	}

	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}

	temp, err := os.CreateTemp(s.dir, fileName+".*.tmp")
	if err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(temp.Name())
		}
	}()

	if _, err := temp.Write(append(content, '\n')); err != nil {
		_ = temp.Close()
		return fmt.Errorf("write settings: %w", err)
	}

	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return fmt.Errorf("write settings: %w", err)
	}

	if err := temp.Close(); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}

	if err := os.Rename(temp.Name(), s.Path()); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}

	return nil
}
