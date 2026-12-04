package effects

import (
	"math/rand"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	dustRoomTiles = 10 // a room of 10 by 10 tiles, from the top left corner of the map
	dustMapTiles  = 14

	// fullRoom is how many motes a room of that size has when it is full of air.
	fullRoom = float64(dustRoomTiles*dustRoomTiles) * float64(dustDensity)
)

// dustRoom is a map of 14 by 14 tiles with a room of floor in its top left corner, in the
// air that the test says.
type dustRoom struct {
	pressure float32
	force    math.Vector

	// wall is a column of tiles that a mote may not cross the east side of, or -1 for none,
	// and door is whether the crossing is a door, which the air carries a mote through.
	wall int
	door bool
}

func (r *dustRoom) air() dustAir {
	return dustAir{
		pressure: func(p math.Vector) float32 {
			if t := maps.TileAt(p); t.Row >= 0 && t.Col >= 0 && t.Row < dustRoomTiles && t.Col < dustRoomTiles {
				return r.pressure
			}

			return 0
		},
		force: func(math.Vector) math.Vector { return r.force },
		canCross: func(tile maps.Tile, side maps.TileSide, flowing bool) bool {
			if r.wall >= 0 && tile.Col == r.wall && side == maps.EastSide {
				return r.door && flowing
			}

			return true
		},
	}
}

func newDust(room *dustRoom, seed int64) *dustModel {
	return newDustModel(room.air(), rand.New(rand.NewSource(seed)), dustMapTiles, dustMapTiles)
}

// everything is a view of the whole map, which a tile of the margin does not add to.
var everything = math.Rect{Max: math.Vector{X: dustMapTiles * constants.TileSize, Y: dustMapTiles * constants.TileSize}}

func (d *dustModel) inRoom() int {
	n := 0
	for _, m := range d.motes {
		if t := maps.TileAt(m.pos); t.Row >= 0 && t.Col >= 0 && t.Row < dustRoomTiles && t.Col < dustRoomTiles {
			n++
		}
	}

	return n
}

func TestDustIsInTheRoomAtItsDensityFromTheFirstFrame(t *testing.T) {
	room := &dustRoom{pressure: 1, wall: -1}
	d := newDust(room, 1)

	d.step(0.016, everything)

	// A hundred tiles of the density, to within a fifth, which the count of a hundred draws
	// does not leave
	assert.InDelta(t, fullRoom, len(d.motes), fullRoom/5)
	assert.Equal(t, len(d.motes), d.inRoom(), "and none is where there is no floor and no air")
}

func TestDustIsFewerInThinnerAirAndNoneWhereThereIsNone(t *testing.T) {
	for _, tc := range []struct {
		name     string
		pressure float32
		expected float64
		delta    float64
	}{
		// Of the square of the pressure
		{"half full", 0.5, fullRoom / 4, fullRoom / 4 / 2},
		{"a tenth full", 0.1, fullRoom / 100, 4},
		{"empty", 0, 0, 0},
		{"too thin to hold any", dustThinAir / 2, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newDust(&dustRoom{pressure: tc.pressure, wall: -1}, 2)
			d.step(0.016, everything)

			assert.InDelta(t, tc.expected, len(d.motes), tc.delta)
		})
	}
}

func TestDustHoldsItsDensityAsMotesComeAndGo(t *testing.T) {
	d := newDust(&dustRoom{pressure: 1, wall: -1}, 3)

	// Long enough for every mote there began with to have gone and been replaced
	for range 60 * 40 {
		d.step(1.0/60, everything)
	}

	assert.InDelta(t, fullRoom, len(d.motes), fullRoom/4)
}

func TestDustIsGoneFromAnEmptiedRoomAndComesBackWithTheAir(t *testing.T) {
	room := &dustRoom{pressure: 1, wall: -1}
	d := newDust(room, 4)
	d.step(0.016, everything)
	require.Greater(t, float64(len(d.motes)), fullRoom/2)

	room.pressure = 0
	for range 60 * 4 {
		d.step(1.0/60, everything)
	}

	assert.Empty(t, d.motes, "a room with no air has no dust, in a moment")

	room.pressure = 1
	for range 60 * 30 {
		d.step(1.0/60, everything)
	}

	assert.InDelta(t, fullRoom, len(d.motes), fullRoom/4, "and has it again when it has air again")
}

func TestDustIsCarriedByTheAirTheWayItGoes(t *testing.T) {
	room := &dustRoom{pressure: 1, wall: -1, force: math.Vector{X: 1}}
	d := newDust(room, 5)
	d.step(0.016, everything)

	room.force = math.Vector{X: 1.5}
	for range 30 {
		d.step(1.0/60, everything)
	}

	var speed float32
	for _, m := range d.motes {
		speed += m.vel.X
	}
	speed /= float32(len(d.motes))

	// It is told to go at 130 a second for each unit of force, and has had half a second to get
	// there at a rate of 5 a second
	assert.Greater(t, speed, float32(100))
	assert.Less(t, speed, float32(dustWindSpeed*1.5+1))
}

func TestDustIsNeverCarriedFasterThanTheMost(t *testing.T) {
	d := newDust(&dustRoom{pressure: 1, wall: -1, force: math.Vector{X: 100}}, 6)
	for range 120 {
		d.step(1.0/60, everything)
	}

	for _, m := range d.motes {
		assert.LessOrEqual(t, m.vel.Len(), dustWindMax+1)
	}
}

func TestDustThatIsNotCarriedWandersSlowlyAndComesToRest(t *testing.T) {
	d := newDust(&dustRoom{pressure: 1, wall: -1}, 7)
	d.step(0.016, everything)
	for i := range d.motes {
		d.motes[i].vel = math.Vector{X: 200}
	}

	for range 60 * 4 {
		d.step(1.0/60, everything)
	}

	for _, m := range d.motes {
		assert.Less(t, m.vel.Len(), float32(40), "what it was given is lost, and what is left is the wander")
	}
}

func TestDustDoesNotGoThroughAWall(t *testing.T) {
	// The east side of the column 5 is a wall, and the air is blowing at it
	room := &dustRoom{pressure: 1, wall: 5, force: math.Vector{X: 2}}
	d := newDust(room, 8)
	d.motes = []mote{{pos: maps.TileCenter(3, 5), lifeSec: 100, shade: 1, air: 1}}
	d.view = maps.TilesIn(everything, dustMapTiles, dustMapTiles)
	d.haveView = true

	for range 60 * 3 {
		d.step(1.0/60, everything)
		for _, m := range d.motes {
			if m.lifeSec == 100 {
				assert.Less(t, m.pos.X, float32(6*constants.TileSize), "it does not cross the edge of tile column 5")
			}
		}
	}
}

func TestDustGoesThroughADoorWhereTheAirGoesThroughIt(t *testing.T) {
	room := &dustRoom{pressure: 1, wall: 5, door: true, force: math.Vector{X: 2}}
	d := newDust(room, 9)
	d.motes = []mote{{pos: maps.TileCenter(3, 5), lifeSec: 100, shade: 1, air: 1}}
	d.view = maps.TilesIn(everything, dustMapTiles, dustMapTiles)
	d.haveView = true

	for range 60 {
		d.step(1.0/60, everything)
	}

	crossed := false
	for _, m := range d.motes {
		if m.lifeSec == 100 && m.pos.X > 6*constants.TileSize {
			crossed = true
		}
	}

	assert.True(t, crossed, "the air that is going through takes it")

	// A door with no air going through is a wall
	room = &dustRoom{pressure: 1, wall: 5, door: true}
	d = newDust(room, 9)
	d.motes = []mote{{pos: maps.TileCenter(3, 5).Add(math.Vector{X: 20}), vel: math.Vector{X: 100}, lifeSec: 100, shade: 1, air: 1}}
	d.view = maps.TilesIn(everything, dustMapTiles, dustMapTiles)
	d.haveView = true
	for range 60 {
		d.step(1.0/60, everything)
		assert.Less(t, d.motes[0].pos.X, float32(6*constants.TileSize))
	}
}

func TestDustThatLeavesTheViewGoesAndDustThatComesIntoItIsAlreadyThere(t *testing.T) {
	d := newDust(&dustRoom{pressure: 1, wall: -1}, 10)

	// Looking at the left half of the room, with the margin, which reaches column 7
	left := math.Rect{Max: math.Vector{X: 5 * constants.TileSize, Y: dustMapTiles * constants.TileSize}}
	d.step(0.016, left)

	for _, m := range d.motes {
		assert.Less(t, m.pos.X, float32(7*constants.TileSize), "there is none past the margin")
	}

	inRight := func() int {
		n := 0
		for _, m := range d.motes {
			if m.pos.X >= 7*constants.TileSize {
				n++
			}
		}

		return n
	}
	assert.Zero(t, inRight())

	// Turn to the right half, and the tiles that come into view are full in that frame
	right := math.Rect{Min: math.Vector{X: 6 * constants.TileSize}, Max: math.Vector{X: dustRoomTiles * constants.TileSize, Y: dustMapTiles * constants.TileSize}}
	d.step(0.016, right)
	assert.Greater(t, inRight(), 15, "the dust was there before it was looked at")

	for _, m := range d.motes {
		assert.GreaterOrEqual(t, m.pos.X, float32(3*constants.TileSize), "and what was left behind is gone")
	}
}

func TestDustIsNeverMoreThanTheCap(t *testing.T) {
	// A map far larger than a view, at a density that the cap is under
	big := newDustModel(dustAir{
		pressure: func(math.Vector) float32 { return 1 },
		force:    func(math.Vector) math.Vector { return math.Vector{} },
		canCross: func(maps.Tile, maps.TileSide, bool) bool { return true },
	}, rand.New(rand.NewSource(1)), 200, 200)
	whole := math.Rect{Max: math.Vector{X: 200 * constants.TileSize, Y: 200 * constants.TileSize}}

	for range 20 {
		big.step(0.016, whole)
		assert.LessOrEqual(t, len(big.motes), dustCap)
	}
	assert.Greater(t, len(big.motes), dustCap*9/10, "and it is held at the cap and not under it")
}

func TestTheSameSeedMakesTheSameDust(t *testing.T) {
	run := func() []mote {
		d := newDust(&dustRoom{pressure: 0.8, wall: -1, force: math.Vector{X: 0.5, Y: 0.2}}, 12)
		for range 200 {
			d.step(1.0/60, everything)
		}

		return d.motes
	}

	assert.Equal(t, run(), run())
}

func TestAMoteFadesInAndOutAndWithTheAir(t *testing.T) {
	m := mote{lifeSec: 10, shade: 1, air: 1}

	m.ageSec = 0
	assert.Zero(t, m.alpha(), "it is not there when it begins")
	m.ageSec = dustFadeInSec / 2
	assert.InDelta(t, 0.5, m.alpha(), 0.01)
	m.ageSec = 5
	assert.InDelta(t, 1, m.alpha(), 0.01)
	m.ageSec = 10 - dustFadeOutSec/2
	assert.InDelta(t, 0.5, m.alpha(), 0.01)
	m.ageSec = 10
	assert.Zero(t, m.alpha(), "or when it ends")

	m.ageSec = 5
	m.air = 0.25
	assert.InDelta(t, 0.25, m.alpha(), 0.01, "the thinner the air the fainter")
	m.air, m.shade = 1, 0.5
	assert.InDelta(t, 0.5, m.alpha(), 0.01)
}

// still holds motes at rest at the given points, in a room that fills the map.
func stillDust(points ...math.Vector) *dustModel {
	d := newDust(&dustRoom{pressure: 1, wall: -1}, 20)
	for _, p := range points {
		d.motes = append(d.motes, mote{pos: p, lifeSec: 100, shade: 1, air: 1})
	}

	return d
}

func TestABodyThatMovesDragsDustAlongAndPushesItAside(t *testing.T) {
	body := disturber{pos: math.Vector{X: 300, Y: 300}, vel: math.Vector{X: 200}, radius: 60}
	d := stillDust(
		math.Vector{X: 320, Y: 300}, // ahead of it, and in its path
		math.Vector{X: 300, Y: 330}, // below it
		math.Vector{X: 300, Y: 270}, // above it
		math.Vector{X: 300, Y: 420}, // well out of reach
	)

	for range 10 {
		d.disturb(1.0/60, []disturber{body})
	}

	ahead, below, above, far := d.motes[0], d.motes[1], d.motes[2], d.motes[3]
	assert.Greater(t, ahead.vel.X, float32(20), "dragged the way the body is going")
	assert.Greater(t, below.vel.X, float32(5), "and so are those at its side")
	assert.Greater(t, below.vel.Y, float32(5), "and pushed away from it: down below it")
	assert.Less(t, above.vel.Y, float32(-5), "and up above it")
	assert.Zero(t, far.vel, "and those beyond its reach are not touched")
}

func TestABodyStirsDustMoreWhereItIsNearer(t *testing.T) {
	body := disturber{pos: math.Vector{X: 300, Y: 300}, vel: math.Vector{X: 200}, radius: 60}
	d := stillDust(math.Vector{X: 310, Y: 300}, math.Vector{X: 340, Y: 300}, math.Vector{X: 355, Y: 300})

	d.disturb(1.0/60, []disturber{body})

	assert.Greater(t, d.motes[0].vel.Len(), d.motes[1].vel.Len())
	assert.Greater(t, d.motes[1].vel.Len(), d.motes[2].vel.Len())
}

func TestABodyThatIsStandingStillOrCreepingStirsNothing(t *testing.T) {
	d := stillDust(math.Vector{X: 310, Y: 300})
	d.motes[0].vel = math.Vector{X: 50}

	d.disturb(1.0/60, []disturber{
		{pos: math.Vector{X: 300, Y: 300}, radius: 60},
		{pos: math.Vector{X: 300, Y: 300}, vel: math.Vector{X: dustWakeSpeed / 2}, radius: 60},
	})

	assert.Equal(t, math.Vector{X: 50}, d.motes[0].vel, "dust that is moving is not stopped by a body that is not")
}

func TestStirredDustIsNeverFasterThanTheMost(t *testing.T) {
	d := stillDust(math.Vector{X: 310, Y: 300})

	for range 120 {
		d.disturb(1.0/60, []disturber{{pos: math.Vector{X: 300, Y: 300}, vel: math.Vector{X: 5000}, radius: 60}})
	}

	assert.LessOrEqual(t, d.motes[0].vel.Len(), dustWindMax+0.01)
}

func TestABlastThrowsDustOutwardAndLessTheFurther(t *testing.T) {
	center := math.Vector{X: 300, Y: 300}
	d := stillDust(
		center.Add(math.Vector{X: 20}),  // near, to the right
		center.Add(math.Vector{Y: -20}), // near, above
		center.Add(math.Vector{X: 100}), // further
		center.Add(math.Vector{X: 250}), // past the reach
	)

	d.blast(center, 200, 400)

	assert.Greater(t, d.motes[0].vel.X, float32(100), "outward")
	assert.InDelta(t, 0, d.motes[0].vel.Y, 0.001)
	assert.Less(t, d.motes[1].vel.Y, float32(-100), "in every direction")
	assert.Greater(t, d.motes[2].vel.X, float32(0))
	assert.Less(t, d.motes[2].vel.X, d.motes[0].vel.X, "less the further")
	assert.Zero(t, d.motes[3].vel, "and none past the reach")
}

func TestABlastThatLandsOnAMoteIsNotAMoteThatIsThrownEverywhere(t *testing.T) {
	d := stillDust(math.Vector{X: 300, Y: 300})

	d.blast(math.Vector{X: 300, Y: 300}, 200, 400)

	assert.Zero(t, d.motes[0].vel, "a mote at the very point has no way that is out, and is left")
}

// BenchmarkDustStep is an update of the dust of a map as large as the default one, all in view:
// about 1,700 motes, a wind blowing through some of them, and a body moving among them. A
// frame has well under a millisecond to spare for it.
func BenchmarkDustStep(b *testing.B) {
	const width, height = 33, 23

	air := dustAir{
		pressure: func(math.Vector) float32 { return 1 },
		force:    func(math.Vector) math.Vector { return math.Vector{X: 0.5} },
		canCross: func(maps.Tile, maps.TileSide, bool) bool { return true },
	}
	d := newDustModel(air, rand.New(rand.NewSource(1)), width, height)
	whole := math.Rect{Max: math.Vector{X: width * constants.TileSize, Y: height * constants.TileSize}}
	body := []disturber{{pos: math.Vector{X: 300, Y: 300}, vel: math.Vector{X: 200}, radius: 60}}

	for range 600 {
		d.step(1.0/60, whole)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		d.disturb(1.0/60, body)
		d.step(1.0/60, whole)
	}

	b.ReportMetric(float64(len(d.motes)), "motes")
}
