package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/efritz/lunar-fever/internal/updates"
)

func TestSignThenVerify(t *testing.T) {
	private, public, err := updates.GenerateKey()
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "manifest.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"files": []}`), 0o644))

	env := map[string]string{signingKeyEnvVar: private, publicKeysEnvVar: public}
	getenv := func(name string) string { return env[name] }

	require.NoError(t, run([]string{"sign", path}, getenv))
	assert.NoError(t, run([]string{"verify", path}, getenv))

	// Another key does not verify it, and that is a refusal and not a failure to run.
	_, other, err := updates.GenerateKey()
	require.NoError(t, err)
	env[publicKeysEnvVar] = other
	assert.ErrorIs(t, run([]string{"verify", path}, getenv), errUnverified)

	// Both keys are accepted when a list holds both.
	env[publicKeysEnvVar] = other + "," + public
	assert.NoError(t, run([]string{"verify", path}, getenv))

	// A manifest changed after it was signed does not verify.
	require.NoError(t, os.WriteFile(path, []byte(`{"files": ["x"]}`), 0o644))
	assert.ErrorIs(t, run([]string{"verify", path}, getenv), errUnverified)
}

func TestSignNeedsAKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "manifest.json")
	require.NoError(t, os.WriteFile(path, []byte("{}"), 0o644))

	none := func(string) string { return "" }
	assert.ErrorContains(t, run([]string{"sign", path}, none), signingKeyEnvVar)
	assert.ErrorContains(t, run([]string{"verify", path}, none), publicKeysEnvVar)
	assert.ErrorContains(t, run(nil, none), "usage")
}

func TestGeneratedKeysAreText(t *testing.T) {
	private, public, err := updates.GenerateKey()
	require.NoError(t, err)

	assert.False(t, strings.ContainsAny(private+public, " \n,"))
}
