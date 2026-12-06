//go:build !windows

package updates

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The binary that an update puts in place is started as a process of its own and not run in
// place of this one, so that this one is still here to end.
func TestStartNextRunsTheBinaryAsAProcessOfItsOwn(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "started")
	script := filepath.Join(dir, "game")

	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho \"$$\" > '"+marker+"'\n"), 0o755))

	require.NoError(t, startNext(script))

	assert.Eventually(t, func() bool {
		contents, err := os.ReadFile(marker)
		return err == nil && len(contents) > 0
	}, 5*time.Second, 10*time.Millisecond, "the binary ran")

	contents, err := os.ReadFile(marker)
	require.NoError(t, err)
	pid, err := strconv.Atoi(strings.TrimSpace(string(contents)))
	require.NoError(t, err)
	assert.NotEqual(t, os.Getpid(), pid, "and it is not this process")
}

func TestStartNextFailsWhenThereIsNoBinary(t *testing.T) {
	assert.Error(t, startNext(filepath.Join(t.TempDir(), "missing")))
}
