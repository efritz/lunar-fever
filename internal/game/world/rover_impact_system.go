package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
)

const (
	// roverImpactMinSpeed is the slowest blow from the rover that hurts, in world units per
	// millisecond. A rover that pulls away from rest against a scientist gains far less
	// than this in an update.
	roverImpactMinSpeed = float32(0.05)

	// roverImpactDamagePerSpeed is the health a blow takes for each unit per millisecond of
	// its speed. A rover driven flat out settles at a third of a unit, so such a blow takes
	// a third of a scientist's health.
	roverImpactDamagePerSpeed = float32(100)

	// roverImpactGapMs is how long the rover and a scientist it has hit must be apart
	// before it can hit them again. A scientist that is knocked on and caught up within it
	// is still in the one collision.
	roverImpactGapMs = int64(250)

	// roverBumpDustMinSpeed is the slowest blow against something that does not move that raises
	// dust, in world units per millisecond, and roverBumpDustPerSpeed how many motes each unit
	// per millisecond of the blow raises, up to roverBumpDustMost. A rover driven flat out
	// settles at a third of a unit, so such a blow raises about sixty.
	roverBumpDustMinSpeed = float32(0.08)
	roverBumpDustPerSpeed = float32(180)
	roverBumpDustMost     = 90
)

// RoverBumpedEvent says that a rover has run into something that does not move, where it met
// it, as hard as Speed (in world units per millisecond), and Away is the direction from the
// thing to the rover, which the sparks of it fly along. It is published once for each contact, with the
// dust that it raises.
type RoverBumpedEvent struct {
	Position math.Vector
	Away     math.Vector
	Speed    float32
}

// roverImpactSystem hurts a scientist that a moving rover runs into, once for each time it
// does. It acts when the collision system announces that two bodies met, and from one
// update to the next it only keeps the time.
type roverImpactSystem struct {
	*World

	// nowMs is how long the world has been updated for.
	nowMs int64

	// struckMs is when the rover last touched each scientist it has hit, by the id of the
	// scientist, and bumpedMs when it last touched each thing that does not move that it has
	// raised dust from, by the id of the thing. They are only ever asked about one entity and
	// never walked, so nothing depends on their order.
	struckMs map[int64]int64
	bumpedMs map[int64]int64
}

func NewRoverImpactSystem(ctx *World) system.System {
	return newRoverImpactSystem(ctx)
}

func newRoverImpactSystem(ctx *World) *roverImpactSystem {
	return &roverImpactSystem{World: ctx, struckMs: map[int64]int64{}, bumpedMs: map[int64]int64{}}
}

func (s *roverImpactSystem) Init() {
	s.EntitiesCollided.Subscribe(s.onEntitiesCollided)
	s.EntityManager.Removed.Subscribe(s.onEntityRemoved)
}

func (s *roverImpactSystem) Process(elapsedMs int64) {
	s.nowMs += elapsedMs
}

func (s *roverImpactSystem) onEntityRemoved(e entity.RemovedEvent) {
	delete(s.struckMs, e.Entity.ID)
	delete(s.bumpedMs, e.Entity.ID)
}

func (s *roverImpactSystem) onEntitiesCollided(e physics.EntitiesCollidedEvent) {
	// The rover's own speed toward what it met is its velocity along the normal, which
	// points from the first body toward the second.
	switch {
	case s.GroupManager.HasGroup(e.Entity1, constants.GroupRover):
		speed := min(e.ClosingSpeed(), e.Velocity1.Dot(e.Normal))
		s.touch(e.Entity2, speed)
		s.bump(e.Entity1, e.Entity2, speed, e.Normal.Neg())
	case s.GroupManager.HasGroup(e.Entity2, constants.GroupRover):
		speed := min(e.ClosingSpeed(), -e.Velocity2.Dot(e.Normal))
		s.touch(e.Entity1, speed)
		s.bump(e.Entity2, e.Entity1, speed, e.Normal)
	}
}

// bump raises dust where the rover has run into something that does not move, a wall, a door, a
// bench, or the edge of the map: in proportion to the blow, at the nearest part of it to the
// rover, and once for each contact, which lasts until the two have been apart for
// roverImpactGapMs, as a blow to a scientist does.
func (s *roverImpactSystem) bump(rover, struck entity.Entity, speed float32, away math.Vector) {
	struckPhysics, ok := s.PhysicsComponentManager.GetComponent(struck)
	if !ok || !struckPhysics.Body.Static() {
		return
	}

	if at, ok := s.bumpedMs[struck.ID]; ok && s.nowMs-at <= roverImpactGapMs {
		s.bumpedMs[struck.ID] = s.nowMs
		return
	}

	if speed < roverBumpDustMinSpeed {
		return
	}

	roverPhysics, ok := s.PhysicsComponentManager.GetComponent(rover)
	if !ok {
		return
	}

	// The part of the thing that is nearest the middle of the rover is where it was met
	bounds := struckPhysics.Body.CoverBound()
	at := roverPhysics.Body.Position
	at.X = max(bounds.Min.X, min(at.X, bounds.Max.X))
	at.Y = max(bounds.Min.Y, min(at.Y, bounds.Max.Y))

	s.bumpedMs[struck.ID] = s.nowMs
	EmitDust(s.World, at, min(int(speed*roverBumpDustPerSpeed), roverBumpDustMost))
	s.RoverBumped.Publish(RoverBumpedEvent{Position: at, Away: away, Speed: speed})
}

// touch takes health from a scientist or a robot that the rover has run into, unless this is the
// same contact that it was last hurt in.
//
// The speed of the blow is the slower of how fast the two closed and how fast the rover was
// itself going toward the scientist, so that one who walks into a rover that is parked, or
// that is driving away, is not hurt by their own speed.
//
// The speed cannot say that a blow has already landed: an npc that stands where it is has
// its velocity taken from it on every update, so a rover that pushes one along meets it at
// its full speed on every step. So a scientist is hurt once in a contact, and the contact
// lasts until the two have been apart for roverImpactGapMs.
func (s *roverImpactSystem) touch(touched entity.Entity, speed float32) {
	// A robot is hurt by the rover as a scientist is
	if !s.GroupManager.HasGroup(touched, constants.KindScientist) && !s.IsRobot(touched) {
		return
	}

	if at, ok := s.struckMs[touched.ID]; ok && s.nowMs-at <= roverImpactGapMs {
		s.struckMs[touched.ID] = s.nowMs
		return
	}

	if speed < roverImpactMinSpeed {
		return
	}

	// A scientist that has died is a body on the floor, and a robot destroyed a wreck, and neither
	// has more health to lose.
	if healthComponent, ok := s.HealthComponentManager.GetComponent(touched); !ok || !healthComponent.Alive() {
		return
	}

	s.struckMs[touched.ID] = s.nowMs
	Damage(s.World, touched, speed*roverImpactDamagePerSpeed)
}
