package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// suspicionScene is the test map with the player in room A, and a scientist that keeps a
// suspicion three tiles from them, turned toward them.
type suspicionScene struct {
	t        *testing.T
	ctx      *World
	player   entity.Entity
	observer entity.Entity
	system   interface{ Process(int64) }
}

func newSuspicionScene(t *testing.T) *suspicionScene {
	t.Helper()

	ctx := newTestScene().ctx
	player := CreatePlayer(ctx, maps.TileCenter(4, 1))
	observer := otherScientist(ctx)
	ctx.SuspicionComponentManager.AddComponent(observer, NewSuspicionComponent())

	scene := &suspicionScene{t: t, ctx: ctx, player: player, observer: observer, system: NewSuspicionSystem(ctx)}
	scene.put(observer, maps.TileCenter(4, 3))
	facing(t, ctx, observer, maps.TileCenter(4, 1))
	ctx.BodyIndex.Refresh()

	return scene
}

func (s *suspicionScene) put(e entity.Entity, at math.Vector) {
	component, ok := s.ctx.PhysicsComponentManager.GetComponent(e)
	require.True(s.t, ok)
	component.Body.Position = at
}

// move gives the player a speed, in units per millisecond, along the way it faces.
func (s *suspicionScene) move(speed float32) {
	component, ok := s.ctx.PhysicsComponentManager.GetComponent(s.player)
	require.True(s.t, ok)
	component.Body.LinearVelocity = math.Vector{X: speed, Y: 0}
}

// run updates the system for a length of time in steps of stepMs, with the speed the player has.
func (s *suspicionScene) run(ms, stepMs int64) {
	for elapsed := int64(0); elapsed < ms; elapsed += stepMs {
		s.system.Process(stepMs)
	}
}

func (s *suspicionScene) level() int64 {
	component, ok := s.ctx.SuspicionComponentManager.GetComponent(s.observer)
	require.True(s.t, ok)
	return component.Level
}

func TestABodyThatWalksPastAWitnessRaisesNothing(t *testing.T) {
	s := newSuspicionScene(t)

	s.move(0.2)
	s.run(5000, constants.StepMs)

	assert.Zero(t, s.level())
}

func TestABodyThatRunsRaisesSuspicionAtTheRateOfRunningAndNoFaster(t *testing.T) {
	s := newSuspicionScene(t)
	rate := s.ctx.Tuning.Suspicion.RunningPerSecond

	s.move(0.4)
	s.run(1000, constants.StepMs)

	assert.Equal(t, rate*1000, s.level(), "a second of running is exactly its rate in points")
	assert.Equal(t, rate, Suspicion(s.ctx, s.observer))

	s.run(1000, constants.StepMs)
	assert.Equal(t, 2*rate*1000, s.level())
}

func TestABodyThatCarriesAChargeRaisesSuspicionAtTheRateOfTheCharge(t *testing.T) {
	s := newSuspicionScene(t)

	_, ok := CreateCarriedObject(s.ctx, ObjectCharge, s.player)
	require.True(t, ok)

	s.run(1000, constants.StepMs)
	assert.Equal(t, s.ctx.Tuning.Suspicion.ChargePerSecond*1000, s.level(), "standing still, with a charge")

	// Both at once raise it by the two rates together, from nothing and for less than the most
	require.True(t, SetSuspicion(s.ctx, s.observer, 0))
	s.move(0.4)
	s.run(504, constants.StepMs)
	assert.Equal(t, (s.ctx.Tuning.Suspicion.ChargePerSecond+s.ctx.Tuning.Suspicion.RunningPerSecond)*504, s.level(), "the two raise it together")
}

func TestARunBehindAWallOrBehindTheObserverRaisesNothing(t *testing.T) {
	s := newSuspicionScene(t)
	s.move(0.4)

	// A wall stub is between rows 2 and 3, columns 1 to 3
	s.put(s.player, maps.TileCenter(1, 2))
	s.put(s.observer, maps.TileCenter(3, 2))
	facing(t, s.ctx, s.observer, maps.TileCenter(1, 2))
	s.ctx.BodyIndex.Refresh()
	s.run(3000, constants.StepMs)
	assert.Zero(t, s.level(), "behind a wall")

	s.put(s.player, maps.TileCenter(4, 1))
	s.put(s.observer, maps.TileCenter(4, 3))
	facing(t, s.ctx, s.observer, maps.TileCenter(4, 5))
	s.ctx.BodyIndex.Refresh()
	s.run(3000, constants.StepMs)
	assert.Zero(t, s.level(), "behind the observer's back")

	s.put(s.observer, maps.TileCenter(4, 3).Add(math.Vector{X: 400}))
	s.ctx.BodyIndex.Refresh()
	s.run(3000, constants.StepMs)
	assert.Zero(t, s.level(), "past the reach")
}

func TestSuspicionFallsWhenTheBodyStopsAndNothingWatchesTheNpc(t *testing.T) {
	s := newSuspicionScene(t)
	fall := s.ctx.Tuning.Suspicion.FallPerSecond

	s.move(0.4)
	s.run(1000, constants.StepMs)
	raised := s.level()

	s.move(0)
	s.run(1000, constants.StepMs)
	assert.Equal(t, raised-fall*1000, s.level(), "it falls at its own rate")

	s.run(10000, constants.StepMs)
	assert.Zero(t, s.level(), "and no lower than nothing")
}

func TestAnNpcWatchesAtWatchAtAndCalmsAtCalmAtAndIsAlertedOnce(t *testing.T) {
	s := newSuspicionScene(t)

	var alerted []NpcAlertedEvent
	s.ctx.NpcAlerted.Subscribe(func(e NpcAlertedEvent) { alerted = append(alerted, e) })

	tuning := s.ctx.Tuning.Suspicion
	s.move(0.4)

	// Four seconds of running reach WatchAt, within one step
	secondsToWatch := tuning.WatchAt / tuning.RunningPerSecond
	s.run(secondsToWatch*1000-constants.StepMs*2, constants.StepMs)
	_, watching := Watching(s.ctx, s.observer)
	assert.False(t, watching)
	assert.Empty(t, alerted)

	s.run(constants.StepMs*4, constants.StepMs)
	subject, watching := Watching(s.ctx, s.observer)
	require.True(t, watching)
	assert.Equal(t, s.player, subject)
	assert.Equal(t, []NpcAlertedEvent{{Observer: s.observer, Subject: s.player, Cause: CauseRunning}}, alerted)

	s.run(2000, constants.StepMs)
	assert.Len(t, alerted, 1, "told once while it goes on watching")

	// It falls past WatchAt and goes on watching until CalmAt
	s.move(0)
	s.run(1000, constants.StepMs)
	_, watching = Watching(s.ctx, s.observer)
	assert.True(t, watching, "above CalmAt")
	assert.Greater(t, Suspicion(s.ctx, s.observer), tuning.CalmAt)

	s.run(10000, constants.StepMs)
	_, watching = Watching(s.ctx, s.observer)
	assert.False(t, watching, "calm")

	// And it can begin again
	s.move(0.4)
	s.run(secondsToWatch*1000+constants.StepMs*2, constants.StepMs)
	assert.Len(t, alerted, 2)
}

func TestTheSameRunGivesTheSameLevelsAtAnyLengthOfStep(t *testing.T) {
	run := func(stepMs int64) int64 {
		s := newSuspicionScene(t)
		s.move(0.4)
		s.run(2000, stepMs)
		s.move(0)
		s.run(800, stepMs)

		return s.level()
	}

	assert.Equal(t, run(8), run(8), "twice")
	assert.Equal(t, run(8), run(16), "steps of 8 and of 16 ms")
	assert.Equal(t, run(8), run(4))
}

func TestAnInfectedOrFallenOrControlledBodySuspectsNothing(t *testing.T) {
	s := newSuspicionScene(t)
	s.move(0.4)
	s.run(1000, constants.StepMs)
	require.NotZero(t, s.level())

	require.True(t, Infect(s.ctx, s.observer))
	s.run(constants.StepMs, constants.StepMs)
	assert.Zero(t, s.level(), "an infected npc is no observer")

	s = newSuspicionScene(t)
	s.move(0.4)
	s.run(1000, constants.StepMs)
	newHealthSystem(s.ctx).Init()
	Damage(s.ctx, s.observer, 1000)
	s.run(constants.StepMs, constants.StepMs)
	assert.Zero(t, s.level(), "a fallen one neither")
}

func TestAWorldWithNoPlayerRaisesNothingAndLetsSuspicionFall(t *testing.T) {
	ctx := newTestScene().ctx
	observer := otherScientist(ctx)
	ctx.SuspicionComponentManager.AddComponent(observer, NewSuspicionComponent())
	require.True(t, SetSuspicion(ctx, observer, 500))

	system := NewSuspicionSystem(ctx)
	system.Process(1000)

	assert.Equal(t, int64(500-130), Suspicion(ctx, observer))
	assert.NotPanics(t, func() { system.Process(constants.StepMs) })
}

func TestAnObserverWithNoSuspicionComponentIsLeftAlone(t *testing.T) {
	s := newSuspicionScene(t)
	bare := otherScientist(s.ctx)
	s.put(bare, maps.TileCenter(4, 2))
	s.ctx.BodyIndex.Refresh()

	s.move(0.4)
	assert.NotPanics(t, func() { s.run(1000, constants.StepMs) })
	assert.False(t, s.ctx.SuspicionComponentManager.HasComponent(bare))
}

// infectionUnderWay has the player infect a target, as the infection system does, and keeps it
// under way without completing it.
func (s *suspicionScene) infectionUnderWay(target entity.Entity) {
	s.ctx.infecting = Infecting{Source: s.player, Target: target, TotalMs: 1 << 30}
	s.ctx.infectingNow = true
}

func TestAWitnessOfAnInfectionGainsSuspicionAndTheTargetDoesNot(t *testing.T) {
	s := newSuspicionScene(t)

	target := otherScientist(s.ctx)
	s.ctx.SuspicionComponentManager.AddComponent(target, NewSuspicionComponent())
	s.put(target, maps.TileCenter(4, 2))
	facing(t, s.ctx, target, maps.TileCenter(4, 1))
	s.ctx.BodyIndex.Refresh()

	s.infectionUnderWay(target)
	s.run(1000, constants.StepMs)

	assert.Equal(t, s.ctx.Tuning.Suspicion.InfectingPerSecond*1000, s.level(), "the one that sees it")

	targetLevel := func() int64 {
		component, _ := s.ctx.SuspicionComponentManager.GetComponent(target)
		return component.Level
	}
	assert.Zero(t, targetLevel(), "the one it is done to is not alarmed by it")
}

func TestAnInfectionNobodyIsInSightOfRaisesNothing(t *testing.T) {
	s := newSuspicionScene(t)
	target := otherScientist(s.ctx)
	s.put(s.observer, maps.TileCenter(1, 2)) // behind the wall stub from the player on row 4
	facing(t, s.ctx, s.observer, maps.TileCenter(4, 1))
	s.ctx.BodyIndex.Refresh()

	s.infectionUnderWay(target)
	s.run(3000, constants.StepMs)

	assert.Zero(t, s.level())
}

func TestAnNpcIsAlertedForTheSignalThatRaisedItTheMost(t *testing.T) {
	s := newSuspicionScene(t)

	var alerted []NpcAlertedEvent
	s.ctx.NpcAlerted.Subscribe(func(e NpcAlertedEvent) { alerted = append(alerted, e) })

	// Running (200) and infecting (400) together: the infection is what it is alerted for
	target := otherScientist(s.ctx)
	s.infectionUnderWay(target)
	s.move(0.4)
	s.run(2000, constants.StepMs)

	require.Len(t, alerted, 1)
	assert.Equal(t, CauseInfecting, alerted[0].Cause)

	// A suspicion that was set, and not raised, is alerted for nothing
	s = newSuspicionScene(t)
	s.ctx.NpcAlerted.Subscribe(func(e NpcAlertedEvent) { alerted = append(alerted, e) })
	require.True(t, SetSuspicion(s.ctx, s.observer, 900))
	s.run(constants.StepMs, constants.StepMs)

	require.Len(t, alerted, 2)
	assert.Equal(t, CauseNone, alerted[1].Cause)
}
