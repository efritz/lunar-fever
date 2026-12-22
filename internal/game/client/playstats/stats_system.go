package playstats

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/world"
	worldstats "github.com/efritz/lunar-fever/internal/game/world/playstats"
)

// StatsSystem takes the play stats of one game while they are on: a sample every ten seconds
// of the world's clock, so that a paused game, or the radial menu's slow world, samples less,
// with the rates the window reported since the sample before. It hands the session a batch
// every sixth sample, at a win or a loss, and when the game is left, whether to the main menu
// or by exiting. It runs last of the update, to count everything the update did, and reads the
// world without changing it.
type StatsSystem struct {
	world   *world.World
	session *Session
	counter *worldstats.Counter
	mapName Map

	// samples are those taken since the last batch, and nextMs the clock at which the next is
	// taken. lastMs is the clock of the last sample, or of the moment play stats came on.
	samples []sample
	nextMs  int64
	lastMs  int64

	// on is whether play stats were on at the last update, so that turning them on starts
	// the counts afresh, and ended is set by the end of the game until a sample is taken of it.
	on    bool
	ended bool
}

// NewStatsSystem returns the stats system of a game on a world, whose batches go to session,
// and which says of the map that it is mapName. It counts from the moment it is made.
func NewStatsSystem(w *world.World, session *Session, mapName Map) *StatsSystem {
	s := &StatsSystem{world: w, session: session, counter: worldstats.NewCounter(w), mapName: mapName}

	w.GameWon.Subscribe(func(world.GameWonEvent) { s.ended = true })
	w.GameLost.Subscribe(func(world.GameLostEvent) { s.ended = true })

	return s
}

func (s *StatsSystem) Init() {
	s.session.playing = true
	s.session.takeRates()
}

func (s *StatsSystem) Process(elapsedMs int64) {
	if !s.session.On() {
		s.on, s.samples = false, nil
		return
	}

	clock := s.world.Clock()
	if !s.on {
		// What happened while play stats were off is not counted
		s.on = true
		s.counter.Take()
		s.session.takeRates()
		s.lastMs, s.nextMs = clock, clock+constants.PlayStatsSampleEveryMs
	}

	if s.ended {
		s.ended = false
		s.take()
		s.send()
		return
	}

	if clock >= s.nextMs {
		s.take()
		s.nextMs = clock + constants.PlayStatsSampleEveryMs

		if len(s.samples) >= BatchSamples {
			s.send()
		}
	}
}

// Exit sends what is left of the game: a sample of the time since the last, and the samples
// not yet sent.
func (s *StatsSystem) Exit() {
	s.Flush()
	s.session.playing = false
	s.session.takeRates()
}

// Flush takes a sample if the world's clock moved since the last, and hands the session the
// samples not yet sent, at once, and has the sender try at once what it holds. The console's
// stats flush is this.
func (s *StatsSystem) Flush() {
	if !s.on || !s.session.On() {
		return
	}

	if s.world.Clock() > s.lastMs {
		s.take()
	}

	s.send()
	s.session.flush()
}

func (s *StatsSystem) take() {
	taken := s.counter.Take()
	s.lastMs = taken.ClockMs
	s.samples = append(s.samples, withRates(taken, s.session.takeRates()))
}

func (s *StatsSystem) send() {
	s.session.send(s.mapName, s.samples)
	s.samples = nil
}

// Describe returns a line of what play stats are doing, for the console.
func (s *StatsSystem) Describe() string {
	return s.session.Describe()
}
