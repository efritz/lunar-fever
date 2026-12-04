package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

const (
	// defaultMaxSize is the side of the largest atlas image a pack is made into unless its
	// pack.json says otherwise. A larger pack goes on to a second image.
	defaultMaxSize = 2048

	// defaultMargin is how many pixels of its own edge each sprite is surrounded by, so that
	// a neighbor does not show where a sprite is drawn off the pixel grid or scaled.
	defaultMargin = 2
)

// Spec is a pack.json: what is in a pack, and where its pixels come from. Every file is
// named relative to the directory of the pack.json.
type Spec struct {
	// MaxSize is the side of the largest image, in pixels, and Margin the pixels of edge kept
	// around each sprite. Zero means the defaults, and a Margin of -1 means none.
	MaxSize int `json:"maxSize"`
	Margin  int `json:"margin"`

	// Sprites are named rectangles of a file, or the whole of it.
	Sprites []SpriteSpec `json:"sprites"`

	// Grids are sheets cut into cells.
	Grids []GridSpec `json:"grids"`

	// Frames are groups of numbered files, which are the frames of an animation.
	Frames []FrameSpec `json:"frames"`

	// Reserve is space left empty for the game to fill itself, such as the glyphs of a font.
	Reserve []ReserveSpec `json:"reserve"`
}

// SpriteSpec is one sprite: the part of a file at Rect (x, y, width, height), or the whole
// of it if there is none.
type SpriteSpec struct {
	Name string `json:"name"`
	File string `json:"file"`
	Rect *Rect  `json:"rect"`
}

// GridSpec is a sheet cut into cells of Cell (width, height) from the top left, left to
// right and then down. Each cell is a sprite whose name is Name given its column and row (as
// `fmt.Sprintf(Name, column, row)`). A cell with nothing in it is left out unless KeepEmpty.
type GridSpec struct {
	Name      string `json:"name"`
	File      string `json:"file"`
	Cell      [2]int `json:"cell"`
	KeepEmpty bool   `json:"keepEmpty"`
}

// FrameSpec is the files File given 1 to Count (as `fmt.Sprintf(File, n)`). Each is the
// sprite Group + "/" + n, and the group is all of them in order. Rect cuts the same part from
// each, as a SpriteSpec does.
type FrameSpec struct {
	Group string `json:"group"`
	File  string `json:"file"`
	Count int    `json:"count"`
	Rect  *Rect  `json:"rect"`
}

// ReserveSpec is a sprite of no pixels, W by H, that the game writes into.
type ReserveSpec struct {
	Name string `json:"name"`
	W    int    `json:"w"`
	H    int    `json:"h"`
}

// Rect is x, y, width, and height.
type Rect [4]int

// readSpec reads a pack.json.
func readSpec(path string) (Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Spec{}, err
	}

	var spec Spec
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&spec); err != nil {
		return Spec{}, fmt.Errorf("%s: %w", path, err)
	}

	return spec, nil
}
