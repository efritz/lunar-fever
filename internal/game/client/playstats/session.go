// Package playstats sends the release server, while a player who opted in plays, batches of
// play stats: samples of the world counted by world/playstats, with how smooth the frames
// were. A Session is one run of the binary and outlives the games played in it; a StatsSystem
// is one game's, and takes its samples; a Sender posts the batches off the game's thread.
// Nothing of it ever makes the game wait.
package playstats

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"runtime"
	"time"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/updates"
)

// EnvVar turns play stats on for this run when it is "on". It is for the owner and for tests.
const EnvVar = "LUNAR_FEVER_STATS"

// maxRates is the most seconds of rates the session keeps between two samples. A sample is
// ten seconds of the world's clock, which a long pause stretches; past this the oldest go.
const maxRates = 600

// Session is the play stats of one run of the binary, from launch to exit: its random id,
// kept nowhere, the number of the last batch, whether play stats are on, the sender while they
// are, and the rates the window reported since the last sample. It is used on the game's
// thread only.
type Session struct {
	id   string
	post func(batch []byte) error

	version, os, arch string

	// on says whether play stats are on, and sender is the sender while they are, nil while
	// they are off.
	on     bool
	sender *Sender

	// seq is the number of the last batch made, from 1, whether or not it was sent, so that a
	// gap the server sees is a batch lost.
	seq int

	// playing is true while a game's stats system is running, and rates is what the window
	// reported since its last sample, which is kept only then.
	playing bool
	rates   []window.Rates
}

// NewSession returns the session of this run, with play stats off. Its batches are posted with
// post, which is updates.SendStats in the game.
func NewSession(post func(batch []byte) error) *Session {
	return &Session{
		id:      newSessionID(),
		post:    post,
		version: label(updates.Version()),
		os:      label(runtime.GOOS),
		arch:    label(runtime.GOARCH),
	}
}

// newSessionID returns 16 random bytes in hex. Nothing of the machine or the player is in it.
func newSessionID() string {
	var id [16]byte
	_, _ = rand.Read(id[:])

	return hex.EncodeToString(id[:])
}

// ID returns the session's id.
func (s *Session) ID() string {
	return s.id
}

// On returns true while play stats are on.
func (s *Session) On() bool {
	return s.on
}

// SetOn turns play stats on, which starts a sender, or off, which stops the sender at once and
// drops what it holds.
func (s *Session) SetOn(on bool) {
	if on == s.on {
		return
	}

	s.on = on
	if on {
		s.sender = NewSender(s.post)
	} else {
		s.sender.Stop()
		s.sender = nil
		s.rates = nil
	}
}

// Status returns what the sender has done since play stats were last turned on, and the zero
// status while they are off.
func (s *Session) Status() SenderStatus {
	if s.sender == nil {
		return SenderStatus{}
	}

	return s.sender.Status()
}

// Describe returns a line of what play stats are doing, for the console.
func (s *Session) Describe() string {
	if !s.on {
		return fmt.Sprintf("play stats off (session %s)", s.id)
	}

	status := s.Status()
	line := fmt.Sprintf("play stats on (session %s): %d sent, %d dropped, %d queued", s.id, status.Sent, status.Dropped, status.Queued)
	if status.Stopped {
		line += ", stopped by the server"
	}
	if status.LastErr != "" {
		line += "; last error: " + status.LastErr
	}

	return line
}

// AddRates keeps how fast the game went over the last second for the next sample, while a game
// is played and play stats are on. It is what the window's OnRates is told.
func (s *Session) AddRates(rates window.Rates) {
	if !s.playing || !s.on {
		return
	}

	s.rates = append(s.rates, rates)
	if len(s.rates) > maxRates {
		s.rates = s.rates[1:]
	}
}

// takeRates returns the rates since it was last called, and forgets them.
func (s *Session) takeRates() []window.Rates {
	rates := s.rates
	s.rates = nil

	return rates
}

// send makes a batch of the samples and offers it to the sender, and does nothing while play
// stats are off or with no samples. It never waits.
func (s *Session) send(mapName Map, samples []sample) {
	if !s.on || len(samples) == 0 {
		return
	}

	s.seq++
	body, err := json.Marshal(batch{
		header: header{
			Schema:        schema,
			Session:       s.id,
			Seq:           s.seq,
			Version:       s.version,
			OS:            s.os,
			Arch:          s.arch,
			Map:           mapName,
			SampleEveryMs: constants.PlayStatsSampleEveryMs,
		},
		Samples: samples,
	})
	if err != nil {
		return
	}

	s.sender.Offer(body)
}

// flush has the sender try at once what it holds.
func (s *Session) flush() {
	if s.sender != nil {
		s.sender.Flush()
	}
}

// closeWait is how long the game waits at exit for what the sender holds to be posted.
const closeWait = time.Second

// Close posts what the sender holds, waiting at most a second, and drops what is left. It is
// called once, as the game exits.
func (s *Session) Close() {
	if s.sender != nil {
		s.sender.Close(closeWait)
		s.sender = nil
	}
	s.on = false
}
