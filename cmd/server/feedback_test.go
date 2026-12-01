package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// send sends feedback as a game does, and returns the status it was answered with.
func send(t *testing.T, handler http.Handler, body string) int {
	t.Helper()

	status, _ := request(t, handler, httptest.NewRequest(http.MethodPost, "/feedback", strings.NewReader(body)))
	return status
}

// admin makes a request of the admin routes with the given password.
func admin(t *testing.T, handler http.Handler, password, method, path, body string) (int, string) {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.SetBasicAuth("", password)

	return request(t, handler, req)
}

// listed returns the feedback the server lists.
func listed(t *testing.T, handler http.Handler, query string) feedbackList {
	t.Helper()

	status, body := admin(t, handler, testPassword, http.MethodGet, "/admin/feedback"+query, "")
	require.Equal(t, http.StatusOK, status)

	var list feedbackList
	require.NoError(t, json.Unmarshal([]byte(body), &list))

	return list
}

func TestFeedbackIsKeptAndListed(t *testing.T) {
	server := newTestServer(t, t.TempDir())
	assert.Empty(t, listed(t, server, "").Entries)

	require.Equal(t, http.StatusCreated, send(t, server, `{"text": "  the doors are too slow \n", "version": "v0.1.2", "os": "darwin", "arch": "arm64"}`))
	require.Equal(t, http.StatusCreated, send(t, server, `{"text": "more npcs"}`))

	list := listed(t, server, "")
	require.Len(t, list.Entries, 2)
	assert.Equal(t, 2, list.Reports)

	first := list.Entries[0]
	assert.Equal(t, 1, first.ID)
	assert.Equal(t, "the doors are too slow", first.Text)
	assert.Equal(t, "v0.1.2", first.Version)
	assert.Equal(t, "darwin", first.OS)
	assert.Equal(t, "arm64", first.Arch)
	assert.Equal(t, feedbackNew, first.Status)
	assert.False(t, first.Received.IsZero())
	assert.Equal(t, 2, list.Entries[1].ID)
}

func TestFeedbackThatIsNotKept(t *testing.T) {
	server := newTestServer(t, t.TempDir())

	assert.Equal(t, http.StatusBadRequest, send(t, server, `{"text": "   "}`))
	assert.Equal(t, http.StatusBadRequest, send(t, server, `not json`))
	assert.Equal(t, http.StatusRequestEntityTooLarge, send(t, server, `{"text": "`+strings.Repeat("a", maxFeedbackBody)+`"}`))
	assert.Empty(t, listed(t, server, "").Entries)

	// What a sender says of itself cannot set what only a reader may
	require.Equal(t, http.StatusCreated, send(t, server, `{"text": "`+strings.Repeat("é", maxFeedbackText+10)+`", "status": "triaged", "note": "mine", "id": 99}`))
	entry := listed(t, server, "").Entries[0]
	assert.Equal(t, maxFeedbackText, len([]rune(entry.Text)))
	assert.Equal(t, feedbackNew, entry.Status)
	assert.Empty(t, entry.Note)
	assert.Equal(t, 1, entry.ID)
}

func TestFeedbackIsRefusedWhenFull(t *testing.T) {
	dir := t.TempDir()
	store := newFeedbackStore(dir)
	require.NoError(t, store.change(func(state *feedbackState) error {
		for range maxFeedbackEntries {
			state.Entries = append(state.Entries, feedbackEntry{ID: state.Next, Text: "x", Status: feedbackNew})
			state.Next++
		}

		return nil
	}))

	server := newTestServer(t, dir)
	assert.Equal(t, http.StatusInsufficientStorage, send(t, server, `{"text": "one more"}`))

	status, _ := admin(t, server, testPassword, http.MethodDelete, "/admin/feedback/1", "")
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, http.StatusCreated, send(t, server, `{"text": "one more"}`))
}

func TestFeedbackIsReadOnlyWithThePassword(t *testing.T) {
	dir := t.TempDir()
	server := newTestServer(t, dir)
	require.Equal(t, http.StatusCreated, send(t, server, `{"text": "a secret wish"}`))

	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/admin/feedback"},
		{http.MethodDelete, "/admin/feedback"},
		{http.MethodDelete, "/admin/feedback/1"},
		{http.MethodPatch, "/admin/feedback/1"},
		{http.MethodPost, "/admin/feedback/consolidate"},
	} {
		for _, password := range []string{"", "wrong"} {
			status, body := admin(t, server, password, route.method, route.path, `{}`)
			assert.Equal(t, http.StatusUnauthorized, status, "%s %s", route.method, route.path)
			assert.NotContains(t, body, "a secret wish")
		}
	}

	// The file is in the directory that is served, and is not served
	require.FileExists(t, filepath.Join(dir, feedbackDir, feedbackFile))
	for _, path := range []string{"/assets/feedback/feedback.json", "/assets/feedback/", "/assets/feedback", "/assets/./feedback/feedback.json", "/assets/x/../feedback/feedback.json"} {
		status, body := get(t, server, path)
		assert.Equal(t, http.StatusNotFound, status, path)
		assert.NotContains(t, body, "a secret wish", path)
	}

	assert.Len(t, listed(t, server, "").Entries, 1)
}

func TestFeedbackIsEdited(t *testing.T) {
	server := newTestServer(t, t.TempDir())
	require.Equal(t, http.StatusCreated, send(t, server, `{"text": "doors"}`))
	require.Equal(t, http.StatusCreated, send(t, server, `{"text": "npcs"}`))

	status, _ := admin(t, server, testPassword, http.MethodPatch, "/admin/feedback/1", `{"status": "triaged", "note": "goals.md: faster doors"}`)
	require.Equal(t, http.StatusOK, status)

	triaged := listed(t, server, "?status=triaged").Entries
	require.Len(t, triaged, 1)
	assert.Equal(t, "doors", triaged[0].Text, "what was not named is left as it was")
	assert.Equal(t, "goals.md: faster doors", triaged[0].Note)
	assert.Len(t, listed(t, server, "?status=new").Entries, 1)

	status, _ = admin(t, server, testPassword, http.MethodPatch, "/admin/feedback/1", `{"status": "done"}`)
	assert.Equal(t, http.StatusBadRequest, status)
	status, _ = admin(t, server, testPassword, http.MethodPatch, "/admin/feedback/1", `{"text": " "}`)
	assert.Equal(t, http.StatusBadRequest, status)
	status, _ = admin(t, server, testPassword, http.MethodPatch, "/admin/feedback/7", `{"note": "x"}`)
	assert.Equal(t, http.StatusNotFound, status)
	status, _ = admin(t, server, testPassword, http.MethodPatch, "/admin/feedback/one", `{"note": "x"}`)
	assert.Equal(t, http.StatusNotFound, status)
}

func TestFeedbackIsConsolidated(t *testing.T) {
	server := newTestServer(t, t.TempDir())
	for _, text := range []string{"doors are slow", "something else", "slow doors!", "the doors take forever"} {
		require.Equal(t, http.StatusCreated, send(t, server, fmt.Sprintf(`{"text": %q, "version": "v1"}`, text)))
	}

	status, _ := admin(t, server, testPassword, http.MethodPost, "/admin/feedback/consolidate", `{"ids": [3, 1], "text": "Doors open too slowly"}`)
	require.Equal(t, http.StatusOK, status)

	list := listed(t, server, "")
	require.Len(t, list.Entries, 3)
	assert.Equal(t, 4, list.Reports, "nothing a player wrote is lost")

	merged := list.Entries[0]
	assert.Equal(t, 5, merged.ID, "it stands where the first of them stood, under an id of its own")
	assert.Equal(t, "Doors open too slowly", merged.Text)
	assert.Equal(t, feedbackNew, merged.Status)
	require.Len(t, merged.Sources, 2)
	assert.Equal(t, "doors are slow", merged.Sources[0].Text)
	assert.Equal(t, "v1", merged.Sources[0].Version)
	assert.Equal(t, merged.Sources[0].Received, merged.Received)

	// One made from several gives its sources to the next, and not itself
	status, _ = admin(t, server, testPassword, http.MethodPost, "/admin/feedback/consolidate", `{"ids": [5, 4], "text": "Doors", "note": "three people"}`)
	require.Equal(t, http.StatusOK, status)

	list = listed(t, server, "")
	require.Len(t, list.Entries, 2)
	assert.Equal(t, 4, list.Reports)
	require.Len(t, list.Entries[0].Sources, 3)
	assert.Equal(t, "three people", list.Entries[0].Note)
	for _, source := range list.Entries[0].Sources {
		assert.Empty(t, source.Sources)
	}

	// Nothing is changed by a request that names an entry that is not there, one twice,
	// fewer than two, or no text
	for _, body := range []string{
		`{"ids": [6, 99], "text": "x"}`,
		`{"ids": [6, 6], "text": "x"}`,
		`{"ids": [6], "text": "x"}`,
		`{"ids": [6, 2], "text": " "}`,
		`{`,
	} {
		status, _ = admin(t, server, testPassword, http.MethodPost, "/admin/feedback/consolidate", body)
		assert.Contains(t, []int{http.StatusBadRequest, http.StatusNotFound}, status, body)
	}
	assert.Equal(t, list, listed(t, server, ""))
}

func TestFeedbackIsCleared(t *testing.T) {
	server := newTestServer(t, t.TempDir())
	for _, text := range []string{"one", "two", "three", "four"} {
		require.Equal(t, http.StatusCreated, send(t, server, fmt.Sprintf(`{"text": %q}`, text)))
	}

	status, _ := admin(t, server, testPassword, http.MethodDelete, "/admin/feedback/2", "")
	require.Equal(t, http.StatusOK, status)
	status, _ = admin(t, server, testPassword, http.MethodDelete, "/admin/feedback/2", "")
	assert.Equal(t, http.StatusNotFound, status)

	status, _ = admin(t, server, testPassword, http.MethodPatch, "/admin/feedback/3", `{"status": "triaged"}`)
	require.Equal(t, http.StatusOK, status)

	status, body := admin(t, server, testPassword, http.MethodDelete, "/admin/feedback?status=triaged", "")
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"cleared": 1}`, body)

	left := listed(t, server, "").Entries
	require.Len(t, left, 2)
	assert.Equal(t, []int{1, 4}, []int{left[0].ID, left[1].ID})

	status, body = admin(t, server, testPassword, http.MethodDelete, "/admin/feedback", "")
	require.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"cleared": 2}`, body)
	assert.Empty(t, listed(t, server, "").Entries)

	// An id is not given again once its entry is gone
	require.Equal(t, http.StatusCreated, send(t, server, `{"text": "five"}`))
	assert.Equal(t, 5, listed(t, server, "").Entries[0].ID)
}

// The feedback is on the disk and not in the server, so it is there after a deploy.
func TestFeedbackOutlastsTheServer(t *testing.T) {
	dir := t.TempDir()
	require.Equal(t, http.StatusCreated, send(t, newTestServer(t, dir), `{"text": "kept"}`))

	list := listed(t, newTestServer(t, dir), "")
	require.Len(t, list.Entries, 1)
	assert.Equal(t, "kept", list.Entries[0].Text)

	// Nothing is left beside the file from writing it
	names, err := os.ReadDir(filepath.Join(dir, feedbackDir))
	require.NoError(t, err)
	require.Len(t, names, 1)
}
