package window

import "github.com/go-gl/gl/all-core/gl"

// gpuTimerQueries is how many frames a query has to be read in. A result is ready a frame or
// two after the commands it timed, and reading it sooner would make the frame wait for it.
const gpuTimerQueries = 3

// gpuTimer times what the graphics card spends on a frame, with timer queries that are read when
// they come round again, so that nothing waits. A frame whose query has not come back in time is
// not timed, and the one after it is.
type gpuTimer struct {
	queries [gpuTimerQueries]uint32
	pending [gpuTimerQueries]bool
	next    int
	timing  bool
}

func newGPUTimer() *gpuTimer {
	t := &gpuTimer{}
	gl.GenQueries(gpuTimerQueries, &t.queries[0])

	return t
}

// begin starts timing a frame, and returns the time in milliseconds that the card took for the
// frame that this query last timed, if that is ready.
func (t *gpuTimer) begin() (ms float64, ok bool) {
	query := t.queries[t.next]

	if t.pending[t.next] {
		var available int32
		gl.GetQueryObjectiv(query, gl.QUERY_RESULT_AVAILABLE, &available)
		if available == 0 {
			// Not back yet: this frame is not timed, and the query is looked at again
			// when it comes round
			return 0, false
		}

		var ns uint64
		gl.GetQueryObjectui64v(query, gl.QUERY_RESULT, &ns)
		ms, ok = float64(ns)/1e6, true
		t.pending[t.next] = false
	}

	gl.BeginQuery(gl.TIME_ELAPSED, query)
	t.timing = true

	return ms, ok
}

// end stops timing the frame that begin started, if it did.
func (t *gpuTimer) end() {
	if !t.timing {
		return
	}

	gl.EndQuery(gl.TIME_ELAPSED)
	t.pending[t.next] = true
	t.next = (t.next + 1) % gpuTimerQueries
	t.timing = false
}
