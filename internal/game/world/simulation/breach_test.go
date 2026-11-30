package simulation

import (
	"path/filepath"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func breachScenario(t *testing.T, name string) Scenario {
	t.Helper()

	for _, scenario := range BreachScenarios() {
		if scenario.Name == name {
			return scenario
		}
	}

	require.FailNow(t, "no breach scenario is named "+name)
	return Scenario{}
}

// positions returns where every body of a run was after every update.
func positions(result Result) (positions [][2]float32) {
	for _, track := range result.Tracks {
		for _, frame := range track.Frames {
			positions = append(positions, [2]float32{frame.Position.X, frame.Position.Y})
		}
	}

	return positions
}

func track(t *testing.T, result Result, name string) Track {
	t.Helper()

	for _, track := range result.Tracks {
		if track.Actor.Name == name {
			return track
		}
	}

	require.FailNow(t, "no body is named "+name)
	return Track{}
}

func end(track Track) math.Vector {
	return track.Frames[len(track.Frames)-1].Position
}

func moved(track Track) float32 {
	return end(track).Sub(track.Actor.Start).Len()
}

func TestBreachScenariosHaveDistinctNames(t *testing.T) {
	seen := map[string]struct{}{}
	for _, scenario := range FixedScenarios() {
		seen[scenario.Name] = struct{}{}
	}

	for _, scenario := range BreachScenarios() {
		_, dup := seen[scenario.Name]
		assert.False(t, dup, "%s is defined twice, or is a fixed scenario", scenario.Name)
		seen[scenario.Name] = struct{}{}

		assert.NotEmpty(t, scenario.Breaches, "%s breaches nothing", scenario.Name)
		assert.Positive(t, scenario.DurationMs)
	}
}

// Every breach scenario plays out the same way twice, and leaves every body somewhere: on
// the map, and not where a number has stopped being one.
func TestBreachScenariosAreRepeatable(t *testing.T) {
	if testing.Short() {
		t.Skip("runs several minutes of simulated time")
	}

	tileMap := maps.NewTestMap()
	sim := New(tileMap)
	width, height := float32(tileMap.Width()*constants.TileSize), float32(tileMap.Height()*constants.TileSize)

	for _, scenario := range BreachScenarios() {
		t.Run(scenario.Name, func(t *testing.T) {
			first := sim.Run(scenario)
			again := sim.Run(scenario)

			assert.Equal(t, positions(first), positions(again))
			assert.Equal(t, first.Breaches, again.Breaches)
			assert.Equal(t, first.Vented, again.Vented)
			assert.Equal(t, first.AirString(), again.AirString())
			assert.Len(t, first.Breaches, len(scenario.Breaches), "every breach came due")

			for _, track := range first.Tracks {
				for _, frame := range track.Frames {
					p := frame.Position
					if p.X != p.X || p.Y != p.Y || p.X < 0 || p.Y < 0 || p.X > width || p.Y > height {
						require.FailNow(t, "a body left the map", "%s at %v after %dms", track.Actor.Name, p, frame.TimeMs)
					}
				}
			}
		})
	}
}

// A breach changes the map for good, so a scenario with one must not run on the world that
// the next scenario gets.
func TestBreachDoesNotLeakIntoTheNextScenario(t *testing.T) {
	// The walk goes through the door between rooms A and B, past where the wall goes
	walk := Scenario{Name: "walk", Start: maps.TileCenter(1, 5), Inputs: []Input{click(0, 5, 6)}, DurationMs: 20000}
	alone := New(maps.NewTestMap()).Run(walk)

	tileMap := maps.NewTestMap()
	sim := New(tileMap)
	base, obstacles := sim.Base(), len(sim.obstacles)

	breached := sim.Run(breachScenario(t, "breach-hull-then-wall"))
	require.True(t, breached.Breached())
	require.NotEmpty(t, breached.Vented)

	assert.Same(t, base, sim.Base(), "the mesh is the one it was built with")
	assert.Len(t, sim.obstacles, obstacles)
	assert.Equal(t, maps.NewTestMap(), tileMap, "the map it was given is as it was")
	assert.Empty(t, sim.ctx.Bursts)
	for _, room := range sim.ctx.Rooms.Rooms() {
		assert.Equal(t, float32(1), sim.ctx.RoomState(room.ID).Pressure, "room %d", room.ID)
	}

	after := sim.Run(walk)
	assert.Equal(t, positions(alone), positions(after))
	assert.Equal(t, alone.Tracks[0].Metrics(), after.Tracks[0].Metrics())
	assert.Empty(t, after.Breaches)
	assert.Empty(t, after.Vented)
}

// What the simulator measures a body against is the world as it is now: a wall that has
// gone is not touched, and the mesh is the one that was built without it.
func TestBreachedWallIsNoLongerAnObstacle(t *testing.T) {
	sim := New(maps.NewTestMap())
	gap := math.Vector{X: 6 * constants.TileSize, Y: 1.5 * constants.TileSize} // on the wall between rooms A and B

	require.False(t, sim.IsClear(gap))
	require.Greater(t, sim.offMeshDistance(gap), float32(8))

	result := sim.Run(Scenario{
		Name: "gap", Start: maps.TileCenter(4, 1), DurationMs: 400,
		Breaches: []Breach{{AtMs: 100, EdgeRef: maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}}},
	})
	require.True(t, result.Breached())
	assert.Equal(t, int64(104), result.Breaches[0].TimeMs, "before the first update that begins at or after it")

	breached := result.world
	require.NotNil(t, breached)
	assert.Less(t, len(breached.obstacles), len(sim.obstacles))
	assert.True(t, breached.IsClear(gap))
	assert.Zero(t, breached.offMeshDistance(gap))
	assert.Less(t, sim.clearance(gap), float32(4))
	assert.Greater(t, breached.clearance(gap), float32(16))
}

func TestBreachOfAnOpenEdgeChangesNothing(t *testing.T) {
	sim := New(maps.NewTestMap())

	scenario := breachScenario(t, "breach-nothing")
	result := sim.Run(scenario)

	require.Len(t, result.Breaches, 1)
	assert.False(t, result.Breaches[0].Applied)
	assert.False(t, result.Breached())
	assert.Empty(t, result.Vented)
	assert.Contains(t, result.Breaches[0].String(), "nothing on that edge")

	scenario.Breaches = nil
	without := sim.Run(scenario)
	assert.Equal(t, positions(without), positions(result))
	assert.Equal(t, without.Tracks[0].Metrics(), result.Tracks[0].Metrics())
}

func TestBreachHullOfARoomOfIdleNpcs(t *testing.T) {
	result := New(maps.NewTestMap()).Run(breachScenario(t, "breach-hull-idle"))

	require.Len(t, result.Breaches, 1)
	record := result.Breaches[0]
	assert.True(t, record.Applied)
	assert.Equal(t, int64(1000), record.TimeMs)
	assert.Equal(t, rooms.Outside, record.Sides[0].Room)
	assert.Equal(t, float32(1), record.Sides[1].Pressure)
	assert.Empty(t, record.Merges)

	require.Len(t, result.Vented, 1)
	assert.Equal(t, record.Sides[1].Room, result.Vented[0].ID)
	assert.Zero(t, result.Vented[0].Pressure, "the run lasts until the room is empty")

	assert.GreaterOrEqual(t, result.Outside(), 1, "the nearest to the hole is carried out")

	neighbor := track(t, result, "neighbor")
	assert.Less(t, moved(neighbor), float32(1), "the room next door is sealed")
	assert.Zero(t, neighbor.Metrics().SweptMs)

	hole := maps.TileCenter(0, 1)
	for _, track := range result.Tracks {
		if track.Actor.Name == "neighbor" {
			continue
		}
		metrics := track.Metrics()

		assert.Positive(t, metrics.SweptMs, track.Actor.Name)
		assert.Greater(t, metrics.SweptDisplacement, float32(32), "%s is dragged along", track.Actor.Name)
		assert.Less(t, metrics.PeakSweptSpeed, float32(1), "%s is carried, not thrown", track.Actor.Name)

		// The one under the wall stub goes round the end of it, which is away from the hole
		if track.Actor.Name != "npc-4" {
			assert.Less(t, end(track).Sub(hole).Len(), track.Actor.Start.Sub(hole).Len(), "%s ends nearer the hole", track.Actor.Name)
		}

		// Through a wall into another room would be a body that the force put through it
		if !metrics.EndedOutside {
			assert.Equal(t, record.Sides[1].Room, metrics.EndRoom, "%s is still in its room", track.Actor.Name)
		}
	}
}

func TestBreachHullWhileAnNpcWalksThroughTheRoom(t *testing.T) {
	sim := New(maps.NewTestMap())

	scenario := breachScenario(t, "breach-hull-walking")
	result := sim.Run(scenario)
	metrics := result.Tracks[0].Metrics()

	// It is blown off its line and walks on once the air has thinned
	assert.Positive(t, metrics.SweptMs)
	assert.GreaterOrEqual(t, metrics.ArrivedAtMs, int64(0), metrics.String())
	assert.Less(t, metrics.RemainingDist, float32(64))
	assert.False(t, metrics.EndedOutside)

	scenario.Breaches = nil
	calm := sim.Run(scenario).Tracks[0].Metrics()
	assert.Greater(t, metrics.ArrivedAtMs, calm.ArrivedAtMs, "the wind costs it time")
}

func TestBreachWallBetweenTwoRoomsOpensAShortcut(t *testing.T) {
	sim := New(maps.NewTestMap())

	scenario := breachScenario(t, "breach-wall-shortcut")
	result := sim.Run(scenario)

	require.True(t, result.Breached())
	assert.Len(t, result.Breaches[0].Merges, 1, "two rooms are one")
	assert.Empty(t, result.Vented, "both had their air")
	assert.Zero(t, result.Outside())

	for _, track := range result.Tracks {
		assert.Zero(t, track.Metrics().SweptMs, "%s is not pushed", track.Actor.Name)
		assertArrived(t, track, 10000)
	}

	scenario.Breaches = nil
	round := sim.Run(scenario)

	shortcut, byDoor := result.Tracks[0].Metrics(), round.Tracks[0].Metrics()
	assert.Less(t, shortcut.ArrivedAtMs, byDoor.ArrivedAtMs, "through the gap is sooner than round by the door")
	assert.Less(t, shortcut.DistanceTraveled, byDoor.DistanceTraveled)
}

func TestBreachDoorUnderAnNpc(t *testing.T) {
	sim := New(maps.NewTestMap())

	scenario := breachScenario(t, "breach-door-walking")
	result := sim.Run(scenario)
	require.True(t, result.Breached())

	// The door goes while the npc is under it
	doorX := float32(6 * constants.TileSize)
	for _, frame := range result.Tracks[0].Frames {
		if frame.TimeMs == result.Breaches[0].TimeMs {
			assert.InDelta(t, doorX, frame.Position.X, float64(constants.AgentRadius))
		}
	}

	assertArrived(t, result.Tracks[0], 5000)
	assert.Zero(t, result.Tracks[0].Metrics().SweptMs)

	scenario.Breaches = nil
	through := sim.Run(scenario).Tracks[0].Metrics()
	assert.InDelta(t, through.ArrivedAtMs, result.Tracks[0].Metrics().ArrivedAtMs, 500, "it walks on as it would have through the door")
}

func TestBreachWallOfAnEmptiedRoomPullsFromTheFullOne(t *testing.T) {
	result := New(maps.NewTestMap()).Run(breachScenario(t, "breach-hull-then-wall"))

	require.Len(t, result.Breaches, 2)
	hull, wall := result.Breaches[0], result.Breaches[1]
	assert.Zero(t, hull.TimeMs)
	assert.Equal(t, int64(8000), wall.TimeMs)

	// By the time the wall goes room A has no air, and room B has all of its own
	low, high := wall.Sides[0].Pressure, wall.Sides[1].Pressure
	assert.Zero(t, low)
	assert.Equal(t, float32(1), high)
	assert.Len(t, wall.Merges, 1)

	require.Len(t, result.Vented, 1)
	assert.Zero(t, result.Vented[0].Pressure, "the air of both has gone out through the hull")

	// Both of those in room B are carried through the gap into what was room A
	gapX := float32(6 * constants.TileSize)
	for _, name := range []string{"npc", "npc-2"} {
		track := track(t, result, name)
		assert.Greater(t, track.Actor.Start.X, gapX)
		assert.Less(t, end(track).X, gapX, "%s ends on the far side of the gap", name)

		for _, frame := range track.Frames {
			if frame.TimeMs <= wall.TimeMs {
				assert.False(t, frame.Swept, "%s is left alone until the wall goes", name)
			}
		}
	}

	assert.Less(t, moved(track(t, result, "room-c")), float32(1), "a room behind doors keeps its air")
}

func TestBreachBeforeTheFirstUpdate(t *testing.T) {
	result := New(maps.NewTestMap()).Run(breachScenario(t, "breach-at-start"))

	require.True(t, result.Breached())
	assert.Zero(t, result.Breaches[0].TimeMs)

	for _, track := range result.Tracks {
		assert.True(t, track.Frames[0].Swept, "%s is pushed from the first update", track.Actor.Name)
	}

	// The one sent next door gets there, against the wind
	metrics := result.Tracks[0].Metrics()
	assert.GreaterOrEqual(t, metrics.ArrivedAtMs, int64(0), metrics.String())
	assert.Less(t, metrics.RemainingDist, float32(64))
}

func TestBreachRecordString(t *testing.T) {
	record := BreachRecord{
		Breach:  Breach{AtMs: 7000, EdgeRef: maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}},
		TimeMs:  7000,
		Applied: true,
		Sides:   [2]world.BreachSide{{Room: 1, Pressure: 0}, {Room: 4, Pressure: 1}},
		Merges:  []rooms.Merge{{From: 4, Into: 1}},
		Rooms:   3,
	}
	assert.Equal(t, "7000ms (1,5) east | room 1 at 0.00 / room 4 at 1.00 | room 4 into room 1 | 3 rooms", record.String())

	record = BreachRecord{
		Breach:  Breach{AtMs: 500, EdgeRef: maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}},
		TimeMs:  504,
		Applied: true,
		Sides:   [2]world.BreachSide{{Room: rooms.Outside}, {Room: 1, Pressure: 1}},
		Rooms:   4,
	}
	assert.Equal(t, "504ms (0,1) south | outside / room 1 at 1.00 | no rooms merged | 4 rooms", record.String())

	record.Applied = false
	assert.Equal(t, "504ms (0,1) south | nothing on that edge", record.String())
}

func TestSweptString(t *testing.T) {
	metrics := Metrics{SweptMs: 1288, SweptDisplacement: 117.6, PeakSweptSpeed: 0.1864, EndedOutside: true}
	assert.Equal(t, "1288ms | displaced 118 | peak speed 0.186 | ended outside", metrics.SweptString())

	metrics.EndedOutside, metrics.EndRoom = false, 3
	assert.Equal(t, "1288ms | displaced 118 | peak speed 0.186 | ended in room 3", metrics.SweptString())
}

// The totals of runs without a breach are compared before and after a change, so only a
// run with one adds a line to them.
func TestSummaryCountsBreaches(t *testing.T) {
	sim := New(maps.NewTestMap())

	var summary Summary
	summary.Add(sim.Run(breachScenario(t, "breach-nothing")))
	assert.NotContains(t, summary.String(), "breaches")

	result := sim.Run(breachScenario(t, "breach-hull-idle"))
	summary.Add(result)
	assert.Equal(t, 1, summary.Breaches)
	assert.Equal(t, result.Outside(), summary.Outside)
	assert.Regexp(t, `\d+ update steps\n1 breaches, \d+ bodies ended outside\n$`, summary.String())
}

func TestRenderDrawsABreach(t *testing.T) {
	tileMap := maps.NewTestMap()
	sim := New(tileMap)
	view := View{
		MaxX:         float32(tileMap.Width() * constants.TileSize),
		MaxY:         float32(tileMap.Height() * constants.TileSize),
		Scale:        1,
		GhostEveryMs: 250,
	}
	dir := t.TempDir()

	render := func(name string, scenario Scenario) map[[4]uint8]int {
		path := filepath.Join(dir, name+".png")
		require.NoError(t, Render(path, sim, sim.Run(scenario), view, name, ""))

		counts := map[[4]uint8]int{}
		for col, count := range countPixels(readImage(t, path)) {
			counts[[4]uint8{col.R, col.G, col.B, col.A}] = count
		}
		return counts
	}
	key := func(r, g, b, a uint8) [4]uint8 { return [4]uint8{r, g, b, a} }
	breach := key(simColorBreach.R, simColorBreach.G, simColorBreach.B, simColorBreach.A)
	wall := key(simColorWall.R, simColorWall.G, simColorWall.B, simColorWall.A)
	door := key(simColorDoorNode.R, simColorDoorNode.G, simColorDoorNode.B, simColorDoorNode.A)

	scenario := breachScenario(t, "breach-door-walking")
	breached := render("breached", scenario)
	scenario.Breaches = nil
	whole := render("whole", scenario)

	assert.Zero(t, whole[breach], "a run without a breach is drawn as it always was")
	assert.Greater(t, breached[breach], constants.TileSize, "the edge that went is marked along its length")
	assert.Less(t, breached[wall], whole[wall], "the door's own walls are gone")
	assert.Less(t, breached[door], whole[door], "the mesh is the one without that doorway")
}
