package motes

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// defaults are the numbers the tests of the motes were written for: the default tuning with
// the dust that hung in the air of a room, which the game no longer has by default.
var defaults = dusty(DefaultTuning())

// dusty returns a tuning with the density of dust that most tests of the motes were written for.
func dusty(tuning Tuning) Tuning {
	tuning.DustDensity = 2.2
	return tuning
}

// tuned returns a tuning of its own, at the defaults, for the motes of one test.
func tuned() *Tuning {
	tuning := dusty(DefaultTuning())
	return &tuning
}

const (
	roomTiles = 10 // a room of 10 by 10 tiles, from the top left corner of the map
	mapTiles  = 14

	dt = float32(1.0 / 60)
)

// fullRoom is how many motes of dust a room of that size has when it is full of air.
var fullRoom = float64(roomTiles*roomTiles) * float64(defaults.DustDensity)

// testRoom is a map of 14 by 14 tiles with a room of floor in its top left corner, in the
// air that the test says.
type testRoom struct {
	pressure float32
	force    math.Vector

	// wall is a column of tiles that a mote may not cross the east side of, or -1 for none,
	// and door is whether the crossing is a door, which the air carries a mote through.
	wall int
	door bool

	// solid is a tile that fills what it is on, as a fixture does, or nil for none.
	solid *maps.Tile

	// asked counts the times the air of the room was asked for.
	asked int
}

func (r *testRoom) atmosphere() Atmosphere {
	return Atmosphere{
		Room: func(p math.Vector) int {
			if t := maps.TileAt(p); t.Row >= 0 && t.Col >= 0 && t.Row < roomTiles && t.Col < roomTiles {
				return 1
			}

			return 0
		},
		Pressure: func(room int) float32 {
			r.asked++
			return r.pressure
		},
		Force: func(math.Vector) math.Vector { return r.force },
		Solid: func(tile maps.Tile) bool { return r.solid != nil && tile == *r.solid },
		CanCross: func(tile maps.Tile, side maps.TileSide, flowing bool) bool {
			if r.wall >= 0 && tile.Col == r.wall && side == maps.EastSide {
				return r.door && flowing
			}

			return true
		},
	}
}

func newMotes(room *testRoom, seed int64) *Motes {
	return New(room.atmosphere(), rand.New(rand.NewSource(seed)), mapTiles, mapTiles, tuned())
}

// started is a model that has had its first step, with only the motes that the test puts in.
func started(room *testRoom, seed int64, motes ...Mote) *Motes {
	m := newMotes(room, seed)
	m.filled = true
	for _, mote := range motes {
		m.add(mote)
	}

	return m
}

func (m *Motes) inRoom() int {
	n := 0
	for _, mote := range m.list {
		if t := maps.TileAt(mote.Pos); t.Row >= 0 && t.Col >= 0 && t.Row < roomTiles && t.Col < roomTiles {
			n++
		}
	}

	return n
}

func TestDustIsInTheRoomAtItsDensityFromTheFirstStep(t *testing.T) {
	m := newMotes(&testRoom{pressure: 1, wall: -1}, 1)
	require.Empty(t, m.All(), "there is none before the first step")

	m.Step(dt)

	// A hundred tiles of the density, to within a fifth, which the count of a hundred draws
	// does not leave
	assert.InDelta(t, fullRoom, len(m.list), fullRoom/5)
	assert.Equal(t, len(m.list), m.inRoom(), "and none is where there is no floor and no air")
	assert.Equal(t, len(m.list), m.Count(Dust))
	assert.Zero(t, m.Count(Poison))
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
		{"too thin to hold any", defaults.ThinAir / 2, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newMotes(&testRoom{pressure: tc.pressure, wall: -1}, 2)
			m.Step(dt)

			assert.InDelta(t, tc.expected, len(m.list), tc.delta)
		})
	}
}

func TestDustHoldsItsDensityAsMotesComeAndGo(t *testing.T) {
	m := newMotes(&testRoom{pressure: 1, wall: -1}, 3)

	// Long enough for every mote there began with to have gone and been replaced
	for range 60 * 40 {
		m.Step(dt)
	}

	assert.InDelta(t, fullRoom, len(m.list), fullRoom/4)
}

func TestDustIsGoneFromAnEmptiedRoomAndComesBackWithTheAir(t *testing.T) {
	room := &testRoom{pressure: 1, wall: -1}
	m := newMotes(room, 4)
	m.Step(dt)
	require.Greater(t, float64(len(m.list)), fullRoom/2)

	room.pressure = 0
	for range 60 * 4 {
		m.Step(dt)
	}

	assert.Empty(t, m.list, "a room with no air has no dust, in a moment")
	assert.Zero(t, m.Count(Dust))

	room.pressure = 1
	for range 60 * 30 {
		m.Step(dt)
	}

	assert.InDelta(t, fullRoom, len(m.list), fullRoom/4, "and has it again when it has air again")
}

func TestMotesAreCarriedByTheAirTheWayItGoes(t *testing.T) {
	room := &testRoom{pressure: 1, wall: -1, force: math.Vector{X: 1}}
	m := newMotes(room, 5)
	m.Step(dt)

	room.force = math.Vector{X: 1.5}
	for range 30 {
		m.Step(dt)
	}

	var speed float32
	for _, mote := range m.list {
		speed += mote.Vel.X
	}
	speed /= float32(len(m.list))

	// It is told to go at 130 a second for each unit of force, and has had half a second to get
	// there at a rate of 5 a second
	assert.Greater(t, speed, float32(100))
	assert.Less(t, speed, defaults.WindSpeed*1.5+1)
}

func TestMotesAreNeverCarriedFasterThanTheMost(t *testing.T) {
	m := newMotes(&testRoom{pressure: 1, wall: -1, force: math.Vector{X: 100}}, 6)
	for range 120 {
		m.Step(dt)
	}

	for _, mote := range m.list {
		assert.LessOrEqual(t, mote.Vel.Len(), defaults.WindMax+1)
	}
}

func TestMotesThatAreNotCarriedWanderSlowlyAndComeToRest(t *testing.T) {
	m := newMotes(&testRoom{pressure: 1, wall: -1}, 7)
	m.Step(dt)
	for i := range m.list {
		m.list[i].Vel = math.Vector{X: 200}
	}

	for range 60 * 4 {
		m.Step(dt)
	}

	for _, mote := range m.list {
		assert.Less(t, mote.Vel.Len(), float32(40), "what it was given is lost, and what is left is the wander")
	}
}

func TestMotesDoNotGoThroughAWall(t *testing.T) {
	// The east side of the column 5 is a wall, and the air is blowing at it
	room := &testRoom{pressure: 1, wall: 5, force: math.Vector{X: 2}}

	for _, kind := range []Kind{Dust, Poison} {
		m := started(room, 8, Mote{Kind: kind, Pos: maps.TileCenter(3, 5), LifeSec: 100, Shade: 1, Air: 1})

		for range 60 * 3 {
			m.Step(dt)
			for _, mote := range m.list {
				if mote.LifeSec == 100 {
					assert.Less(t, mote.Pos.X, float32(6*constants.TileSize), "%s does not cross the edge of tile column 5", kind)
				}
			}
		}
	}
}

func TestMotesGoThroughADoorWhereTheAirGoesThroughIt(t *testing.T) {
	room := &testRoom{pressure: 1, wall: 5, door: true, force: math.Vector{X: 2}}
	m := started(room, 9, Mote{Pos: maps.TileCenter(3, 5), LifeSec: 100, Shade: 1, Air: 1})

	for range 60 {
		m.Step(dt)
	}

	crossed := false
	for _, mote := range m.list {
		if mote.LifeSec == 100 && mote.Pos.X > 6*constants.TileSize {
			crossed = true
		}
	}

	assert.True(t, crossed, "the air that is going through takes it")

	// A door with no air going through is a wall
	room = &testRoom{pressure: 1, wall: 5, door: true}
	m = started(room, 9, Mote{Pos: maps.TileCenter(3, 5).Add(math.Vector{X: 20}), Vel: math.Vector{X: 100}, LifeSec: 100, Shade: 1, Air: 1})
	for range 60 {
		m.Step(dt)
		assert.Less(t, m.list[0].Pos.X, float32(6*constants.TileSize))
	}
}

func TestMotesAreNeverMoreThanTheirCaps(t *testing.T) {
	// A map far larger than the cap holds at the density
	big := New(Atmosphere{
		Room:     func(math.Vector) int { return 1 },
		Pressure: func(int) float32 { return 1 },
		Force:    func(math.Vector) math.Vector { return math.Vector{} },
		CanCross: func(maps.Tile, maps.TileSide, bool) bool { return true },
	}, rand.New(rand.NewSource(1)), 200, 200, tuned())

	for range 20 {
		big.Step(dt)
		assert.LessOrEqual(t, big.Count(Dust), defaults.DustCap)
	}
	assert.Greater(t, big.Count(Dust), defaults.DustCap*9/10, "and dust is held at the cap and not under it")

	assert.Equal(t, 10, big.Emit(Poison, math.Vector{X: 100, Y: 100}, 10), "poison has a cap of its own")
	assert.Equal(t, defaults.PoisonCap-10, big.Emit(Poison, math.Vector{X: 100, Y: 100}, defaults.PoisonCap), "and is made up to it")
	assert.Zero(t, big.Emit(Poison, math.Vector{X: 100, Y: 100}, 1))
	assert.Equal(t, defaults.PoisonCap, big.Count(Poison))
}

func TestTheSameSeedMakesTheSameMotes(t *testing.T) {
	run := func(seed int64) []Mote {
		m := newMotes(&testRoom{pressure: 0.8, wall: -1, force: math.Vector{X: 0.5, Y: 0.2}}, seed)
		for range 200 {
			m.Step(dt)
			if len(m.list)%7 == 0 {
				m.Emit(Poison, maps.TileCenter(4, 4), 5)
			}
		}

		return m.list
	}

	assert.Equal(t, run(12), run(12))
	assert.NotEqual(t, run(12), run(13))
}

func TestEmitMakesMotesOfTheKindAtThePointAndSpreadsThem(t *testing.T) {
	m := started(&testRoom{pressure: 1, wall: -1}, 14)
	point := maps.TileCenter(4, 4)

	assert.Equal(t, 5, m.Emit(Poison, point, 5))

	require.Len(t, m.list, 5)
	assert.Equal(t, 5, m.Count(Poison))
	assert.Zero(t, m.Count(Dust))

	spread := math.Vector{}
	for _, mote := range m.list {
		spread = spread.Add(mote.Vel)
		assert.Equal(t, Poison, mote.Kind)
		assert.Equal(t, point, mote.Pos)
		assert.LessOrEqual(t, max(mote.Vel.X, -mote.Vel.X, mote.Vel.Y, -mote.Vel.Y), defaults.EmitSpeed)
		assert.Zero(t, mote.AgeSec)
		assert.InDelta(t, defaults.PoisonLifeSec, mote.LifeSec, float64(defaults.PoisonLifeSec*defaults.LifeSpread)+0.01)
	}
	assert.NotZero(t, spread, "they do not all go the one way")

	// A puff is some tens of units across by the time it has come to rest
	for range 60 * 4 {
		m.Step(dt)
	}
	var farthest float32
	for _, mote := range m.list {
		if mote.Kind == Poison {
			farthest = max(farthest, mote.Pos.Sub(point).Len())
		}
	}
	assert.Greater(t, farthest, float32(20))
	assert.Less(t, farthest, float32(2*constants.TileSize))
}

func TestPoisonIsGoneInAirThatIsGoneAndIsNotMadeOfTheAir(t *testing.T) {
	room := &testRoom{pressure: 1, wall: -1}
	m := started(room, 15)
	m.Emit(Poison, maps.TileCenter(4, 4), 20)

	// Room with air makes dust, and never poison
	for range 60 * 5 {
		m.Step(dt)
	}
	assert.Equal(t, 20, m.Count(Poison))
	assert.Greater(t, m.Count(Dust), 0)

	// Pressure falls to nothing, as it does when a hole opens: it is gone in moments
	room.pressure = 0
	for range 60 * 4 {
		m.Step(dt)
	}
	assert.Zero(t, m.Count(Poison))
}

func TestRemoveTakesAMoteAway(t *testing.T) {
	m := started(&testRoom{pressure: 1, wall: -1}, 16)
	m.Emit(Poison, maps.TileCenter(1, 1), 1)
	m.Emit(Dust, maps.TileCenter(2, 2), 1)
	m.Emit(Poison, maps.TileCenter(3, 3), 1)

	m.Remove(0)

	assert.Equal(t, 1, m.Count(Poison))
	assert.Equal(t, 1, m.Count(Dust))
	require.Len(t, m.list, 2)

	m.Remove(0)
	m.Remove(0)
	assert.Zero(t, m.Count(Poison))
	assert.Zero(t, m.Count(Dust))
	assert.Empty(t, m.list)
}

func TestRemoveWithinTakesEveryMoteInACircleOfAnyKindAndNoOthers(t *testing.T) {
	m := started(&testRoom{pressure: 1, wall: -1}, 17)
	m.Step(dt)
	m.Emit(Poison, maps.TileCenter(3, 3), 20)
	m.Emit(Dust, maps.TileCenter(3, 3), 20)
	m.Emit(Dust, maps.TileCenter(6, 6), 20)

	point, radius := maps.TileCenter(3, 3), float32(40)
	var outside []Mote
	inside := 0
	for _, mote := range m.list {
		if mote.Pos.Sub(point).Len() < radius {
			inside++
		} else {
			outside = append(outside, mote)
		}
	}
	require.Positive(t, inside)

	assert.Equal(t, inside, m.RemoveWithin(point, radius))
	assert.ElementsMatch(t, outside, m.list, "every mote outside is left, and none inside")
	assert.Equal(t, len(m.list), m.Count(Dust)+m.Count(Poison))
	assert.Zero(t, m.RemoveWithin(point, radius), "and there is nothing left there to take")
}

func TestRemoveWithinLeavesTheSameMotesForTheSameList(t *testing.T) {
	run := func() []Mote {
		m := started(&testRoom{pressure: 1, wall: -1}, 18)
		m.Emit(Dust, maps.TileCenter(2, 2), 200)
		m.Emit(Poison, maps.TileCenter(2, 3), 200)
		for i := range 20 {
			m.Step(dt)
			m.RemoveWithin(maps.TileCenter(2, 2).Add(math.Vector{X: float32(i) * 6}), 22)
		}

		return slices.Clone(m.list)
	}

	assert.Equal(t, run(), run())
}

func TestRemoveWithinAllocatesNothingOnceItHasRoom(t *testing.T) {
	m := started(&testRoom{pressure: 1, wall: -1}, 19)
	m.Emit(Dust, maps.TileCenter(2, 2), 50)
	m.RemoveWithin(maps.TileCenter(2, 2), 200)

	allocs := testing.AllocsPerRun(100, func() {
		m.Emit(Dust, maps.TileCenter(2, 2), 30)
		m.RemoveWithin(maps.TileCenter(2, 2), 200)
	})
	assert.Zero(t, allocs)
}

func TestMotesFillAMapOnlyOnce(t *testing.T) {
	m := newMotes(&testRoom{pressure: 1, wall: -1}, 17)
	m.Step(dt)
	first := len(m.list)

	m.Step(dt)
	assert.InDelta(t, first, len(m.list), float64(first)/20, "the second step makes only what comes")
}

// still holds motes at rest at the given points, in a room that fills the map.
func stillMotes(points ...math.Vector) *Motes {
	m := started(&testRoom{pressure: 1, wall: -1}, 20)
	for _, p := range points {
		m.add(Mote{Pos: p, LifeSec: 100, Shade: 1, Air: 1})
	}

	return m
}

func TestABlastThrowsMotesOutwardAndLessTheFurther(t *testing.T) {
	center := math.Vector{X: 300, Y: 300}
	m := stillMotes(
		center.Add(math.Vector{X: 20}),  // near, to the right
		center.Add(math.Vector{Y: -20}), // near, above
		center.Add(math.Vector{X: 100}), // further
		center.Add(math.Vector{X: 250}), // past the reach
	)

	m.Blast(center, 200, 400)

	assert.Greater(t, m.list[0].Vel.X, float32(100), "outward")
	assert.InDelta(t, 0, m.list[0].Vel.Y, 0.001)
	assert.Less(t, m.list[1].Vel.Y, float32(-100), "in every direction")
	assert.Greater(t, m.list[2].Vel.X, float32(0))
	assert.Less(t, m.list[2].Vel.X, m.list[0].Vel.X, "less the further")
	assert.Zero(t, m.list[3].Vel, "and none past the reach")
}

func TestABlastThatLandsOnAMoteIsNotAMoteThatIsThrownEverywhere(t *testing.T) {
	m := stillMotes(math.Vector{X: 300, Y: 300})

	m.Blast(math.Vector{X: 300, Y: 300}, 200, 400)

	assert.Zero(t, m.list[0].Vel, "a mote at the very point has no way that is out, and is left")
}

func TestTheAirOfARoomIsAskedOnceInAStepAndNotForEachMote(t *testing.T) {
	room := &testRoom{pressure: 1, wall: -1}
	m := newMotes(room, 21)
	m.Step(dt)
	require.Greater(t, len(m.list), 150)

	room.asked = 0
	m.Step(dt)
	assert.Equal(t, 1, room.asked, "one room, one question, for all its motes and tiles")

	room.asked = 0
	m.Emit(Poison, maps.TileCenter(2, 2), 5)
	m.Emit(Poison, maps.TileCenter(3, 3), 5)
	assert.Equal(t, 2, room.asked, "and a release is a question of its own, since the air may have changed")
}

func TestARoomThatLosesItsAirBetweenStepsIsAskedAgain(t *testing.T) {
	room := &testRoom{pressure: 1, wall: -1}
	m := newMotes(room, 22)
	m.Step(dt)

	room.pressure = 0
	m.Step(dt)
	for _, mote := range m.list {
		assert.Zero(t, mote.Air)
	}
}

func TestWithinFindsTheMotesInACircleAndNoOthers(t *testing.T) {
	room := &testRoom{pressure: 1, wall: -1}
	m := newMotes(room, 23)
	m.Step(dt)

	for _, c := range []struct {
		point  math.Vector
		radius float32
	}{
		{math.Vector{X: 300, Y: 300}, 90},
		{math.Vector{X: 64, Y: 64}, 200},
		{math.Vector{X: 10, Y: 600}, 70},    // at the edge of the map
		{math.Vector{X: -20, Y: -20}, 100},  // past it
		{math.Vector{X: 5000, Y: 5000}, 80}, // nowhere near
		{math.Vector{X: 300, Y: 300}, 1},
	} {
		var found []int
		m.Within(c.point, c.radius, func(i int) { found = append(found, i) })

		var expected []int
		for i, mote := range m.list {
			if mote.Pos.Sub(c.point).Len() < c.radius {
				expected = append(expected, i)
			}
		}

		assert.ElementsMatch(t, expected, found, "%v within %v", c.point, c.radius)
	}
}

func TestWithinSeesTheMotesAsTheyAreAfterTheListChanges(t *testing.T) {
	m := started(&testRoom{pressure: 1, wall: -1}, 24)
	point := maps.TileCenter(4, 4)

	count := func() int {
		n := 0
		m.Within(point, 30, func(int) { n++ })
		return n
	}

	assert.Zero(t, count())

	m.Emit(Poison, point, 3)
	assert.Equal(t, 3, count(), "after an emit")

	m.Remove(0)
	assert.Equal(t, 2, count(), "after a removal")

	// A step moves them
	m.Step(dt)
	n := 0
	for _, mote := range m.list {
		if mote.Pos.Sub(point).Len() < 30 {
			n++
		}
	}
	assert.Equal(t, n, count(), "after a step")
}

func TestABodyThatMovesDragsMotesAlongAndPushesThemAside(t *testing.T) {
	body := Disturber{Pos: math.Vector{X: 300, Y: 300}, Vel: math.Vector{X: 200}, Radius: 60}
	m := stillMotes(
		math.Vector{X: 320, Y: 300}, // ahead of it, and in its path
		math.Vector{X: 300, Y: 330}, // below it
		math.Vector{X: 300, Y: 270}, // above it
		math.Vector{X: 300, Y: 420}, // well out of reach
	)

	for range 10 {
		m.Disturb(dt, []Disturber{body})
	}

	ahead, below, above, far := m.list[0], m.list[1], m.list[2], m.list[3]
	assert.Greater(t, ahead.Vel.X, float32(20), "dragged the way the body is going")
	assert.Greater(t, below.Vel.X, float32(5), "and so are those at its side")
	assert.Greater(t, below.Vel.Y, float32(5), "and pushed away from it: down below it")
	assert.Less(t, above.Vel.Y, float32(-5), "and up above it")
	assert.Zero(t, far.Vel, "and those beyond its reach are not touched")
}

func TestABodyStirsMotesMoreWhereItIsNearer(t *testing.T) {
	body := Disturber{Pos: math.Vector{X: 300, Y: 300}, Vel: math.Vector{X: 200}, Radius: 60}
	m := stillMotes(math.Vector{X: 310, Y: 300}, math.Vector{X: 340, Y: 300}, math.Vector{X: 355, Y: 300})

	m.Disturb(dt, []Disturber{body})

	assert.Greater(t, m.list[0].Vel.Len(), m.list[1].Vel.Len())
	assert.Greater(t, m.list[1].Vel.Len(), m.list[2].Vel.Len())
}

func TestABodyThatIsStandingStillOrCreepingStirsNothing(t *testing.T) {
	m := stillMotes(math.Vector{X: 310, Y: 300})
	m.list[0].Vel = math.Vector{X: 50}

	m.Disturb(dt, []Disturber{
		{Pos: math.Vector{X: 300, Y: 300}, Radius: 60},
		{Pos: math.Vector{X: 300, Y: 300}, Vel: math.Vector{X: defaults.WakeSpeed / 2}, Radius: 60},
	})

	assert.Equal(t, math.Vector{X: 50}, m.list[0].Vel, "a mote that is moving is not stopped by a body that is not")
}

func TestStirredMotesAreNeverFasterThanTheMost(t *testing.T) {
	m := stillMotes(math.Vector{X: 310, Y: 300})

	for range 120 {
		m.Disturb(dt, []Disturber{{Pos: math.Vector{X: 300, Y: 300}, Vel: math.Vector{X: 5000}, Radius: 60}})
	}

	assert.LessOrEqual(t, m.list[0].Vel.Len(), defaults.WindMax+0.01)
}

func TestADisturberIsAsWideAsItsBodyAndTheReach(t *testing.T) {
	m := newMotes(&testRoom{pressure: 1, wall: -1}, 1)
	d := m.DisturberOf(math.Vector{X: 1, Y: 2}, math.Vector{X: 3}, 40, 60)

	assert.Equal(t, Disturber{Pos: math.Vector{X: 1, Y: 2}, Vel: math.Vector{X: 3}, Radius: 30 + defaults.WakeReach}, d)

	m.Tuning().WakeReach = 100
	assert.Equal(t, float32(130), m.DisturberOf(math.Vector{}, math.Vector{}, 40, 60).Radius, "the reach is read when it is asked")
}

// The motes read their numbers from the tuning they were given each step, so a number changed
// while they run is seen at once, and a tuning that is not theirs changes nothing of them.
func TestMotesRunOnTheTuningTheyWereGiven(t *testing.T) {
	room := &testRoom{pressure: 1, wall: -1}

	own := tuned()
	m := New(room.atmosphere(), rand.New(rand.NewSource(3)), mapTiles, mapTiles, own)
	require.Same(t, own, m.Tuning())

	m.Step(dt)
	assert.InDelta(t, fullRoom, float64(m.Count(Dust)), fullRoom*0.2, "at the default density, a full room is full")

	other := newMotes(room, 3)
	dust := other.Count(Dust)
	own.DustDensity = 0
	for range 1200 {
		// Twenty seconds, which is longer than the longest life a mote of dust was given
		m.Step(dt)
	}

	assert.Zero(t, m.Count(Dust), "with no density no dust comes, and what there was ages away")
	assert.Equal(t, dust, other.Count(Dust), "a tuning of another one is not theirs")

	own.PoisonCap = 3
	assert.Equal(t, 3, m.Emit(Poison, math.Vector{X: 100, Y: 100}, 10), "a cap changed is the cap of the next puff")
}

// A tuning that is left as it is gives the numbers that the motes were tuned to.
func TestDefaultTuningIsWhatTheMotesWereTunedTo(t *testing.T) {
	tuning := DefaultTuning()

	// There is no dust in the air of a room: only what is made (Emit)
	assert.Equal(t, Tuning{
		DustDensity: 0, DustLifeSec: 14, PoisonLifeSec: 24, LifeSpread: 0.3,
		DustCap: 8192, PoisonCap: 4096, ThinAir: 0.02, GoneRate: 8,
		Drift: 14, Damping: 1.2, WindSpeed: 130, WindMax: 320, WindRelax: 5, Bounce: 0.4,
		WakeReach: 34, WakeDrag: 0.7, WakeSpread: 0.35, WakeRelax: 8, WakeSpeed: 20,
		EmitSpeed: 100, MaxStepSec: 0.05,
		VentReach: 24, VentDrawPerSec: 1.2, VentSuction: 8, VentExitSpeed: 50,
	}, tuning)
}

// BenchmarkStep is an update of the motes of a map as large as the default one: about 1,700
// motes, a wind blowing through them, and a body moving among them. An update has well under
// a millisecond to spare for it.
func BenchmarkStep(b *testing.B) {
	const width, height = 33, 23

	m := New(Atmosphere{
		Room:     func(math.Vector) int { return 1 },
		Pressure: func(int) float32 { return 1 },
		Force:    func(math.Vector) math.Vector { return math.Vector{X: 0.5} },
		CanCross: func(maps.Tile, maps.TileSide, bool) bool { return true },
	}, rand.New(rand.NewSource(1)), width, height, tuned())
	body := []Disturber{{Pos: math.Vector{X: 300, Y: 300}, Vel: math.Vector{X: 200}, Radius: 60}}

	for range 600 {
		m.Step(dt)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		m.Disturb(dt, body)
		m.Step(dt)
	}

	b.ReportMetric(float64(len(m.list)), "motes")
}

// A fixture fills its tiles: dust that is blown at one is held by it, as by a wall, and does not
// float over it.
func TestMotesDoNotGoOverWhatIsSolid(t *testing.T) {
	solid := maps.Tile{Row: 3, Col: 6}
	room := &testRoom{pressure: 1, wall: -1, force: math.Vector{X: 2}, solid: &solid}

	for _, kind := range []Kind{Dust, Poison} {
		m := started(room, 8, Mote{Kind: kind, Pos: maps.TileCenter(3, 5), LifeSec: 100, Shade: 1, Air: 1})

		for range 60 * 3 {
			m.Step(dt)
			for _, mote := range m.list {
				if mote.LifeSec == 100 {
					assert.NotEqual(t, solid, maps.TileAt(mote.Pos), "%s is never in the tile of the fixture", kind)
				}
			}
		}
	}
}

func TestNothingIsMadeInsideWhatIsSolid(t *testing.T) {
	solid := maps.Tile{Row: 3, Col: 6}
	room := &testRoom{pressure: 1, wall: -1, solid: &solid}
	m := newMotes(room, 3)

	assert.Zero(t, m.Emit(Dust, maps.TileCenter(solid.Row, solid.Col), 20), "a burst of dust at a fixture makes none")
	assert.Equal(t, 20, m.Emit(Dust, maps.TileCenter(3, 5), 20), "and one beside it makes all")

	// The dust of the room comes from the first step and then from time, and none of it is on the fixture
	for range 600 {
		m.Step(dt)
	}

	for _, mote := range m.All() {
		assert.NotEqual(t, solid, maps.TileAt(mote.Pos))
	}
}
