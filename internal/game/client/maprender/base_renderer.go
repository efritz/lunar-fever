package maprender

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client/sprites"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
)

type BaseRenderer struct {
	spriteBatch   *rendering.SpriteBatch
	tileMap       *maps.TileMap
	decorated     *maps.TileMap
	decoratedFrom *maps.TileMap
	sprites       *sprites.Set

	// floor and overlay are what a tile is drawn with, in the order that its bits are drawn
	// in: the floor first, and then the rest of the bits that have a texture.
	floor, overlay []tileLayer
}

// tileLayer is how a tile that has a bit set is drawn for it: the bit, and the texture with
// the options to draw it, which are the same for every tile and so are made once and not on
// every draw.
type tileLayer struct {
	mask    int64
	texture rendering.Texture
	options rendering.DrawOptions
}

// newTileLayers splits the textures of the bits into those of the floor and of everything
// else, each in the order of maps.TileBitIndexes, which is the order that they are drawn in.
func newTileLayers(textures map[maps.TileBitIndex]baseTexture) (floor, overlay []tileLayer) {
	for _, bitIndex := range maps.TileBitIndexes {
		baseTexture, ok := textures[bitIndex]
		if !ok {
			continue
		}

		layer := tileLayer{
			mask:    1 << bitIndex,
			texture: baseTexture.texture,
			options: rendering.DrawOptions{
				Color:    rendering.White,
				ScaleX:   1,
				ScaleY:   1,
				Rotation: baseTexture.rotation,
				OriginX:  constants.TileSize / 2,
				OriginY:  constants.TileSize / 2,
			},
		}

		if bitIndex == maps.FloorBit {
			floor = append(floor, layer)
		} else {
			overlay = append(overlay, layer)
		}
	}

	return floor, overlay
}

func NewBaseRenderer(spriteBatch *rendering.SpriteBatch, spriteSet *sprites.Set, tileMap *maps.TileMap, renderDoors bool) *BaseRenderer {
	floor, overlay := newTileLayers(newBaseTextureMap(spriteSet, renderDoors))

	return &BaseRenderer{
		spriteBatch: spriteBatch,
		tileMap:     tileMap,
		sprites:     spriteSet,
		floor:       floor,
		overlay:     overlay,
	}
}

// Render draws the tiles of the map that lie in the part of the world in view.
func (r *BaseRenderer) Render(view math.Rect, rooms []navmesh.Room, navigationGraph *navmesh.NavigationGraph, debugging bool) {
	tileMap := r.decoratedTileMap()
	visible := maps.TilesIn(view, tileMap.Width(), tileMap.Height())

	r.spriteBatch.Begin()

	// Fixtures stand on the floor, and the walls are drawn over both.
	r.drawTiles(tileMap, visible, true)
	r.drawFixtures(tileMap, visible)
	r.drawTiles(tileMap, visible, false)

	if navigationGraph != nil && debugging {
		r.drawMesh(rooms, navigationGraph)
	}

	r.spriteBatch.End()
}

// decoratedTileMap returns the map with the bits that exist only to be drawn. Deriving them
// copies the map and passes over all of it twice, so the result is kept for as long as the
// map is what it was derived from. The editor writes to the map with every edit and the
// game with every breach, and neither says so: the tiles are compared on every frame, which
// is one pass over them that allocates nothing.
func (r *BaseRenderer) decoratedTileMap() *maps.TileMap {
	if r.decorated == nil || !r.tileMap.Equal(r.decoratedFrom) {
		r.decoratedFrom = r.tileMap.Clone()
		r.decorated = maps.WithAestheticBits(r.tileMap)
	}

	return r.decorated
}

// drawTiles draws, on every tile in view, either the texture of its floor or the textures
// of every other bit it has. A tile's bits are read once, and a tile with none is passed over.
func (r *BaseRenderer) drawTiles(tileMap *maps.TileMap, visible maps.TileRange, floor bool) {
	layers := r.overlay
	if floor {
		layers = r.floor
	}

	for col := visible.StartCol; col < visible.EndCol; col++ {
		for row := visible.StartRow; row < visible.EndRow; row++ {
			bits := tileMap.GetBits(row, col)
			if bits == 0 {
				continue
			}

			for i := range layers {
				layer := &layers[i]
				if bits&layer.mask == 0 {
					continue
				}

				r.spriteBatch.DrawWithOptions(
					layer.texture,
					float32(col)*constants.TileSize, float32(row)*constants.TileSize, constants.TileSize, constants.TileSize,
					layer.options,
				)
			}
		}
	}
}

// fixtureScan returns the tiles to look for the anchors of fixtures in, to draw every fixture that
// shows in a range of tiles: a fixture is kept at its top left tile and reaches right and down
// from it, so one whose top left is off the top or the left of the view still shows, and the
// range reaches back as far as the largest fixture does.
func fixtureScan(visible maps.TileRange) maps.TileRange {
	reachCols, reachRows := 0, 0
	for _, fixture := range maps.Fixtures {
		reachCols = max(reachCols, fixture.TileWidth-1)
		reachRows = max(reachRows, fixture.TileHeight-1)
	}

	visible.StartCol = max(0, visible.StartCol-reachCols)
	visible.StartRow = max(0, visible.StartRow-reachRows)

	return visible
}

// drawFixtures draws every fixture that shows in the tiles in view, which includes one whose top
// left tile is not (fixtureScan).
func (r *BaseRenderer) drawFixtures(tileMap *maps.TileMap, visible maps.TileRange) {
	visible = fixtureScan(visible)

	for col := visible.StartCol; col < visible.EndCol; col++ {
		for row := visible.StartRow; row < visible.EndRow; row++ {
			if fixture, ok := tileMap.GetFixture(row, col); ok {
				r.spriteBatch.Draw(
					r.sprites.Fixture(fixture.Sprite),
					float32(col)*constants.TileSize, float32(row)*constants.TileSize, float32(fixture.TileWidth)*constants.TileSize, float32(fixture.TileHeight)*constants.TileSize,
				)
			}
		}
	}
}

// drawMesh outlines the bounds of every room of the navigation mesh, and draws the nodes
// of the navigation graph and the connections between them.
func (r *BaseRenderer) drawMesh(rooms []navmesh.Room, navigationGraph *navmesh.NavigationGraph) {
	size := float32(10)
	lineSize := float32(2)

	for i, room := range rooms {
		c := RoomColor(i)
		for _, bound := range room.Bounds {
			for i, vertex := range bound.Vertices {
				r.spriteBatch.FillRect(vertex.X-size/2, vertex.Y-size/2, size, size, c, rendering.WithOrigin(size/2, size/2))

				to := bound.Vertices[(i+1)%len(bound.Vertices)]
				r.spriteBatch.DrawLine(vertex, to, lineSize, c)
			}
		}
	}

	for _, node := range navigationGraph.Nodes {
		r.spriteBatch.FillRect(node.Center.X-size/2, node.Center.Y-size/2, size, size, rendering.Color{1, 0, 0, 1}, rendering.WithOrigin(size/2, size/2))
	}

	// Draw each connection through the middle of the segment where its two nodes touch,
	// rather than straight between their centers, so that it shows where a path crosses.
	for _, edge := range navigationGraph.Edges {
		crossing := edge.Crossing.Middle()

		for _, center := range []math.Vector{navigationGraph.Nodes[edge.From].Center, navigationGraph.Nodes[edge.To].Center} {
			r.spriteBatch.DrawLine(center, crossing, 1, rendering.Color{1, 0, 0, 1})
		}
	}
}

type baseTexture struct {
	texture  rendering.Texture
	rotation float32
}

func newBaseTexture(texture rendering.Texture, rotation float32) baseTexture {
	return baseTexture{
		texture:  texture,
		rotation: (rotation + 180) * stdmath.Pi / 180,
	}
}

func newBaseTextureMap(set *sprites.Set, renderDoors bool) map[maps.TileBitIndex]baseTexture {
	m := map[maps.TileBitIndex]baseTexture{
		maps.FloorBit:                   newBaseTexture(set.Tiles.Floor, 0),
		maps.InteriorWallNBit:           newBaseTexture(set.Tiles.InteriorWall, 0),
		maps.InteriorWallSBit:           newBaseTexture(set.Tiles.InteriorWall, 180),
		maps.InteriorWallEBit:           newBaseTexture(set.Tiles.InteriorWall, 90),
		maps.InteriorWallWBit:           newBaseTexture(set.Tiles.InteriorWall, 270),
		maps.ExteriorWallNBit:           newBaseTexture(set.Tiles.ExteriorWall, 0),
		maps.ExteriorWallSBit:           newBaseTexture(set.Tiles.ExteriorWall, 180),
		maps.ExteriorWallEBit:           newBaseTexture(set.Tiles.ExteriorWall, 90),
		maps.ExteriorWallWBit:           newBaseTexture(set.Tiles.ExteriorWall, 270),
		maps.ExteriorCornerConvexNEBit:  newBaseTexture(set.Tiles.ExteriorCornerConvex, 90),
		maps.ExteriorCornerConvexNWBit:  newBaseTexture(set.Tiles.ExteriorCornerConvex, 0),
		maps.ExteriorCornerConvexSEBit:  newBaseTexture(set.Tiles.ExteriorCornerConvex, 180),
		maps.ExteriorCornerConvexSWBit:  newBaseTexture(set.Tiles.ExteriorCornerConvex, 270),
		maps.ExteriorCornerConcaveNEBit: newBaseTexture(set.Tiles.ExteriorCornerConcave, 90),
		maps.ExteriorCornerConcaveNWBit: newBaseTexture(set.Tiles.ExteriorCornerConcave, 0),
		maps.ExteriorCornerConcaveSEBit: newBaseTexture(set.Tiles.ExteriorCornerConcave, 180),
		maps.ExteriorCornerConcaveSWBit: newBaseTexture(set.Tiles.ExteriorCornerConcave, 270),
		maps.TerminusSWBit:              newBaseTexture(set.Tiles.Terminus, 270),
		maps.TerminusSEBit:              newBaseTexture(set.Tiles.Terminus, 180),
		maps.TerminusNWBit:              newBaseTexture(set.Tiles.Terminus, 0),
		maps.TerminusNEBit:              newBaseTexture(set.Tiles.Terminus, 90),
	}

	if renderDoors {
		m[maps.DoorNBit] = newBaseTexture(set.Tiles.Door, 0)
		m[maps.DoorSBit] = newBaseTexture(set.Tiles.Door, 180)
		m[maps.DoorEBit] = newBaseTexture(set.Tiles.Door, 90)
		m[maps.DoorWBit] = newBaseTexture(set.Tiles.Door, 270)
	}

	return m
}

// RoomColor returns the color that the mesh of the room at the given index is outlined in.
// Neighboring indexes get hues far apart, and a room keeps its color from run to run. The
// debug overlay tints the floor of a room with the same color.
func RoomColor(index int) rendering.Color {
	const goldenRatioConjugate = 0.618033988749895

	hue := stdmath.Mod(float64(index)*goldenRatioConjugate, 1) * 6
	x := float32(1 - stdmath.Abs(stdmath.Mod(hue, 2)-1))

	switch int(hue) {
	case 0:
		return rendering.Color{R: 1, G: x, B: 0, A: 1}
	case 1:
		return rendering.Color{R: x, G: 1, B: 0, A: 1}
	case 2:
		return rendering.Color{R: 0, G: 1, B: x, A: 1}
	case 3:
		return rendering.Color{R: 0, G: x, B: 1, A: 1}
	case 4:
		return rendering.Color{R: x, G: 0, B: 1, A: 1}
	default:
		return rendering.Color{R: 1, G: 0, B: x, A: 1}
	}
}
