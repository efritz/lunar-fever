package playstats

import (
	"errors"
	"sync"
	"time"

	"github.com/efritz/lunar-fever/internal/updates"
)

const (
	// maxHeld is the most batches the sender holds while it cannot send: ten minutes of play.
	// Past it, the oldest is dropped.
	maxHeld = 10

	// offerBuffer is how many batches the game can hand the sender while it is busy posting
	// one. An offer past it is dropped and the game goes on.
	offerBuffer = maxHeld

	// firstBackoff is how long the sender waits after a batch could not be sent, doubling
	// each time it fails again up to lastBackoff.
	firstBackoff = 30 * time.Second
	lastBackoff  = 10 * time.Minute
)

// Sender posts the batches of play stats of a session, one at a time, on a goroutine of its own,
// so that the game never waits for the network. A batch it cannot send it keeps, at most
// maxHeld of them, and tries again after a wait that doubles, or after as long as the server
// said; a batch the server refuses (a 4xx other than 429) stops it for the session. Nothing
// it holds is ever written to disk.
type Sender struct {
	post  func(batch []byte) error
	after func(time.Duration) <-chan time.Time

	offers  chan []byte
	flushes chan struct{}

	// stop is closed to drop what the sender holds and end it, drain to post what it holds
	// once more and then end it, and done is closed when its goroutine has ended.
	stop, drain chan struct{}
	done        chan struct{}
	closeOnce   sync.Once

	mu     sync.Mutex
	status SenderStatus
}

// SenderStatus is what the sender has done so far, for the console.
type SenderStatus struct {
	// Sent and Dropped count batches: dropped is held past maxHeld, offered while the sender
	// was busy and full, refused by the server, or left when it was stopped.
	Sent, Dropped int

	// Queued is how many batches are waiting to be sent.
	Queued int

	// LastErr is why the last batch that failed did, and empty before one has.
	LastErr string

	// Stopped is true once the server refused a batch, after which nothing more is sent.
	Stopped bool
}

// NewSender starts a sender that posts batches with post, which is updates.SendStats in the
// game.
func NewSender(post func(batch []byte) error) *Sender {
	return newSender(post, time.After)
}

// newSender starts a sender that waits with after, which a test makes return at once.
func newSender(post func(batch []byte) error, after func(time.Duration) <-chan time.Time) *Sender {
	s := &Sender{
		post:    post,
		after:   after,
		offers:  make(chan []byte, offerBuffer),
		flushes: make(chan struct{}, 1),
		stop:    make(chan struct{}),
		drain:   make(chan struct{}),
		done:    make(chan struct{}),
	}

	go s.run()
	return s
}

// Offer hands the sender a batch and returns at once, whatever the sender is doing: a batch
// it has no room for is dropped. It returns false for a dropped batch.
func (s *Sender) Offer(batch []byte) bool {
	select {
	case s.offers <- batch:
		return true
	default:
		s.update(func(status *SenderStatus) { status.Dropped++ })
		return false
	}
}

// Flush has a sender that is waiting to try again try at once.
func (s *Sender) Flush() {
	select {
	case s.flushes <- struct{}{}:
	default:
	}
}

// Status returns what the sender has done so far.
func (s *Sender) Status() SenderStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	status := s.status
	status.Queued += len(s.offers)
	return status
}

// Stop drops what the sender holds and ends it, without waiting for a post under way, whose
// answer is ignored.
func (s *Sender) Stop() {
	s.closeOnce.Do(func() { close(s.stop) })
}

// Close posts what the sender holds, at once and once each, and waits at most timeout for
// that to finish. What is not sent by then is dropped.
func (s *Sender) Close(timeout time.Duration) {
	s.closeOnce.Do(func() { close(s.drain) })

	select {
	case <-s.done:
	case <-time.After(timeout):
	}
}

func (s *Sender) update(change func(status *SenderStatus)) {
	s.mu.Lock()
	defer s.mu.Unlock()

	change(&s.status)
}

// run is the sender's goroutine.
func (s *Sender) run() {
	defer close(s.done)

	var (
		held    [][]byte
		wait    <-chan time.Time
		backoff time.Duration
		stopped bool
	)

	hold := func(batch []byte) {
		if stopped {
			s.update(func(status *SenderStatus) { status.Dropped++ })
			return
		}

		held = append(held, batch)
		if len(held) > maxHeld {
			held = held[1:]
			s.update(func(status *SenderStatus) { status.Dropped++ })
		}

		s.update(func(status *SenderStatus) { status.Queued = len(held) })
	}

	// send posts the oldest batch held, and returns how long to wait before the next, which
	// is nothing when it was sent.
	send := func() time.Duration {
		err := s.post(held[0])

		select {
		case <-s.stop:
			return 0
		default:
		}

		if err == nil {
			held = held[1:]
			backoff = 0
			s.update(func(status *SenderStatus) { status.Sent++; status.Queued = len(held) })
			return 0
		}

		var statsErr *updates.StatsError
		if errors.As(err, &statsErr) && !statsErr.Retry {
			dropped := len(held)
			held, stopped = nil, true
			s.update(func(status *SenderStatus) {
				status.Dropped += dropped
				status.Queued = 0
				status.Stopped = true
				status.LastErr = err.Error()
			})
			return 0
		}

		s.update(func(status *SenderStatus) { status.LastErr = err.Error() })

		backoff = min(max(2*backoff, firstBackoff), lastBackoff)
		if statsErr != nil && statsErr.RetryAfter > 0 {
			return statsErr.RetryAfter
		}
		return backoff
	}

	for {
		select {
		case <-s.stop:
			s.dropAll(len(held))
			return
		default:
		}

		if len(held) > 0 && wait == nil && !stopped {
			if delay := send(); delay > 0 {
				wait = s.after(delay)
			}
			continue
		}

		select {
		case batch := <-s.offers:
			hold(batch)
		case <-wait:
			wait = nil
		case <-s.flushes:
			wait = nil
		case <-s.stop:
			s.dropAll(len(held))
			return
		case <-s.drain:
			s.drainHeld(held, stopped)
			return
		}
	}
}

// dropAll counts the batches held and offered as dropped, for a sender that is stopped.
func (s *Sender) dropAll(held int) {
	s.update(func(status *SenderStatus) {
		status.Dropped += held + len(s.offers)
		status.Queued = 0
	})
}

// drainHeld posts the batches held and those offered but not taken yet, once each, unless
// the sender was stopped by the server.
func (s *Sender) drainHeld(held [][]byte, stopped bool) {
offered:
	for {
		select {
		case batch := <-s.offers:
			held = append(held, batch)
		default:
			break offered
		}
	}

	for i, batch := range held {
		if stopped {
			s.update(func(status *SenderStatus) { status.Dropped += len(held) - i })
			return
		}

		err := s.post(batch)
		s.update(func(status *SenderStatus) {
			status.Queued = len(held) - i - 1
			if err == nil {
				status.Sent++
			} else {
				status.Dropped++
				status.LastErr = err.Error()
			}
		})

		var statsErr *updates.StatsError
		if errors.As(err, &statsErr) && !statsErr.Retry {
			stopped = true
		}
	}
}
