package updates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The sha256 of "hello world".
const helloChecksum = "b94d27b9934d3e08a52e52d7da7dabfac484efe37a5380ee9088f7ace2efcde9"

func TestChecksumFromReader(t *testing.T) {
	for _, tc := range []struct {
		name, content, expected string
	}{
		{"empty", "", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"hello world", "hello world", helloChecksum},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checksum, err := checksumFromReader(strings.NewReader(tc.content))
			require.NoError(t, err)
			assert.Equal(t, tc.expected, checksum)
		})
	}
}

func TestChecksumFromPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "binary")
	require.NoError(t, os.WriteFile(path, []byte("hello world"), 0644))

	checksum, err := checksumFromPath(path)
	require.NoError(t, err)
	assert.Equal(t, helloChecksum, checksum)

	_, err = checksumFromPath(filepath.Join(t.TempDir(), "missing"))
	assert.Error(t, err)
}

func TestNewUpdaterSkipsUpdates(t *testing.T) {
	if !skipUpdate {
		t.Skip("NewUpdater fetches the manifest from the network unless updates are skipped")
	}

	updater, err := NewUpdater()
	require.NoError(t, err)

	hasUpdate, err := updater.HasUpdate()
	require.NoError(t, err)
	assert.False(t, hasUpdate)
}

func TestHasUpdate(t *testing.T) {
	// HasUpdate compares against the running binary, which is this test binary
	self, err := checksumFromPath(os.Args[0])
	require.NoError(t, err)

	hasUpdate, err := (&Updater{updateChecksum: self}).HasUpdate()
	require.NoError(t, err)
	assert.False(t, hasUpdate, "the binary is already the update")

	hasUpdate, err = (&Updater{updateChecksum: helloChecksum}).HasUpdate()
	require.NoError(t, err)
	assert.True(t, hasUpdate)
}
