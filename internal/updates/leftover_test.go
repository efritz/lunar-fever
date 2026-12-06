package updates

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Windows cannot remove the binary of a running game, so an update leaves it beside the new
// one and the game that is restarted into removes it. That leftover is made here as it is
// there, and the cleanup is tested on every platform.
func TestRemoveOldBinaryOfRemovesTheLeftoverOfAnUpdate(t *testing.T) {
	targetPath := binaryDir(t)
	oldPath := oldBinaryPath(targetPath)
	require.NoError(t, os.WriteFile(oldPath, []byte("old"), 0o755))

	removeOldBinaryOf(targetPath)

	assert.NoFileExists(t, oldPath)
	assertFile(t, targetPath, "old")
}

func TestRemoveOldBinaryOfWithNothingLeftIsNotAnError(t *testing.T) {
	targetPath := binaryDir(t)

	removeOldBinaryOf(targetPath)

	assertFile(t, targetPath, "old")
}
