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
	// Sprite is the name of the sprite the fixture is drawn with, which the client finds in
	// the atlas. FixtureNone has none.
	Sprite     string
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
	FixtureCrate
	FixtureLocker
	FixtureConsole
	FixtureTable
)

var Fixtures = []Fixture{
	{"", 1, 1, FixtureNone},
	{"world/fixture/bench", 1, 2, FixtureBench},
	{"world/fixture/chair", 1, 1, FixtureChair},
	{"world/fixture/giant_thing", 2, 2, FixtureGiantThing},
	{"world/fixture/crate", 1, 1, FixtureCrate},
	{"world/fixture/locker", 1, 1, FixtureLocker},
	{"world/fixture/console", 1, 1, FixtureConsole},
	{"world/fixture/table", 1, 2, FixtureTable},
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

// MaxTileMapSide is the most tiles a map that is read or written has along a side. The
// default map is 33 by 23 and the editor starts at fifty a side, so this is far past any map
// that was drawn: 1024 tiles are 64 windows across. It is here so that a file that is not a
// map cannot ask for more memory than the largest map takes, which is 8 MB.
const MaxTileMapSide = 1024

// ErrMapSize is returned for a map with a side that is negative or longer than
// MaxTileMapSide, which no map that was saved has.
var ErrMapSize = errors.New("the map has a size this game does not read or write")

// ReadTileMap reads the tiles of a map that WriteTileMap or WriteMap wrote. A file that is
// not one, or that was cut short, is an error: its width and height are checked against
// MaxTileMapSide and against the data that follows them before anything is made of that
// size. What follows the last tile is not read: ReadMap reads the items there.
func ReadTileMap(r io.Reader) (*TileMap, error) {
	m, _, err := readTiles(r)
	return m, err
}

// readTiles reads the tiles of a map, and returns what follows the last of them.
func readTiles(r io.Reader) (*TileMap, []byte, error) {
	byteReader := bufio.NewReader(r)

	width, err := binary.ReadVarint(byteReader)
	if err != nil {
		return nil, nil, err
	}

	height, err := binary.ReadVarint(byteReader)
	if err != nil {
		return nil, nil, err
	}

	gridSize, err := binary.ReadVarint(byteReader)
	if err != nil {
		return nil, nil, err
	}

	if gridSize != constants.TileSize {
		return nil, nil, fmt.Errorf("%w: %d, want %d", ErrTileSize, gridSize, constants.TileSize)
	}

	if err := checkSize(width, height); err != nil {
		return nil, nil, err
	}

	// A tile takes at least one byte and at most MaxVarintLen64, and the sections after the
	// tiles no more than maxSectionBytes, so no more than that is read, and fewer bytes
	// than tiles is a file that was cut short.
	tiles := width * height
	data, err := io.ReadAll(io.LimitReader(byteReader, tiles*binary.MaxVarintLen64+maxSectionBytes(tiles)))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(data)) < tiles {
		return nil, nil, fmt.Errorf(
			"%d by %d tiles with %d bytes after them: %w",
			width, height, len(data), io.ErrUnexpectedEOF,
		)
	}

	m := NewTileMap(int(width), int(height))
	for i := range m.data {
		val, n := binary.Varint(data)
		if n == 0 {
			return nil, nil, fmt.Errorf("tile %d of %d: %w", i, tiles, io.ErrUnexpectedEOF)
		}
		if n < 0 {
			return nil, nil, fmt.Errorf("tile %d of %d: the value does not fit in 64 bits", i, tiles)
		}

		m.data[i] = val
		data = data[n:]
	}

	return m, data, nil
}

// WriteTileMap writes the tiles of a map for ReadTileMap, with nothing after them. It
// refuses a map that ReadTileMap would, so that nothing is saved that cannot be read back.
func WriteTileMap(m *TileMap, w io.Writer) error {
	buf, err := appendTiles(nil, m)
	if err != nil {
		return err
	}

	_, err = w.Write(buf)
	return err
}

// appendTiles appends the tiles of a map as they are written to a file.
func appendTiles(buf []byte, m *TileMap) ([]byte, error) {
	if err := checkSize(int64(m.width), int64(m.height)); err != nil {
		return nil, err
	}

	buf = binary.AppendVarint(buf, int64(m.width))
	buf = binary.AppendVarint(buf, int64(m.height))
	// The file has always recorded the size of a tile, so it still does
	buf = binary.AppendVarint(buf, constants.TileSize)

	for _, val := range m.data {
		buf = binary.AppendVarint(buf, int64(val))
	}

	return buf, nil
}

// checkSize returns ErrMapSize for a width or height that a saved map cannot have.
func checkSize(width, height int64) error {
	if width < 0 || width > MaxTileMapSide || height < 0 || height > MaxTileMapSide {
		return fmt.Errorf("%w: %d by %d tiles, at most %d a side", ErrMapSize, width, height, MaxTileMapSide)
	}

	return nil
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

// Equal reports whether the other map has the same size and the same tiles.
func (m *TileMap) Equal(other *TileMap) bool {
	return m.width == other.width && m.height == other.height && slices.Equal(m.data, other.data)
}

// Trim returns the part of the map that has anything on it, with a tile to spare around
// it.
func (m *TileMap) Trim() *TileMap {
	trimmed, _, _ := m.TrimShift()
	return trimmed
}

// TrimShift returns what Trim does, and how far down and right a tile of this map lies in
// it, which is not a positive number of tiles unless the map had nothing in its first row
// or column. Whatever is placed by tile on the map, such as its items, moves by as much.
func (m *TileMap) TrimShift() (trimmed *TileMap, dRow, dCol int) {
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
		return NewTileMap(0, 0), 0, 0
	}

	const borderSize = 1
	const padding = 2 * borderSize

	trimmed = NewTileMap((maxCol-minCol+1)+padding, (maxRow-minRow+1)+padding)

	for row := minRow; row <= maxRow; row++ {
		for col := minCol; col <= maxCol; col++ {
			trimmed.SetBits(
				row-minRow+borderSize,
				col-minCol+borderSize,
				m.GetBits(row, col),
			)
		}
	}

	return trimmed, borderSize - minRow, borderSize - minCol
}
