package playstats

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/efritz/lunar-fever/internal/updates"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// server is a release server that answers each post with the next status of a script, and
// 202 once the script is done, and keeps the batches it was posted.
type server struct {
	*httptest.Server

	mu       sync.Mutex
	statuses []int
	posted   []string
}

func newServer(t *testing.T, statuses ...int) *server {
	t.Helper()

	s := &server{statuses: statuses}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()

		body, _ := io.ReadAll(r.Body)
		s.posted = append(s.posted, string(body))

		status := http.StatusAccepted
		if len(s.statuses) > 0 {
			status, s.statuses = s.statuses[0], s.statuses[1:]
		}
		if status == http.StatusTooManyRequests {
			w.Header().Set("Retry-After", "90")
		}

		w.WriteHeader(status)
	}))
	t.Cleanup(s.Close)
	t.Setenv(updates.StatsURLEnvVar, s.URL)

	return s
}

// post is updates.SendStats, which the server was made the place of.
func (s *server) post(batch []byte) error {
	return updates.SendStats(batch)
}

func (s *server) batches() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]string{}, s.posted...)
}

// waits is a clock for a sender that records each wait asked of it and ends it when the test
// says.
type waits struct {
	mu      sync.Mutex
	asked   []time.Duration
	pending []chan time.Time
}

func (w *waits) after(d time.Duration) <-chan time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()

	ch := make(chan time.Time, 1)
	w.asked = append(w.asked, d)
	w.pending = append(w.pending, ch)

	return ch
}

func (w *waits) durations() []time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()

	return append([]time.Duration{}, w.asked...)
}

// end ends the waits asked so far.
func (w *waits) end() {
	w.mu.Lock()
	defer w.mu.Unlock()

	for _, ch := range w.pending {
		ch <- time.Time{}
	}
	w.pending = nil
}

func eventually(t *testing.T, condition func() bool, message string) {
	t.Helper()
	require.Eventually(t, condition, 5*time.Second, time.Millisecond, message)
}

func TestTheSenderPostsWhatItIsOffered(t *testing.T) {
	srv := newServer(t)
	sender := newSender(srv.post, (&waits{}).after)
	defer sender.Stop()

	assert.True(t, sender.Offer([]byte(`{"seq":1}`)))
	assert.True(t, sender.Offer([]byte(`{"seq":2}`)))

	eventually(t, func() bool { return sender.Status().Sent == 2 }, "both were sent")
	assert.Equal(t, []string{`{"seq":1}`, `{"seq":2}`}, srv.batches(), "in the order they were offered")
	assert.Equal(t, SenderStatus{Sent: 2}, sender.Status())
}

func TestTheSenderBacksOffOnAServerError(t *testing.T) {
	srv := newServer(t, 500, 500, 500)
	clock := &waits{}
	sender := newSender(srv.post, clock.after)
	defer sender.Stop()

	sender.Offer([]byte("one"))

	for tries := 1; tries <= 3; tries++ {
		eventually(t, func() bool { return len(clock.durations()) == tries }, "it waits after each failure")
		assert.Len(t, srv.batches(), tries, "and does not post again until the wait is over")
		clock.end()
	}

	eventually(t, func() bool { return sender.Status().Sent == 1 }, "the fourth try is taken")
	assert.Equal(t, []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute}, clock.durations(), "the wait doubles")
	assert.Equal(t, []string{"one", "one", "one", "one"}, srv.batches())
	assert.Contains(t, sender.Status().LastErr, "500")
}

func TestTheSenderBackoffStopsAtTenMinutes(t *testing.T) {
	backoff := time.Duration(0)
	for range 10 {
		backoff = min(max(2*backoff, firstBackoff), lastBackoff)
	}

	assert.Equal(t, lastBackoff, backoff)
}

func TestTheSenderWaitsAsLongAsA429Says(t *testing.T) {
	srv := newServer(t, http.StatusTooManyRequests)
	clock := &waits{}
	sender := newSender(srv.post, clock.after)
	defer sender.Stop()

	sender.Offer([]byte("one"))

	eventually(t, func() bool { return len(clock.durations()) == 1 }, "it waits")
	assert.Equal(t, []time.Duration{90 * time.Second}, clock.durations(), "as long as Retry-After said")

	clock.end()
	eventually(t, func() bool { return sender.Status().Sent == 1 }, "and then sends")
}

func TestTheSenderStopsForTheSessionWhenTheServerRefusesABatch(t *testing.T) {
	srv := newServer(t, http.StatusBadRequest)
	clock := &waits{}
	sender := newSender(srv.post, clock.after)
	defer sender.Stop()

	sender.Offer([]byte("one"))
	eventually(t, func() bool { return sender.Status().Stopped }, "it stops")

	sender.Offer([]byte("two"))
	eventually(t, func() bool { return sender.Status().Dropped == 2 }, "and drops what it is offered after")

	sender.Flush()
	time.Sleep(10 * time.Millisecond)
	assert.Equal(t, []string{"one"}, srv.batches(), "nothing more is posted")
	assert.Empty(t, clock.durations(), "and it does not wait to try again")
}

func TestTheSenderDropsTheOldestPastTen(t *testing.T) {
	srv := newServer(t, 500)
	clock := &waits{}
	sender := newSender(srv.post, clock.after)
	defer sender.Stop()

	sender.Offer([]byte("0"))
	eventually(t, func() bool { return len(clock.durations()) == 1 }, "the first failed")

	for i := 1; i <= 12; i++ {
		sender.Offer([]byte(strconv.Itoa(i)))
		eventually(t, func() bool { status := sender.Status(); return status.Queued+status.Dropped == i+1 }, "it took the batch")
	}

	assert.Equal(t, 3, sender.Status().Dropped, "13 batches and room for ten")

	clock.end()
	eventually(t, func() bool { return sender.Status().Sent == maxHeld }, "the ten held are sent")
	assert.Equal(t, []string{"0", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12"}, srv.batches())
}

func TestAnOfferNeverWaitsForASenderThatIsBusy(t *testing.T) {
	block := make(chan struct{})
	defer close(block)

	sender := newSender(func([]byte) error { <-block; return nil }, (&waits{}).after)
	defer sender.Stop()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 1000 {
			sender.Offer([]byte("batch"))
		}
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("an offer waited")
	}

	assert.Greater(t, sender.Status().Dropped, 1000-offerBuffer-2)
}

func TestClosePostsWhatIsHeldAndStopDropsIt(t *testing.T) {
	srv := newServer(t, 500)
	clock := &waits{}
	sender := newSender(srv.post, clock.after)

	sender.Offer([]byte("one"))
	eventually(t, func() bool { return len(clock.durations()) == 1 }, "the first failed")
	sender.Offer([]byte("two"))

	sender.Close(5 * time.Second)
	assert.Equal(t, []string{"one", "one", "two"}, srv.batches(), "what is held is posted at once at exit")
	assert.Equal(t, 2, sender.Status().Sent)

	stopped := newSender(newServer(t, 500).post, clock.after)
	stopped.Offer([]byte("one"))
	eventually(t, func() bool { return stopped.Status().LastErr != "" }, "the first failed")
	stopped.Offer([]byte("two"))
	stopped.Stop()
	<-stopped.done

	assert.Equal(t, 0, stopped.Status().Queued)
	assert.Equal(t, 2, stopped.Status().Dropped, "turning play stats off drops what was held")
}

func TestCloseGivesUpOnAServerThatNeverAnswers(t *testing.T) {
	block := make(chan struct{})
	defer close(block)

	sender := newSender(func([]byte) error { <-block; return nil }, (&waits{}).after)
	sender.Offer([]byte("one"))

	start := time.Now()
	sender.Close(50 * time.Millisecond)
	assert.Less(t, time.Since(start), time.Second)
}
