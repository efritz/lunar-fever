package level

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func populatedDefault(t *testing.T) (*world.World, Level) {
	t.Helper()

	level := Default()
	ctx := world.New(level.TileMap, navmesh.Construct(level.TileMap))
	assert.Empty(t, Populate(ctx, level), "nothing about the default level is wrong")

	return ctx, level
}

// The default map is a base of many rooms in five sectors, with every fixture in it, air locks to
// the surface, vents between its sectors, and a crowd to match.
func TestDefaultMapIsABigFurnishedBase(t *testing.T) {
	ctx, level := populatedDefault(t)

	assert.LessOrEqual(t, level.TileMap.Width(), maps.MaxTileMapSide)
	assert.LessOrEqual(t, level.TileMap.Height(), maps.MaxTileMapSide)

	assert.GreaterOrEqual(t, len(ctx.Rooms.Rooms()), 25, "rooms of air, counting each cabin and each air lock")
	assert.GreaterOrEqual(t, len(level.Rovers), 3)
	assert.GreaterOrEqual(t, len(level.AirLocks), 3)
	assert.Len(t, ctx.AirLocks(), len(level.AirLocks), "every air lock is one")
	assert.GreaterOrEqual(t, len(ctx.Vents()), 5)
	assert.GreaterOrEqual(t, len(level.Npcs), 30)

	kinds := map[maps.FixtureBit]int{}
	for row := 0; row < level.TileMap.Height(); row++ {
		for col := 0; col < level.TileMap.Width(); col++ {
			if fixture, ok := level.TileMap.GetFixture(row, col); ok {
				kinds[fixture.Bit]++
			}
		}
	}
	for _, kind := range []maps.FixtureBit{
		maps.FixtureBench, maps.FixtureChair, maps.FixtureGiantThing, maps.FixtureCrate,
		maps.FixtureLocker, maps.FixtureConsole, maps.FixtureTable,
	} {
		assert.NotZero(t, kinds[kind], "fixture %d is in the default map", kind)
	}

	hosts := ctx.Hosts()
	assert.Equal(t, len(level.Npcs)+1, hosts.Total(), "everyone is a scientist, the player too")
	assert.Equal(t, 2, hosts.Infected, "the player and the patient")
}

// The rovers are all in the garage, which has no air, and the garage has no way in but the doors of
// air locks, each of which comes out of a room of the base that has air, and a rover door for
// each bay, onto an apron that has no air either.
func TestDefaultMapRoversAreOutdoorsBehindAirLocks(t *testing.T) {
	ctx, level := populatedDefault(t)

	surface := ctx.Rooms.AtPoint(level.Rovers[0])
	require.NotEqual(t, rooms.Outside, surface)
	for i, rover := range level.Rovers {
		assert.Equal(t, surface, ctx.Rooms.AtPoint(rover), "rover %d is in the garage", i)
	}
	assert.Zero(t, ctx.RoomState(surface).Pressure, "the garage has no air")
	assert.Empty(t, ctx.Bursts, "and nothing is let out of it on the first update")
	assert.NotEmpty(t, ctx.Rooms.Openings(), "it has a hole in its hull, so it would not fill")

	apron := ctx.Rooms.At(46, 30)
	require.NotEqual(t, rooms.Outside, apron)
	require.NotEqual(t, surface, apron, "the apron is the room beyond the rover doors")
	assert.Zero(t, ctx.RoomState(apron).Pressure, "the apron has no air")

	locks := map[*world.AirLock]bool{}
	roverDoors := 0
	for _, portal := range ctx.Rooms.Portals() {
		if portal.A != surface && portal.B != surface {
			continue
		}

		if _, ok := ctx.RoverDoorOf(portal.EdgeRef); ok {
			roverDoors++
			assert.True(t, portal.A == apron || portal.B == apron, "a rover door opens on the apron")
			continue
		}

		lock, _, ok := ctx.AirLockOf(portal.EdgeRef)
		require.True(t, ok, "a door onto the garage is a door of an air lock or of a rover door")
		locks[lock] = true

		inside := portal.A
		if inside == surface {
			inside = portal.B
		}
		assert.Equal(t, lock.Room, inside, "and it opens on the chamber")
	}
	assert.Len(t, locks, len(level.AirLocks), "every air lock leads to the garage")
	assert.Equal(t, 5*len(level.Rovers), roverDoors, "five doors of a rover door for each bay")

	for lock := range locks {
		// The other doorway of a chamber leads into a room of the base with air
		for _, portal := range ctx.Rooms.Portals() {
			if portal.A != lock.Room && portal.B != lock.Room {
				continue
			}
			room := portal.A
			if room == lock.Room {
				room = portal.B
			}
			if room != surface {
				assert.InDelta(t, 1, ctx.RoomState(room).Pressure, 1e-6, "the base has air")
				assert.NotEqual(t, surface, room)
			}
		}
	}

	assert.InDelta(t, 1, ctx.RoomState(ctx.Rooms.AtPoint(level.Player)).Pressure, 1e-6, "the player starts in air")
}

// Nothing stands in a doorway, and no fixture covers another: the doors of the default map
// open onto floor that is clear on both sides.
func TestDefaultMapDoorsAreClearOfFurniture(t *testing.T) {
	m := NewDefaultTileMap()

	covered := map[maps.Tile]bool{}
	for row := 0; row < m.Height(); row++ {
		for col := 0; col < m.Width(); col++ {
			fixture, ok := m.GetFixture(row, col)
			if !ok {
				continue
			}
			for r := row; r < row+fixture.TileHeight; r++ {
				for c := col; c < col+fixture.TileWidth; c++ {
					tile := maps.Tile{Row: r, Col: c}
					assert.False(t, covered[tile], "two fixtures cover row %d and column %d", r, c)
					assert.True(t, m.GetBit(r, c, maps.FloorBit), "a fixture on row %d and column %d is on floor", r, c)
					covered[tile] = true
				}
			}
		}
	}

	for row := 0; row < m.Height(); row++ {
		for col := 0; col < m.Width(); col++ {
			for _, edge := range []maps.TileEdge{maps.SouthEdge, maps.EastEdge} {
				if !m.EdgeIs(row, col, edge, maps.EdgeDoor) {
					continue
				}

				nRow, nCol := edge.Neighbor(row, col)
				assert.False(t, covered[maps.Tile{Row: row, Col: col}], "a fixture is at the door at row %d and column %d", row, col)
				assert.False(t, covered[maps.Tile{Row: nRow, Col: nCol}], "a fixture is at the door at row %d and column %d", row, col)
			}
		}
	}
}
