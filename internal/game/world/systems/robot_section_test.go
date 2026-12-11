package systems_test

import (
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// enterable returns the rooms that a walk from the given points reaches through doors without
// passing through a room that a robot may not enter, in the order of their ids.
func enterable(ctx *world.World, starts []math.Vector) []rooms.ID {
	seen := map[rooms.ID]bool{}
	var queue []rooms.ID
	for _, start := range starts {
		if room := ctx.Rooms.AtPoint(start); room != rooms.Outside && ctx.RobotMayEnter(room) && !seen[room] {
			seen[room] = true
			queue = append(queue, room)
		}
	}

	for len(queue) > 0 {
		room := queue[0]
		queue = queue[1:]
		for _, portal := range ctx.Rooms.Portals() {
			for _, pair := range [][2]rooms.ID{{portal.A, portal.B}, {portal.B, portal.A}} {
				if pair[0] == room && pair[1] != rooms.Outside && ctx.RobotMayEnter(pair[1]) && !seen[pair[1]] {
					seen[pair[1]] = true
					queue = append(queue, pair[1])
				}
			}
		}
	}

	var all []rooms.ID
	for room := range seen {
		all = append(all, room)
	}
	slices.Sort(all)
	return all
}

// assertPartition asserts that the sections are disjoint, none empty, and together the rooms want.
func assertPartition(t *testing.T, sections [][]rooms.ID, want []rooms.ID) {
	t.Helper()

	var all []rooms.ID
	for i, section := range sections {
		assert.NotEmpty(t, section, "robot %d has a section", i)
		all = append(all, section...)
	}
	slices.Sort(all)
	assert.Equal(t, want, all, "the sections cover every room a robot may enter, each once")
}

// Two robots on the test map, one in room A and one in room B, divide its rooms between them: the
// room each starts in is its own, the sections share no room and together hold every room a robot
// can walk to, and the same starts give the same sections.
func TestTwoRobotsDivideTheTestMapBetweenThem(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	starts := []math.Vector{maps.TileCenter(4, 3), maps.TileCenter(3, 8)}
	sections := world.DivideSections(ctx, starts, ctx.RobotMayEnter)
	require.Len(t, sections, 2)

	assertPartition(t, sections, enterable(ctx, starts))
	assert.Contains(t, sections[0], ctx.Rooms.At(4, 3), "room A is the first robot's")
	assert.Contains(t, sections[1], ctx.Rooms.At(3, 8), "room B is the second robot's")
	assert.Equal(t, sections, world.DivideSections(ctx, starts, ctx.RobotMayEnter), "the same starts give the same sections")

	same := world.DivideSections(ctx, []math.Vector{starts[0], starts[0]}, ctx.RobotMayEnter)
	assert.Contains(t, same[0], ctx.Rooms.At(4, 3), "of two robots in one room, it is the first's")
	assert.NotContains(t, same[1], ctx.Rooms.At(4, 3))
}

// The robots of the default level divide the base between them when they are first updated: each
// gets a section, the sections share no room, and together they hold every room a robot can walk
// to from where they start, which is no chamber of an air lock. A second base built the same way
// is divided the same way.
func TestTheRobotsOfTheDefaultLevelDivideTheBase(t *testing.T) {
	build := func() (*world.World, [][]rooms.ID) {
		defaultLevel := level.Default()
		ctx := world.New(defaultLevel.TileMap, navmesh.Construct(defaultLevel.TileMap))
		manager := system.NewManager()
		systems.Add(manager, ctx)
		require.Empty(t, level.Populate(ctx, defaultLevel))
		manager.Init()
		manager.Process(16)

		var sections [][]rooms.ID
		for _, robot := range ctx.RobotCollection.Entities() {
			component, ok := ctx.RobotComponentManager.GetComponent(robot)
			require.True(t, ok)
			require.True(t, component.Sectioned)
			sections = append(sections, component.Section)
		}
		return ctx, sections
	}

	ctx, sections := build()
	require.Len(t, sections, len(level.Default().Robots))
	assertPartition(t, sections, enterable(ctx, level.Default().Robots))
	for _, section := range sections {
		for _, room := range section {
			assert.False(t, ctx.IsAirLockRoom(room), "room %d is no air lock", room)
		}
	}

	_, again := build()
	assert.Equal(t, sections, again, "the base is divided the same way each time")
}

// Two robots on the test map each sweep only the rooms of their own section, for a minute.
func TestEachRobotSweepsOnlyItsOwnSection(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	robots := []*worldtest.Actor{scene.AddRobot(maps.TileCenter(4, 3)), scene.AddRobot(maps.TileCenter(3, 8))}
	components := make([]*world.RobotComponent, len(robots))
	for i, robot := range robots {
		component, ok := ctx.RobotComponentManager.GetComponent(robot.Entity)
		require.True(t, ok)
		components[i] = component
	}

	visited := make([]map[rooms.ID]bool, len(robots))
	for i := range visited {
		visited[i] = map[rooms.ID]bool{}
	}

	scene.Run(60000, func() {
		for i, component := range components {
			if component.Room != rooms.Outside {
				visited[i][component.Room] = true
			}
			for _, room := range component.Cleaned {
				visited[i][room] = true
			}
		}
	})

	for i, component := range components {
		require.True(t, component.Sectioned)
		assert.NotEmpty(t, visited[i], "robot %d went to some room", i)
		for room := range visited[i] {
			assert.Contains(t, component.Section, room, "robot %d went only to rooms of its section", i)
		}
	}
}
