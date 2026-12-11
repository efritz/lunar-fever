package world

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
)

const (
	// moteBlastReach and moteBlastSpeed are how far from a breach the motes are thrown, and
	// how fast at the wall, in units a second.
	moteBlastReach = float32(constants.TileSize * 4)
	moteBlastSpeed = float32(900)

	// PoisonReach is how near the middle of a scientist a mote of poison has to be to infect
	// them: it is touching their body, which is an octagon of the apothem of an agent.
	PoisonReach = float32(constants.AgentApothem)

	// motePuffReach and motePuffSpeed are how far from a door that opens or shuts the motes
	// are stirred, and how fast at the door: a puff, and not a breach.
	motePuffReach = float32(constants.TileSize * 1.5)
	motePuffSpeed = float32(160)
)

// Emit makes motes of a kind at a point of the world, which spread from it, and returns how many it made:
// fewer than asked if the world is at the most it holds of the kind. It is what a controller
// calls to release poison.
func Emit(ctx *World, kind motes.Kind, point math.Vector, count int) int {
	return ctx.Motes.Emit(kind, point, count)
}

// dustPerWallUnit is how many motes of dust a wall that is destroyed gives for each unit of its
// length, and dustPerCharge how many a charge gives where it goes off.
const (
	dustPerWallUnit = float32(0.9)
	dustPerCharge   = 60
)

// EmitDust leaves dust at a point of the world, which spreads from it and hangs for a while: what
// something messy leaves when it goes off or breaks, such as a charge. It returns how many motes it
// made, which is fewer than asked at the most the world holds of them.
func EmitDust(ctx *World, point math.Vector, count int) int {
	return ctx.Motes.Emit(motes.Dust, point, count)
}

// EmitDustAlong leaves dust along a line from one point of the world to another, so many motes
// for each unit of its length, in a spot every eight units, each pushed a little to one side or the
// other of the line, which is what a wall that is destroyed gives from all its parts.
func EmitDustAlong(ctx *World, from, to math.Vector, perUnit float32) int {
	const spacing = float32(8)

	length := to.Sub(from).Len()
	spots := max(1, int(length/spacing))
	perSpot := max(1, int(perUnit*length/float32(spots)+0.5))
	across := to.Sub(from).Orthogonalize().Normalize().Muls(spacing)

	made := 0
	for i := range spots {
		at := from.Add(to.Sub(from).Muls((float32(i) + 0.5) / float32(spots)))
		side := across
		if i%2 == 1 {
			side = across.Neg()
		}

		made += ctx.Motes.Emit(motes.Dust, at.Add(side), perSpot)
	}

	return made
}

// motesSystem steps the motes of the world, stirs them round the bodies that move, takes some
// through the vents, throws
// them out through a wall that is breached, infects the scientists that poison reaches, and has the
// robots take up the motes they pass over.
// It runs after the decompression system, so that the force on a mote is that of the same
// update as the force on a body.
type motesSystem struct {
	*World

	// bodies are the bodies that are moving, found again on every update.
	bodies []motes.Disturber

	// spent are the indexes of the motes of poison that have infected someone in this update.
	spent []int
}

func NewMotesSystem(ctx *World) system.System {
	return &motesSystem{World: ctx}
}

func (s *motesSystem) Init() {
	s.WallBreached.Subscribe(s.onWallBreached)
	s.DoorOpened.Subscribe(func(e DoorOpenedEvent) { s.puff(e.EdgeRef) })
	s.DoorShut.Subscribe(func(e DoorShutEvent) { s.puff(e.EdgeRef) })
}

// puff stirs the motes at a door that has opened or shut, as the leaf moving through the air
// does.
func (s *motesSystem) puff(edge maps.EdgeRef) {
	from, to := edge.Ends()
	s.Motes.Blast(from.Add(to).Divs(2), motePuffReach, motePuffSpeed)
}

// onWallBreached throws the motes round the wall outward.
func (s *motesSystem) onWallBreached(e WallBreachedEvent) {
	from, to := e.Ends()
	s.Motes.Blast(from.Add(to).Divs(2), moteBlastReach, moteBlastSpeed)

	// What was the wall comes off it as dust, along its whole length and on both sides
	EmitDustAlong(s.World, from, to, dustPerWallUnit)
}

// findBodies lists every body that is moving, with how far from it motes are stirred.
func (s *motesSystem) findBodies() {
	s.bodies = s.bodies[:0]

	for _, entity := range s.PhysicsCollection.Entities() {
		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok || physicsComponent.Body.Static() {
			continue
		}

		// A robot takes up the motes in its way (clean), and does not push them out of it
		if s.IsRobot(entity) {
			continue
		}

		// A body's velocity is in units a millisecond
		body := physicsComponent.Body
		velocity := body.LinearVelocity.Muls(1000)
		if velocity.Len() < s.Motes.Tuning().WakeSpeed {
			continue
		}

		bound := body.CoverBound()
		s.bodies = append(s.bodies, s.Motes.DisturberOf(body.Position, velocity, bound.Width(), bound.Height()))
	}
}

func (s *motesSystem) Process(elapsedMs int64) {
	dtSec := float32(elapsedMs) / 1000

	s.findBodies()
	s.Motes.Disturb(dtSec, s.bodies)
	s.Motes.Carry(s.ventPoints, dtSec)
	s.Motes.Step(dtSec)
	s.infect()
	s.clean()
}

// clean takes away the motes, of any kind, within Tuning.Robot.CleanReach of the middle of each
// robot that has not been destroyed, wherever it is and whatever it is doing: it is a vacuum
// whether it sweeps, goes to a room, or flees. The robots are taken in the order of the collection.
func (s *motesSystem) clean() {
	reach := s.Tuning.Robot.CleanReach
	if reach <= 0 || len(s.Motes.All()) == 0 {
		return
	}

	for _, robot := range s.RobotCollection.Entities() {
		if s.Fallen(robot) {
			continue
		}

		if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(robot); ok {
			s.Motes.RemoveWithin(physicsComponent.Body.Position, reach)
		}
	}
}

// infect infects every scientist that a mote of poison has reached and uses the mote up: a
// scientist who is up and not infected, with a mote of poison within PoisonReach of the
// middle of their body. A mote infects one scientist, the first to reach it in the order
// of the scientist collection, and a scientist is infected by one mote, the first that
// the grid of the motes offers.
func (s *motesSystem) infect() {
	if s.Motes.Count(motes.Poison) == 0 {
		return
	}

	s.spent = s.spent[:0]

	for _, entity := range s.ScientistCollection.Entities() {
		// A scientist with the helmet of a suit shut is not reached, and the mote stays
		if !CanInfect(s.World, entity) || Sealed(s.World, entity) {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		reaching := -1
		s.Motes.Within(physicsComponent.Body.Position, PoisonReach, func(index int) {
			if reaching < 0 && s.Motes.All()[index].Kind == motes.Poison && !slices.Contains(s.spent, index) {
				reaching = index
			}
		})

		if reaching < 0 {
			continue
		}

		// Infect announces it, and what hears may do anything but change the motes
		if Infect(s.World, entity) {
			s.spent = append(s.spent, reaching)
		}
	}

	// From the last, so that the mote that takes the place of one is not one to be removed
	slices.SortFunc(s.spent, func(a, b int) int { return b - a })
	for _, index := range s.spent {
		s.Motes.Remove(index)
	}
}
