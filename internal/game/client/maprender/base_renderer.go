package maprender

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
)

type BaseRenderer struct {
	spriteBatch   *rendering.SpriteBatch
	tileMap       *maps.TileMap
	textures      map[maps.TileBitIndex]baseTexture
	fixturesAtlas rendering.Texture
}

func NewBaseRenderer(spriteBatch *rendering.SpriteBatch, textureLoader *rendering.TextureLoader, tileMap *maps.TileMap, renderDoors bool) *BaseRenderer {
	return &BaseRenderer{
		spriteBatch:   spriteBatch,
		tileMap:       tileMap,
		textures:      newBaseTextureMap(textureLoader.Load("base"), renderDoors),
		fixturesAtlas: textureLoader.Load("fixtures"),
	}
}

// Render draws the tiles of the map that lie in the part of the world in view.
func (r *BaseRenderer) Render(view math.Rect, rooms []navmesh.Room, navigationGraph *navmesh.NavigationGraph, debugging bool) {
	tileMap := maps.WithAestheticBits(r.tileMap) // TODO - cache

	r.spriteBatch.Begin()

	startCol := max(0, math.PrevMultiple(int(view.Min.X), constants.TileSize)/constants.TileSize)
	startRow := max(0, math.PrevMultiple(int(view.Min.Y), constants.TileSize)/constants.TileSize)

	endCol := min(tileMap.Width(), math.NextMultiple(int(view.Max.X), constants.TileSize)/constants.TileSize)
	endRow := min(tileMap.Height(), math.NextMultiple(int(view.Max.Y), constants.TileSize)/constants.TileSize)

	// Floors
	for col := startCol; col < endCol; col++ {
		for row := startRow; row < endRow; row++ {
			for _, bitIndex := range maps.TileBitIndexes {
				if bitIndex != maps.FloorBit {
					continue
				}
				baseTexture, ok := r.textures[bitIndex]
				if !ok {
					continue
				}

				if tileMap.GetBit(row, col, bitIndex) {
					r.spriteBatch.Draw(
						baseTexture.texture,
						float32(col)*constants.TileSize, float32(row)*constants.TileSize, constants.TileSize, constants.TileSize,
						rendering.WithRotation(baseTexture.rotation),
						rendering.WithOrigin(constants.TileSize/2, constants.TileSize/2),
					)
				}
			}
		}
	}

	// maps.Fixtures
	for col := startCol; col < endCol; col++ {
		for row := startRow; row < endRow; row++ {
			if fixture, ok := tileMap.GetFixture(row, col); ok {
				r.spriteBatch.Draw(
					r.fixturesAtlas.Region(
						float32(fixture.AtlasRow)*64,
						float32(fixture.AtlasCol)*64,
						float32(fixture.TileWidth)*64,
						float32(fixture.TileHeight)*64,
					),
					float32(col)*constants.TileSize, float32(row)*constants.TileSize, float32(fixture.TileWidth)*constants.TileSize, float32(fixture.TileHeight)*constants.TileSize,
				)
			}
		}
	}

	// Non-floors
	for col := startCol; col < endCol; col++ {
		for row := startRow; row < endRow; row++ {
			for _, bitIndex := range maps.TileBitIndexes {
				if bitIndex == maps.FloorBit {
					continue
				}
				baseTexture, ok := r.textures[bitIndex]
				if !ok {
					continue
				}

				if tileMap.GetBit(row, col, bitIndex) {
					r.spriteBatch.Draw(
						baseTexture.texture,
						float32(col)*constants.TileSize, float32(row)*constants.TileSize, constants.TileSize, constants.TileSize,
						rendering.WithRotation(baseTexture.rotation),
						rendering.WithOrigin(constants.TileSize/2, constants.TileSize/2),
					)
				}
			}
		}
	}

	if navigationGraph != nil && debugging {
		size := float32(10)
		lineSize := float32(2)

		for i, room := range rooms {
			c := RoomColor(i)
			for _, bound := range room.Bounds {
				for i, vertex := range bound.Vertices {
					r.spriteBatch.FillRect(vertex.X-size/2, vertex.Y-size/2, size, size, c, rendering.WithOrigin(size/2, size/2))

					to := bound.Vertices[(i+1)%len(bound.Vertices)]
					r.spriteBatch.DrawLine(vertex.X, vertex.Y, to.Sub(vertex), lineSize, c)
				}
			}
		}

		if true {
			for _, node := range navigationGraph.Nodes {
				r.spriteBatch.FillRect(node.Center.X-size/2, node.Center.Y-size/2, size, size, rendering.Color{1, 0, 0, 1}, rendering.WithOrigin(size/2, size/2))
			}

			// Draw each connection through the middle of the segment where its two nodes touch,
			// rather than straight between their centers, so that it shows where a path crosses.
			for _, edge := range navigationGraph.Edges {
				crossing := edge.Crossing.Middle()

				for _, center := range []math.Vector{navigationGraph.Nodes[edge.From].Center, navigationGraph.Nodes[edge.To].Center} {
					r.spriteBatch.DrawLine(center.X, center.Y, crossing.Sub(center), 1, rendering.Color{1, 0, 0, 1})
				}
			}
		}
	}

	r.spriteBatch.End()
}

type baseTexture struct {
	texture  rendering.Texture
	rotation float32
}

func newBaseTexture(texture rendering.Texture, x, y int, rotation float32) baseTexture {
	return baseTexture{
		texture:  texture.Region(float32(x)*64, float32(y)*64, 64, 64),
		rotation: (rotation + 180) * stdmath.Pi / 180,
	}
}

func newBaseTextureMap(texture rendering.Texture, renderDoors bool) map[maps.TileBitIndex]baseTexture {
	m := map[maps.TileBitIndex]baseTexture{
		maps.FloorBit:                   newBaseTexture(texture, 0, 1, 0),
		maps.InteriorWallNBit:           newBaseTexture(texture, 2, 1, 0),
		maps.InteriorWallSBit:           newBaseTexture(texture, 2, 1, 180),
		maps.InteriorWallEBit:           newBaseTexture(texture, 2, 1, 90),
		maps.InteriorWallWBit:           newBaseTexture(texture, 2, 1, 270),
		maps.ExteriorWallNBit:           newBaseTexture(texture, 1, 1, 0),
		maps.ExteriorWallSBit:           newBaseTexture(texture, 1, 1, 180),
		maps.ExteriorWallEBit:           newBaseTexture(texture, 1, 1, 90),
		maps.ExteriorWallWBit:           newBaseTexture(texture, 1, 1, 270),
		maps.ExteriorCornerConvexNEBit:  newBaseTexture(texture, 1, 0, 90),
		maps.ExteriorCornerConvexNWBit:  newBaseTexture(texture, 1, 0, 0),
		maps.ExteriorCornerConvexSEBit:  newBaseTexture(texture, 1, 0, 180),
		maps.ExteriorCornerConvexSWBit:  newBaseTexture(texture, 1, 0, 270),
		maps.ExteriorCornerConcaveNEBit: newBaseTexture(texture, 2, 0, 90),
		maps.ExteriorCornerConcaveNWBit: newBaseTexture(texture, 2, 0, 0),
		maps.ExteriorCornerConcaveSEBit: newBaseTexture(texture, 2, 0, 180),
		maps.ExteriorCornerConcaveSWBit: newBaseTexture(texture, 2, 0, 270),
		maps.TerminusSWBit:              newBaseTexture(texture, 0, 0, 270),
		maps.TerminusSEBit:              newBaseTexture(texture, 0, 0, 180),
		maps.TerminusNWBit:              newBaseTexture(texture, 0, 0, 0),
		maps.TerminusNEBit:              newBaseTexture(texture, 0, 0, 90),
	}

	if renderDoors {
		m[maps.DoorNBit] = newBaseTexture(texture, 3, 1, 0)
		m[maps.DoorSBit] = newBaseTexture(texture, 3, 1, 180)
		m[maps.DoorEBit] = newBaseTexture(texture, 3, 1, 90)
		m[maps.DoorWBit] = newBaseTexture(texture, 3, 1, 270)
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
