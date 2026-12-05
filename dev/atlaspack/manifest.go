package main

import "encoding/json"

// manifestVersion is the version of the format below. The engine refuses one it does not know.
const manifestVersion = 1

// Manifest says where everything the packs hold is in the images that were made. It is the
// whole of what the game reads besides the images, and the schema of it is in
// docs/explanation/engine.md, under drawing.
type Manifest struct {
	Version int `json:"version"`

	// Atlases are the images, in the order that they were made.
	Atlases []AtlasInfo `json:"atlases"`

	// Sprites are by name. A name is unique across every pack.
	Sprites map[string]SpriteInfo `json:"sprites"`

	// Groups are the names of sprites in order, by the name of the group.
	Groups map[string][]string `json:"groups"`
}

// AtlasInfo is an image: the name of its pack and page, the file it was written to, and its
// size in pixels.
type AtlasInfo struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// SpriteInfo is where a sprite is: the atlas that holds it by name, and its rectangle in
// pixels, which does not include the margin around it.
type SpriteInfo struct {
	Atlas string `json:"atlas"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
	W     int    `json:"w"`
	H     int    `json:"h"`
}

// encode returns the manifest as JSON. Maps are written in the order of their keys, so the
// same manifest is the same bytes.
func (m Manifest) encode() ([]byte, error) {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}

	return append(data, '\n'), nil
}
