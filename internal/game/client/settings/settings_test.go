package settings

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestASettingWrittenIsReadBack(t *testing.T) {
	store := At(filepath.Join(t.TempDir(), "lunar-fever"))

	require.NoError(t, store.Write(Settings{SharePlayStats: true}))
	assert.Equal(t, Settings{SharePlayStats: true}, store.Read())

	content, err := os.ReadFile(store.Path())
	require.NoError(t, err)
	assert.JSONEq(t, `{"share_play_stats": true}`, string(content))

	require.NoError(t, store.Write(Settings{}))
	assert.Equal(t, Settings{}, store.Read())

	entries, err := os.ReadDir(filepath.Dir(store.Path()))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "nothing is left beside the file")
}

func TestAFileThatIsMissingOrCannotBeReadIsEveryDefault(t *testing.T) {
	store := At(t.TempDir())
	assert.Equal(t, Settings{}, store.Read(), "missing")

	require.NoError(t, os.WriteFile(store.Path(), []byte("{not json"), 0o644))
	assert.Equal(t, Settings{}, store.Read(), "not JSON")

	require.NoError(t, os.WriteFile(store.Path(), []byte(`{"share_play_stats": "yes"}`), 0o644))
	assert.Equal(t, Settings{}, store.Read(), "a value of the wrong kind")

	assert.Equal(t, Settings{}, Store{}.Read(), "no configuration directory")
	assert.Error(t, Store{}.Write(Settings{SharePlayStats: true}))
}

func TestTheDefaultStoreIsInTheUserConfigurationDirectory(t *testing.T) {
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Skip("no configuration directory here")
	}

	assert.Equal(t, filepath.Join(dir, "lunar-fever", "settings.json"), Default().Path())
}
