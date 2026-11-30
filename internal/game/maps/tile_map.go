package maps

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"

	"github.com/efritz/lunar-fever/internal/constants"
)

type TileBitIndex int64

const (
	FloorBit TileBitIndex = iota
	InteriorWallNBit
	InteriorWallSBit
	InteriorWallEBit
	InteriorWallWBit
	ExteriorWallNBit
	ExteriorWallSBit
	ExteriorWallEBit
	ExteriorWallWBit
	ExteriorCornerConvexNWBit
	ExteriorCornerConvexNEBit
	ExteriorCornerConvexSWBit
	ExteriorCornerConvexSEBit
	ExteriorCornerConcaveNWBit
	ExteriorCornerConcaveNEBit
	ExteriorCornerConcaveSEBit
	ExteriorCornerConcaveSWBit
	TerminusSWBit
	TerminusNWBit
	TerminusSEBit
	TerminusNEBit
	DoorNBit
	DoorEBit
	DoorSBit
	DoorWBit
	FixtureWallNBit
	FixtureWallSBit
	FixtureWallEBit
	FixtureWallWBit
)

var TileBitIndexes = []TileBitIndex{
	FloorBit,
	InteriorWallNBit,
	InteriorWallSBit,
	InteriorWallEBit,
	InteriorWallWBit,
	ExteriorWallNBit,
	ExteriorWallSBit,
	ExteriorWallEBit,
	ExteriorWallWBit,
	ExteriorCornerConvexNWBit,
	ExteriorCornerConvexNEBit,
	ExteriorCornerConvexSWBit,
	ExteriorCornerConvexSEBit,
	ExteriorCornerConcaveNWBit,
	ExteriorCornerConcaveNEBit,
	ExteriorCornerConcaveSEBit,
	ExteriorCornerConcaveSWBit,
	DoorNBit,
	DoorEBit,
	DoorSBit,
	DoorWBit,
	TerminusSWBit,
	TerminusNWBit,
	TerminusSEBit,
	TerminusNEBit,
}

type Fixture struct {
	AtlasRow   int
	AtlasCol   int
	TileWidth  int
	TileHeight int
	Bit        FixtureBit
}

type FixtureBit int64

const (
	FixtureNone FixtureBit = iota
	FixtureBench
	FixtureChair
	FixtureGiantThing
)

var Fixtures = []Fixture{
	{0, 0, 1, 1, FixtureNone},
	{0, 0, 1, 2, FixtureBench},
	{2, 0, 1, 1, FixtureChair},
	{4, 0, 2, 2, FixtureGiantThing},
}

// BitMask returns the tile bits with each of the given indexes set.
func BitMask(indexes ...TileBitIndex) int64 {
	var val int64
	for _, index := range indexes {
		val |= 1 << index
	}

	return val
}

// TileMap is a grid of tiles, each constants.TileSize on a side.
type TileMap struct {
	width  int
	height int
	data   []int64
}

// ErrTileSize is returned for a map that was saved with tiles of another size. The size of a
// tile is fixed (constants.TileSize): the navigation mesh, the bodies, and the art are all
// built for it.
var ErrTileSize = errors.New("the map was saved with a tile size this game does not use")

func ReadTileMap(r io.Reader) (*TileMap, error) {
	byteReader := bufio.NewReader(r)

	width, err := binary.ReadVarint(byteReader)
	if err != nil {
		return nil, err
	}

	height, err := binary.ReadVarint(byteReader)
	if err != nil {
		return nil, err
	}

	gridSize, err := binary.ReadVarint(byteReader)
	if err != nil {
		return nil, err
	}

	if gridSize != constants.TileSize {
		return nil, fmt.Errorf("%w: %d, want %d", ErrTileSize, gridSize, constants.TileSize)
	}

	m := NewTileMap(int(width), int(height))
	for i := 0; i < len(m.data); i++ {
		val, err := binary.ReadVarint(byteReader)
		if err != nil {
			return nil, err
		}

		m.data[i] = val
	}

	return m, nil
}

func WriteTileMap(m *TileMap, w io.Writer) error {
	var buf []byte
	buf = binary.AppendVarint(buf, int64(m.width))
	buf = binary.AppendVarint(buf, int64(m.height))
	// The file has always recorded the size of a tile, so it still does
	buf = binary.AppendVarint(buf, constants.TileSize)

	for _, val := range m.data {
		buf = binary.AppendVarint(buf, int64(val))
	}

	_, err := w.Write(buf)
	return err
}

func NewTileMap(width, height int) *TileMap {
	return &TileMap{
		width:  width,
		height: height,
		data:   make([]int64, width*height),
	}
}

func (m *TileMap) Width() int {
	return m.width
}

func (m *TileMap) Height() int {
	return m.height
}

func (m *TileMap) GetBit(row, col int, bitIndex TileBitIndex) bool {
	return m.GetAllBits(row, col, bitIndex)
}

func (m *TileMap) GetAllBits(row, col int, bitIndexes ...TileBitIndex) bool {
	bits := m.GetBits(row, col)

	for _, bit := range bitIndexes {
		if bits&(1<<bit) == 0 {
			return false
		}
	}

	return true
}

// GetBits returns the bits of the tile at (row, col), or zero for a tile outside the map.
func (m *TileMap) GetBits(row, col int) int64 {
	if !m.inBounds(row, col) {
		return 0
	}

	return m.data[m.bitsetIndex(row, col)]
}

func (m *TileMap) GetFixture(row, col int) (Fixture, bool) {
	if fixtureBits := m.GetBits(row, col) >> 48; fixtureBits > 0 {
		return Fixtures[fixtureBits], true
	}

	return Fixture{}, false
}

func (m *TileMap) SetFixture(row, col int, Fixture Fixture) {
	m.SetBits(row, col, (m.GetBits(row, col)&0x0000FFFFFFFFFFFF)|(int64(Fixture.Bit)<<48))
}

func (m *TileMap) SetBit(row, col int, bitIndex TileBitIndex) {
	m.SetBits(row, col, m.GetBits(row, col)|(1<<bitIndex))
}

// SetBits sets the bits of the tile at (row, col). Writes to tiles outside the map are dropped,
// so that edits touching a neighbor of an edge tile need not check for it.
func (m *TileMap) SetBits(row, col int, val int64) {
	if !m.inBounds(row, col) {
		return
	}

	m.data[m.bitsetIndex(row, col)] = val
}

func (m *TileMap) ClearBit(row, col int, bitIndex TileBitIndex) {
	m.SetBits(row, col, m.GetBits(row, col) & ^(1<<bitIndex))
}

func (m *TileMap) ClearBits(row, col int) {
	m.SetBits(row, col, 0)
}

func (m *TileMap) ClearAll() {
	for i := range m.data {
		m.data[i] = 0
	}
}

func (m *TileMap) inBounds(row, col int) bool {
	return row >= 0 && row < m.height && col >= 0 && col < m.width
}

func (m *TileMap) bitsetIndex(row, col int) int {
	return col*m.height + row
}

// Clone returns a map with the same tiles that shares nothing with this one.
func (m *TileMap) Clone() *TileMap {
	return &TileMap{width: m.width, height: m.height, data: slices.Clone(m.data)}
}

func (m *TileMap) Trim() *TileMap {
	minRow, maxRow := math.MaxInt, -1
	minCol, maxCol := math.MaxInt, -1

	for col := 0; col < m.Width(); col++ {
		for row := 0; row < m.Height(); row++ {
			if m.GetBits(row, col) != 0 {
				minRow = min(minRow, row)
				maxRow = max(maxRow, row)
				minCol = min(minCol, col)
				maxCol = max(maxCol, col)
			}
		}
	}

	if maxRow < 0 || maxCol < 0 {
		return NewTileMap(0, 0)
	}

	const borderSize = 1
	const padding = 2 * borderSize

	trimmed := NewTileMap((maxCol-minCol+1)+padding, (maxRow-minRow+1)+padding)

	for row := minRow; row <= maxRow; row++ {
		for col := minCol; col <= maxCol; col++ {
			trimmed.SetBits(
				row-minRow+borderSize,
				col-minCol+borderSize,
				m.GetBits(row, col),
			)
		}
	}

	return trimmed
}
