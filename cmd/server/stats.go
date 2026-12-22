package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v5"
)

const (
	// statsDir is the directory, inside the one the server keeps its files in, that holds the
	// play stats games sent. Like the feedback, it is not served under /assets (publicFS).
	statsDir = "stats"

	// statsDayLayout is how the day of a file of stats is written: its name is the day the
	// batches in it were received, in UTC, with statsDayExt after it.
	statsDayLayout = "2006-01-02"
	statsDayExt    = ".jsonl"

	// statsSchema is the one version of a batch the server knows. A game that sends another
	// is refused, so a batch that says more than this server reads is never kept as if it did.
	statsSchema = 1

	// maxStatsBody is the most bytes read of a batch, and maxStatsSamples the most samples one
	// may hold: a batch is six samples a minute, and a game that could not send for ten
	// minutes sends them one batch at a time.
	maxStatsBody    = 64 << 10
	maxStatsSamples = 60

	// maxStatsLabel is the most characters of the session, version, and platform a game names.
	maxStatsLabel = 64

	// labelRunes are the characters a session, version, or platform may be written in.
	labelRunes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._"
)

// statsHeader is what a batch says once of the game it is from.
type statsHeader struct {
	Schema        int    `json:"schema"`
	Session       string `json:"session"`
	Seq           int    `json:"seq"`
	Version       string `json:"version"`
	OS            string `json:"os"`
	Arch          string `json:"arch"`
	Map           string `json:"map"`
	SampleEveryMs int64  `json:"sample_every_ms"`
}

// statsSample is what a game was like at one moment of its world's clock (world/playstats in
// the game, which the server does not import). The frame fields are absent in a game that has
// not measured a frame yet.
type statsSample struct {
	ClockMs             int64  `json:"clock_ms"`
	Outcome             string `json:"outcome"`
	Infected            int    `json:"infected"`
	Uninfected          int    `json:"uninfected"`
	Dead                int    `json:"dead"`
	Npcs                int    `json:"npcs"`
	Wary                int    `json:"wary"`
	Watching            int    `json:"watching"`
	SuspicionMax        int    `json:"suspicion_max"`
	SuspicionMean       int    `json:"suspicion_mean"`
	AlarmsRaisedNow     int    `json:"alarms_raised_now"`
	AlarmsRaised        int    `json:"alarms_raised"`
	AlarmsAnswered      int    `json:"alarms_answered"`
	AlarmsCleared       int    `json:"alarms_cleared"`
	NpcsWary            int    `json:"npcs_wary"`
	NpcsAlerted         int    `json:"npcs_alerted"`
	InfectionsStarted   int    `json:"infections_started"`
	InfectionsCompleted int    `json:"infections_completed"`
	Switches            int    `json:"switches"`
	Deaths              int    `json:"deaths"`
	Breaches            int    `json:"breaches"`

	FrameMsP50   *float64 `json:"frame_ms_p50,omitempty"`
	FrameMsP99   *float64 `json:"frame_ms_p99,omitempty"`
	FrameMsMax   *float64 `json:"frame_ms_max,omitempty"`
	UpdateMsP99  *float64 `json:"update_ms_p99,omitempty"`
	FPS          *float64 `json:"fps,omitempty"`
	CPUMs        *float64 `json:"cpu_ms,omitempty"`
	GCPauseMsMax *float64 `json:"gc_pause_ms_max,omitempty"`
}

// statsBatch is what a game posts: the header, and the samples in the order they were taken.
type statsBatch struct {
	statsHeader
	Samples []statsSample `json:"samples"`
}

// storedBatch is a line of a day's file: a batch as it was checked, with when it was received
// and nothing of who sent it.
type storedBatch struct {
	Received time.Time `json:"received"`
	statsBatch
}

var (
	errStatsInvalid = errors.New("the batch is not one the server keeps")
	errStatsFull    = errors.New("the server is holding as much play stats today as it keeps")
)

// invalid returns why a batch is refused, as an error the request is answered 400 with.
func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errStatsInvalid, fmt.Sprintf(format, args...))
}

// check returns why the batch is not one the server keeps, and nil if it is.
func (b statsBatch) check() error {
	h := b.statsHeader
	switch {
	case h.Schema != statsSchema:
		return invalid("schema %d is not %d", h.Schema, statsSchema)
	case !isLabel(h.Session, false):
		return invalid("session is not a name of letters, digits, and dashes")
	case h.Seq < 1:
		return invalid("seq is not a positive number")
	case !isLabel(h.Version, true), !isLabel(h.OS, true), !isLabel(h.Arch, true):
		return invalid("version, os, or arch is not a short name")
	case h.Map != "builtin" && h.Map != "saved":
		return invalid("map is not builtin or saved")
	case h.SampleEveryMs < 1:
		return invalid("sample_every_ms is not a positive number")
	case len(b.Samples) == 0 || len(b.Samples) > maxStatsSamples:
		return invalid("a batch holds from 1 to %d samples", maxStatsSamples)
	}

	for i, sample := range b.Samples {
		if err := sample.check(); err != nil {
			return invalid("sample %d: %s", i, err)
		}
	}

	return nil
}

// check returns why the sample is not one the server keeps: an outcome it does not know, or a
// count or measure that is negative or not a number.
func (s statsSample) check() error {
	if s.Outcome != "playing" && s.Outcome != "won" && s.Outcome != "lost" {
		return errors.New("outcome is not playing, won, or lost")
	}

	counts := []int{
		s.Infected, s.Uninfected, s.Dead, s.Npcs, s.Wary, s.Watching, s.SuspicionMax, s.SuspicionMean,
		s.AlarmsRaisedNow, s.AlarmsRaised, s.AlarmsAnswered, s.AlarmsCleared, s.NpcsWary, s.NpcsAlerted,
		s.InfectionsStarted, s.InfectionsCompleted, s.Switches, s.Deaths, s.Breaches,
	}
	if s.ClockMs < 0 || slices.ContainsFunc(counts, func(n int) bool { return n < 0 }) {
		return errors.New("a count is negative")
	}

	measures := []*float64{s.FrameMsP50, s.FrameMsP99, s.FrameMsMax, s.UpdateMsP99, s.FPS, s.CPUMs, s.GCPauseMsMax}
	for _, measure := range measures {
		if measure != nil && (*measure < 0 || math.IsNaN(*measure) || math.IsInf(*measure, 0)) {
			return errors.New("a frame measure is negative")
		}
	}

	return nil
}

// isLabel returns true for a short name of letters, digits, dots, dashes, and underscores: a
// session id, a version, or a platform. It may be empty if empty is true.
func isLabel(label string, empty bool) bool {
	if label == "" {
		return empty
	}
	if len(label) > maxStatsLabel {
		return false
	}

	return !strings.ContainsFunc(label, func(r rune) bool {
		return !strings.ContainsRune(labelRunes, r)
	})
}

// statsStore appends batches to the file of the day they were received. A lock around each
// append is all that keeps two apart: the server is one process.
type statsStore struct {
	mu          sync.Mutex
	dir         string
	now         func() time.Time
	maxDayBytes int64
	retention   time.Duration

	// day is the day the last batch was appended on, so that the days past keeping are pruned
	// once a day, with the first batch of each.
	day string
}

func newStatsStore(dir string, now func() time.Time, lim limits) *statsStore {
	return &statsStore{dir: filepath.Join(dir, statsDir), now: now, maxDayBytes: int64(lim.statsMaxDayBytes), retention: lim.statsRetention}
}

// add appends a batch, as one line written with one write to a file opened to append, to the
// file of today. A day whose file has grown to its limit takes nothing more.
func (s *statsStore) add(batch statsBatch) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now().UTC()
	line, err := json.Marshal(storedBatch{Received: now, statsBatch: batch})
	if err != nil {
		return err
	}
	line = append(line, '\n')

	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}

	day := now.Format(statsDayLayout)
	if day != s.day {
		s.day = day
		pruneStatsLogged(s.dir, now, s.retention)
	}

	file, err := os.OpenFile(filepath.Join(s.dir, day+statsDayExt), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.Size()+int64(len(line)) > s.maxDayBytes {
		return errStatsFull
	}

	if _, err := file.Write(line); err != nil {
		return err
	}

	return file.Close()
}

// statsDay is a day of stats as the list of them names it.
type statsDay struct {
	Date  string `json:"date"`
	Bytes int64  `json:"bytes"`
}

// days returns the days there are stats of, oldest first.
func (s *statsStore) days() ([]statsDay, error) {
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []statsDay{}, nil
	}
	if err != nil {
		return nil, err
	}

	days := []statsDay{}
	for _, entry := range entries {
		date, ok := statsDate(entry)
		if !ok {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return nil, err
		}

		days = append(days, statsDay{Date: date.Format(statsDayLayout), Bytes: info.Size()})
	}

	return days, nil
}

// open returns the file of a day's stats. A date that is not one is a day that has none.
func (s *statsStore) open(date string) (*os.File, error) {
	if _, err := time.Parse(statsDayLayout, date); err != nil {
		return nil, fs.ErrNotExist
	}

	return os.Open(filepath.Join(s.dir, date+statsDayExt))
}

// statsDate returns the day an entry of the stats directory holds, and false if it is not the
// file of a day.
func statsDate(entry fs.DirEntry) (time.Time, bool) {
	name := entry.Name()
	if !entry.Type().IsRegular() || !strings.HasSuffix(name, statsDayExt) {
		return time.Time{}, false
	}

	date, err := time.Parse(statsDayLayout, strings.TrimSuffix(name, statsDayExt))
	return date, err == nil
}

// statsError turns what the store refused into what the request is answered with.
func statsError(err error) error {
	switch {
	case errors.Is(err, errStatsInvalid):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, errStatsFull):
		return echo.NewHTTPError(http.StatusInsufficientStorage, err.Error())
	default:
		return err
	}
}

// sendStats takes a batch of play stats. Anyone may send one: a game has no password. A field
// the server does not know is refused, and so is anything after the batch.
func sendStats(store *statsStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		decoder := json.NewDecoder(c.Request().Body)
		decoder.DisallowUnknownFields()

		var batch statsBatch
		if err := decoder.Decode(&batch); err != nil {
			// A body past the limit is answered as the limit answers it, and not as a bad batch
			var status *echo.HTTPError
			if errors.As(err, &status) {
				return status
			}

			return statsError(invalid("%s", err))
		}
		if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
			return statsError(invalid("there is more after the batch"))
		}

		if err := batch.check(); err != nil {
			return statsError(err)
		}
		if err := store.add(batch); err != nil {
			return statsError(err)
		}

		return c.NoContent(http.StatusAccepted)
	}
}

func listStats(store *statsStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		days, err := store.days()
		if err != nil {
			return err
		}

		return c.JSON(http.StatusOK, map[string][]statsDay{"days": days})
	}
}

func getStats(store *statsStore) echo.HandlerFunc {
	return func(c *echo.Context) error {
		file, err := store.open(c.Param("date"))
		if errors.Is(err, fs.ErrNotExist) {
			return echo.NewHTTPError(http.StatusNotFound, "there are no stats of that day")
		}
		if err != nil {
			return err
		}
		defer file.Close()

		return c.Stream(http.StatusOK, "application/x-ndjson", file)
	}
}
