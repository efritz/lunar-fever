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

// spreadScene is the test map with a player standing far off in room B, who does nothing, and
// npcs that keep a suspicion, one of which watches the player at the start.
type spreadScene struct {
	*suspicionScene
	watcher entity.Entity
}

func newSpreadScene(t *testing.T) *spreadScene {
	t.Helper()

	scene := newSuspicionScene(t)
	scene.put(scene.player, maps.TileCenter(1, 9))

	// The npc that the scene made is not wanted: put it out of the way, and calm
	scene.put(scene.observer, maps.TileCenter(1, 10))

	s := &spreadScene{suspicionScene: scene}
	scene.ctx.Tuning.Suspicion.SpreadReach = 200
	s.watcher = s.npcAt(maps.TileCenter(5, 1), math.Vector{X: 1})
	s.hold(s.watcher)

	return s
}

// npcAt adds an npc that keeps a suspicion, turned the way given.
func (s *spreadScene) npcAt(at, toward math.Vector) entity.Entity {
	npc := otherScientist(s.ctx)
	s.ctx.SuspicionComponentManager.AddComponent(npc, NewSuspicionComponent())
	s.put(npc, at)
	facing(s.t, s.ctx, npc, at.Add(toward))
	s.ctx.BodyIndex.Refresh()

	return npc
}

// hold makes an npc watch the player at the top of its level.
func (s *spreadScene) hold(npc entity.Entity) {
	component, ok := s.ctx.SuspicionComponentManager.GetComponent(npc)
	require.True(s.t, ok)

	component.Level, component.Watching, component.Subject = SuspicionMax*thousandths, true, s.player
}

// levelOf is the level of an npc, in thousandths of a point.
func (s *spreadScene) levelOf(npc entity.Entity) int64 {
	component, ok := s.ctx.SuspicionComponentManager.GetComponent(npc)
	require.True(s.t, ok)

	return component.Level
}

// runHolding updates the system for a length of time with the watcher kept watching, as a subject
// that goes on being seen would keep it.
func (s *spreadScene) runHolding(ms int64) {
	for elapsed := int64(0); elapsed < ms; elapsed += constants.StepMs {
		s.hold(s.watcher)
		s.system.Process(constants.StepMs)
	}
}

func TestAWatcherMakesTheNpcsThatSeeItWaryAtTheRateAndNoHigherThanTheCap(t *testing.T) {
	s := newSpreadScene(t)
	tuning := s.ctx.Tuning.Suspicion

	near := s.npcAt(maps.TileCenter(5, 3), math.Vector{X: -1})
	far := s.npcAt(maps.TileCenter(3, 5), math.Vector{X: -1})

	s.runHolding(1000)
	assert.Equal(t, tuning.SpreadPerSecond*1000, s.levelOf(near), "the near one rises at the rate")
	assert.Zero(t, s.levelOf(far), "the far one is out of its reach")

	s.runHolding(10000)
	assert.Equal(t, tuning.SpreadCap*1000, s.levelOf(near), "and not past the cap")
	_, watching := Watching(s.ctx, near)
	assert.False(t, watching, "wary by spread alone does not watch")
}

func TestSpreadDoesNotGoThroughAWallOrToAnNpcLookingAway(t *testing.T) {
	s := newSpreadScene(t)

	// Room B is across the wall from the east end of room A
	s.put(s.watcher, maps.TileCenter(5, 5))
	behindWall := s.npcAt(maps.TileCenter(5, 6), math.Vector{X: -1})
	turnedAway := s.npcAt(maps.TileCenter(5, 3), math.Vector{X: -1})
	facing(t, s.ctx, turnedAway, maps.TileCenter(5, 1))
	s.ctx.BodyIndex.Refresh()

	s.runHolding(3000)

	assert.Zero(t, s.levelOf(behindWall), "behind a wall")
	assert.Zero(t, s.levelOf(turnedAway), "with its back to it")
}

func TestSpreadReplacesTheFallAndHoldsALevelAtOrAboveTheCap(t *testing.T) {
	s := newSpreadScene(t)
	tuning := s.ctx.Tuning.Suspicion

	low := s.npcAt(maps.TileCenter(5, 3), math.Vector{X: -1})
	high := s.npcAt(maps.TileCenter(4, 3), math.Vector{X: -1})
	require.True(t, SetSuspicion(s.ctx, low, 100))
	require.True(t, SetSuspicion(s.ctx, high, tuning.SpreadCap+100))

	s.runHolding(1000)
	assert.Equal(t, (100+tuning.SpreadPerSecond)*1000, s.levelOf(low), "it rises by the rate, and does not fall as well")
	assert.Equal(t, (tuning.SpreadCap+100)*1000, s.levelOf(high), "one above the cap neither rises nor falls")

	// Out of sight of any watcher it falls again
	s.system.Process(constants.StepMs)
	s.watcherCalms()
	before := s.levelOf(high)
	s.run(1000, constants.StepMs)
	assert.Less(t, s.levelOf(high), before)
}

// watcherCalms has the watcher stop watching.
func (s *spreadScene) watcherCalms() {
	component, ok := s.ctx.SuspicionComponentManager.GetComponent(s.watcher)
	require.True(s.t, ok)
	component.Level, component.Watching, component.Subject = 0, false, entity.Entity{}
}

func TestWhatAnNpcSeesTheSubjectDoCountsBeforeSpread(t *testing.T) {
	s := newSpreadScene(t)

	// The player runs where the npc sees them, and the watcher is in its sight as well
	s.put(s.player, maps.TileCenter(5, 3).Add(math.Vector{X: 0, Y: -128}))
	npc := s.npcAt(maps.TileCenter(5, 3), math.Vector{X: -1})
	facing(t, s.ctx, npc, maps.TileCenter(4, 2))
	s.ctx.BodyIndex.Refresh()
	s.move(0.4)

	var alerted []NpcAlertedEvent
	s.ctx.NpcAlerted.Subscribe(func(e NpcAlertedEvent) { alerted = append(alerted, e) })

	s.runHolding(1000)
	assert.Equal(t, s.ctx.Tuning.Suspicion.RunningPerSecond*1000, s.levelOf(npc), "by the running rate and not that and spread too")

	s.runHolding(4000)
	require.NotEmpty(t, alerted)
	for _, event := range alerted {
		if event.Observer == npc {
			assert.Equal(t, CauseRunning, event.Cause, "alerted for what it saw, since spread is no signal")
		}
	}
}

func TestACoworkerIsMadeWaryFasterAndFromFurtherOff(t *testing.T) {
	s := newSpreadScene(t)
	tuning := s.ctx.Tuning.Suspicion

	const roleA, roleB = Role(11), Role(12)
	require.True(t, GiveBadge(s.ctx, s.watcher, roleA))

	// 220 units from the watcher, past SpreadReach and within CoworkerReach
	coworker := s.npcAt(maps.TileCenter(5, 1).Add(math.Vector{X: 220}), math.Vector{X: -1})
	stranger := s.npcAt(maps.TileCenter(4, 1).Add(math.Vector{X: 220}), math.Vector{X: -1})
	require.True(t, GiveBadge(s.ctx, coworker, roleA))
	require.True(t, GiveBadge(s.ctx, stranger, roleB))

	// Closer than SpreadReach, a stranger rises at the rate and a coworker at the factor of it
	closeStranger := s.npcAt(maps.TileCenter(3, 1).Add(math.Vector{X: 100}), math.Vector{X: -1})
	closeCoworker := s.npcAt(maps.TileCenter(4, 2), math.Vector{X: -1})
	require.True(t, GiveBadge(s.ctx, closeStranger, roleB))
	require.True(t, GiveBadge(s.ctx, closeCoworker, roleA))

	s.runHolding(1000)

	assert.Equal(t, tuning.SpreadPerSecond*tuning.CoworkerFactor*1000, s.levelOf(coworker), "from further than anyone else, and faster")
	assert.Zero(t, s.levelOf(stranger), "a stranger that far off is out of reach")
	assert.Equal(t, tuning.SpreadPerSecond*1000, s.levelOf(closeStranger))
	assert.Equal(t, tuning.SpreadPerSecond*tuning.CoworkerFactor*1000, s.levelOf(closeCoworker))
}

func TestTheLevelsAreTheSameWhateverOrderTheNpcsWereMadeIn(t *testing.T) {
	levels := func(reversed bool) []int64 {
		s := newSpreadScene(t)

		spots := []math.Vector{maps.TileCenter(5, 2), maps.TileCenter(4, 3), maps.TileCenter(5, 3), maps.TileCenter(3, 3)}
		if reversed {
			spots = []math.Vector{spots[3], spots[2], spots[1], spots[0]}
		}

		npcs := map[math.Vector]entity.Entity{}
		for _, spot := range spots {
			npcs[spot] = s.npcAt(spot, math.Vector{X: -1})
		}

		s.runHolding(2500)

		var levels []int64
		for _, spot := range []math.Vector{maps.TileCenter(5, 2), maps.TileCenter(4, 3), maps.TileCenter(5, 3), maps.TileCenter(3, 3)} {
			levels = append(levels, s.levelOf(npcs[spot]))
		}

		return levels
	}

	assert.Equal(t, levels(false), levels(true))
	assert.NotZero(t, levels(false)[0])
}

func TestAFallenOrInfectedWatcherSpreadsNothing(t *testing.T) {
	s := newSpreadScene(t)
	near := s.npcAt(maps.TileCenter(5, 3), math.Vector{X: -1})

	require.True(t, Infect(s.ctx, s.watcher))
	s.runHolding(1000)
	assert.Zero(t, s.levelOf(near), "an infected npc does not watch")
}

func TestNoSubjectMeansNoSpread(t *testing.T) {
	s := newSpreadScene(t)
	near := s.npcAt(maps.TileCenter(5, 3), math.Vector{X: -1})

	s.ctx.EntityManager.Remove(s.player)
	s.ctx.TagManager.RemoveTag(s.player)
	s.runHolding(500)

	assert.Zero(t, s.levelOf(near))
}

// A crowd of calm npcs costs the step what it did, and ten watchers among two hundred cost a bounded
// look at each.
func BenchmarkSuspicionSystemWithWatchers(b *testing.B) {
	scene := &spreadScene{suspicionScene: newSuspicionScene(&testing.T{})}
	ctx := scene.ctx

	for i := range 200 {
		npc := scene.npcAt(maps.TileCenter(3+i%3, 1+i/60), math.Vector{X: -1})
		if i%20 == 0 {
			scene.hold(npc)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		scene.system.Process(constants.StepMs)
		for _, npc := range ctx.ScientistCollection.Entities() {
			if component, ok := ctx.SuspicionComponentManager.GetComponent(npc); ok && component.Level < 100000 {
				component.Level = 100000
			}
		}
	}
}
