package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/labstack/echo/v5"
)

const (
	// feedbackDir is the directory, inside the one the server keeps its files in, that holds
	// what players have written. The rest of that directory is served to anyone under
	// /assets, and this part of it is not (publicFS).
	feedbackDir = "feedback"

	// feedbackFile is the one file in it, every entry in the order it was received.
	feedbackFile = "feedback.json"

	// maxFeedbackBody is the most bytes read of a request that sends feedback, and
	// maxFeedbackText the most characters of text kept from it.
	maxFeedbackBody = 16 << 10
	maxFeedbackText = 4000

	// maxFeedbackLabel is the most characters kept of the version and platform a game names.
	maxFeedbackLabel = 64

	// maxFeedbackEntries is how many entries are kept. Anyone may send feedback, so this is
	// what stops the disk the releases are on from being filled. Past it, feedback is refused
	// until some is cleared.
	maxFeedbackEntries = 1000
)

// The states of an entry: new as it arrives, and triaged once someone has read it and said
// what became of it.
const (
	feedbackNew     = "new"
	feedbackTriaged = "triaged"
)

// feedbackEntry is something a player wrote, or several such things made into one.
type feedbackEntry struct {
	ID       int       `json:"id"`
	Received time.Time `json:"received"`
	Text     string    `json:"text"`

	// Version, OS, and Arch are what the game that sent it said of itself. An entry made
	// from several has none of its own: its sources carry theirs.
	Version string `json:"version,omitempty"`
	OS      string `json:"os,omitempty"`
	Arch    string `json:"arch,omitempty"`

	Status string `json:"status"`

	// Note is what whoever read the entry wrote on it, such as the goal it became.
	Note string `json:"note,omitempty"`

	// Sources are the entries this one was made from, as they stood, so that consolidating
	// loses nothing a player wrote.
	Sources []feedbackEntry `json:"sources,omitempty"`
}

// reports returns how many things players wrote are in the entry.
func (e feedbackEntry) reports() int {
	if len(e.Sources) == 0 {
		return 1
	}

	total := 0
	for _, source := range e.Sources {
		total += source.reports()
	}

	return total
}

// feedbackState is what the file holds.
type feedbackState struct {
	// Next is the id the next entry is given. An id is never given twice, so that one read
	// from a list still names the same entry, or none, after others are cleared.
	Next    int             `json:"next"`
	Entries []feedbackEntry `json:"entries"`
}

// feedbackStore keeps the feedback in memory and in one file. The server is one process, so
// the entries are read from the file once, the first time they are asked for, and from then
// on the file is only written, when an entry is accepted or managed. A lock around each
// request is all that keeps two apart.
type feedbackStore struct {
	mu   sync.Mutex
	path string
	now  func() time.Time

	// state is what the file holds, once loaded.
	state  feedbackState
	loaded bool
}

func newFeedbackStore(dir string) *feedbackStore {
	return &feedbackStore{path: filepath.Join(dir, feedbackDir, feedbackFile), now: time.Now}
}

var (
	errFeedbackFull    = errors.New("the server is holding as much feedback as it keeps")
	errFeedbackMissing = errors.New("there is no such feedback")
	errFeedbackInvalid = errors.New("the feedback is not something the server keeps")
)

// load reads the file into memory if that has not been done. The lock is held.
func (s *feedbackStore) load() error {
	if s.loaded {
		return nil
	}

	state, err := s.read()
	if err != nil {
		return err
	}

	s.state, s.loaded = state, true
	return nil
}

// change hands the entries to apply, and keeps what it leaves and writes it if apply returns
// no error. Apply works on a copy, so an error of it or of the write leaves the entries as
// they were. The file is written beside itself and renamed into place, so that a server
// stopped midway leaves the old file and not half of the new one.
func (s *feedbackStore) change(apply func(state *feedbackState) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.load(); err != nil {
		return err
	}

	next := feedbackState{Next: s.state.Next, Entries: slices.Clone(s.state.Entries)}
	if err := apply(&next); err != nil {
		return err
	}

	if err := s.write(next); err != nil {
		return err
	}

	s.state = next
	return nil
}

// write replaces the file with state.
func (s *feedbackStore) write(state feedbackState) error {
	contents, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), os.ModePerm); err != nil {
		return err
	}

	temp := s.path + ".tmp"
	if err := os.WriteFile(temp, contents, 0o600); err != nil {
		return err
	}

	return os.Rename(temp, s.path)
}

// read returns what the file holds. No file is no feedback yet.
func (s *feedbackStore) read() (feedbackState, error) {
	state := feedbackState{Next: 1}

	contents, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, err
	}

	return state, json.Unmarshal(contents, &state)
}

// list returns the entries in the given state, or all of them if it is empty.
func (s *feedbackStore) list(status string) ([]feedbackEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.load(); err != nil {
		return nil, err
	}

	entries := []feedbackEntry{}
	for _, entry := range s.state.Entries {
		if status == "" || entry.Status == status {
			entries = append(entries, entry)
		}
	}

	return entries, nil
}

// add keeps something a player wrote.
func (s *feedbackStore) add(entry feedbackEntry) (feedbackEntry, error) {
	entry.Text = clip(strings.TrimSpace(entry.Text), maxFeedbackText)
	if entry.Text == "" {
		return entry, errFeedbackInvalid
	}

	entry.Version = clip(entry.Version, maxFeedbackLabel)
	entry.OS = clip(entry.OS, maxFeedbackLabel)
	entry.Arch = clip(entry.Arch, maxFeedbackLabel)
	entry.Status, entry.Note, entry.Sources = feedbackNew, "", nil

	err := s.change(func(state *feedbackState) error {
		if len(state.Entries) >= maxFeedbackEntries {
			return errFeedbackFull
		}

		entry.ID, entry.Received = state.Next, s.now().UTC()
		state.Next++
		state.Entries = append(state.Entries, entry)

		return nil
	})

	return entry, err
}

// feedbackEdit is what may be changed of an entry. A field that is nil is left as it is.
type feedbackEdit struct {
	Text   *string `json:"text"`
	Status *string `json:"status"`
	Note   *string `json:"note"`
}

// edit changes one entry.
func (s *feedbackStore) edit(id int, edit feedbackEdit) (feedbackEntry, error) {
	var edited feedbackEntry

	err := s.change(func(state *feedbackState) error {
		at := slices.IndexFunc(state.Entries, func(e feedbackEntry) bool { return e.ID == id })
		if at < 0 {
			return errFeedbackMissing
		}

		entry := &state.Entries[at]
		if edit.Text != nil {
			text := strings.TrimSpace(*edit.Text)
			if text == "" {
				return errFeedbackInvalid
			}

			entry.Text = text
		}
		if edit.Status != nil {
			if *edit.Status != feedbackNew && *edit.Status != feedbackTriaged {
				return errFeedbackInvalid
			}

			entry.Status = *edit.Status
		}
		if edit.Note != nil {
			entry.Note = strings.TrimSpace(*edit.Note)
		}

		edited = *entry
		return nil
	})

	return edited, err
}

// consolidate makes one entry of several: the given text, with the entries it was made from
// kept inside it. It stands where the first of them stood. An entry that was itself made
// from others gives those and not itself, so sources are always what players wrote.
func (s *feedbackStore) consolidate(ids []int, text, note string) (feedbackEntry, error) {
	var merged feedbackEntry

	text = strings.TrimSpace(text)
	if text == "" || len(ids) < 2 {
		return merged, errFeedbackInvalid
	}

	err := s.change(func(state *feedbackState) error {
		var sources, kept []feedbackEntry
		first := -1

		for _, entry := range state.Entries {
			if !slices.Contains(ids, entry.ID) {
				kept = append(kept, entry)
				continue
			}
			if first < 0 {
				first = len(kept)
			}

			if len(entry.Sources) > 0 {
				sources = append(sources, entry.Sources...)
			} else {
				sources = append(sources, entry)
			}
		}

		// Every id names an entry, and no entry twice, or nothing is changed.
		found := len(state.Entries) - len(kept)
		slices.Sort(ids)
		if found != len(slices.Compact(ids)) || found != len(ids) {
			return errFeedbackMissing
		}

		received := sources[0].Received
		for _, source := range sources {
			if source.Received.Before(received) {
				received = source.Received
			}
		}

		merged = feedbackEntry{
			ID:       state.Next,
			Received: received,
			Text:     text,
			Status:   feedbackNew,
			Note:     strings.TrimSpace(note),
			Sources:  sources,
		}
		state.Next++
		state.Entries = slices.Insert(kept, first, merged)

		return nil
	})

	return merged, err
}

// remove drops one entry.
func (s *feedbackStore) remove(id int) error {
	return s.change(func(state *feedbackState) error {
		at := slices.IndexFunc(state.Entries, func(e feedbackEntry) bool { return e.ID == id })
		if at < 0 {
			return errFeedbackMissing
		}

		state.Entries = slices.Delete(state.Entries, at, at+1)
		return nil
	})
}

// clear drops the entries in the given state, or all of them if it is empty, and returns
// how many that was.
func (s *feedbackStore) clear(status string) (int, error) {
	cleared := 0

	err := s.change(func(state *feedbackState) error {
		before := len(state.Entries)
		state.Entries = slices.DeleteFunc(state.Entries, func(e feedbackEntry) bool {
			return status == "" || e.Status == status
		})
		cleared = before - len(state.Entries)

		return nil
	})

	return cleared, err
}

// clip returns at most limit characters of text, and never part of one.
func clip(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}

	return string([]rune(text)[:limit])
}

// feedbackError turns what the store refused into what the request is answered with.
func feedbackError(err error) error {
	switch {
	case errors.Is(err, errFeedbackInvalid):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, errFeedbackMissing):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, errFeedbackFull):
		return echo.NewHTTPError(http.StatusInsufficientStorage, err.Error())
	default:
		return err
	}
}

// decodeJSON reads the body of a request as one JSON value.
func decodeJSON(c *echo.Context, into any) error {
	if err := json.NewDecoder(c.Request().Body).Decode(into); err != nil {
		return echo.ErrBadRequest.Wrap(err)
	}

	return nil
}

// sendFeedback takes what a player wrote. Anyone may send it: a game has no password.
func sendFeedback(store *feedbackStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var sent struct {
			Text    string `json:"text"`
			Version string `json:"version"`
			OS      string `json:"os"`
			Arch    string `json:"arch"`
		}
		if err := decodeJSON(c, &sent); err != nil {
			return err
		}

		entry, err := store.add(feedbackEntry{Text: sent.Text, Version: sent.Version, OS: sent.OS, Arch: sent.Arch})
		if err != nil {
			return feedbackError(err)
		}

		// The sender is told that it was kept and nothing of what else is.
		return c.JSON(http.StatusCreated, map[string]int{"id": entry.ID})
	}
}

// feedbackList is what the list of feedback is answered with.
type feedbackList struct {
	// Reports is how many things players wrote are in the entries, counting those an entry
	// was made from.
	Reports int             `json:"reports"`
	Entries []feedbackEntry `json:"entries"`
}

func listFeedback(store *feedbackStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		entries, err := store.list(c.QueryParam("status"))
		if err != nil {
			return err
		}

		list := feedbackList{Entries: entries}
		for _, entry := range entries {
			list.Reports += entry.reports()
		}

		return c.JSON(http.StatusOK, list)
	}
}

func consolidateFeedback(store *feedbackStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		var asked struct {
			IDs  []int  `json:"ids"`
			Text string `json:"text"`
			Note string `json:"note"`
		}
		if err := decodeJSON(c, &asked); err != nil {
			return err
		}

		entry, err := store.consolidate(asked.IDs, asked.Text, asked.Note)
		if err != nil {
			return feedbackError(err)
		}

		return c.JSON(http.StatusOK, entry)
	}
}

// feedbackID returns the id a request names in its path.
func feedbackID(c *echo.Context) (int, error) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return 0, feedbackError(errFeedbackMissing)
	}

	return id, nil
}

func editFeedback(store *feedbackStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		id, err := feedbackID(c)
		if err != nil {
			return err
		}

		var edit feedbackEdit
		if err := decodeJSON(c, &edit); err != nil {
			return err
		}

		entry, err := store.edit(id, edit)
		if err != nil {
			return feedbackError(err)
		}

		return c.JSON(http.StatusOK, entry)
	}
}

func removeFeedback(store *feedbackStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		id, err := feedbackID(c)
		if err != nil {
			return err
		}
		if err := store.remove(id); err != nil {
			return feedbackError(err)
		}

		return c.JSON(http.StatusOK, map[string]int{"cleared": 1})
	}
}

func clearFeedback(store *feedbackStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		cleared, err := store.clear(c.QueryParam("status"))
		if err != nil {
			return err
		}

		return c.JSON(http.StatusOK, map[string]int{"cleared": cleared})
	}
}

// publicFS is the directory the server keeps its files in, as anyone may read it: all of it
// but the feedback and the play stats.
type publicFS struct {
	fs.FS
}

func (f publicFS) Open(name string) (fs.File, error) {
	for _, private := range []string{feedbackDir, statsDir} {
		if name == private || strings.HasPrefix(name, private+"/") {
			return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
		}
	}

	return f.FS.Open(name)
}
