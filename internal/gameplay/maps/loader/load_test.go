package loader

import (
	"bytes"
	"os"
	"testing"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// inTempDir runs the test from an empty temporary directory, as the loader reads and
// writes a path relative to the working directory.
func inTempDir(t *testing.T) string {
	t.Helper()

	wd, err := os.Getwd()
	require.NoError(t, err)

	dir := t.TempDir()
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(wd) })

	return dir
}

func TestReadTileMapMissingFile(t *testing.T) {
	inTempDir(t)

	_, err := ReadTileMap()
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestWriteReadRoundTrip(t *testing.T) {
	inTempDir(t)

	m := maps.NewTileMap(4, 3, 64)
	m.SetBit(1, 1, maps.FLOOR_BIT)
	m.SetBit(1, 1, maps.INTERIOR_WALL_N_BIT)
	m.SetBit(2, 3, maps.DOOR_E_BIT)
	m.SetFixture(1, 1, maps.Fixtures[maps.FIXTURE_BENCH])

	require.NoError(t, Write(m))

	read, err := ReadTileMap()
	require.NoError(t, err)
	assert.Equal(t, m, read)
}

func TestWriteOverwritesLargerMap(t *testing.T) {
	inTempDir(t)

	large := maps.NewTileMap(10, 10, 64)
	for col := 0; col < 10; col++ {
		for row := 0; row < 10; row++ {
			large.SetBits(row, col, -1)
		}
	}
	require.NoError(t, Write(large))

	small := maps.NewTileMap(2, 2, 64)
	small.SetBit(0, 1, maps.FLOOR_BIT)
	require.NoError(t, Write(small))

	// The file holds only the smaller map, with nothing of the larger one left after it.
	var encoded bytes.Buffer
	require.NoError(t, maps.WriteTileMap(small, &encoded))
	contents, err := os.ReadFile(tempPath)
	require.NoError(t, err)
	assert.Equal(t, encoded.Bytes(), contents)

	read, err := ReadTileMap()
	require.NoError(t, err)
	assert.Equal(t, small, read)
}

func TestReadTileMapCorruptFile(t *testing.T) {
	inTempDir(t)

	require.NoError(t, os.WriteFile(tempPath, []byte{0x04}, 0o644))

	_, err := ReadTileMap()
	assert.Error(t, err)
}
