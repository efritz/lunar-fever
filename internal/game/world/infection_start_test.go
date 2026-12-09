package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// infectionScene is the test map with an infected player and a scientist beside them, and the
// infection system, which is run on its own.
type infectionScene struct {
	t      *testing.T
	ctx    *World
	player entity.Entity
	target entity.Entity
	system system.System
}

func newInfectionScene(t *testing.T) *infectionScene {
	t.Helper()

	ctx := newTestScene().ctx
	player := CreatePlayer(ctx, maps.TileCenter(4, 2))
	require.True(t, Infect(ctx, player))

	target := otherScientist(ctx)
	moveTo(t, ctx, target, maps.TileCenter(4, 3))
	ctx.BodyIndex.Refresh()

	return &infectionScene{t: t, ctx: ctx, player: player, target: target, system: NewInfectionSystem(ctx)}
}

func (s *infectionScene) run(ms int64) {
	for elapsed := int64(0); elapsed < ms; elapsed += 8 {
		s.system.Process(8)
	}
}

func TestStandingNextToAScientistInfectsNobody(t *testing.T) {
	s := newInfectionScene(t)

	s.run(2 * s.ctx.Tuning.Body.InfectionMs)

	assert.False(t, s.ctx.Infected(s.target), "nobody is infected by being near")
	_, underWay := s.ctx.Infecting()
	assert.False(t, underWay)
}

func TestAnInfectionThatIsBegunIsDoneAfterTheTimeAndAnnouncedOnce(t *testing.T) {
	s := newInfectionScene(t)

	var started, completed []entity.Entity
	s.ctx.InfectionStarted.Subscribe(func(e InfectionStartedEvent) { started = append(started, e.Target) })
	s.ctx.InfectionCompleted.Subscribe(func(e InfectionCompletedEvent) { completed = append(completed, e.Target) })

	require.True(t, StartInfection(s.ctx, s.player, s.target))
	s.run(s.ctx.Tuning.Body.InfectionMs / 2)

	infecting, ok := s.ctx.Infecting()
	require.True(t, ok)
	assert.Equal(t, s.target, infecting.Target)
	assert.InDelta(t, 0.5, infecting.Progress(), 0.02)
	assert.False(t, s.ctx.Infected(s.target))

	s.run(s.ctx.Tuning.Body.InfectionMs)
	assert.True(t, s.ctx.Infected(s.target))
	assert.Equal(t, []entity.Entity{s.target}, started)
	assert.Equal(t, []entity.Entity{s.target}, completed)

	_, underWay := s.ctx.Infecting()
	assert.False(t, underWay, "and it is over")
}

func TestAnInfectionIsLetGoWhenTheTargetGoesOutOfReachOrBehindAWallAndBeginsAgainFromNothing(t *testing.T) {
	s := newInfectionScene(t)
	require.True(t, StartInfection(s.ctx, s.player, s.target))
	s.run(s.ctx.Tuning.Body.InfectionMs / 2)

	// Out of reach
	moveTo(t, s.ctx, s.target, maps.TileCenter(4, 2).Add(math.Vector{X: InfectionReach + 20}))
	s.ctx.BodyIndex.Refresh()
	s.run(8)
	_, underWay := s.ctx.Infecting()
	assert.False(t, underWay, "it is let go")

	// Back in reach, it is not the same infection: nothing goes on until it is begun again
	moveTo(t, s.ctx, s.target, maps.TileCenter(4, 3))
	s.ctx.BodyIndex.Refresh()
	s.run(s.ctx.Tuning.Body.InfectionMs * 2)
	assert.False(t, s.ctx.Infected(s.target))

	require.True(t, StartInfection(s.ctx, s.player, s.target))
	s.run(16)
	infecting, ok := s.ctx.Infecting()
	require.True(t, ok)
	assert.Less(t, infecting.Progress(), float32(0.1), "from the start")

	// Behind the wall stub, which is between rows 2 and 3
	moveTo(t, s.ctx, s.player, maps.TileCenter(2, 2))
	moveTo(t, s.ctx, s.target, maps.TileCenter(3, 2))
	s.ctx.BodyIndex.Refresh()
	s.run(8)
	_, underWay = s.ctx.Infecting()
	assert.False(t, underWay, "a wall between them lets it go")
}

func TestAnInfectionIsLetGoWhenTheCarrierFallsOrIsSealedAndBeginsOnAnotherFromNothing(t *testing.T) {
	s := newInfectionScene(t)
	other := otherScientist(s.ctx)
	moveTo(t, s.ctx, other, maps.TileCenter(5, 2))
	s.ctx.BodyIndex.Refresh()

	require.True(t, StartInfection(s.ctx, s.player, s.target))
	s.run(s.ctx.Tuning.Body.InfectionMs / 2)

	require.True(t, StartInfection(s.ctx, s.player, other), "another can be begun on")
	s.run(16)
	infecting, ok := s.ctx.Infecting()
	require.True(t, ok)
	assert.Equal(t, other, infecting.Target)
	assert.Less(t, infecting.Progress(), float32(0.1), "and the time spent on the first is lost")

	suit, ok := CreateCarriedObject(s.ctx, ObjectSuit, s.player)
	require.True(t, ok)
	require.True(t, PutOn(s.ctx, s.player, suit))
	require.True(t, SealHelmet(s.ctx, s.player))
	s.run(8)
	_, underWay := s.ctx.Infecting()
	assert.False(t, underWay, "a helmet that is shut lets it go")
}

func TestAnInfectionCannotBeBegunBySomeoneWhoCannotOrOnSomeoneWhoCannotBeInfected(t *testing.T) {
	s := newInfectionScene(t)

	assert.True(t, CanStartInfection(s.ctx, s.player, s.target))
	assert.False(t, CanStartInfection(s.ctx, s.player, s.player), "not oneself")
	assert.False(t, StartInfection(s.ctx, s.player, s.player))

	// Only the body the player holds infects
	bystander := otherScientist(s.ctx)
	moveTo(t, s.ctx, bystander, maps.TileCenter(5, 3))
	require.True(t, Infect(s.ctx, bystander))
	other := otherScientist(s.ctx)
	moveTo(t, s.ctx, other, maps.TileCenter(5, 4))
	s.ctx.BodyIndex.Refresh()
	assert.False(t, CanStartInfection(s.ctx, bystander, other), "an infected npc left standing does not")
	assert.Equal(t, "Only the body you hold infects", whyInfect(s.ctx, bystander, other))

	// Too far
	far := otherScientist(s.ctx)
	moveTo(t, s.ctx, far, maps.TileCenter(4, 2).Add(math.Vector{X: InfectionReach + 20}))
	s.ctx.BodyIndex.Refresh()
	assert.False(t, CanStartInfection(s.ctx, s.player, far))
	assert.Equal(t, "Too far, or something is in the way", whyInfect(s.ctx, s.player, far))

	// Not one that is infected already, nor one that has fallen
	require.True(t, Infect(s.ctx, s.target))
	assert.False(t, CanStartInfection(s.ctx, s.player, s.target))

	// Not by a body that is not infected
	clean := newInfectionScene(t)
	clean.ctx.InfectedComponentManager.RemoveComponent(clean.player)
	assert.False(t, CanStartInfection(clean.ctx, clean.player, clean.target))
	assert.Equal(t, "You are not infected", whyInfect(clean.ctx, clean.player, clean.target))

	// Not on one who is sealed in a suit, until the helmet is open
	sealed := newInfectionScene(t)
	suit, ok := CreateCarriedObject(sealed.ctx, ObjectSuit, sealed.target)
	require.True(t, ok)
	require.True(t, PutOn(sealed.ctx, sealed.target, suit))
	require.True(t, SealHelmet(sealed.ctx, sealed.target))
	assert.False(t, CanStartInfection(sealed.ctx, sealed.player, sealed.target))
	assert.Equal(t, "Their helmet is shut", whyInfect(sealed.ctx, sealed.player, sealed.target))
	require.True(t, OpenHelmet(sealed.ctx, sealed.target))
	assert.True(t, CanStartInfection(sealed.ctx, sealed.player, sealed.target))

	newHealthSystem(clean.ctx).Init()
	Damage(clean.ctx, clean.target, 1000)
	require.True(t, Infect(clean.ctx, clean.player))
	assert.False(t, CanStartInfection(clean.ctx, clean.player, clean.target), "one that has fallen")
}

func TestInfectIsAChoiceOfAScientistThatIsNotInfectedAndWorksFromTheMenu(t *testing.T) {
	s := newInfectionScene(t)

	target, ok := InteractableFor(s.ctx, s.player)
	require.True(t, ok)
	require.Equal(t, InteractableScientist, target.Kind)
	assert.Equal(t, s.target, target.Entity)
	assert.Equal(t, "Scientist", NameOf(s.ctx, target))
	assert.Equal(t, "Infect", ActionInfect.Label())

	assert.Equal(t, []Choice{{ActionInfect, true}}, MenuChoices(s.ctx, s.player, target))
	require.True(t, Interact(s.ctx, s.player, target, ActionInfect))

	_, begun := s.ctx.Infecting()
	assert.False(t, begun, "it begins in the next update of the infection system")
	s.run(16)
	infecting, ok := s.ctx.Infecting()
	require.True(t, ok)
	assert.Equal(t, s.target, infecting.Target)

	// Offered to nobody but the body the player holds, which is the one that infects
	_, ok = InteractableFor(s.ctx, s.target)
	assert.False(t, ok, "an npc is offered no scientist, nor itself")
}

func TestAnInfectionRingIsLongerThanItsChoicesAreGreyForABodyThatIsNotInfected(t *testing.T) {
	s := newInfectionScene(t)
	s.ctx.InfectedComponentManager.RemoveComponent(s.player)

	target, ok := InteractableFor(s.ctx, s.player)
	require.True(t, ok)
	assert.Equal(t, []Choice{{ActionInfect, false}}, MenuChoices(s.ctx, s.player, target), "it is shown, grey, so the menu is the same")
	assert.False(t, Interact(s.ctx, s.player, target, ActionInfect))
}
