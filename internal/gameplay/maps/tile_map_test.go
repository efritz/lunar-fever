package maps

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBits(t *testing.T) {
	assert.Equal(t, int64(0), BitMask())
	assert.Equal(t, int64(1), BitMask(FLOOR_BIT))
	assert.Equal(t, int64(1|1<<DOOR_E_BIT), BitMask(FLOOR_BIT, DOOR_E_BIT))
	assert.Equal(t, int64(1), BitMask(FLOOR_BIT, FLOOR_BIT))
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

	m.SetBit(1, 2, FLOOR_BIT)
	m.SetBit(1, 2, DOOR_S_BIT)

	assert.True(t, m.GetBit(1, 2, FLOOR_BIT))
	assert.True(t, m.GetBit(1, 2, DOOR_S_BIT))
	assert.False(t, m.GetBit(1, 2, DOOR_N_BIT))
	assert.True(t, m.GetAllBits(1, 2, FLOOR_BIT, DOOR_S_BIT))
	assert.False(t, m.GetAllBits(1, 2, FLOOR_BIT, DOOR_N_BIT))
	assert.True(t, m.GetAllBits(1, 2), "no bits requested is vacuously true")
	assert.Equal(t, BitMask(FLOOR_BIT, DOOR_S_BIT), m.GetBits(1, 2))

	// Neighbors are untouched (row-major vs column-major mix-ups would show here)
	assert.Zero(t, m.GetBits(2, 1))
	assert.Zero(t, m.GetBits(1, 1))
	assert.Zero(t, m.GetBits(1, 3))

	m.ClearBit(1, 2, FLOOR_BIT)
	assert.False(t, m.GetBit(1, 2, FLOOR_BIT))
	assert.True(t, m.GetBit(1, 2, DOOR_S_BIT))

	m.SetBits(0, 0, 0x1234)
	assert.Equal(t, int64(0x1234), m.GetBits(0, 0))
	m.ClearBits(0, 0)
	assert.Zero(t, m.GetBits(0, 0))

	m.SetBit(2, 3, FLOOR_BIT)
	m.ClearAll()
	for col := 0; col < m.Width(); col++ {
		for row := 0; row < m.Height(); row++ {
			assert.Zero(t, m.GetBits(row, col))
		}
	}
}

func TestTileMapGetBitsOutOfRange(t *testing.T) {
	m := NewTileMap(2, 2)
	for col := 0; col < 2; col++ {
		for row := 0; row < 2; row++ {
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
	assert.False(t, m.GetBit(0, 5, FLOOR_BIT))
}

func TestTileMapSetBitsOutOfRange(t *testing.T) {
	m := NewTileMap(2, 2)

	for _, index := range [][2]int{{-1, 0}, {-1, 1}, {2, 0}, {0, -1}, {0, 2}, {5, 5}} {
		assert.NotPanics(t, func() { m.SetBits(index[0], index[1], -1) }, "SetBits(%d, %d)", index[0], index[1])
		assert.NotPanics(t, func() { m.SetBit(index[0], index[1], FLOOR_BIT) }, "SetBit(%d, %d)", index[0], index[1])
	}

	for col := 0; col < 2; col++ {
		for row := 0; row < 2; row++ {
			assert.Zero(t, m.GetBits(row, col), "tile (%d, %d) is untouched", row, col)
		}
	}
}

func TestTileMapFixtures(t *testing.T) {
	m := NewTileMap(3, 3)

	_, ok := m.GetFixture(1, 1)
	assert.False(t, ok)

	m.SetBit(1, 1, FLOOR_BIT)
	m.SetBit(1, 1, FIXTURE_WALL_N_BIT)

	for _, fixture := range Fixtures[1:] {
		m.SetFixture(1, 1, fixture)

		got, ok := m.GetFixture(1, 1)
		require.True(t, ok)
		assert.Equal(t, fixture, got)

		// Low tile bits survive setting a fixture
		assert.True(t, m.GetAllBits(1, 1, FLOOR_BIT, FIXTURE_WALL_N_BIT))
	}

	m.SetFixture(1, 1, Fixtures[FIXTURE_NONE])
	_, ok = m.GetFixture(1, 1)
	assert.False(t, ok)
	assert.Equal(t, BitMask(FLOOR_BIT, FIXTURE_WALL_N_BIT), m.GetBits(1, 1))
}

func TestTileMapReadWriteRoundTrip(t *testing.T) {
	m := NewTileMap(4, 3)
	m.SetBit(0, 0, FLOOR_BIT)
	m.SetBit(2, 3, DOOR_E_BIT)
	m.SetBits(1, 1, -12345) // negative values exercise zig-zag encoding
	m.SetFixture(1, 2, Fixtures[FIXTURE_GIANT_THING])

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
	m.SetBit(1, 1, FLOOR_BIT)

	var buf bytes.Buffer
	require.NoError(t, WriteTileMap(m, &buf))
	data := buf.Bytes()

	// Every strict prefix of the encoding is missing at least one value
	for n := 0; n < len(data); n++ {
		_, err := ReadTileMap(bytes.NewReader(data[:n]))
		assert.Error(t, err, "prefix of length %d", n)
	}
}

func TestTileMapTrim(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		trimmed := NewTileMap(5, 5).Trim()
		assert.Equal(t, 0, trimmed.Width())
		assert.Equal(t, 0, trimmed.Height())
	})

	t.Run("content", func(t *testing.T) {
		m := NewTileMap(10, 8)
		m.SetBit(3, 4, FLOOR_BIT)
		m.SetBit(5, 6, DOOR_N_BIT)

		trimmed := m.Trim()
		// Content spans rows 3-5 and cols 4-6, plus a one-tile border on every side
		assert.Equal(t, 5, trimmed.Width())
		assert.Equal(t, 5, trimmed.Height())

		assert.Equal(t, BitMask(FLOOR_BIT), trimmed.GetBits(1, 1))
		assert.Equal(t, BitMask(DOOR_N_BIT), trimmed.GetBits(3, 3))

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
