package playstats

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// posted keeps the batches a session posted, decoded.
type posted struct {
	mu      sync.Mutex
	batches []batch
}

func (p *posted) post(body []byte) error {
	var b batch
	if err := json.Unmarshal(body, &b); err != nil {
		return err
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	p.batches = append(p.batches, b)

	return nil
}

func (p *posted) all() []batch {
	p.mu.Lock()
	defer p.mu.Unlock()

	return append([]batch{}, p.batches...)
}

// game is a game without a window whose update runs the world's systems and the stats system,
// last, as gameplay adds them.
type game struct {
	world   *world.World
	manager *system.Manager
	stats   *StatsSystem
}

func newGame(t *testing.T, session *Session) *game {
	t.Helper()

	// A scientist who is not infected keeps the game from being won
	ctx, _ := clienttest.DoorGameContext(t)
	npc.Create(ctx.World, npc.Spawn{Position: maps.TileCenter(1, 2)})
	stats := NewStatsSystem(ctx.World, session, MapSaved)

	manager := system.NewManager()
	systems.Add(manager, ctx.World)
	manager.Add(stats, 0)
	manager.Init()

	return &game{world: ctx.World, manager: manager, stats: stats}
}

// run runs the game for ms of the world's clock, in the simulator's steps.
func (g *game) run(ms int64) {
	for elapsed := int64(0); elapsed < ms; elapsed += constants.StepMs {
		g.manager.Process(constants.StepMs)
	}
}

func onSession(post func([]byte) error) *Session {
	session := NewSession(post)
	session.SetOn(true)

	return session
}

func TestBatchesCarrySamplesTenSecondsOfTheWorldApartWithNoGapInSeq(t *testing.T) {
	sent := &posted{}
	session := onSession(sent.post)
	g := newGame(t, session)

	g.run(125_000)
	g.manager.Exit()
	session.Close()

	batches := sent.all()
	require.Len(t, batches, 3, "two of six samples, and what was left when the game was left")

	var clocks []int64
	for i, b := range batches {
		assert.Equal(t, i+1, b.Seq)
		assert.Equal(t, schema, b.Schema)
		assert.Equal(t, session.ID(), b.Session)
		assert.Equal(t, MapSaved, b.Map)
		assert.Equal(t, constants.PlayStatsSampleEveryMs, b.SampleEveryMs)

		for _, s := range b.Samples {
			clocks = append(clocks, s.ClockMs)
		}
	}

	assert.Len(t, batches[0].Samples, BatchSamples)
	assert.Len(t, batches[1].Samples, BatchSamples)
	assert.Len(t, batches[2].Samples, 1)

	for i := 1; i < 12; i++ {
		assert.Equal(t, constants.PlayStatsSampleEveryMs, clocks[i]-clocks[i-1], "sample %d", i)
	}
	assert.Equal(t, g.world.Clock(), clocks[12], "the last is of when the game was left")
}

func TestASampleCarriesTheRatesOfTheSecondsSinceTheOneBefore(t *testing.T) {
	sent := &posted{}
	session := onSession(sent.post)
	g := newGame(t, session)
	g.run(constants.StepMs)

	session.AddRates(window.Rates{Frames: 60, Frame: window.Spread{Median: 16, P99: 20, Max: 40}, Update: window.Spread{P99: 2}, CPUMs: 4, GCPauseMs: 1})
	session.AddRates(window.Rates{Frames: 58, Frame: window.Spread{Median: 17, P99: 30, Max: 33}, Update: window.Spread{P99: 3}, CPUMs: 5, GCPauseMs: 0.5})
	session.AddRates(window.Rates{Frames: 59, Frame: window.Spread{Median: 18, P99: 25, Max: 35}, Update: window.Spread{P99: 1}, CPUMs: 6, GCPauseMs: 0})
	g.run(constants.StepMs)
	g.stats.Flush()
	session.Close()

	batches := sent.all()
	require.Len(t, batches, 1)
	s := batches[0].Samples[0]
	assert.Equal(t, 17.0, *s.FrameMsP50, "the median of the medians")
	assert.Equal(t, 30.0, *s.FrameMsP99, "the worst")
	assert.Equal(t, 40.0, *s.FrameMsMax)
	assert.Equal(t, 3.0, *s.UpdateMsP99)
	assert.Equal(t, 59.0, *s.FPS)
	assert.Equal(t, 5.0, *s.CPUMs)
	assert.Equal(t, 1.0, *s.GCPauseMsMax)

	sent = &posted{}
	session = onSession(sent.post)
	g = newGame(t, session)
	g.run(2 * constants.StepMs)
	g.stats.Flush()
	session.Close()

	require.Len(t, sent.all(), 1)
	assert.Nil(t, sent.all()[0].Samples[0].FPS, "no second measured, no frame times")
}

func TestTheEndOfTheGameIsSentAtOnce(t *testing.T) {
	sent := &posted{}
	session := onSession(sent.post)
	g := newGame(t, session)

	g.run(3000)
	g.world.GameLost.Publish(world.GameLostEvent{})
	g.run(constants.StepMs)

	require.Eventually(t, func() bool { return len(sent.all()) == 1 }, 5*time.Second, time.Millisecond)
	assert.Len(t, sent.all()[0].Samples, 1)

	g.manager.Exit()
	session.Close()
	assert.Len(t, sent.all(), 1, "a game left when nothing has happened since sends no more")
}

func TestAGameWithPlayStatsOffSendsNothing(t *testing.T) {
	sent := &posted{}
	session := NewSession(sent.post)
	g := newGame(t, session)

	g.run(70_000)
	g.manager.Exit()
	session.Close()

	assert.Empty(t, sent.all())
}

func TestTurningPlayStatsOffDropsWhatIsHeldAndOnCountsAfresh(t *testing.T) {
	sent := &posted{}
	session := onSession(sent.post)
	g := newGame(t, session)

	g.run(30_000)
	session.SetOn(false)
	g.run(30_000)
	session.SetOn(true)
	g.run(constants.StepMs)
	start := g.world.Clock()
	g.run(20_000)
	g.manager.Exit()
	session.Close()

	batches := sent.all()
	require.Len(t, batches, 1, "the samples taken before it was turned off are not sent")
	assert.Equal(t, 1, batches[0].Seq)
	require.Len(t, batches[0].Samples, 2)
	assert.Equal(t, start+constants.PlayStatsSampleEveryMs, batches[0].Samples[0].ClockMs, "the cadence starts when it was turned on")
}

// The game never waits for the sender: a thousand updates, each of which hands the session a
// batch, finish against a server that never answers, and what did not fit is dropped.
func TestAThousandUpdatesNeverWaitForASenderThatNeverReturns(t *testing.T) {
	block := make(chan struct{})
	defer close(block)

	session := onSession(func([]byte) error { <-block; return nil })
	g := newGame(t, session)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 1000 {
			g.manager.Process(constants.StepMs)
			g.stats.Flush()
		}
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("an update waited for the sender")
	}

	assert.Greater(t, session.Status().Dropped, 900)
	session.SetOn(false)
}

func TestAVersionIsSentAsALabelTheServerTakes(t *testing.T) {
	assert.Equal(t, "dev-abc1234", label("dev (abc1234)"))
	assert.Equal(t, "v0.1.2", label("v0.1.2"))
	assert.Equal(t, "darwin", label("darwin"))
	assert.Equal(t, "x", label("\x00\x00 x"))
	assert.Len(t, label(strings.Repeat("ab", 100)), maxLabel)
}

func TestTheConsoleLineSaysWhatPlayStatsAreDoing(t *testing.T) {
	session := NewSession(func([]byte) error { return nil })
	assert.Equal(t, "play stats off (session "+session.ID()+")", session.Describe())

	session.SetOn(true)
	defer session.SetOn(false)
	assert.Equal(t, "play stats on (session "+session.ID()+"): 0 sent, 0 dropped, 0 queued", session.Describe())
}
