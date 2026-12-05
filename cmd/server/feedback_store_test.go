package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fullStore returns a store at the most entries it keeps, each of the size of a long piece of
// feedback.
func fullStore(tb testing.TB, dir string) *feedbackStore {
	tb.Helper()

	store := newFeedbackStore(dir)
	text := strings.Repeat("x", maxFeedbackText)
	require.NoError(tb, store.change(func(state *feedbackState) error {
		for range maxFeedbackEntries {
			state.Entries = append(state.Entries, feedbackEntry{ID: state.Next, Text: text, Status: feedbackNew})
			state.Next++
		}

		return nil
	}))

	return store
}

// The entries are in memory once they are loaded, so a post at capacity is refused without
// reading or writing the disk.
func TestFeedbackAtCapacityIsRefusedWithoutIO(t *testing.T) {
	dir := t.TempDir()
	store := fullStore(t, dir)

	require.NoError(t, os.RemoveAll(filepath.Join(dir, feedbackDir)))

	_, err := store.add(feedbackEntry{Text: "one more"})
	require.ErrorIs(t, err, errFeedbackFull)
	assert.NoDirExists(t, filepath.Join(dir, feedbackDir), "nothing was written")
}

// An entry that was accepted is in the file for a server that starts again, and one that
// failed to be written is not kept in memory either.
func TestFeedbackFailedWriteIsNotKept(t *testing.T) {
	dir := t.TempDir()
	store := newFeedbackStore(dir)
	_, err := store.add(feedbackEntry{Text: "first"})
	require.NoError(t, err)

	// A directory where the temporary file goes makes the write fail.
	require.NoError(t, os.Mkdir(store.path+".tmp", os.ModePerm))
	_, err = store.add(feedbackEntry{Text: "second"})
	require.Error(t, err)

	entries, err := store.list("")
	require.NoError(t, err)
	assert.Len(t, entries, 1)

	require.NoError(t, os.Remove(store.path+".tmp"))
	added, err := store.add(feedbackEntry{Text: "third"})
	require.NoError(t, err)
	assert.Equal(t, 2, added.ID, "the id of the failed entry was not used")

	again, err := newFeedbackStore(dir).list("")
	require.NoError(t, err)
	assert.Len(t, again, 2)
}

// BenchmarkFeedbackPostAtCapacity is a post that is refused for the box being full, of
// entries as long as they are let be.
func BenchmarkFeedbackPostAtCapacity(b *testing.B) {
	store := fullStore(b, b.TempDir())

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_, _ = store.add(feedbackEntry{Text: "one more"})
	}
}
