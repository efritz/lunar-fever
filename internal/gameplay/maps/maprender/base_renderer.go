package maprender

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

type BaseRenderer struct {
	spriteBatch   *rendering.SpriteBatch
	tileMap       *maps.TileMap
	textures      map[maps.TileBitIndex]baseTexture
	emptyTexture  rendering.Texture
	fixturesAtlas rendering.Texture
}

func NewBaseRenderer(spriteBatch *rendering.SpriteBatch, textureLoader *rendering.TextureLoader, tileMap *maps.TileMap, renderDoors bool) *BaseRenderer {
	return &BaseRenderer{
		spriteBatch:   spriteBatch,
		tileMap:       tileMap,
		textures:      newBaseTextureMap(textureLoader.Load("base"), renderDoors),
		emptyTexture:  textureLoader.Load("base").Region(7*32, 1*32, 32, 32),
		fixturesAtlas: textureLoader.Load("fixtures"),
	}
}

func (r *BaseRenderer) Render(x1, y1, x2, y2 float32, rooms []maps.Room, navigationGraph *maps.NavigationGraph, debugging bool) {
	tileMap := maps.WithAestheticBits(r.tileMap) // TODO - cache

	r.spriteBatch.Begin()

	startCol := math.Max(0, math.PrevMultiple(int(x1), maps.TileSize)/maps.TileSize)
	startRow := math.Max(0, math.PrevMultiple(int(y1), maps.TileSize)/maps.TileSize)

	endCol := math.Min(tileMap.Width(), math.NextMultiple(int(x2), maps.TileSize)/maps.TileSize)
	endRow := math.Min(tileMap.Height(), math.NextMultiple(int(y2), maps.TileSize)/maps.TileSize)

	// Floors
	for col := startCol; col < endCol; col++ {
		for row := startRow; row < endRow; row++ {
			for _, bitIndex := range maps.TileBitIndexes {
				if bitIndex != maps.FLOOR_BIT {
					continue
				}
				baseTexture, ok := r.textures[bitIndex]
				if !ok {
					continue
				}

				if tileMap.GetBit(row, col, bitIndex) {
					r.spriteBatch.Draw(
						baseTexture.texture,
						float32(col)*maps.TileSize, float32(row)*maps.TileSize, maps.TileSize, maps.TileSize,
						rendering.WithRotation(baseTexture.rotation),
						rendering.WithOrigin(maps.TileSize/2, maps.TileSize/2),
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
					float32(col)*maps.TileSize, float32(row)*maps.TileSize, float32(fixture.TileWidth)*maps.TileSize, float32(fixture.TileHeight)*maps.TileSize,
				)
			}
		}
	}

	// Non-floors
	for col := startCol; col < endCol; col++ {
		for row := startRow; row < endRow; row++ {
			for _, bitIndex := range maps.TileBitIndexes {
				if bitIndex == maps.FLOOR_BIT {
					continue
				}
				baseTexture, ok := r.textures[bitIndex]
				if !ok {
					continue
				}

				if tileMap.GetBit(row, col, bitIndex) {
					r.spriteBatch.Draw(
						baseTexture.texture,
						float32(col)*maps.TileSize, float32(row)*maps.TileSize, maps.TileSize, maps.TileSize,
						rendering.WithRotation(baseTexture.rotation),
						rendering.WithOrigin(maps.TileSize/2, maps.TileSize/2),
					)
				}
			}
		}
	}

	if navigationGraph != nil && debugging {
		size := float32(10)
		lineSize := float32(2)

		for i, room := range rooms {
			c := roomColor(i)
			for _, bound := range room.Bounds {
				for i, vertex := range bound.Vertices {
					r.spriteBatch.Draw(
						r.emptyTexture,
						vertex.X-size/2, vertex.Y-size/2, size, size,
						rendering.WithOrigin(size/2, size/2),
						rendering.WithColor(c),
					)

					to := bound.Vertices[(i+1)%len(bound.Vertices)]
					edge := to.Sub(vertex)
					angle := math.Atan232(edge.Y, edge.X)

					r.spriteBatch.Draw(
						r.emptyTexture,
						vertex.X, vertex.Y, edge.Len(), lineSize,
						rendering.WithRotation(angle),
						rendering.WithOrigin(0, 1),
						rendering.WithColor(c),
					)
				}
			}
		}

		if true {
			for _, node := range navigationGraph.Nodes {
				r.spriteBatch.Draw(
					r.emptyTexture,
					node.Center.X-size/2, node.Center.Y-size/2, size, size,
					rendering.WithOrigin(size/2, size/2),
					rendering.WithColor(rendering.Color{1, 0, 0, 1}),
				)
			}

			// Draw each connection through the middle of the segment where its two nodes touch,
			// rather than straight between their centers, so that it shows where a path crosses.
			for _, edge := range navigationGraph.Edges {
				crossing := edge.Crossing.From.Add(edge.Crossing.To).Divs(2)

				for _, center := range []math.Vector{navigationGraph.Nodes[edge.From].Center, navigationGraph.Nodes[edge.To].Center} {
					line := crossing.Sub(center)

					r.spriteBatch.Draw(
						r.emptyTexture,
						center.X, center.Y, line.Len(), 1,
						rendering.WithRotation(math.Atan232(line.Y, line.X)),
						rendering.WithOrigin(0, 1),
						rendering.WithColor(rendering.Color{1, 0, 0, 1}),
					)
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
		maps.FLOOR_BIT:                      newBaseTexture(texture, 0, 1, 0),
		maps.INTERIOR_WALL_N_BIT:            newBaseTexture(texture, 2, 1, 0),
		maps.INTERIOR_WALL_S_BIT:            newBaseTexture(texture, 2, 1, 180),
		maps.INTERIOR_WALL_E_BIT:            newBaseTexture(texture, 2, 1, 90),
		maps.INTERIOR_WALL_W_BIT:            newBaseTexture(texture, 2, 1, 270),
		maps.EXTERIOR_WALL_N_BIT:            newBaseTexture(texture, 1, 1, 0),
		maps.EXTERIOR_WALL_S_BIT:            newBaseTexture(texture, 1, 1, 180),
		maps.EXTERIOR_WALL_E_BIT:            newBaseTexture(texture, 1, 1, 90),
		maps.EXTERIOR_WALL_W_BIT:            newBaseTexture(texture, 1, 1, 270),
		maps.EXTERIOR_CORNER_CONVEX_NE_BIT:  newBaseTexture(texture, 1, 0, 90),
		maps.EXTERIOR_CORNER_CONVEX_NW_BIT:  newBaseTexture(texture, 1, 0, 0),
		maps.EXTERIOR_CORNER_CONVEX_SE_BIT:  newBaseTexture(texture, 1, 0, 180),
		maps.EXTERIOR_CORNER_CONVEX_SW_BIT:  newBaseTexture(texture, 1, 0, 270),
		maps.EXTERIOR_CORNER_CONCAVE_NE_BIT: newBaseTexture(texture, 2, 0, 90),
		maps.EXTERIOR_CORNER_CONCAVE_NW_BIT: newBaseTexture(texture, 2, 0, 0),
		maps.EXTERIOR_CORNER_CONCAVE_SE_BIT: newBaseTexture(texture, 2, 0, 180),
		maps.EXTERIOR_CORNER_CONCAVE_SW_BIT: newBaseTexture(texture, 2, 0, 270),
		maps.TERMINUS_SW_BIT:                newBaseTexture(texture, 0, 0, 270),
		maps.TERMINUS_SE_BIT:                newBaseTexture(texture, 0, 0, 180),
		maps.TERMINUS_NW_BIT:                newBaseTexture(texture, 0, 0, 0),
		maps.TERMINUS_NE_BIT:                newBaseTexture(texture, 0, 0, 90),
	}

	if renderDoors {
		m[maps.DOOR_N_BIT] = newBaseTexture(texture, 3, 1, 0)
		m[maps.DOOR_S_BIT] = newBaseTexture(texture, 3, 1, 180)
		m[maps.DOOR_E_BIT] = newBaseTexture(texture, 3, 1, 90)
		m[maps.DOOR_W_BIT] = newBaseTexture(texture, 3, 1, 270)
	}

	return m
}

// roomColor returns the color that the mesh of the room at the given index is outlined in.
// Neighboring indexes get hues far apart, and a room keeps its color from run to run.
func roomColor(index int) rendering.Color {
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
