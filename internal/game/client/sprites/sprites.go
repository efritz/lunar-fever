// Package sprites is what the game draws, found once in the atlas when the game starts. It is
// the one place that knows what a sprite is called, where a sheet is cut, and which frames
// make an animation, so that the systems that draw say where a sprite goes and which, and load
// nothing. A name that is wrong panics when the set is made, and a test makes one from the
// atlas that is generated.
package sprites

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
)

const (
	// tileColumns and tileRows are the cells of the sheet of the base, each a tile across,
	// and fixtureCell the pixels across a cell of the sheet of fixtures.
	tileColumns = 4
	tileRows    = 2
	fixtureCell = 64
)

// Set is every sprite the game draws.
type Set struct {
	Scientist Scientist
	Rover     Rover
	Icons     Icons

	// Door is the thin strip a door is drawn with, the width of a tile and two pixels high.
	Door rendering.Texture

	// Regolith is the three sizes of the ground's speckle, from the smallest, which are
	// tiled over the ground.
	Regolith []rendering.Texture

	// tiles are the cells of the base's sheet by column and row: a floor, a wall, a corner,
	// a door, each with its own cell. A cell with nothing in it is not in the atlas.
	tiles    [tileColumns][tileRows]rendering.Texture
	hasTile  [tileColumns][tileRows]bool
	fixtures rendering.Texture
}

// Scientist is the frames of a scientist, in groups by what it is doing, in order.
type Scientist struct {
	// Head is the head from above, then tipping back until it is face up.
	Head []rendering.Texture

	// Walk has eight frames, of which the third and the seventh are standing poses, Run ten
	// over the same stride, and Interact, Idle, and Death what their names say. Death is a
	// body wide and two long, and the others a body wide.
	Walk, Run, Interact, Idle, Death []rendering.Texture
}

// Rover is the parts of the rover, which are each a texture of their own.
type Rover struct {
	Base, Axle, Tire rendering.Texture
}

// Icons are the pictures on the menus.
type Icons struct {
	Pause, Objectives rendering.Texture
}

// Load finds every sprite of the game in an atlas. It panics on one that is not there.
func Load(atlas *rendering.Atlas) *Set {
	s := &Set{
		Scientist: Scientist{
			Head:     atlas.Group("scientist/head"),
			Walk:     atlas.Group("scientist/walk"),
			Run:      atlas.Group("scientist/run"),
			Interact: atlas.Group("scientist/interact"),
			Idle:     atlas.Group("scientist/idle"),
			Death:    atlas.Group("scientist/death"),
		},
		Rover: Rover{
			Base: atlas.Sprite("rover/base"),
			Axle: atlas.Sprite("rover/axle"),
			Tire: atlas.Sprite("rover/tire"),
		},
		Icons: Icons{
			Pause:      atlas.Sprite("ui/pause"),
			Objectives: atlas.Sprite("ui/objectives"),
		},
		Door: atlas.Sprite("world/door"),
		Regolith: []rendering.Texture{
			atlas.Sprite("world/regolith/small"),
			atlas.Sprite("world/regolith/medium"),
			atlas.Sprite("world/regolith/large"),
		},
		fixtures: atlas.Sprite("world/fixtures"),
	}

	for col := range tileColumns {
		for row := range tileRows {
			if name := fmt.Sprintf("world/tile/%d_%d", col, row); atlas.Has(name) {
				s.tiles[col][row], s.hasTile[col][row] = atlas.Sprite(name), true
			}
		}
	}

	return s
}

// Tile returns the cell of the base's sheet at a column and row, which is how the sheet is
// laid out: it panics on one with nothing in it.
func (s *Set) Tile(col, row int) rendering.Texture {
	if col < 0 || col >= tileColumns || row < 0 || row >= tileRows || !s.hasTile[col][row] {
		panic(fmt.Sprintf("the sheet of the base has no tile at column %d, row %d", col, row))
	}

	return s.tiles[col][row]
}

// Fixture returns the part of the sheet of fixtures that a fixture is drawn with: its
// position on the sheet, which a fixture says in cells (and which of its two numbers goes
// across is as the maps package has it), and its size in tiles.
func (s *Set) Fixture(atlasRow, atlasCol, tileWidth, tileHeight int) rendering.Texture {
	return s.fixtures.Region(
		float32(atlasRow)*fixtureCell,
		float32(atlasCol)*fixtureCell,
		float32(tileWidth)*fixtureCell,
		float32(tileHeight)*fixtureCell,
	)
}
