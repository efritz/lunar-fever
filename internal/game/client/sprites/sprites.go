// Package sprites is what the game draws, found once in the atlas when the game starts. It is
// the one place that knows what a sprite is called and which frames make an animation, so that
// the systems that draw say where a sprite goes and which, and load nothing. A name that is wrong panics when the set is made, and a test makes one from the
// atlas that is generated.
package sprites

import (
	"fmt"
	"strings"

	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// fixturePrefix is what the names of the sprites of fixtures start with.
const fixturePrefix = "world/fixture/"

// Set is every sprite the game draws.
type Set struct {
	Scientist Scientist
	Rover     Rover
	Icons     Icons

	// Door is the thin strip a door is drawn with, the width of a tile and two pixels high.
	Door rendering.Texture

	// AirLockDoor is the strip an air lock door is drawn with, the width of a tile and eight
	// pixels high: thicker than Door, framed, and striped toward a seam in the middle, so that
	// it is told from an ordinary door at a glance. Its body is no thicker than any door's.
	AirLockDoor rendering.Texture

	// RobotWreck is what is left of a robot vacuum that has been destroyed: its round body broken
	// into three pieces, pushed apart, with a few loose bits, forty pixels across.
	RobotWreck rendering.Texture

	// Regolith is the three sizes of the ground's speckle, from the smallest, which are
	// tiled over the ground.
	Regolith []rendering.Texture

	// Tiles are what the map's floor, walls, and doors are drawn with.
	Tiles Tiles

	// fixtures are the sprites of the fixtures that stand on the map, by name.
	fixtures map[string]rendering.Texture

	// items are the sprites of the kinds of item that have one.
	items map[maps.ItemKind]rendering.Texture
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

// Tiles are the pictures of a tile of the base, each a tile across. The walls, corners,
// termini, and doors face one way and are turned to face the others.
type Tiles struct {
	Floor, InteriorWall, ExteriorWall                           rendering.Texture
	ExteriorCornerConvex, ExteriorCornerConcave, Terminus, Door rendering.Texture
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
		Door:        atlas.Sprite("world/door"),
		AirLockDoor: atlas.Sprite("world/air_lock_door"),
		RobotWreck:  atlas.Sprite("world/robot_wreck"),
		Regolith: []rendering.Texture{
			atlas.Sprite("world/regolith/small"),
			atlas.Sprite("world/regolith/medium"),
			atlas.Sprite("world/regolith/large"),
		},
		Tiles: Tiles{
			Floor:                 atlas.Sprite("world/tile/floor"),
			InteriorWall:          atlas.Sprite("world/tile/interior_wall"),
			ExteriorWall:          atlas.Sprite("world/tile/exterior_wall"),
			ExteriorCornerConvex:  atlas.Sprite("world/tile/exterior_corner_convex"),
			ExteriorCornerConcave: atlas.Sprite("world/tile/exterior_corner_concave"),
			Terminus:              atlas.Sprite("world/tile/terminus"),
			Door:                  atlas.Sprite("world/tile/door"),
		},
		fixtures: map[string]rendering.Texture{},
		items:    map[maps.ItemKind]rendering.Texture{},
	}

	for kind := maps.ItemKind(0); kind < maps.ItemKinds; kind++ {
		if name := itemPrefix + kind.Name(); atlas.Has(name) {
			s.items[kind] = atlas.Sprite(name)
		}
	}

	for _, name := range atlas.Names() {
		if strings.HasPrefix(name, fixturePrefix) {
			s.fixtures[name] = atlas.Sprite(name)
		}
	}

	return s
}

// itemPrefix is what the names of the sprites of the kinds of item start with; the rest is
// the name the kind is saved by (maps.ItemKind.Name).
const itemPrefix = "world/item/"

// Item returns the sprite an item of a kind is drawn with, in the editor and on the floor of
// the game, and false for a kind that has none, which is drawn as a square of its color.
func (s *Set) Item(kind maps.ItemKind) (rendering.Texture, bool) {
	if s == nil || kind < 0 || kind >= maps.ItemKinds {
		return rendering.Texture{}, false
	}

	texture, ok := s.items[kind]

	return texture, ok
}

// Fixture returns the sprite that a fixture of the map is drawn with, by the name that the
// fixture has (maps.Fixture.Sprite). It panics on one that is not in the atlas.
func (s *Set) Fixture(name string) rendering.Texture {
	texture, ok := s.fixtures[name]
	if !ok {
		panic(fmt.Sprintf("there is no sprite of a fixture called %q", name))
	}

	return texture
}
