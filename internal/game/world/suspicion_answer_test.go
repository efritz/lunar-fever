package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// answer gives an npc an answer to the alarm on a tile, as the npc movement system does when it sends
// one, which is what its floor is of.
func (s *suspicionScene) answer(e entity.Entity) {
	s.ctx.AnswerComponentManager.AddComponent(e, &AnswerComponent{Tile: maps.Tile{Row: 1, Col: 6}})
}

func (s *suspicionScene) suspicionOf(e entity.Entity) *SuspicionComponent {
	component, ok := s.ctx.SuspicionComponentManager.GetComponent(e)
	require.True(s.t, ok)
	return component
}

func TestAnAnswererThatSeesNothingHoldsAtItsFloorAndFallsWhenItsAnswerEnds(t *testing.T) {
	s := newSuspicionScene(t)
	floor := s.ctx.Tuning.Suspicion.AnswerAt

	s.answer(s.observer)
	s.run(10_000, constants.StepMs)
	assert.Equal(t, floor*thousandths, s.level(), "raised to its floor when it is sent, and held there")
	assert.True(t, s.suspicionOf(s.observer).Wary)

	s.ctx.AnswerComponentManager.RemoveComponent(s.observer)
	s.run(floor*thousandths/s.ctx.Tuning.Suspicion.FallPerSecond+constants.StepMs, constants.StepMs)
	assert.Zero(t, s.level(), "and falls as any level does once it has none")
	assert.False(t, s.suspicionOf(s.observer).Wary)
}

func TestAnAnswererAboveItsFloorFallsToItAndNoLower(t *testing.T) {
	s := newSuspicionScene(t)

	s.answer(s.observer)
	require.True(t, SetSuspicion(s.ctx, s.observer, 600))
	s.run(10_000, constants.StepMs)

	assert.Equal(t, s.ctx.Tuning.Suspicion.AnswerAt*thousandths, s.level())
}

// The answerer and a calm npc beside it face the player, who runs: the answerer, which starts at its
// floor, watches a second sooner.
func TestAnAnswererThatSeesARunWatchesSoonerThanACalmNpc(t *testing.T) {
	s := newSuspicionScene(t)
	calm := otherScientist(s.ctx)
	s.ctx.SuspicionComponentManager.AddComponent(calm, NewSuspicionComponent())
	s.put(calm, maps.TileCenter(5, 3))
	facing(t, s.ctx, calm, maps.TileCenter(4, 1))
	s.ctx.BodyIndex.Refresh()

	s.answer(s.observer)
	s.run(constants.StepMs, constants.StepMs)

	began := map[entity.Entity]int64{}
	s.move(0.4)
	for elapsed := int64(0); elapsed < 6000; elapsed += constants.StepMs {
		s.system.Process(constants.StepMs)
		for _, e := range []entity.Entity{s.observer, calm} {
			if _, seen := began[e]; !seen && s.suspicionOf(e).Watching {
				began[e] = elapsed
			}
		}
	}

	require.Contains(t, began, s.observer)
	require.Contains(t, began, calm)
	tuning := s.ctx.Tuning.Suspicion
	assert.InDelta(t, (tuning.WatchAt-tuning.AnswerAt)*1000/tuning.RunningPerSecond, began[s.observer], float64(constants.StepMs), "from its floor")
	assert.InDelta(t, tuning.WatchAt*1000/tuning.RunningPerSecond, began[calm], float64(constants.StepMs), "from nothing")
}

func TestAnAnswererBecomesWaryForTheAlarm(t *testing.T) {
	s := newSuspicionScene(t)

	var wary []NpcWaryEvent
	s.ctx.NpcWary.Subscribe(func(e NpcWaryEvent) { wary = append(wary, e) })

	s.answer(s.observer)
	s.run(1000, constants.StepMs)

	require.Len(t, wary, 1)
	assert.Equal(t, NpcWaryEvent{Observer: s.observer, Subject: s.player, Cause: CauseAlarm}, wary[0])
}

func TestAnAnswererThatSeesARunAsItIsSentIsWaryForTheRun(t *testing.T) {
	s := newSuspicionScene(t)

	var wary []NpcWaryEvent
	s.ctx.NpcWary.Subscribe(func(e NpcWaryEvent) { wary = append(wary, e) })

	s.answer(s.observer)
	s.move(0.4)
	s.run(constants.StepMs, constants.StepMs)

	require.Len(t, wary, 1)
	assert.Equal(t, CauseRunning, wary[0].Cause, "what it saw itself is why")
}
