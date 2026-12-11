// Package sound makes the noises of the game: it listens to what the world announces and
// asks the engine's player for the sound that goes with it.
package sound

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/audio"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// The sounds the game plays, which are the files of assets/sounds.
const (
	Breach    audio.Sound = "breach"
	Explosion audio.Sound = "explosion"
	FuseTick  audio.Sound = "fuse_tick"
	Hurt      audio.Sound = "hurt"
	Death     audio.Sound = "death"
	Thud      audio.Sound = "thud"
	Siren     audio.Sound = "siren"

	DoorOpen    audio.Sound = "door_open"
	DoorShut    audio.Sound = "door_shut"
	DoorRefused audio.Sound = "door_refused"

	SuitRustle audio.Sound = "suit_rustle"
	SuitSeal   audio.Sound = "suit_seal"
)

// Sounds are all of them, for a test that holds that each has a file.
var Sounds = []audio.Sound{Breach, Explosion, FuseTick, Hurt, Death, Thud, Siren, DoorOpen, DoorShut, DoorRefused, SuitRustle, SuitSeal}

const (
	// hearingRange is how far from the middle of the view a sound can still be heard: twenty
	// tiles, which is a little more than the width of the window.
	hearingRange = float32(20 * constants.TileSize)

	// panRange is how far to one side of the middle of the view a sound is heard from one
	// speaker alone: the edge of the window. A sound that happens on screen is heard from
	// where it is seen.
	panRange = float32(constants.DisplayWidth) / 2

	// inaudible is the volume below which a sound is not asked for. It would take one of the
	// mixer's voices and nobody could hear it.
	inaudible = 0.01
)

const (
	// hurtGapMs is how long a scientist is quiet for after crying out. Being outside costs
	// health on every update, and would otherwise be a cry on every one.
	hurtGapMs = int64(400)

	// thudGapMs is how long a thing that the rover hit stays quiet for. The rover pressed
	// against a wall meets it on every step.
	thudGapMs = int64(250)

	// thudMinSpeed is the slowest blow from the rover that is heard, in units per
	// millisecond, and thudLoudSpeed the speed at which it is as loud as it gets. A rover
	// that settles against a wall, or a scientist that walks into it, is below the first.
	thudMinSpeed  = float32(0.1)
	thudLoudSpeed = float32(0.35)

	// refusedGapMs is how long a door stays quiet for after it refused. An npc waiting at a door
	// asks it again on every update.
	refusedGapMs = int64(600)
)

// cueSystem plays the sound that goes with what the world announces. It acts when it is told
// of something, and from one update to the next only keeps the time.
//
// A sound is placed by where it happened, as heard from the middle of the view: it is quieter
// the further it is, and comes from the side that it is on.
type cueSystem struct {
	*client.GameContext

	// nowMs is how long the game has been updated for.
	nowMs int64

	// hurt and thud are when each scientist last cried out, and each body the rover hit last
	// sounded, by entity id.
	hurt quiet
	thud quiet

	// refused is when each door last refused, by doorKey.
	refused quiet
}

func NewCueSystem(ctx *client.GameContext) system.System {
	return newCueSystem(ctx)
}

func newCueSystem(ctx *client.GameContext) *cueSystem {
	return &cueSystem{
		GameContext: ctx,
		hurt:        quiet{gapMs: hurtGapMs, lastMs: map[int64]int64{}},
		thud:        quiet{gapMs: thudGapMs, lastMs: map[int64]int64{}},
		refused:     quiet{gapMs: refusedGapMs, lastMs: map[int64]int64{}},
	}
}

func (s *cueSystem) Init() {
	s.WallBreached.Subscribe(s.onWallBreached)
	s.ChargeFuseTicked.Subscribe(s.onChargeFuseTicked)
	s.ChargeDetonated.Subscribe(s.onChargeDetonated)
	s.EntityDamaged.Subscribe(s.onEntityDamaged)
	s.EntityDied.Subscribe(s.onEntityDied)
	s.EntitiesCollided.Subscribe(s.onEntitiesCollided)
	s.EntityManager.Removed.Subscribe(s.onEntityRemoved)
	s.DoorOpened.Subscribe(s.onDoorOpened)
	s.DoorShut.Subscribe(s.onDoorShut)
	s.DoorRefused.Subscribe(s.onDoorRefused)
	s.SuitChanged.Subscribe(s.onSuitChanged)
}

func (s *cueSystem) Process(elapsedMs int64) {
	s.nowMs += elapsedMs
}

func (s *cueSystem) onWallBreached(e world.WallBreachedEvent) {
	from, to := e.Ends()
	s.playAt(Breach, from.Add(to).Divs(2), 0.8)
}

func (s *cueSystem) onChargeFuseTicked(e world.ChargeFuseTickedEvent) {
	s.playAt(FuseTick, e.Position, 0.5)
}

func (s *cueSystem) onChargeDetonated(e world.ChargeDetonatedEvent) {
	s.playAt(Explosion, e.Position, 1)
}

func (s *cueSystem) onEntityDamaged(e world.EntityDamagedEvent) {
	// A blow that killed is heard as a death, which is announced on its own, and a robot has no
	// voice to cry out with.
	if s.IsRobot(e.Entity) || s.Fallen(e.Entity) || !s.hurt.allow(e.Entity.ID, s.nowMs) {
		return
	}

	s.playAtEntity(Hurt, e.Entity, 0.8, voicePitch(e.Entity.ID))
}

func (s *cueSystem) onEntityDied(e world.EntityDeathEvent) {
	if s.IsRobot(e.Entity) {
		return
	}

	s.playAtEntity(Death, e.Entity, 1, voicePitch(e.Entity.ID))
}

func (s *cueSystem) onEntitiesCollided(e physics.EntitiesCollidedEvent) {
	rover, other := e.Entity1, e.Entity2
	switch {
	case s.GroupManager.HasGroup(e.Entity1, constants.GroupRover):
	case s.GroupManager.HasGroup(e.Entity2, constants.GroupRover):
		rover, other = e.Entity2, e.Entity1
	default:
		return
	}

	// The rover is what is heard, as it is where the blow was, near enough, where the other
	// body may be a long wall.
	speed := e.ClosingSpeed()
	if speed < thudMinSpeed || !s.thud.allow(other.ID, s.nowMs) {
		return
	}

	// A harder blow is louder and lower, and a glancing one lighter, so that a rover that
	// brushes along a wall does not knock the same note each time.
	strength := min(1, speed/thudLoudSpeed)
	s.playAtEntity(Thud, rover, 0.9*strength, 1.2-0.4*strength)
}

func (s *cueSystem) onDoorOpened(e world.DoorOpenedEvent) {
	s.playAt(DoorOpen, edgeMiddle(e.EdgeRef), 0.5)
}

func (s *cueSystem) onDoorShut(e world.DoorShutEvent) {
	s.playAt(DoorShut, edgeMiddle(e.EdgeRef), 0.5)
}

func (s *cueSystem) onDoorRefused(e world.DoorRefusedEvent) {
	if !s.refused.allow(doorKey(e.EdgeRef), s.nowMs) {
		return
	}

	s.playAt(DoorRefused, edgeMiddle(e.EdgeRef), 0.7)
}

// onSuitChanged is heard from the scientist: a shut helmet is its own sound, and anything else
// (the suit put on or taken off, the helmet opened) is the cloth.
func (s *cueSystem) onSuitChanged(e world.SuitChangedEvent) {
	sound := SuitRustle
	if e.Sealed {
		sound = SuitSeal
	}

	s.playAtEntity(sound, e.Scientist, 0.5, 1)
}

// edgeMiddle is the middle of an edge of the map, where a door on it is heard from.
func edgeMiddle(edge maps.EdgeRef) math.Vector {
	from, to := edge.Ends()
	return from.Add(to).Divs(2)
}

// doorKey numbers an edge of the map for the throttle, which is kept by an id.
func doorKey(edge maps.EdgeRef) int64 {
	return (int64(edge.Row)*1_000_000+int64(edge.Col))*4 + int64(edge.Edge)
}

func (s *cueSystem) onEntityRemoved(e entity.RemovedEvent) {
	s.hurt.forget(e.Entity.ID)
	s.thud.forget(e.Entity.ID)
}

// voicePitch is the pitch of a scientist's voice, by entity id, from a little under to a little
// over one. Each scientist has their own, which is the same every time, so that a crowd does
// not cry out in one voice, and a test knows what to expect.
func voicePitch(id int64) float32 {
	return 0.9 + 0.05*float32(id%5)
}

// playAtEntity plays a sound where an entity is, at a pitch. An entity with no body is not heard.
func (s *cueSystem) playAtEntity(sound audio.Sound, e entity.Entity, volume, pitch float32) {
	if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(e); ok {
		s.play(sound, physicsComponent.Body.Position, volume, pitch)
	}
}

// playAt plays a sound that happened at a position in the world, at the volume it has where it
// happened, as heard from the middle of the view.
func (s *cueSystem) playAt(sound audio.Sound, position math.Vector, volume float32) {
	s.play(sound, position, volume, 1)
}

func (s *cueSystem) play(sound audio.Sound, position math.Vector, volume, pitch float32) {
	if options := hearingFrom(s.GameContext, hearingRange).Place(position, volume); options.Volume >= inaudible {
		options.Pitch = pitch
		s.AudioContext.Play(sound, options)
	}
}

// hearingFrom returns the listener of the game: the middle of the view, which hears as far
// as a range.
func hearingFrom(ctx *client.GameContext, hearing float32) audio.Listener {
	return audio.Listener{Position: ctx.Camera.Bounds().Center(), Range: hearing, PanRange: panRange}
}

// quiet remembers when each thing last made a sound, to keep something that happens on every
// update from being heard on every update.
type quiet struct {
	gapMs  int64
	lastMs map[int64]int64
}

// allow returns true, and remembers the time, if the thing with an id has not sounded in the
// last gap. It is only ever asked about one thing, never walked.
func (q *quiet) allow(id, nowMs int64) bool {
	if last, ok := q.lastMs[id]; ok && nowMs-last < q.gapMs {
		return false
	}

	q.lastMs[id] = nowMs
	return true
}

func (q *quiet) forget(id int64) {
	delete(q.lastMs, id)
}
