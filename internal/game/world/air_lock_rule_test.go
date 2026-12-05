package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// airLockScene is the world of the air lock test map with its chamber made an air lock, and
// the opener that runs over it.
type airLockScene struct {
	ctx    *World
	opener interface{ Process(int64) }
}

func newAirLockScene(t *testing.T) *airLockScene {
	t.Helper()

	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	require.NoError(t, ctx.AddAirLock(maps.AirLockTestChamber))

	return &airLockScene{ctx: ctx, opener: NewDoorOpenerSystem(ctx)}
}

// addScientist puts a scientist, with no health to lose, at a position.
func (s *airLockScene) addScientist(position math.Vector) entity.Entity {
	scientist := s.ctx.EntityManager.Create()
	s.ctx.GroupManager.AddGroup(scientist, constants.KindScientist)

	body := NewScientistBody()
	body.Position = position
	s.ctx.PhysicsComponentManager.AddComponent(scientist, &physics.PhysicsComponent{Body: body})

	return scientist
}

func (s *airLockScene) move(scientist entity.Entity, position math.Vector) {
	component, _ := s.ctx.PhysicsComponentManager.GetComponent(scientist)
	component.Body.Position = position
}

func (s *airLockScene) update() {
	s.opener.Process(16)
}

// atIn and atOut are beside the door into the chamber from room A and the door out of it
// into room B, and away from the other.
var (
	atIn  = math.Vector{X: 4*64 - 20, Y: 2*64 + 32}
	atOut = math.Vector{X: 6*64 + 20, Y: 2*64 + 32}
	away  = math.Vector{X: 2*64 + 32, Y: 3*64 + 32}
)

func TestADoorOfAnAirLockMayNotOpenWhileTheOtherIsOpen(t *testing.T) {
	s := newAirLockScene(t)
	scientist := s.addScientist(away)

	assert.True(t, s.ctx.MayOpen(doorIn, scientist))
	assert.True(t, s.ctx.MayOpen(doorOut, scientist))

	for _, body := range s.ctx.edgeBodies[doorIn] {
		component, _ := s.ctx.PhysicsComponentManager.GetComponent(body)
		component.CollisionsDisabled = true
	}

	assert.False(t, s.ctx.MayOpen(doorOut, scientist), "the other door is open")
	assert.True(t, s.ctx.doorOpen(doorIn))

	// A door that is no door of an air lock is not asked
	assert.True(t, s.ctx.MayOpen(maps.EdgeRef{Row: 1, Col: 1, Edge: maps.EastEdge}, scientist))
}

func TestAnOpenDoorIsNotShutByTheRule(t *testing.T) {
	s := newAirLockScene(t)
	scientist := s.addScientist(atIn)

	s.update()
	assert.True(t, s.ctx.doorOpen(doorIn))

	// It stays open update after update, with the other door shut and the rule asking about it
	for range 3 {
		s.update()
		assert.True(t, s.ctx.doorOpen(doorIn))
		assert.False(t, s.ctx.doorOpen(doorOut))
	}

	s.move(scientist, away)
	s.update()
	assert.False(t, s.ctx.doorOpen(doorIn), "a door shuts as it does for any other, once nobody is at it")
}

func TestTheDoorsOfAnAirLockAreNeverOpenTogether(t *testing.T) {
	s := newAirLockScene(t)
	inside := s.addScientist(atIn)
	outside := s.addScientist(atOut)

	// Both are at a door, in the same update: the door that comes first opens.
	s.update()
	assert.True(t, s.ctx.doorOpen(doorIn))
	assert.False(t, s.ctx.doorOpen(doorOut), "refused while the other is open")

	for range 3 {
		s.update()
		assert.False(t, s.ctx.doorOpen(doorIn) && s.ctx.doorOpen(doorOut))
		assert.False(t, s.ctx.doorOpen(doorOut))
	}

	// The one who held the first away, it shuts and the other opens
	s.move(inside, away)
	s.update()
	assert.False(t, s.ctx.doorOpen(doorIn))
	assert.False(t, s.ctx.doorOpen(doorIn) && s.ctx.doorOpen(doorOut))

	s.update()
	assert.True(t, s.ctx.doorOpen(doorOut))
	assert.False(t, s.ctx.doorOpen(doorIn))

	// And it is the same the other way round
	s.move(inside, atIn)
	for range 3 {
		s.update()
		assert.False(t, s.ctx.doorOpen(doorIn))
		assert.True(t, s.ctx.doorOpen(doorOut))
	}

	s.move(outside, away)
	s.update()
	s.update()
	assert.True(t, s.ctx.doorOpen(doorIn))
	assert.False(t, s.ctx.doorOpen(doorOut))
}

// A door that no air lock has is opened as it always was.
func TestADoorOfNoAirLockIsOpenedByTheOpenerAlone(t *testing.T) {
	ctx := newAirLockWorld(maps.NewAirLockTestMap())
	s := &airLockScene{ctx: ctx, opener: NewDoorOpenerSystem(ctx)}
	s.addScientist(atIn)
	s.addScientist(atOut)

	s.update()
	assert.True(t, ctx.doorOpen(doorIn))
	assert.True(t, ctx.doorOpen(doorOut))
}

// A rule that allows is not asked after, so a rule that overrides the others goes before them.
func TestARuleThatAllowsComesBeforeTheOthers(t *testing.T) {
	allow := func(*World, DoorRequest) Verdict { return Allow }
	rules := airLockRules
	t.Cleanup(func() { airLockRules = rules })
	airLockRules = append([]AirLockRule{allow}, rules...)

	s := newAirLockScene(t)
	s.addScientist(atIn)
	s.addScientist(atOut)

	s.update()
	assert.True(t, s.ctx.doorOpen(doorIn))
	assert.True(t, s.ctx.doorOpen(doorOut), "the rule that allows is asked before the rule of the other door")

	// A rule that refuses is last asked, after a rule that passes
	airLockRules = []AirLockRule{func(*World, DoorRequest) Verdict { return Pass }, func(*World, DoorRequest) Verdict { return Refuse }}
	s = newAirLockScene(t)
	s.addScientist(atIn)
	s.update()
	assert.False(t, s.ctx.doorOpen(doorIn))
}

// A door that opens or shuts is announced once, and not once for each of its bodies, with who
// it opened for. A door that is refused says nothing.
func TestDoorsAnnounceOpeningAndShutting(t *testing.T) {
	s := newAirLockScene(t)

	var opened []DoorOpenedEvent
	var shut []DoorShutEvent
	s.ctx.DoorOpened.Subscribe(func(e DoorOpenedEvent) { opened = append(opened, e) })
	s.ctx.DoorShut.Subscribe(func(e DoorShutEvent) { shut = append(shut, e) })

	require.Len(t, s.ctx.edgeBodies[doorIn], 2, "a door between two floor tiles is a body on each")

	inside := s.addScientist(atIn)
	s.addScientist(atOut)

	s.update()
	assert.Equal(t, []DoorOpenedEvent{{EdgeRef: doorIn, By: inside}}, opened)
	assert.Empty(t, shut)

	// Nothing is announced while it stays open, or while the other door is refused
	for range 3 {
		s.update()
	}
	assert.Len(t, opened, 1)

	s.move(inside, away)
	s.update()
	assert.Equal(t, []DoorShutEvent{{EdgeRef: doorIn}}, shut)
}

// A door that the rules keep shut for someone at it says so on its component while they are
// there, and says so no longer once it may open. A lock is a different thing.
func TestARefusedDoorSaysSoUntilItMayOpen(t *testing.T) {
	s := newAirLockScene(t)
	inside := s.addScientist(atIn)
	s.addScientist(atOut)

	refused := func(edge maps.EdgeRef) bool {
		for _, body := range s.ctx.edgeBodies[edge] {
			component, _ := s.ctx.DoorComponentManager.GetComponent(body)
			if component.Refused {
				return true
			}
		}

		return false
	}

	s.update()
	assert.False(t, refused(doorIn))
	assert.True(t, refused(doorOut), "somebody is at the outer door and the inner one is open")
	assert.False(t, s.ctx.DoorLocked(doorOut), "a refusal is no lock")

	s.move(inside, away)
	s.update()
	s.update()
	assert.True(t, s.ctx.doorOpen(doorOut))
	assert.False(t, refused(doorOut), "it opened")
	assert.False(t, refused(doorIn))
}
