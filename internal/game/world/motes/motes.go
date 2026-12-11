// Package motes is the specks that hang in the air of a base: dust, which does nothing, and
// poison, which infects. They are carried by the air, held by walls, let through a door that
// the air is going through, and wander when nothing carries them. It knows the tile map and
// asks what it needs of the air through an [Atmosphere], and knows nothing of entities. The
// world holds one [Motes], steps it, and acts on the poison.
//
// Everything here is deterministic: the motes draw on the *rand.Rand their caller gave, and
// nothing depends on the order of a map or on the clock.
package motes

import (
	stdmath "math"
	"math/rand"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// Kind is what a mote is.
type Kind uint8

const (
	// Dust does nothing. It comes of the air of a room, and goes with it.
	Dust Kind = iota

	// Poison infects a scientist it reaches. It is made by Emit, and nothing makes it
	// of itself.
	Poison
)

func (k Kind) String() string {
	switch k {
	case Dust:
		return "dust"
	case Poison:
		return "poison"
	}

	return "unknown"
}

// Tuning is the numbers that say how motes come, go, and move. The world holds one (which a
// file, the console, or a flag of the simulator can change), and the motes read it each step,
// so a change is seen in the next. Where a time is in seconds and a speed in units a second,
// the name says so.
type Tuning struct {
	// DustDensity is how many motes of dust hang over each floor tile in a room that is full
	// of air, and DustLifeSec how long one lasts. The rate that they come at is the first
	// over the second for every tile of the map. It is none by default: the air of a base is
	// clean, and dust is only what something messy leaves (Emit), which lasts DustLifeSec.
	DustDensity float32
	DustLifeSec float32

	// PoisonLifeSec is how long a mote of poison lasts in air. Both lives differ by up to
	// LifeSpread of themselves from one mote to the next, so that motes that began together
	// do not go together.
	PoisonLifeSec float32
	LifeSpread    float32

	// DustCap is the most motes of dust there are at once, and PoisonCap the most of poison.
	// A map of more tiles than the cap holds at its density is given less dust than that:
	// the cost of each is a step of the update.
	DustCap   int
	PoisonCap int

	// ThinAir is the pressure under which a room holds no dust, and GoneRate how many times
	// faster than usual a mote ages in air that thin: it is gone in a moment, as it is when
	// it is sucked out through a hole in the hull.
	ThinAir  float32
	GoneRate float32

	// Drift is how much a mote that the air is not carrying changes its velocity each
	// second, in units a second, and Damping how fast it loses what it has: they make a slow
	// wandering, and a mote that was blown comes to rest.
	Drift   float32
	Damping float32

	// WindSpeed is how fast the air carries a mote for each unit of the force that a burst
	// puts on a body there, in units a second, and WindMax the fastest it does. WindRelax
	// is how quickly a mote comes to that speed, for each second.
	WindSpeed float32
	WindMax   float32
	WindRelax float32

	// Bounce is how much of its speed a mote keeps, turned round, when it meets a wall.
	Bounce float32

	// A body that moves drags the motes round it along and pushes them aside, as far from it
	// as its own size and WakeReach more. WakeDrag is the share of the body's speed that the
	// motes closest to it are brought to, WakeSpread how hard they are pushed away from it, as
	// a share of its speed, and WakeRelax how quickly, for each second. A body slower than
	// WakeSpeed, in units a second, stirs nothing.
	WakeReach  float32
	WakeDrag   float32
	WakeSpread float32
	WakeRelax  float32
	WakeSpeed  float32

	// EmitSpeed is the most that a mote made by Emit is given of speed along each axis, in
	// units a second, so that a puff of them spreads: with the damping, a mote goes some tens
	// of units from where it was made.
	EmitSpeed float32

	// MaxStepSec is the longest time that motes are moved in one go. A step that took
	// longer, after a pause, would move motes through walls.
	MaxStepSec float32

	// VentReach is how near the middle of a vent end a mote has to be to be drawn into it, in
	// units. By default it is under half a tile, so a mote within it is in the tile of the
	// end, and what is drawn in has no wall between it and the grate.
	VentReach float32

	// VentDrawPerSec is how likely, for each second, a mote within reach of a vent end is to
	// be taken out at the other end, when the rooms at the two ends are at one pressure: the
	// air is going nowhere then, and motes wander into a grate and out of the other. Where the
	// room of the end has more air than the other, the chance is multiplied by one more than
	// VentSuction for each unit of the difference, and the other end is not changed: a vent
	// carries motes with the air, and a little against it.
	VentDrawPerSec float32
	VentSuction    float32

	// VentExitSpeed is the least speed, in units a second, that a mote comes out of a vent
	// end with, turned outward from the middle of the end.
	VentExitSpeed float32
}

// DefaultTuning returns the numbers that the motes were tuned to by hand.
func DefaultTuning() Tuning {
	return Tuning{
		DustDensity:   0,
		DustLifeSec:   14,
		PoisonLifeSec: 24,
		LifeSpread:    0.3,
		DustCap:       8192,
		PoisonCap:     4096,
		ThinAir:       0.02,
		GoneRate:      8,
		Drift:         14,
		Damping:       1.2,
		WindSpeed:     130,
		WindMax:       320,
		WindRelax:     5,
		Bounce:        0.4,
		WakeReach:     34,
		WakeDrag:      0.7,
		WakeSpread:    0.35,
		WakeRelax:     8,
		WakeSpeed:     20,
		EmitSpeed:     100,
		MaxStepSec:    0.05,

		VentReach:      24,
		VentDrawPerSec: 1.2,
		VentSuction:    8,
		VentExitSpeed:  50,
	}
}

// Mote is a speck hanging in the air.
type Mote struct {
	Kind     Kind
	Pos, Vel math.Vector

	// AgeSec and LifeSec are how long ago it began and how long it lasts.
	AgeSec, LifeSec float32

	// Size is how big it is drawn in units of the world, Shade how dark, from zero to one,
	// and Air how much air it hangs in as of the last step, which thins it.
	Size, Shade, Air float32
}

// Atmosphere is what the motes ask of the world, as functions so that they are tested without
// one.
type Atmosphere struct {
	// Room is the room that a point is in, as a number that is the same for every point of
	// the room and for nothing else, and zero for the outside and where there is no floor.
	Room func(point math.Vector) int

	// Pressure is how much air there is in a room, from zero to one: none in the vacuum
	// outside, which is room zero. It is asked once for each room in a step, and not for
	// each mote.
	Pressure func(room int) float32

	// Force is the way the air is going at a point, as the force of a burst on a body there,
	// and zero where it is not going anywhere.
	Force func(point math.Vector) math.Vector

	// CanCross says whether a mote may go from a tile through the given side of it. flowing
	// is true if the air is going somewhere where it is, which takes it through a door.
	CanCross func(tile maps.Tile, side maps.TileSide, flowing bool) bool

	// Solid says whether a tile is filled by something that a mote cannot be in or go into, as a
	// fixture fills the tiles it covers: it is a wall on every side. It may be nil, which is a map
	// with nothing of the kind.
	Solid func(tile maps.Tile) bool
}

// Motes is every mote of a base, and the rules for how they come, go, and move.
//
// A room is not recorded. How much dust there is in one is whatever motes are in its tiles,
// and how much it is to have is worked out from its pressure when motes are made and as they
// age, so a room that merges with another or splits has its dust as it was.
type Motes struct {
	atmosphere Atmosphere
	rng        *rand.Rand

	// tuning is the numbers the motes run on, which are not the motes' own: the world holds
	// them, and a change to them is seen on the next step.
	tuning *Tuning

	list []Mote

	// dust and poison count the motes of each kind, to hold them to their caps.
	dust, poison int

	// carrying is what Carry keeps its list of motes to move in, to not make one each time, and
	// removing what RemoveWithin keeps its list of motes to take away in.
	carrying []carry
	removing []int

	// width and height are the size of the map in tiles.
	width, height int

	// filled is whether the dust that a base begins with has been made, which the first
	// step does.
	filled bool

	// spawnCarry is the part of a mote that has not been made yet.
	spawnCarry float32

	// pressures holds the pressure of each room as it was asked of the atmosphere, by the
	// number of the room, and known says in which generation. A step is a new generation,
	// so no room is asked for more than once in one.
	pressures  []float32
	known      []uint32
	generation uint32

	// The grid lists the motes by the tile they are in: the motes of the tile at an index
	// are cellMotes[cellStart[index]:cellStart[index+1]]. gridValid says that it is as
	// the motes are, which a step or a change of the list makes untrue.
	cellStart []int32
	cellMotes []int32
	gridValid bool
}

// New returns the motes of a map of the given size in tiles, which run on the given tuning
// for as long as they live: it is read and never copied, so what changes it changes them. They
// draw on rng, which nothing else may draw on if a run is to be the same twice. There are none
// until the first Step.
func New(atmosphere Atmosphere, rng *rand.Rand, width, height int, tuning *Tuning) *Motes {
	return &Motes{atmosphere: atmosphere, rng: rng, width: width, height: height, tuning: tuning}
}

// Tuning returns the numbers that the motes run on. Changing one changes the next step.
func (m *Motes) Tuning() *Tuning { return m.tuning }

// All returns every mote, in no order that means anything. The slice is the motes' own: it
// is valid until the next Step, Emit, Remove, or Blast, and is not to be changed in length.
func (m *Motes) All() []Mote { return m.list }

// Count returns how many motes of a kind there are.
func (m *Motes) Count(kind Kind) int {
	if kind == Poison {
		return m.poison
	}

	return m.dust
}

// Step moves the motes on by a time: makes the dust that comes, and ages, carries, and moves
// every mote, and removes those that are done. The first step fills every tile with the
// dust that it would have if the base had stood for a while, so that there is dust from the
// first frame and it does not grow in.
func (m *Motes) Step(dtSec float32) {
	dtSec = min(dtSec, m.tuning.MaxStepSec)

	m.generation++
	m.gridValid = false

	if !m.filled {
		m.filled = true
		m.fill()
	}

	m.spawn(dtSec)
	m.move(dtSec)
}

// Emit makes motes of a kind at a point, each with a small random velocity (EmitSpeed) that
// spreads them, up to the cap of the kind, and returns how many it made.
func (m *Motes) Emit(kind Kind, point math.Vector, count int) int {
	// Nothing is made inside what is solid
	if m.solid(maps.TileAt(point)) {
		return 0
	}

	// The air may be other than it was when the last step asked
	m.generation++

	made := 0
	for range count {
		if m.full(kind) {
			break
		}

		mote := m.newMote(kind, point, m.pressureAt(point))
		mote.Vel = math.Vector{X: 2*m.rng.Float32() - 1, Y: 2*m.rng.Float32() - 1}.Muls(m.tuning.EmitSpeed)
		m.add(mote)
		made++
	}

	return made
}

// pressureAt returns how much air there is at a point, asking the atmosphere for the room
// that it is in only if it has not been asked in this generation.
func (m *Motes) pressureAt(point math.Vector) float32 {
	room := m.atmosphere.Room(point)
	if room <= 0 {
		return 0
	}

	for room >= len(m.pressures) {
		m.pressures = append(m.pressures, 0)
		m.known = append(m.known, 0)
	}

	if m.known[room] != m.generation {
		m.pressures[room] = m.atmosphere.Pressure(room)
		m.known[room] = m.generation
	}

	return m.pressures[room]
}

// Remove takes away the mote at an index of All, which moves the last mote into its place.
func (m *Motes) Remove(index int) {
	m.gridValid = false

	if m.list[index].Kind == Poison {
		m.poison--
	} else {
		m.dust--
	}

	last := len(m.list) - 1
	m.list[index] = m.list[last]
	m.list = m.list[:last]
}

// RemoveWithin takes away every mote, of any kind, whose middle is less than a radius from a point,
// and returns how many it took. It finds them through the grid (Within), and takes them from the
// last index to the first, so that the mote moved into the place of one is never one still to be
// taken, and the motes left are in the same order for the same list. It allocates only when it
// takes more motes at once than it has before.
func (m *Motes) RemoveWithin(point math.Vector, radius float32) int {
	m.removing = m.removing[:0]
	m.Within(point, radius, func(index int) { m.removing = append(m.removing, index) })

	slices.Sort(m.removing)
	for i := len(m.removing) - 1; i >= 0; i-- {
		m.Remove(m.removing[i])
	}

	return len(m.removing)
}

func (m *Motes) full(kind Kind) bool {
	if kind == Poison {
		return m.poison >= m.tuning.PoisonCap
	}

	return m.dust >= m.tuning.DustCap
}

func (m *Motes) add(mote Mote) {
	m.gridValid = false

	if mote.Kind == Poison {
		m.poison++
	} else {
		m.dust++
	}

	m.list = append(m.list, mote)
}

// fill puts into every tile the motes that it would have if it had stood for a while.
func (m *Motes) fill() {
	for row := range m.height {
		for col := range m.width {
			m.fillTile(row, col)
		}
	}
}

func (m *Motes) fillTile(row, col int) {
	if m.solid(maps.Tile{Row: row, Col: col}) {
		return
	}

	pressure := m.pressureAt(maps.TileCenter(row, col))
	if pressure <= m.tuning.ThinAir {
		return
	}

	expected := m.tuning.DustDensity * pressure * pressure
	count := int(expected)
	if m.rng.Float32() < expected-float32(count) {
		count++
	}

	for range count {
		if m.full(Dust) {
			return
		}

		mote := m.newMote(Dust, maps.TileOrigin(row, col).Add(m.inTile()), pressure)
		mote.AgeSec = m.rng.Float32() * mote.LifeSec
		m.add(mote)
	}
}

// spawn makes the dust that comes over a time: at random tiles of the map, which a floor tile
// with air takes in proportion to the square of its pressure, so that a room that is half
// full has a quarter of the dust. A tile that is not floor takes none.
func (m *Motes) spawn(dtSec float32) {
	if m.width <= 0 || m.height <= 0 {
		return
	}

	m.spawnCarry += m.tuning.DustDensity / m.tuning.DustLifeSec * float32(m.width*m.height) * dtSec
	attempts := int(m.spawnCarry)
	m.spawnCarry -= float32(attempts)

	for range attempts {
		if m.full(Dust) {
			return
		}

		row, col := m.rng.Intn(m.height), m.rng.Intn(m.width)
		if m.solid(maps.Tile{Row: row, Col: col}) {
			continue
		}

		pressure := m.pressureAt(maps.TileCenter(row, col))
		if pressure <= m.tuning.ThinAir || m.rng.Float32() > pressure*pressure {
			continue
		}

		m.add(m.newMote(Dust, maps.TileOrigin(row, col).Add(m.inTile()), pressure))
	}
}

// inTile returns a random offset inside a tile.
func (m *Motes) inTile() math.Vector {
	return math.Vector{X: m.rng.Float32() * constants.TileSize, Y: m.rng.Float32() * constants.TileSize}
}

// newMote returns a mote of a kind at a point, at rest.
func (m *Motes) newMote(kind Kind, pos math.Vector, pressure float32) Mote {
	life := m.tuning.DustLifeSec
	if kind == Poison {
		life = m.tuning.PoisonLifeSec
	}

	return Mote{
		Kind:    kind,
		Pos:     pos,
		LifeSec: life * (1 + m.tuning.LifeSpread*(2*m.rng.Float32()-1)),
		Size:    2 + 3*m.rng.Float32(),
		Shade:   0.4 + 0.6*m.rng.Float32(),
		Air:     pressure,
	}
}

// Blast throws the motes round a point outward, once: those at the point as fast as the
// strength, in units a second, and fewer the further from it, to none at the radius.
func (m *Motes) Blast(center math.Vector, radius, strength float32) {
	for i := range m.list {
		mote := &m.list[i]

		away := mote.Pos.Sub(center)
		distance := away.Len()
		if distance >= radius || distance < 0.001 {
			continue
		}

		near := 1 - distance/radius
		mote.Vel = mote.Vel.Add(away.Muls(strength * near * near / distance)).ClampLen(m.tuning.WindMax)
	}
}

// move ages and moves every mote, and removes those that are done.
func (m *Motes) move(dtSec float32) {
	damping := float32(stdmath.Exp(-float64(m.tuning.Damping * dtSec)))

	for i := 0; i < len(m.list); {
		mote := &m.list[i]

		mote.Air = m.pressureAt(mote.Pos)
		rate := float32(1)
		if mote.Air <= m.tuning.ThinAir {
			rate = m.tuning.GoneRate
		}

		mote.AgeSec += dtSec * rate
		if mote.AgeSec >= mote.LifeSec {
			m.Remove(i)
			continue
		}

		force := m.atmosphere.Force(mote.Pos)
		flowing := force != (math.Vector{})

		if flowing {
			// The air takes it, along the way that it is going
			target := force.Normalize().Muls(min(force.Len()*m.tuning.WindSpeed, m.tuning.WindMax))
			mote.Vel = mote.Vel.Add(target.Sub(mote.Vel).Muls(min(1, m.tuning.WindRelax*dtSec)))
		} else {
			wander := math.Vector{X: 2*m.rng.Float32() - 1, Y: 2*m.rng.Float32() - 1}
			mote.Vel = mote.Vel.Add(wander.Muls(m.tuning.Drift * dtSec)).Muls(damping)
		}

		mote.Pos = m.slide(mote.Pos, &mote.Vel, dtSec, flowing)
		i++
	}
}

// slide moves a point along its velocity for a time, an axis at a time, and turns the
// velocity round on an axis where a wall is in the way. A move is far less than a tile, so
// each axis meets at most one edge.
func (m *Motes) slide(pos math.Vector, vel *math.Vector, dtSec float32, flowing bool) math.Vector {
	if next := (math.Vector{X: pos.X + vel.X*dtSec, Y: pos.Y}); m.mayGo(pos, next, flowing) {
		pos = next
	} else {
		vel.X = -vel.X * m.tuning.Bounce
	}

	if next := (math.Vector{X: pos.X, Y: pos.Y + vel.Y*dtSec}); m.mayGo(pos, next, flowing) {
		pos = next
	} else {
		vel.Y = -vel.Y * m.tuning.Bounce
	}

	return pos
}

// mayGo returns true if a mote may go from one point to a point next to it: it is in the same
// tile, or the edge between the tiles lets it through.
func (m *Motes) mayGo(from, to math.Vector, flowing bool) bool {
	a, b := maps.TileAt(from), maps.TileAt(to)
	if a == b {
		return true
	}

	// What is solid is a wall on every side: a mote does not go over it as it would over floor
	if m.solid(b) {
		return false
	}

	for _, side := range maps.TileSides {
		if row, col := side.Neighbor(a.Row, a.Col); row == b.Row && col == b.Col {
			return m.atmosphere.CanCross(a, side, flowing)
		}
	}

	// A jump of more than a tile, which no step makes
	return false
}

// solid returns true if a tile is filled by something that motes cannot be in.
func (m *Motes) solid(tile maps.Tile) bool {
	return m.atmosphere.Solid != nil && m.atmosphere.Solid(tile)
}
