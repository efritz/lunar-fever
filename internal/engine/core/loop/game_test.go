package loop

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeDelegate struct {
	game      *Game
	stopAfter int // stop the game during this many-th update (0 = never)

	// updateTakes is how long each update keeps the loop.
	updateTakes time.Duration

	log           []string
	updates       int
	renders       int
	updateElapsed []int64
	renderElapsed []int64
}

func (d *fakeDelegate) Init() { d.log = append(d.log, "init") }
func (d *fakeDelegate) Exit() { d.log = append(d.log, "exit") }

func (d *fakeDelegate) Update(elapsedMs int64) {
	d.updates++
	d.updateElapsed = append(d.updateElapsed, elapsedMs)
	d.log = append(d.log, "update")

	if d.updateTakes > 0 {
		time.Sleep(d.updateTakes)
	}

	if d.stopAfter != 0 && d.updates >= d.stopAfter {
		d.game.Stop()
	}
}

func (d *fakeDelegate) Render(elapsedMs int64) {
	d.renders++
	d.renderElapsed = append(d.renderElapsed, elapsedMs)
	d.log = append(d.log, "render")
}

func newTestGame(d *fakeDelegate) *Game {
	g := New(d)
	d.game = g
	return g
}

func sum(values []int64) int64 {
	var total int64
	for _, value := range values {
		total += value
	}

	return total
}

func TestNew(t *testing.T) {
	d := &fakeDelegate{}
	g := New(d)
	require.NotNil(t, g)

	assert.Same(t, d, g.delegate)
	assert.False(t, g.isStarted)
	assert.False(t, g.isRunning)
}

func TestStartRunsLoopUntilStopped(t *testing.T) {
	d := &fakeDelegate{stopAfter: 3}
	g := newTestGame(d)

	g.Start()

	// Render is skipped on the tick in which update stops the game.
	assert.Equal(t, []string{"init", "update", "render", "update", "render", "update", "exit"}, d.log)
	assert.True(t, g.isStarted)
	assert.False(t, g.isRunning)
}

func TestFirstTickReportsZeroElapsed(t *testing.T) {
	d := &fakeDelegate{stopAfter: 2}
	g := newTestGame(d)
	g.Start()

	require.Len(t, d.updateElapsed, 2)
	require.Len(t, d.renderElapsed, 1)
	assert.Zero(t, d.updateElapsed[0])
	assert.Zero(t, d.renderElapsed[0])
}

// With a delegate that takes no time, nothing paces the loop but the wait for a whole
// millisecond: every update after the first is told of at least one, every update is
// rendered, and the time told keeps up with the time that passed.
func TestLoopNeverTellsAnUpdateOfNoTime(t *testing.T) {
	d := &fakeDelegate{stopAfter: 200}
	g := newTestGame(d)

	start := time.Now()
	g.Start()
	wall := time.Since(start)

	require.Len(t, d.updateElapsed, 200)
	assert.Equal(t, 199, d.renders)

	for i, elapsed := range d.updateElapsed[1:] {
		require.GreaterOrEqual(t, elapsed, int64(1), "update %d", i+1)
	}

	// All of the time from the first update to the last was told, to within the
	// millisecond not yet handed out. The first update began after Start did.
	told := sum(d.updateElapsed)
	assert.GreaterOrEqual(t, wall, 199*time.Millisecond)
	assert.LessOrEqual(t, told, wall.Milliseconds())
	assert.GreaterOrEqual(t, told, int64(199))
}

// The loop has no step to wait out: an update that takes longer than a millisecond is
// followed at once by its render and the next update, which is told how long it took.
func TestLoopDoesNotWaitAfterALongUpdate(t *testing.T) {
	d := &fakeDelegate{stopAfter: 6, updateTakes: 5 * time.Millisecond}
	g := newTestGame(d)

	start := time.Now()
	g.Start()
	wall := time.Since(start)

	require.Len(t, d.updateElapsed, 6)
	assert.Equal(t, 5, d.renders, "a slow update is still rendered")

	for i, elapsed := range d.updateElapsed[1:] {
		assert.GreaterOrEqual(t, elapsed, int64(4), "update %d is told of the update before it", i+1)
	}

	told := sum(d.updateElapsed)
	assert.GreaterOrEqual(t, told, int64(5*5-1))
	assert.LessOrEqual(t, told, wall.Milliseconds())

	// The renders are told of the same time, by a count of their own.
	assert.GreaterOrEqual(t, sum(d.renderElapsed), int64(4*5-1))
	assert.LessOrEqual(t, sum(d.renderElapsed), wall.Milliseconds())
}

func TestUntilWholeMs(t *testing.T) {
	g := New(&fakeDelegate{})
	now := time.Unix(100, 0)
	assert.Zero(t, g.untilWholeMs(now), "the first update does not wait")

	g.hasCalledUpdate = true
	g.lastUpdate = now

	assert.Equal(t, time.Millisecond, g.untilWholeMs(now))
	assert.Equal(t, 700*time.Microsecond, g.untilWholeMs(now.Add(300*time.Microsecond)))
	assert.Zero(t, g.untilWholeMs(now.Add(time.Millisecond)))
	assert.Zero(t, g.untilWholeMs(now.Add(20*time.Millisecond)), "a late update does not wait")

	// What was carried from the last update counts toward the millisecond.
	g.updateCarry = 600 * time.Microsecond
	assert.Equal(t, 100*time.Microsecond, g.untilWholeMs(now.Add(300*time.Microsecond)))
	assert.Zero(t, g.untilWholeMs(now.Add(400*time.Microsecond)))
}

func TestTakeMsSinceLastUpdateCarriesTheRemainder(t *testing.T) {
	g := New(&fakeDelegate{})
	now := time.Unix(100, 0)
	assert.Zero(t, g.takeMsSinceLastUpdate(now), "no time has passed before the first update")

	g.hasCalledUpdate = true
	g.lastUpdate = now

	// Updates 1.6ms apart are told 1, 2, 1, 2, 2: 8ms in all, where dropping the remainder
	// of each would tell them 5.
	var told []int64
	for range 5 {
		now = now.Add(1600 * time.Microsecond)
		told = append(told, g.takeMsSinceLastUpdate(now))
		g.lastUpdate = now
	}
	assert.Equal(t, []int64{1, 2, 1, 2, 2}, told)
}

func TestTakeMsSinceLastRenderCarriesItsOwnRemainder(t *testing.T) {
	g := New(&fakeDelegate{})
	now := time.Unix(100, 0)
	assert.Zero(t, g.takeMsSinceLastRender(now), "no time has passed before the first render")

	g.hasCalledUpdate = true
	g.hasCalledRender = true
	g.lastUpdate = now
	g.lastRender = now

	var told []int64
	for range 5 {
		now = now.Add(1600 * time.Microsecond)
		told = append(told, g.takeMsSinceLastRender(now))
		g.lastRender = now
	}
	assert.Equal(t, []int64{1, 2, 1, 2, 2}, told)
	assert.Zero(t, g.updateCarry, "the updates' remainder is not the renders'")
}

func TestStartTwicePanics(t *testing.T) {
	d := &fakeDelegate{stopAfter: 1}
	g := newTestGame(d)
	g.Start()

	assert.PanicsWithValue(t, "illegal state", g.Start)
}

func TestStopBeforeStartPanics(t *testing.T) {
	g := New(&fakeDelegate{})
	assert.PanicsWithValue(t, "illegal state", g.Stop)
}

func TestTickUpdatesAndRenders(t *testing.T) {
	d := &fakeDelegate{}
	g := newTestGame(d)
	g.isRunning = true

	g.tick()
	assert.Equal(t, 1, d.updates)
	assert.Equal(t, 1, d.renders)
	assert.True(t, g.hasCalledUpdate)
	assert.True(t, g.hasCalledRender)
}
