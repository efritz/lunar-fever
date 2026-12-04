package rendering

import (
	"image"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// packerGolden is a manifest as dev/atlaspack writes it: the same file its own test holds the
// packer to, so that a change to either side of the format fails a test.
const packerGolden = "../../../../dev/atlaspack/testdata/manifest.golden.json"

func testPages(m manifest) map[string]Texture {
	pages := map[string]Texture{}
	for i, info := range m.Atlases {
		pages[info.Name] = NewTexture(uint32(10+i), float32(info.Width), float32(info.Height))
	}

	return pages
}

func TestTheAtlasReadsWhatThePackerWrote(t *testing.T) {
	data, err := os.ReadFile(packerGolden)
	require.NoError(t, err)

	m, err := parseManifest(data)
	require.NoError(t, err)

	atlas, err := newAtlas(m, testPages(m))
	require.NoError(t, err)

	assert.Equal(t, []string{"glyphs", "one", "tile/0_0", "tile/1_0", "walk/1", "walk/2"}, atlas.Names())

	// The sprite is its rectangle of the page, which is 64 by 28, and is drawn as nearest
	one := atlas.Sprite("one")
	assert.True(t, one.Pixelated)
	assert.Equal(t, uint32(10), one.ID)
	assert.InDelta(t, 2.0/64, one.U1, 1e-6)
	assert.InDelta(t, 2.0/28, one.V1, 1e-6)
	assert.InDelta(t, 12.0/64, one.U2, 1e-6)
	assert.InDelta(t, 14.0/28, one.V2, 1e-6)

	// A group is its sprites in order
	assert.Equal(t, []Texture{atlas.Sprite("walk/1"), atlas.Sprite("walk/2")}, atlas.Group("walk"))
	assert.True(t, atlas.Has("one"))
	assert.False(t, atlas.Has("two"))
}

func TestAnAtlasPanicsOnANameThatIsNotThere(t *testing.T) {
	m, err := parseManifest([]byte(`{"version":1,"atlases":[{"name":"a","file":"a.png","width":8,"height":8}],"sprites":{"s":{"atlas":"a","x":0,"y":0,"w":2,"h":2}},"groups":{"g":["s"]}}`))
	require.NoError(t, err)
	atlas, err := newAtlas(m, testPages(m))
	require.NoError(t, err)

	assert.PanicsWithValue(t, `no sprite called "nope" in the atlas`, func() { atlas.Sprite("nope") })
	assert.PanicsWithValue(t, `no group called "nope" in the atlas`, func() { atlas.Group("nope") })
	assert.NotPanics(t, func() { atlas.Sprite("s"); atlas.Group("g") })
}

func TestAManifestThatIsWrongSaysWhy(t *testing.T) {
	header := `{"version":1,"atlases":[{"name":"a","file":"a.png","width":8,"height":8}],`

	for name, test := range map[string]struct{ json, want string }{
		"a version it does not know": {`{"version":2}`, "version 2"},
		"not json":                   {`nope`, "atlas manifest"},
		"an atlas that is not":       {header + `"sprites":{"s":{"atlas":"b","x":0,"y":0,"w":1,"h":1}}}`, "which there is not"},
		"a sprite outside":           {header + `"sprites":{"s":{"atlas":"a","x":7,"y":0,"w":2,"h":1}}}`, "not inside"},
		"a sprite of nothing":        {header + `"sprites":{"s":{"atlas":"a","x":0,"y":0,"w":0,"h":1}}}`, "not inside"},
		"a group of what is not":     {header + `"sprites":{},"groups":{"g":["s"]}}`, "not a sprite"},
	} {
		t.Run(name, func(t *testing.T) {
			m, err := parseManifest([]byte(test.json))
			if err == nil {
				_, err = newAtlas(m, testPages(m))
			}

			require.Error(t, err)
			assert.Contains(t, err.Error(), test.want)
		})
	}
}

// A sprite of an atlas that is a sheet is cut as it was when it was an image of its own.
func TestARegionOfASpriteIsRelativeToTheSprite(t *testing.T) {
	page := NewTexture(3, 100, 50)
	sprite := page.Region(40, 10, 20, 20)
	sprite.Pixelated = true

	part := sprite.Region(5, 6, 10, 4)

	assert.InDelta(t, 45.0/100, part.U1, 1e-6)
	assert.InDelta(t, 16.0/50, part.V1, 1e-6)
	assert.InDelta(t, 55.0/100, part.U2, 1e-6)
	assert.InDelta(t, 20.0/50, part.V2, 1e-6)
	assert.True(t, part.Pixelated, "a part of a pixelated sprite is pixelated")
	assert.Equal(t, float32(100), part.Width, "the size is of the whole image")
}

// The image of an atlas is smooth, and a sprite of it is drawn as nearest, where what is not
// a sprite is as smooth as the image: the two are what let text share an image with sprites.
func TestASpriteOfAnAtlasIsDrawnAsNearestAndTextIsSmooth(t *testing.T) {
	withGL(t, func(scene *glScene) {
		page := image.NewRGBA(image.Rect(0, 0, 16, 16))
		set := func(x, y int, r, g, b uint8) {
			i := page.PixOffset(x, y)
			page.Pix[i], page.Pix[i+1], page.Pix[i+2], page.Pix[i+3] = r, g, b, 255
		}
		set(4, 4, 255, 0, 0)
		set(5, 4, 0, 255, 0)
		set(4, 5, 0, 0, 255)
		set(5, 5, 255, 255, 255)

		texture := uploadTexture(page)
		texture.SetFilter(FilterLinear)
		texture.SetWrap(WrapClamp)

		pixelated := texture.Region(4, 4, 2, 2)
		pixelated.Pixelated = true
		smooth := texture.Region(4, 4, 2, 2)

		// A texel is sixteen pixels across
		scene.batch.Begin()
		scene.batch.Draw(pixelated, 0, 0, 32, 32)
		scene.batch.End()

		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(15, 8), "the last pixel of the first texel")
		assert.Equal(t, [4]uint8{0, 255, 0, 255}, scene.pixel(16, 8), "the first of the next: no blend between")
		assert.Equal(t, [4]uint8{0, 0, 255, 255}, scene.pixel(8, 24))
		assert.Equal(t, [4]uint8{255, 255, 255, 255}, scene.pixel(24, 24))

		Clear(Color{})
		scene.batch.Begin()
		scene.batch.Draw(smooth, 0, 0, 32, 32)
		scene.batch.End()

		blended := scene.pixel(16, 8)
		assert.NotEqual(t, [4]uint8{0, 255, 0, 255}, blended, "a texture that is not pixelated is as smooth as its image")
		assert.NotEqual(t, [4]uint8{255, 0, 0, 255}, blended)
	})
}

// What is written into the space an atlas kept is drawn from where it was put.
func TestPixelsWrittenIntoKeptSpaceAreDrawnFromThere(t *testing.T) {
	withGL(t, func(scene *glScene) {
		texture := uploadTexture(image.NewRGBA(image.Rect(0, 0, 16, 16)))
		texture.SetFilter(FilterLinear)
		texture.SetWrap(WrapClamp)

		m, err := parseManifest([]byte(`{"version":1,"atlases":[{"name":"a","file":"a.png","width":16,"height":16}],"sprites":{"kept":{"atlas":"a","x":6,"y":8,"w":8,"h":6}}}`))
		require.NoError(t, err)
		atlas, err := newAtlas(m, map[string]Texture{"a": texture})
		require.NoError(t, err)

		red := make([]uint8, 4*4*3)
		for i := 0; i < len(red); i += 4 {
			red[i], red[i+3] = 255, 255
		}

		placed, err := atlas.place("kept", red, 4, 3)
		require.NoError(t, err)
		assert.False(t, placed.Pixelated, "text is smooth")

		// The rectangle of what was written, drawn at four times its size
		scene.batch.Begin()
		scene.batch.Draw(placed.Region(0, 0, 4, 3), 0, 0, 16, 12)
		scene.batch.End()

		assert.Equal(t, [4]uint8{255, 0, 0, 255}, scene.pixel(8, 6), "what was written")

		_, err = atlas.place("kept", red, 9, 3)
		assert.ErrorContains(t, err, "does not fit")
		_, err = atlas.place("nope", red, 4, 3)
		assert.ErrorContains(t, err, "kept no space")
	})
}
