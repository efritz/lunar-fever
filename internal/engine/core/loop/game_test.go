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
	g := New(d, 8)
	d.game = g
	return g
}

func TestNew(t *testing.T) {
	d := &fakeDelegate{}
	g := New(d, 8)
	require.NotNil(t, g)

	assert.Same(t, d, g.delegate)
	assert.Equal(t, 20, g.slowUpdateThreshold)
	assert.Equal(t, int64(8), g.targetElapsedTimeMs)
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

func TestFixedTimeStepWaitsBetweenUpdates(t *testing.T) {
	d := &fakeDelegate{stopAfter: 6}
	g := newTestGame(d)

	start := time.Now()
	g.Start()
	wall := time.Since(start)

	// Five steps pass between the first update and the sixth. A single update may come
	// less than a step after a late one, but together they do not run ahead of the schedule.
	require.Len(t, d.updateElapsed, 6)
	assert.GreaterOrEqual(t, wall, 5*8*time.Millisecond)

	// The delegate is told of all the time that passed, to within the millisecond not yet
	// handed out.
	var told int64
	for _, elapsed := range d.updateElapsed {
		told += elapsed
	}
	assert.GreaterOrEqual(t, told, int64(5*8-1))
	assert.LessOrEqual(t, told, wall.Milliseconds())
}

func TestScheduleNextUpdate(t *testing.T) {
	g := New(&fakeDelegate{}, 8)
	start := time.Unix(100, 0)
	step := 8 * time.Millisecond

	g.scheduleNextUpdate(start)
	assert.Equal(t, start.Add(step), g.nextUpdate, "the first update starts the schedule")

	// An update that begins late does not move the schedule: the wait that follows is
	// shorter by as much as the update was late.
	g.scheduleNextUpdate(start.Add(step + 3*time.Millisecond))
	assert.Equal(t, start.Add(2*step), g.nextUpdate)

	// An update that begins after the next was already due starts the schedule again.
	late := start.Add(2*step + 20*time.Millisecond)
	g.scheduleNextUpdate(late)
	assert.Equal(t, late.Add(step), g.nextUpdate)
}

func TestTakeMsSinceLastUpdateCarriesTheRemainder(t *testing.T) {
	g := New(&fakeDelegate{}, 8)
	now := time.Unix(100, 0)
	assert.Zero(t, g.takeMsSinceLastUpdate(now), "no time has passed before the first update")

	g.hasCalledUpdate = true
	g.lastUpdateNs = now.UnixNano()

	// Updates 7.6ms apart are told 7, 8, 7, 8, 8: 38ms in all, where dropping the remainder
	// of each would tell them 35.
	var told []int64
	for range 5 {
		now = now.Add(7600 * time.Microsecond)
		told = append(told, g.takeMsSinceLastUpdate(now))
		g.lastUpdateNs = now.UnixNano()
	}
	assert.Equal(t, []int64{7, 8, 7, 8, 8}, told)
}

func TestStartTwicePanics(t *testing.T) {
	d := &fakeDelegate{stopAfter: 1}
	g := newTestGame(d)
	g.Start()

	assert.PanicsWithValue(t, "illegal state", g.Start)
}

func TestStopBeforeStartPanics(t *testing.T) {
	g := New(&fakeDelegate{}, 8)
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

func TestTickRunningSlowly(t *testing.T) {
	d := &fakeDelegate{}
	g := newTestGame(d)
	g.isRunning = true
	g.slowUpdateThreshold = 3
	// A negative target makes every update count as slow without sleeping.
	g.targetElapsedTimeMs = -1

	for i := 1; i <= 2; i++ {
		g.tick()
		assert.Equal(t, i, g.slowUpdates)
		assert.False(t, g.runningSlowly())
	}
	assert.Equal(t, 2, d.renders)

	g.tick()
	g.tick()
	assert.Equal(t, 4, g.slowUpdates)
	assert.True(t, g.runningSlowly())
	assert.Equal(t, 4, d.updates)
	assert.Equal(t, 2, d.renders, "rendering is skipped while running slowly")

	// An update that is on time resets the counter.
	g.targetElapsedTimeMs = 1000
	g.hasCalledUpdate = false
	g.tick()
	assert.Zero(t, g.slowUpdates)
	assert.False(t, g.runningSlowly())
	assert.Equal(t, 3, d.renders)
}
