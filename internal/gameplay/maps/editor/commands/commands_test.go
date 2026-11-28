package commands

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func snapshot(m *maps.TileMap) []int64 {
	var bits []int64
	for col := 0; col < m.Width(); col++ {
		for row := 0; row < m.Height(); row++ {
			bits = append(bits, m.GetBits(row, col))
		}
	}

	return bits
}

func floorMap(width, height int, row1, col1, row2, col2 int) *maps.TileMap {
	m := maps.NewTileMap(width, height, 64)
	for row := row1; row <= row2; row++ {
		for col := col1; col <= col2; col++ {
			NewAddFloorMapCommand(m, row, col).Execute()
		}
	}

	return m
}

// assertRoundTrip executes the command, runs check against the result, then unexecutes
// the command and asserts that the map is exactly as it was.
func assertRoundTrip(t *testing.T, m *maps.TileMap, command MapCommand, check func(t *testing.T)) {
	t.Helper()

	before := snapshot(m)
	command.Execute()
	check(t)
	command.Unexecute()
	assert.Equal(t, before, snapshot(m), "unexecute did not restore the map")
}

func TestMapCommandFactory(t *testing.T) {
	m := maps.NewTileMap(1, 1, 64)
	var created MapCommand = &AddFloorMapCommand{}

	factory := NewMapCommandFactory(
		func(fm *maps.TileMap, row, col int) MapCommand {
			assert.Same(t, m, fm)
			assert.Equal(t, 2, row)
			assert.Equal(t, 3, col)
			return created
		},
		func(fm *maps.TileMap, row, col int) []TileIndex {
			return []TileIndex{{row, col}}
		},
	)

	assert.Same(t, created, factory.Create(m, 2, 3))
	assert.Equal(t, []TileIndex{{4, 5}}, factory.AffectedTileIndexes(m, 4, 5))
}

func TestAddFloor(t *testing.T) {
	t.Run("isolated tile is walled on every side", func(t *testing.T) {
		m := maps.NewTileMap(5, 5, 64)
		assertRoundTrip(t, m, NewAddFloorMapCommand(m, 2, 2), func(t *testing.T) {
			assert.True(t, m.GetAllBits(2, 2,
				maps.FLOOR_BIT,
				maps.INTERIOR_WALL_N_BIT,
				maps.INTERIOR_WALL_S_BIT,
				maps.INTERIOR_WALL_E_BIT,
				maps.INTERIOR_WALL_W_BIT,
			))
		})
	})

	t.Run("adjacent tiles share no wall", func(t *testing.T) {
		m := floorMap(6, 5, 2, 2, 2, 2)
		assertRoundTrip(t, m, NewAddFloorMapCommand(m, 2, 3), func(t *testing.T) {
			assert.False(t, m.GetBit(2, 2, maps.INTERIOR_WALL_E_BIT))
			assert.False(t, m.GetBit(2, 3, maps.INTERIOR_WALL_W_BIT))
			assert.True(t, m.GetAllBits(2, 3, maps.FLOOR_BIT, maps.INTERIOR_WALL_N_BIT, maps.INTERIOR_WALL_S_BIT, maps.INTERIOR_WALL_E_BIT))
			assert.True(t, m.GetAllBits(2, 2, maps.FLOOR_BIT, maps.INTERIOR_WALL_N_BIT, maps.INTERIOR_WALL_S_BIT, maps.INTERIOR_WALL_W_BIT))
		})
	})

	t.Run("filling a hole clears all four neighbor walls", func(t *testing.T) {
		m := floorMap(5, 5, 1, 1, 3, 3)
		NewRemoveFloorMapCommand(m, 2, 2).Execute()

		assertRoundTrip(t, m, NewAddFloorMapCommand(m, 2, 2), func(t *testing.T) {
			assert.Equal(t, int64(1<<maps.FLOOR_BIT), m.GetBits(2, 2))
			assert.False(t, m.GetBit(1, 2, maps.INTERIOR_WALL_S_BIT))
			assert.False(t, m.GetBit(3, 2, maps.INTERIOR_WALL_N_BIT))
			assert.False(t, m.GetBit(2, 1, maps.INTERIOR_WALL_E_BIT))
			assert.False(t, m.GetBit(2, 3, maps.INTERIOR_WALL_W_BIT))
		})
	})

	factory := NewAddFloorMapCommandFactory()
	m := floorMap(5, 5, 2, 2, 2, 2)
	assert.Equal(t, []TileIndex{{1, 1}}, factory.AffectedTileIndexes(m, 1, 1))
	assert.Nil(t, factory.AffectedTileIndexes(m, 2, 2))
	assert.IsType(t, &AddFloorMapCommand{}, factory.Create(m, 1, 1))
}

func TestRemoveFloor(t *testing.T) {
	t.Run("neighbors gain walls", func(t *testing.T) {
		m := floorMap(5, 5, 1, 1, 3, 3)
		assertRoundTrip(t, m, NewRemoveFloorMapCommand(m, 2, 2), func(t *testing.T) {
			assert.Zero(t, m.GetBits(2, 2))
			assert.True(t, m.GetBit(1, 2, maps.INTERIOR_WALL_S_BIT))
			assert.True(t, m.GetBit(3, 2, maps.INTERIOR_WALL_N_BIT))
			assert.True(t, m.GetBit(2, 1, maps.INTERIOR_WALL_E_BIT))
			assert.True(t, m.GetBit(2, 3, maps.INTERIOR_WALL_W_BIT))
		})
	})

	t.Run("doors onto the tile are removed", func(t *testing.T) {
		m := floorMap(6, 5, 2, 1, 2, 3)
		NewAddVerticalWallMapCommand(m, 2, 2).Execute()
		NewAddVerticalDoorMapCommand(m, 2, 2).Execute()

		assertRoundTrip(t, m, NewRemoveFloorMapCommand(m, 2, 3), func(t *testing.T) {
			assert.Zero(t, m.GetBits(2, 3))
			assert.False(t, m.GetBit(2, 2, maps.DOOR_E_BIT))
			assert.True(t, m.GetBit(2, 2, maps.INTERIOR_WALL_E_BIT))
		})
	})

	t.Run("removing the only tile leaves an empty map", func(t *testing.T) {
		m := floorMap(5, 5, 2, 2, 2, 2)
		NewRemoveFloorMapCommand(m, 2, 2).Execute()
		assert.Equal(t, make([]int64, 25), snapshot(m))
	})

	factory := NewRemoveFloorMapCommandFactory()
	m := floorMap(5, 5, 2, 2, 2, 2)
	assert.Equal(t, []TileIndex{{2, 2}}, factory.AffectedTileIndexes(m, 2, 2))
	assert.Nil(t, factory.AffectedTileIndexes(m, 1, 1))
	assert.IsType(t, &RemoveFloorMapCommand{}, factory.Create(m, 2, 2))
}

// edgeCase describes a wall or door command acting on the edge between tile (row, col)
// and its neighbor (row+dRow, col+dCol).
type edgeCase struct {
	name       string
	dRow, dCol int
	wall       [2]maps.TileBitIndex // wall bit on self, then on neighbor
	door       [2]maps.TileBitIndex // door bit on self, then on neighbor
}

var edgeCases = []edgeCase{
	{
		name: "horizontal", dRow: 1,
		wall: [2]maps.TileBitIndex{maps.INTERIOR_WALL_S_BIT, maps.INTERIOR_WALL_N_BIT},
		door: [2]maps.TileBitIndex{maps.DOOR_S_BIT, maps.DOOR_N_BIT},
	},
	{
		name: "vertical", dCol: 1,
		wall: [2]maps.TileBitIndex{maps.INTERIOR_WALL_E_BIT, maps.INTERIOR_WALL_W_BIT},
		door: [2]maps.TileBitIndex{maps.DOOR_E_BIT, maps.DOOR_W_BIT},
	},
}

func TestWallCommands(t *testing.T) {
	factories := map[string][2]MapCommandFactory{
		"horizontal": {NewAddHorizontalWallMapCommandFactory(), NewRemoveHorizontalWallMapCommandFactory()},
		"vertical":   {NewAddVerticalWallMapCommandFactory(), NewRemoveVerticalWallMapCommandFactory()},
	}

	for _, testCase := range edgeCases {
		t.Run(testCase.name, func(t *testing.T) {
			add, remove := factories[testCase.name][0], factories[testCase.name][1]
			nRow, nCol := 2+testCase.dRow, 2+testCase.dCol

			m := floorMap(6, 6, 1, 1, 4, 4)

			// Add is offered only between two floor tiles with no wall yet
			assert.Equal(t, []TileIndex{{2, 2}}, add.AffectedTileIndexes(m, 2, 2))
			assert.Nil(t, remove.AffectedTileIndexes(m, 2, 2))
			assert.Nil(t, add.AffectedTileIndexes(m, 0, 0))

			assertRoundTrip(t, m, add.Create(m, 2, 2), func(t *testing.T) {
				assert.True(t, m.GetBit(2, 2, testCase.wall[0]))
				assert.True(t, m.GetBit(nRow, nCol, testCase.wall[1]))
			})

			add.Create(m, 2, 2).Execute()
			assert.Nil(t, add.AffectedTileIndexes(m, 2, 2))
			assert.Equal(t, []TileIndex{{2, 2}}, remove.AffectedTileIndexes(m, 2, 2))

			assertRoundTrip(t, m, remove.Create(m, 2, 2), func(t *testing.T) {
				assert.False(t, m.GetBit(2, 2, testCase.wall[0]))
				assert.False(t, m.GetBit(nRow, nCol, testCase.wall[1]))
			})
		})
	}
}

func TestAddWallReplacesDoor(t *testing.T) {
	m := floorMap(6, 6, 1, 1, 4, 4)
	NewAddVerticalWallMapCommand(m, 2, 2).Execute()
	NewAddVerticalDoorMapCommand(m, 2, 2).Execute()

	assertRoundTrip(t, m, NewAddVerticalWallMapCommand(m, 2, 2), func(t *testing.T) {
		assert.True(t, m.GetBit(2, 2, maps.INTERIOR_WALL_E_BIT))
		assert.False(t, m.GetBit(2, 2, maps.DOOR_E_BIT))
		assert.True(t, m.GetBit(2, 3, maps.INTERIOR_WALL_W_BIT))
		assert.False(t, m.GetBit(2, 3, maps.DOOR_W_BIT))
	})

	m = floorMap(6, 6, 1, 1, 4, 4)
	NewAddHorizontalWallMapCommand(m, 2, 2).Execute()
	NewAddHorizontalDoorMapCommand(m, 2, 2).Execute()

	assertRoundTrip(t, m, NewAddHorizontalWallMapCommand(m, 2, 2), func(t *testing.T) {
		assert.True(t, m.GetBit(2, 2, maps.INTERIOR_WALL_S_BIT))
		assert.False(t, m.GetBit(2, 2, maps.DOOR_S_BIT))
		assert.True(t, m.GetBit(3, 2, maps.INTERIOR_WALL_N_BIT))
		assert.False(t, m.GetBit(3, 2, maps.DOOR_N_BIT))
	})
}

func TestDoorCommands(t *testing.T) {
	factories := map[string][3]MapCommandFactory{
		"horizontal": {NewAddHorizontalWallMapCommandFactory(), NewAddHorizontalDoorMapCommandFactory(), NewRemoveHorizontalDoorMapCommandFactory()},
		"vertical":   {NewAddVerticalWallMapCommandFactory(), NewAddVerticalDoorMapCommandFactory(), NewRemoveVerticalDoorMapCommandFactory()},
	}

	for _, testCase := range edgeCases {
		t.Run(testCase.name, func(t *testing.T) {
			wall, add, remove := factories[testCase.name][0], factories[testCase.name][1], factories[testCase.name][2]
			nRow, nCol := 2+testCase.dRow, 2+testCase.dCol

			m := floorMap(6, 6, 1, 1, 4, 4)

			// A door can only replace a wall
			assert.Nil(t, add.AffectedTileIndexes(m, 2, 2))
			wall.Create(m, 2, 2).Execute()
			assert.Equal(t, []TileIndex{{2, 2}}, add.AffectedTileIndexes(m, 2, 2))
			assert.Nil(t, remove.AffectedTileIndexes(m, 2, 2))

			assertRoundTrip(t, m, add.Create(m, 2, 2), func(t *testing.T) {
				assert.True(t, m.GetBit(2, 2, testCase.door[0]))
				assert.True(t, m.GetBit(nRow, nCol, testCase.door[1]))
				assert.False(t, m.GetBit(2, 2, testCase.wall[0]))
				assert.False(t, m.GetBit(nRow, nCol, testCase.wall[1]))
			})

			add.Create(m, 2, 2).Execute()
			assert.Nil(t, add.AffectedTileIndexes(m, 2, 2))
			assert.Equal(t, []TileIndex{{2, 2}}, remove.AffectedTileIndexes(m, 2, 2))

			// Removing a door puts the wall back
			assertRoundTrip(t, m, remove.Create(m, 2, 2), func(t *testing.T) {
				assert.False(t, m.GetBit(2, 2, testCase.door[0]))
				assert.False(t, m.GetBit(nRow, nCol, testCase.door[1]))
				assert.True(t, m.GetBit(2, 2, testCase.wall[0]))
				assert.True(t, m.GetBit(nRow, nCol, testCase.wall[1]))
			})
		})
	}
}

func TestRemoveWallAlsoRemovesHorizontalDoorBits(t *testing.T) {
	// The horizontal remove factory requires a wall, but Execute also clears door bits
	m := floorMap(6, 6, 1, 1, 4, 4)
	NewAddHorizontalWallMapCommand(m, 2, 2).Execute()
	m.SetBit(2, 2, maps.DOOR_S_BIT)
	m.SetBit(3, 2, maps.DOOR_N_BIT)

	assertRoundTrip(t, m, NewRemoveHorizontalWallMapCommand(m, 2, 2), func(t *testing.T) {
		assert.False(t, m.GetBit(2, 2, maps.DOOR_S_BIT))
		assert.False(t, m.GetBit(3, 2, maps.DOOR_N_BIT))
	})
}

func TestAddFixture(t *testing.T) {
	bench := maps.Fixtures[maps.FIXTURE_BENCH]
	factory := NewAddFixtureMapCommandFactory(bench)

	t.Run("affected tiles", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		assert.ElementsMatch(t, []TileIndex{{2, 2}, {3, 2}}, factory.AffectedTileIndexes(m, 2, 2))

		// The bench is two tiles tall, so it does not fit on the last floor row
		assert.Nil(t, factory.AffectedTileIndexes(m, 4, 2))
		assert.Nil(t, factory.AffectedTileIndexes(m, 0, 0))

		NewAddFixtureMapCommand(m, 2, 2, maps.Fixtures[maps.FIXTURE_BENCH]).Execute()
		assert.Nil(t, factory.AffectedTileIndexes(m, 2, 2), "same tiles")
		assert.Nil(t, factory.AffectedTileIndexes(m, 1, 2), "overlaps the bench's top tile")
		assert.Nil(t, factory.AffectedTileIndexes(m, 3, 2), "overlaps the bench's bottom tile")
		assert.ElementsMatch(t, []TileIndex{{2, 3}, {3, 3}}, factory.AffectedTileIndexes(m, 2, 3), "beside the bench")
	})

	t.Run("execute", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		command := factory.Create(m, 2, 2)
		command.Execute()

		fixture, ok := m.GetFixture(2, 2)
		require.True(t, ok)
		assert.Equal(t, bench, fixture)

		// Fixture walls enclose both tiles of the bench
		assert.True(t, m.GetBit(2, 2, maps.FIXTURE_WALL_N_BIT))
		assert.True(t, m.GetBit(1, 2, maps.FIXTURE_WALL_S_BIT))
		assert.True(t, m.GetBit(3, 2, maps.FIXTURE_WALL_S_BIT))
		assert.True(t, m.GetBit(4, 2, maps.FIXTURE_WALL_N_BIT))
		for _, row := range []int{2, 3} {
			assert.True(t, m.GetAllBits(row, 2, maps.FIXTURE_WALL_E_BIT, maps.FIXTURE_WALL_W_BIT))
			assert.True(t, m.GetBit(row, 1, maps.FIXTURE_WALL_E_BIT))
			assert.True(t, m.GetBit(row, 3, maps.FIXTURE_WALL_W_BIT))
		}

		command.Unexecute()
		_, ok = m.GetFixture(2, 2)
		assert.False(t, ok)
	})

	t.Run("unexecute restores the map", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		assertRoundTrip(t, m, factory.Create(m, 2, 2), func(t *testing.T) {})
	})

	t.Run("overlaps a fixture under its far columns", func(t *testing.T) {
		// A fixture wider than it is tall must see fixtures under every one of its columns.
		original := maps.Fixtures
		t.Cleanup(func() { maps.Fixtures = original })
		wide := maps.Fixture{TileWidth: 4, TileHeight: 1, Bit: maps.FixtureBit(len(original))}
		maps.Fixtures = append(append([]maps.Fixture{}, original...), wide)

		m := floorMap(6, 6, 1, 1, 4, 4)
		NewAddFixtureMapCommand(m, 2, 4, maps.Fixtures[maps.FIXTURE_CHAIR]).Execute()
		assert.Nil(t, NewAddFixtureMapCommandFactory(wide).AffectedTileIndexes(m, 2, 1))
		assert.Len(t, NewAddFixtureMapCommandFactory(wide).AffectedTileIndexes(m, 3, 1), 4)
	})

	t.Run("places the factory's fixture", func(t *testing.T) {
		chair := maps.Fixtures[maps.FIXTURE_CHAIR]
		m := floorMap(6, 6, 1, 1, 4, 4)
		NewAddFixtureMapCommandFactory(chair).Create(m, 4, 2).Execute()

		fixture, ok := m.GetFixture(4, 2)
		require.True(t, ok)
		assert.Equal(t, chair, fixture)
		assert.True(t, m.GetBit(3, 2, maps.FIXTURE_WALL_S_BIT))
		assert.True(t, m.GetBit(4, 2, maps.FIXTURE_WALL_N_BIT))
	})
}

func TestRemoveFixture(t *testing.T) {
	bench := maps.Fixtures[maps.FIXTURE_BENCH]
	factory := NewRemoveFixtureMapCommandFactory(bench)

	t.Run("affected tiles", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		assert.Nil(t, factory.AffectedTileIndexes(m, 2, 2))

		NewAddFixtureMapCommand(m, 2, 2, maps.Fixtures[maps.FIXTURE_BENCH]).Execute()
		assert.ElementsMatch(t, []TileIndex{{2, 2}, {3, 2}}, factory.AffectedTileIndexes(m, 2, 2))
	})

	t.Run("execute clears the fixture and its walls", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		before := snapshot(m)
		NewAddFixtureMapCommand(m, 2, 2, maps.Fixtures[maps.FIXTURE_BENCH]).Execute()

		command := factory.Create(m, 2, 2)
		command.Execute()
		assert.Equal(t, before, snapshot(m))

		command.Unexecute()
		fixture, ok := m.GetFixture(2, 2)
		require.True(t, ok)
		assert.Equal(t, bench, fixture)
	})

	t.Run("execute without a fixture is a no-op", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		assertRoundTrip(t, m, factory.Create(m, 2, 2), func(t *testing.T) {})
	})

	t.Run("unexecute restores the map", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		NewAddFixtureMapCommand(m, 2, 2, maps.Fixtures[maps.FIXTURE_BENCH]).Execute()
		assertRoundTrip(t, m, factory.Create(m, 2, 2), func(t *testing.T) {})
	})
}
