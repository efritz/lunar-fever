package savedmap

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// inTempDir runs the test from an empty temporary directory, as the map is read from and
// written to a path relative to the working directory.
func inTempDir(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

func TestReadWithNoFileFindsNothing(t *testing.T) {
	inTempDir(t)

	tileMap, found, err := Read()
	require.NoError(t, err)
	assert.False(t, found)
	assert.Nil(t, tileMap)
}

func TestWriteReadRoundTrip(t *testing.T) {
	inTempDir(t)

	m := maps.NewTileMap(4, 3)
	m.SetBit(1, 1, maps.FloorBit)
	m.SetBit(1, 1, maps.InteriorWallNBit)
	m.SetBit(2, 3, maps.DoorEBit)
	m.SetFixture(1, 1, maps.Fixtures[maps.FixtureBench])

	require.NoError(t, Write(m))

	read, found, err := Read()
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, m, read)
}

func TestWriteOverwritesLargerMap(t *testing.T) {
	inTempDir(t)

	large := maps.NewTileMap(10, 10)
	for col := range 10 {
		for row := range 10 {
			large.SetBits(row, col, -1)
		}
	}
	require.NoError(t, Write(large))

	small := maps.NewTileMap(2, 2)
	small.SetBit(0, 1, maps.FloorBit)
	require.NoError(t, Write(small))

	// The file holds only the smaller map, with nothing of the larger one left after it.
	var encoded bytes.Buffer
	require.NoError(t, maps.WriteTileMap(small, &encoded))
	contents, err := os.ReadFile(Path)
	require.NoError(t, err)
	assert.Equal(t, encoded.Bytes(), contents)

	read, found, err := Read()
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, small, read)
}

// A file that is there and cannot be read is never taken for no file: the error names it
// and says what was wrong with it.
func TestReadFileThatCannotBeReadIsAnError(t *testing.T) {
	var wrongTileSize []byte
	for _, v := range []int64{1, 1, constants.TileSize + 1, 0} {
		wrongTileSize = binary.AppendVarint(wrongTileSize, v)
	}

	for _, testCase := range []struct {
		name     string
		write    func(t *testing.T)
		contains string
		is       error
	}{
		{
			name:     "truncated",
			write:    func(t *testing.T) { require.NoError(t, os.WriteFile(Path, []byte{0x04}, 0o644)) },
			contains: "EOF",
		},
		{
			name:     "empty",
			write:    func(t *testing.T) { require.NoError(t, os.WriteFile(Path, nil, 0o644)) },
			contains: "EOF",
		},
		{
			name:     "another tile size",
			write:    func(t *testing.T) { require.NoError(t, os.WriteFile(Path, wrongTileSize, 0o644)) },
			contains: "tile size",
			is:       maps.ErrTileSize,
		},
		{
			name:     "a directory",
			write:    func(t *testing.T) { require.NoError(t, os.Mkdir(Path, 0o755)) },
			contains: "directory",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			inTempDir(t)
			testCase.write(t)

			tileMap, found, err := Read()
			require.Error(t, err)
			assert.False(t, found)
			assert.Nil(t, tileMap)
			assert.NotErrorIs(t, err, os.ErrNotExist)
			assert.Contains(t, err.Error(), "read saved map")
			assert.Contains(t, err.Error(), Path)
			assert.Contains(t, err.Error(), testCase.contains)
			if testCase.is != nil {
				assert.ErrorIs(t, err, testCase.is)
			}
		})
	}
}
