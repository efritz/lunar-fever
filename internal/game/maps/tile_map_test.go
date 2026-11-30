package maps

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBits(t *testing.T) {
	assert.Equal(t, int64(0), BitMask())
	assert.Equal(t, int64(1), BitMask(FloorBit))
	assert.Equal(t, int64(1|1<<DoorEBit), BitMask(FloorBit, DoorEBit))
	assert.Equal(t, int64(1), BitMask(FloorBit, FloorBit))
}

func TestTileMapDimensions(t *testing.T) {
	m := NewTileMap(3, 5)
	assert.Equal(t, 3, m.Width())
	assert.Equal(t, 5, m.Height())

	for col := 0; col < m.Width(); col++ {
		for row := 0; row < m.Height(); row++ {
			assert.Zero(t, m.GetBits(row, col))
		}
	}
}

func TestTileMapSetGetClearBits(t *testing.T) {
	m := NewTileMap(4, 3)

	m.SetBit(1, 2, FloorBit)
	m.SetBit(1, 2, DoorSBit)

	assert.True(t, m.GetBit(1, 2, FloorBit))
	assert.True(t, m.GetBit(1, 2, DoorSBit))
	assert.False(t, m.GetBit(1, 2, DoorNBit))
	assert.True(t, m.GetAllBits(1, 2, FloorBit, DoorSBit))
	assert.False(t, m.GetAllBits(1, 2, FloorBit, DoorNBit))
	assert.True(t, m.GetAllBits(1, 2), "no bits requested is vacuously true")
	assert.Equal(t, BitMask(FloorBit, DoorSBit), m.GetBits(1, 2))

	// Neighbors are untouched (row-major vs column-major mix-ups would show here)
	assert.Zero(t, m.GetBits(2, 1))
	assert.Zero(t, m.GetBits(1, 1))
	assert.Zero(t, m.GetBits(1, 3))

	m.ClearBit(1, 2, FloorBit)
	assert.False(t, m.GetBit(1, 2, FloorBit))
	assert.True(t, m.GetBit(1, 2, DoorSBit))

	m.SetBits(0, 0, 0x1234)
	assert.Equal(t, int64(0x1234), m.GetBits(0, 0))
	m.ClearBits(0, 0)
	assert.Zero(t, m.GetBits(0, 0))

	m.SetBit(2, 3, FloorBit)
	m.ClearAll()
	for col := 0; col < m.Width(); col++ {
		for row := 0; row < m.Height(); row++ {
			assert.Zero(t, m.GetBits(row, col))
		}
	}
}

func TestTileMapGetBitsOutOfRange(t *testing.T) {
	m := NewTileMap(2, 2)
	for col := range 2 {
		for row := range 2 {
			m.SetBits(row, col, -1)
		}
	}

	// Tiles outside the map read as empty, including those whose flat index would fall
	// on a tile of a neighboring column.
	assert.Zero(t, m.GetBits(-1, 0))
	assert.Zero(t, m.GetBits(-1, 1))
	assert.Zero(t, m.GetBits(2, 0))
	assert.Zero(t, m.GetBits(0, 2))
	assert.Zero(t, m.GetBits(2, 1))
	assert.False(t, m.GetBit(0, 5, FloorBit))
}

func TestTileMapSetBitsOutOfRange(t *testing.T) {
	m := NewTileMap(2, 2)

	for _, index := range [][2]int{{-1, 0}, {-1, 1}, {2, 0}, {0, -1}, {0, 2}, {5, 5}} {
		assert.NotPanics(t, func() { m.SetBits(index[0], index[1], -1) }, "SetBits(%d, %d)", index[0], index[1])
		assert.NotPanics(t, func() { m.SetBit(index[0], index[1], FloorBit) }, "SetBit(%d, %d)", index[0], index[1])
	}

	for col := range 2 {
		for row := range 2 {
			assert.Zero(t, m.GetBits(row, col), "tile (%d, %d) is untouched", row, col)
		}
	}
}

func TestTileMapFixtures(t *testing.T) {
	m := NewTileMap(3, 3)

	_, ok := m.GetFixture(1, 1)
	assert.False(t, ok)

	m.SetBit(1, 1, FloorBit)
	m.SetBit(1, 1, FixtureWallNBit)

	for _, fixture := range Fixtures[1:] {
		m.SetFixture(1, 1, fixture)

		got, ok := m.GetFixture(1, 1)
		require.True(t, ok)
		assert.Equal(t, fixture, got)

		// Low tile bits survive setting a fixture
		assert.True(t, m.GetAllBits(1, 1, FloorBit, FixtureWallNBit))
	}

	m.SetFixture(1, 1, Fixtures[FixtureNone])
	_, ok = m.GetFixture(1, 1)
	assert.False(t, ok)
	assert.Equal(t, BitMask(FloorBit, FixtureWallNBit), m.GetBits(1, 1))
}

func TestTileMapReadWriteRoundTrip(t *testing.T) {
	m := NewTileMap(4, 3)
	m.SetBit(0, 0, FloorBit)
	m.SetBit(2, 3, DoorEBit)
	m.SetBits(1, 1, -12345) // negative values exercise zig-zag encoding
	m.SetFixture(1, 2, Fixtures[FixtureGiantThing])

	var buf bytes.Buffer
	require.NoError(t, WriteTileMap(m, &buf))

	read, err := ReadTileMap(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	assert.Equal(t, m, read)
}

func TestTileMapReadEmptyRoundTrip(t *testing.T) {
	m := NewTileMap(0, 0)

	var buf bytes.Buffer
	require.NoError(t, WriteTileMap(m, &buf))

	read, err := ReadTileMap(&buf)
	require.NoError(t, err)
	assert.Equal(t, 0, read.Width())
	assert.Equal(t, 0, read.Height())
}

func TestTileMapReadRejectsAnotherTileSize(t *testing.T) {
	// Width and height of zero, then a tile size of 32
	var buf []byte
	for _, value := range []int64{0, 0, 32} {
		buf = binary.AppendVarint(buf, value)
	}

	_, err := ReadTileMap(bytes.NewReader(buf))
	assert.ErrorIs(t, err, ErrTileSize)
}

func TestTileMapReadTruncated(t *testing.T) {
	m := NewTileMap(3, 3)
	m.SetBit(1, 1, FloorBit)

	var buf bytes.Buffer
	require.NoError(t, WriteTileMap(m, &buf))
	data := buf.Bytes()

	// Every strict prefix of the encoding is missing at least one value
	for n := range data {
		_, err := ReadTileMap(bytes.NewReader(data[:n]))
		assert.Error(t, err, "prefix of length %d", n)
	}
}

// A file that is not a map is an error, whatever it claims to hold: nothing panics, and
// nothing is made of a size the file only names.
func TestTileMapReadCorruptIsAnError(t *testing.T) {
	encode := func(values ...int64) []byte {
		var buf []byte
		for _, value := range values {
			buf = binary.AppendVarint(buf, value)
		}

		return buf
	}

	// Ten bytes that all say another follows: a value too long for 64 bits.
	overlong := bytes.Repeat([]byte{0xff}, binary.MaxVarintLen64)

	for _, testCase := range []struct {
		name string
		data []byte
		is   error
	}{
		{name: "no data", data: nil, is: io.EOF},
		{name: "width alone", data: encode(2), is: io.EOF},
		{name: "no tile size", data: encode(2, 2), is: io.EOF},
		{name: "width cut short", data: []byte{0x80}, is: io.ErrUnexpectedEOF},
		{name: "overlong width", data: overlong},
		{name: "negative width", data: encode(-1, 2, constants.TileSize), is: ErrMapSize},
		{name: "negative height", data: encode(2, -1, constants.TileSize), is: ErrMapSize},
		{name: "both negative", data: encode(-2, -2, constants.TileSize, 0, 0, 0, 0), is: ErrMapSize},
		{name: "width past the limit", data: encode(MaxTileMapSide+1, 1, constants.TileSize), is: ErrMapSize},
		{name: "height past the limit", data: encode(1, MaxTileMapSide+1, constants.TileSize), is: ErrMapSize},
		{name: "width of every bit", data: encode(math.MaxInt64, 1, constants.TileSize), is: ErrMapSize},
		{name: "sides whose product overflows", data: encode(1<<32, 1<<32, constants.TileSize), is: ErrMapSize},
		{name: "smallest width", data: encode(math.MinInt64, math.MinInt64, constants.TileSize), is: ErrMapSize},
		{name: "largest map with no tiles", data: encode(MaxTileMapSide, MaxTileMapSide, constants.TileSize), is: io.ErrUnexpectedEOF},
		{name: "one tile missing", data: encode(2, 2, constants.TileSize, 1, 1, 1), is: io.ErrUnexpectedEOF},
		{
			// As many bytes as there are tiles, and still fewer values than tiles.
			name: "last tile cut short",
			data: append(encode(2, 2, constants.TileSize, 1, 1), 0x80, 0x80),
			is:   io.ErrUnexpectedEOF,
		},
		{name: "overlong tile", data: append(encode(1, 1, constants.TileSize), overlong...)},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var (
				m   *TileMap
				err error
			)
			require.NotPanics(t, func() { m, err = ReadTileMap(bytes.NewReader(testCase.data)) })
			require.Error(t, err)
			assert.Nil(t, m)
			if testCase.is != nil {
				assert.ErrorIs(t, err, testCase.is)
			}
		})
	}
}

// The largest map that is read is also written, and one tile more a side is neither.
func TestTileMapReadWriteAtTheLimit(t *testing.T) {
	m := NewTileMap(MaxTileMapSide, MaxTileMapSide)
	m.SetBits(MaxTileMapSide-1, MaxTileMapSide-1, -1)

	var buf bytes.Buffer
	require.NoError(t, WriteTileMap(m, &buf))

	read, err := ReadTileMap(&buf)
	require.NoError(t, err)
	assert.Equal(t, m, read)

	for _, size := range [][2]int{{MaxTileMapSide + 1, 1}, {1, MaxTileMapSide + 1}} {
		var buf bytes.Buffer
		err := WriteTileMap(NewTileMap(size[0], size[1]), &buf)
		assert.ErrorIs(t, err, ErrMapSize, "%d by %d", size[0], size[1])
		assert.Zero(t, buf.Len(), "nothing is written of a map that could not be read back")
	}
}

// What follows the last tile of a map is not part of it.
func TestTileMapReadIgnoresWhatFollowsTheMap(t *testing.T) {
	m := NewTileMap(2, 2)
	m.SetBits(1, 1, -12345)

	var buf bytes.Buffer
	require.NoError(t, WriteTileMap(m, &buf))
	buf.WriteString("anything at all, of any length, after the last tile")

	read, err := ReadTileMap(&buf)
	require.NoError(t, err)
	assert.Equal(t, m, read)
}

func TestTileMapTrim(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		trimmed := NewTileMap(5, 5).Trim()
		assert.Equal(t, 0, trimmed.Width())
		assert.Equal(t, 0, trimmed.Height())
	})

	t.Run("content", func(t *testing.T) {
		m := NewTileMap(10, 8)
		m.SetBit(3, 4, FloorBit)
		m.SetBit(5, 6, DoorNBit)

		trimmed := m.Trim()
		// Content spans rows 3-5 and cols 4-6, plus a one-tile border on every side
		assert.Equal(t, 5, trimmed.Width())
		assert.Equal(t, 5, trimmed.Height())

		assert.Equal(t, BitMask(FloorBit), trimmed.GetBits(1, 1))
		assert.Equal(t, BitMask(DoorNBit), trimmed.GetBits(3, 3))

		nonZero := 0
		for col := 0; col < trimmed.Width(); col++ {
			for row := 0; row < trimmed.Height(); row++ {
				if trimmed.GetBits(row, col) != 0 {
					nonZero++
				}
			}
		}
		assert.Equal(t, 2, nonZero)
	})
}

func TestCanStep(t *testing.T) {
	m := NewTileMap(3, 1)
	m.AddFloor(0, 0)
	m.AddFloor(0, 1)

	north, south, west, east := TileSides[0], TileSides[1], TileSides[2], TileSides[3]

	assert.True(t, m.CanStep(0, 0, east), "two floor tiles side by side")
	assert.True(t, m.CanStep(0, 1, west))
	assert.False(t, m.CanStep(0, 1, east), "the neighbor is not floor")
	assert.False(t, m.CanStep(0, 0, west), "the neighbor is off the map")
	assert.False(t, m.CanStep(0, 0, north))
	assert.False(t, m.CanStep(0, 0, south))

	m.SetEdge(0, 0, EastEdge, EdgeWall)
	assert.False(t, m.CanStep(0, 0, east), "a wall stands between them")
	assert.False(t, m.CanStep(0, 1, west), "from either side")

	m.SetEdge(0, 0, EastEdge, EdgeDoor)
	assert.False(t, m.CanStep(0, 0, east), "a door is not walked through here: it is a node of its own in the mesh")

	m.SetEdge(0, 0, EastEdge, EdgeOpen)
	assert.True(t, m.CanStep(0, 0, east))
}
