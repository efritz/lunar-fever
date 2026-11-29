package rendering

import (
	"testing"
	"unsafe"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/go-gl/gl/all-core/gl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestColors(t *testing.T) {
	assert.Equal(t, Color{R: 1, G: 1, B: 1, A: 1}, White)
	assert.Equal(t, Color{R: 0, G: 0, B: 0, A: 1}, Black)
}

func TestDisplayConstants(t *testing.T) {
	assert.Equal(t, 1024, constants.DisplayWidth)
	assert.Equal(t, 576, constants.DisplayHeight)
	assert.Equal(t, "Lunar Fever", constants.WindowTitle)
}

func TestVertexAttributes(t *testing.T) {
	require.Len(t, vertexAttributes, 3)

	for i, attr := range vertexAttributes {
		assert.Equal(t, uint32(i), attr.location, "locations are dense and ordered")
		assert.True(t, len(attr.name) > 1 && attr.name[len(attr.name)-1] == 0, "%q is null terminated for gl.Str", attr.name)
	}

	assert.Equal(t, "Position\x00", vertexAttributes[0].name)
	assert.Equal(t, "TexCoord\x00", vertexAttributes[1].name)
	assert.Equal(t, "Color\x00", vertexAttributes[2].name)

	assert.Equal(t, int32(8), numValuesPerVertex)
	assert.Equal(t, int32(32), renderStride)
}

func TestNewTexture(t *testing.T) {
	tex := NewTexture(7, 128, 64)
	assert.Equal(t, Texture{ID: 7, Width: 128, Height: 64, U1: 0, V1: 0, U2: 1, V2: 1}, tex)
}

func TestTextureRegion(t *testing.T) {
	testCases := []struct {
		name           string
		x, y, w, h     float32
		u1, v1, u2, v2 float32
	}{
		{name: "whole", x: 0, y: 0, w: 128, h: 64, u1: 0, v1: 0, u2: 1, v2: 1},
		{name: "top left quarter", x: 0, y: 0, w: 64, h: 32, u1: 0, v1: 0, u2: 0.5, v2: 0.5},
		{name: "bottom right tile", x: 96, y: 48, w: 32, h: 16, u1: 0.75, v1: 0.75, u2: 1, v2: 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewTexture(3, 128, 64).Region(tc.x, tc.y, tc.w, tc.h)
			assert.Equal(t, uint32(3), r.ID)
			assert.Equal(t, float32(128), r.Width)
			assert.Equal(t, float32(64), r.Height)
			assert.InDelta(t, tc.u1, r.U1, 1e-6)
			assert.InDelta(t, tc.v1, r.V1, 1e-6)
			assert.InDelta(t, tc.u2, r.U2, 1e-6)
			assert.InDelta(t, tc.v2, r.V2, 1e-6)
		})
	}
}

func TestTextureEquals(t *testing.T) {
	base := NewTexture(1, 32, 32)

	testCases := []struct {
		name  string
		other Texture
		equal bool
	}{
		{name: "same", other: NewTexture(1, 32, 32), equal: true},
		{name: "id", other: NewTexture(2, 32, 32)},
		{name: "width", other: NewTexture(1, 16, 32)},
		{name: "height", other: NewTexture(1, 32, 16)},
		{name: "u1", other: Texture{ID: 1, Width: 32, Height: 32, U1: 0.5, U2: 1, V2: 1}},
		{name: "v1", other: Texture{ID: 1, Width: 32, Height: 32, V1: 0.5, U2: 1, V2: 1}},
		{name: "u2", other: Texture{ID: 1, Width: 32, Height: 32, U2: 0.5, V2: 1}},
		{name: "v2", other: Texture{ID: 1, Width: 32, Height: 32, U2: 1, V2: 0.5}},
		{name: "region of whole", other: base.Region(0, 0, 32, 32), equal: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.equal, base.Equals(tc.other))
			assert.Equal(t, tc.equal, tc.other.Equals(base))
		})
	}
}

func TestTextureLoaderCacheHit(t *testing.T) {
	l := NewTextureLoader()
	require.NotNil(t, l.cache)

	cached := NewTexture(42, 10, 10)
	l.cache["floor"] = cached
	assert.Equal(t, cached, l.Load("floor"), "cached textures are returned without touching GL")
}

func TestTextOptions(t *testing.T) {
	o := TextOptions{Color: Black, Scale: 1}
	WithTextColor(White)(&o)
	WithTextScale(0.5)(&o)

	assert.Equal(t, White, o.Color)
	assert.InDelta(t, 0.5, o.Scale, 1e-6)
}

func TestGlTestSuccess(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var calls []uint32
		fns := glProgramShaderLogFns{
			getiv: func(id, pname uint32, params *int32) {
				calls = append(calls, pname)
				*params = gl.TRUE
			},
			getInfoLog: func(uint32, int32, *int32, *uint8) { t.Fatal("unexpected info log read") },
		}

		log, ok := glTestSuccess(5, gl.LINK_STATUS, fns)
		assert.True(t, ok)
		assert.Empty(t, log)
		assert.Equal(t, []uint32{gl.LINK_STATUS}, calls)
	})

	t.Run("failure", func(t *testing.T) {
		const message = "boom"
		fns := glProgramShaderLogFns{
			getiv: func(id, pname uint32, params *int32) {
				switch pname {
				case gl.COMPILE_STATUS:
					*params = gl.FALSE
				case gl.INFO_LOG_LENGTH:
					*params = int32(len(message))
				}
			},
			getInfoLog: func(id uint32, bufSize int32, length *int32, infoLog *uint8) {
				assert.Equal(t, uint32(9), id)
				assert.Equal(t, int32(len(message)), bufSize)
				copy(unsafe.Slice(infoLog, bufSize), message)
			},
		}

		log, ok := glTestSuccess(9, gl.COMPILE_STATUS, fns)
		assert.False(t, ok)
		assert.Equal(t, message+"\x00", log)
	})
}

func TestTextureLoaderWhite(t *testing.T) {
	l := NewTextureLoader()
	l.cache["base"] = NewTexture(42, 256, 64)

	white := l.White()
	assert.Equal(t, uint32(42), white.ID)

	// The region is one 32 pixel cell of the base atlas
	assert.InDelta(t, 32, (white.U2-white.U1)*white.Width, 1e-4)
	assert.InDelta(t, 32, (white.V2-white.V1)*white.Height, 1e-4)
	assert.True(t, white.Equals(l.White()), "the same region every time")
}
