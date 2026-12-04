package effects

import (
	stdmath "math"
	"math/rand"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

const (
	// dustDensity is how many motes hang over each floor tile in a room that is full of air,
	// and dustLifeSec how long one lasts. The rate that they come at is the first over the
	// second for every tile in view.
	dustDensity = float32(2.2)
	dustLifeSec = float32(14)

	// dustLifeSpread is how much a mote's life may differ from that, as a share of it, so
	// that motes that began together do not go together.
	dustLifeSpread = float32(0.3)

	// dustCap is the most motes there are at once. A view zoomed right out holds that many
	// tiles that the density would fill, and the draw of each is a rectangle.
	dustCap = 3072

	// dustMarginTiles is how many tiles past the edge of the view the motes are kept, so that
	// those that come into it have been there.
	dustMarginTiles = 2

	// dustFadeInSec and dustFadeOutSec are how long a mote takes to appear and to go.
	dustFadeInSec  = float32(1.2)
	dustFadeOutSec = float32(2.5)

	// dustThinAir is the pressure under which a room holds no dust, and dustGoneRate how many
	// times faster than usual a mote ages in air that thin: it is gone in a moment, as it is
	// when it is sucked out through a hole in the hull.
	dustThinAir  = float32(0.02)
	dustGoneRate = float32(8)

	// dustDrift is how much a mote that the air is not carrying changes its velocity each
	// second, in units a second, and dustDamping how fast it loses what it has: they make
	// a slow wandering, and a mote that was blown comes to rest.
	dustDrift   = float32(14)
	dustDamping = float32(1.2)

	// dustWindSpeed is how fast the air carries a mote for each unit of the force that a
	// burst puts on a body there, in units a second, and dustWindMax the fastest it does.
	// dustWindRelax is how quickly a mote comes to that speed, for each second.
	dustWindSpeed = float32(130)
	dustWindMax   = float32(320)
	dustWindRelax = float32(5)

	// dustBounce is how much of its speed a mote keeps, turned round, when it meets a wall.
	dustBounce = float32(0.4)

	// A body that moves drags the motes round it along and pushes them aside, as far from it as
	// its own size and dustWakeReach more. dustWakeDrag is the share of the body's speed that
	// the motes closest to it are brought to, dustWakeSpread how hard they are pushed away
	// from it, as a share of its speed, and dustWakeRelax how quickly, for each second. A
	// body slower than dustWakeSpeed, in units a second, stirs nothing.
	dustWakeReach  = float32(34)
	dustWakeDrag   = float32(0.7)
	dustWakeSpread = float32(0.35)
	dustWakeRelax  = float32(8)
	dustWakeSpeed  = float32(20)

	// dustMaxStepSec is the longest time that dust is moved in one go. A frame that took
	// longer, after a pause, would move motes through walls.
	dustMaxStepSec = float32(0.05)
)

// mote is a speck of dust hanging in the air.
type mote struct {
	pos, vel math.Vector

	// ageSec and lifeSec are how long ago it began and how long it lasts.
	ageSec, lifeSec float32

	// size is how big it is drawn in units of the world, shade how dark, from zero to one, and
	// air how much air it hangs in as of the last step, which thins it.
	size, shade, air float32
}

// dustAir is what dust asks of the world, as functions so that it is tested without one.
type dustAir struct {
	// pressure is how much air there is at a point, from zero to one: none in the vacuum
	// outside, and none where there is no floor.
	pressure func(point math.Vector) float32

	// force is the way the air is going at a point, as the force of a burst on a body there,
	// and zero where it is not going anywhere.
	force func(point math.Vector) math.Vector

	// canCross says whether a mote may go from a tile through the given side of it. flowing
	// is true if the air is going somewhere where it is, which takes it through a door.
	canCross func(tile maps.Tile, side maps.TileSide, flowing bool) bool
}

// dustModel is every mote, and the rules for how they come, go, and move. It knows nothing of
// drawing, or of the world but what dustAir tells it.
//
// A room is not recorded. How much dust there is in one is whatever motes are in its tiles,
// and how much it is to have is worked out from its pressure when motes are made and as they
// age, so a room that merges with another or splits has its dust as it was.
type dustModel struct {
	air dustAir
	rng *rand.Rand

	motes []mote

	// width and height are the size of the map in tiles, and view the tiles that motes are
	// kept for, which is those in sight and a margin.
	width, height int
	view          maps.TileRange
	haveView      bool

	// spawnCarry is the part of a mote that has not been made yet.
	spawnCarry float32
}

func newDustModel(air dustAir, rng *rand.Rand, width, height int) *dustModel {
	return &dustModel{air: air, rng: rng, width: width, height: height}
}

// step moves the dust on by a time, for a camera that shows the given part of the world.
func (d *dustModel) step(dtSec float32, view math.Rect) {
	dtSec = min(dtSec, dustMaxStepSec)

	d.setView(view)
	d.spawn(dtSec)
	d.move(dtSec)
}

// setView sets the tiles that motes are kept for, and fills any that were not kept before
// with what they would have had, so that panning shows dust that was there and not dust that
// grows in.
func (d *dustModel) setView(view math.Rect) {
	margin := math.Vector{X: dustMarginTiles * constants.TileSize, Y: dustMarginTiles * constants.TileSize}
	next := maps.TilesIn(math.Rect{Min: view.Min.Sub(margin), Max: view.Max.Add(margin)}, d.width, d.height)

	if next == d.view && d.haveView {
		return
	}

	previous, had := d.view, d.haveView
	d.view, d.haveView = next, true

	for row := next.StartRow; row < next.EndRow; row++ {
		for col := next.StartCol; col < next.EndCol; col++ {
			if had && row >= previous.StartRow && row < previous.EndRow && col >= previous.StartCol && col < previous.EndCol {
				continue
			}

			d.fill(row, col)
		}
	}
}

// fill puts into a tile the motes that it would have if it had been in view for a while.
func (d *dustModel) fill(row, col int) {
	pressure := d.air.pressure(maps.TileCenter(row, col))
	if pressure <= dustThinAir {
		return
	}

	expected := dustDensity * pressure * pressure
	count := int(expected)
	if d.rng.Float32() < expected-float32(count) {
		count++
	}

	for range count {
		if len(d.motes) >= dustCap {
			return
		}

		m := d.newMote(row, col, pressure)
		m.ageSec = d.rng.Float32() * m.lifeSec
		d.motes = append(d.motes, m)
	}
}

// spawn makes the motes that come over a time: at random tiles of those in view, which a
// floor tile with air takes in proportion to the square of its pressure, so that a room that
// is half full has a quarter of the dust. A tile that is not floor takes none.
func (d *dustModel) spawn(dtSec float32) {
	rows, cols := d.view.EndRow-d.view.StartRow, d.view.EndCol-d.view.StartCol
	if rows <= 0 || cols <= 0 {
		return
	}

	d.spawnCarry += dustDensity / dustLifeSec * float32(rows*cols) * dtSec
	attempts := int(d.spawnCarry)
	d.spawnCarry -= float32(attempts)

	for range attempts {
		if len(d.motes) >= dustCap {
			return
		}

		row := d.view.StartRow + d.rng.Intn(rows)
		col := d.view.StartCol + d.rng.Intn(cols)

		pressure := d.air.pressure(maps.TileCenter(row, col))
		if pressure <= dustThinAir || d.rng.Float32() > pressure*pressure {
			continue
		}

		d.motes = append(d.motes, d.newMote(row, col, pressure))
	}
}

// newMote returns a mote at a random point of a tile, at rest.
func (d *dustModel) newMote(row, col int, pressure float32) mote {
	origin := maps.TileOrigin(row, col)

	return mote{
		pos:     origin.Add(math.Vector{X: d.rng.Float32() * constants.TileSize, Y: d.rng.Float32() * constants.TileSize}),
		lifeSec: dustLifeSec * (1 + dustLifeSpread*(2*d.rng.Float32()-1)),
		size:    2 + 3*d.rng.Float32(),
		shade:   0.4 + 0.6*d.rng.Float32(),
		air:     pressure,
	}
}

// disturber is a body that stirs the dust as it moves: where it is, how fast it is going in
// units a second, and how far from its middle the motes are stirred.
type disturber struct {
	pos, vel math.Vector
	radius   float32
}

// disturb drags and pushes the motes round every body that is moving, for a time, so that dust
// is seen to part for whoever walks through it and to trail behind them. Motes nearer a body
// are moved more, and by the square of how near.
func (d *dustModel) disturb(dtSec float32, bodies []disturber) {
	dtSec = min(dtSec, dustMaxStepSec)

	for _, b := range bodies {
		speed := b.vel.Len()
		if speed < dustWakeSpeed {
			continue
		}

		for i := range d.motes {
			m := &d.motes[i]

			away := m.pos.Sub(b.pos)
			distance := away.Len()
			if distance >= b.radius {
				continue
			}

			near := 1 - distance/b.radius
			near *= near

			// Along with the body, and out of its way
			m.vel = m.vel.Add(b.vel.Muls(dustWakeDrag).Sub(m.vel).Muls(min(1, dustWakeRelax*dtSec*near)))
			if distance > 0.001 {
				m.vel = m.vel.Add(away.Muls(speed * dustWakeSpread * dustWakeRelax * dtSec * near / distance))
			}

			m.vel = m.vel.ClampLen(dustWindMax)
		}
	}
}

// blast throws the motes round a point outward, once: those at the point as fast as the
// strength, in units a second, and fewer the further from it, to none at the radius.
func (d *dustModel) blast(center math.Vector, radius, strength float32) {
	for i := range d.motes {
		m := &d.motes[i]

		away := m.pos.Sub(center)
		distance := away.Len()
		if distance >= radius || distance < 0.001 {
			continue
		}

		near := 1 - distance/radius
		m.vel = m.vel.Add(away.Muls(strength * near * near / distance)).ClampLen(dustWindMax)
	}
}

// move ages and moves every mote, and removes those that are done or are out of view.
func (d *dustModel) move(dtSec float32) {
	damping := float32(stdmath.Exp(-float64(dustDamping * dtSec)))

	for i := 0; i < len(d.motes); {
		m := &d.motes[i]

		m.air = d.air.pressure(m.pos)
		rate := float32(1)
		if m.air <= dustThinAir {
			rate = dustGoneRate
		}

		m.ageSec += dtSec * rate

		tile := maps.TileAt(m.pos)
		if m.ageSec >= m.lifeSec || !d.inView(tile) {
			d.motes[i] = d.motes[len(d.motes)-1]
			d.motes = d.motes[:len(d.motes)-1]
			continue
		}

		force := d.air.force(m.pos)
		flowing := force != (math.Vector{})

		if flowing {
			// The air takes it, along the way that it is going
			target := force.Normalize().Muls(min(force.Len()*dustWindSpeed, dustWindMax))
			m.vel = m.vel.Add(target.Sub(m.vel).Muls(min(1, dustWindRelax*dtSec)))
		} else {
			wander := math.Vector{X: 2*d.rng.Float32() - 1, Y: 2*d.rng.Float32() - 1}
			m.vel = m.vel.Add(wander.Muls(dustDrift * dtSec)).Muls(damping)
		}

		m.pos = d.slide(m.pos, &m.vel, dtSec, flowing)
		i++
	}
}

// slide moves a point along its velocity for a time, an axis at a time, and turns the
// velocity round on an axis where a wall is in the way. A move is far less than a tile, so
// each axis meets at most one edge.
func (d *dustModel) slide(pos math.Vector, vel *math.Vector, dtSec float32, flowing bool) math.Vector {
	if next := (math.Vector{X: pos.X + vel.X*dtSec, Y: pos.Y}); d.mayGo(pos, next, flowing) {
		pos = next
	} else {
		vel.X = -vel.X * dustBounce
	}

	if next := (math.Vector{X: pos.X, Y: pos.Y + vel.Y*dtSec}); d.mayGo(pos, next, flowing) {
		pos = next
	} else {
		vel.Y = -vel.Y * dustBounce
	}

	return pos
}

// mayGo returns true if a mote may go from one point to a point next to it: it is in the same
// tile, or the edge between the tiles lets it through.
func (d *dustModel) mayGo(from, to math.Vector, flowing bool) bool {
	a, b := maps.TileAt(from), maps.TileAt(to)
	if a == b {
		return true
	}

	for _, side := range maps.TileSides {
		if row, col := side.Neighbor(a.Row, a.Col); row == b.Row && col == b.Col {
			return d.air.canCross(a, side, flowing)
		}
	}

	// A jump of more than a tile, which no step makes
	return false
}

func (d *dustModel) inView(tile maps.Tile) bool {
	return tile.Row >= d.view.StartRow && tile.Row < d.view.EndRow && tile.Col >= d.view.StartCol && tile.Col < d.view.EndCol
}

// alpha is how much of its color a mote is drawn with, from zero to one: it fades in as it
// begins and out as it ends, is fainter the more it differs from the darkest, and thinner as
// the air it hangs in is.
func (m mote) alpha() float32 {
	in := min(1, m.ageSec/dustFadeInSec)
	out := min(1, max(0, (m.lifeSec-m.ageSec)/dustFadeOutSec))

	return in * out * m.shade * min(1, m.air)
}
