package edits

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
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
	m := maps.NewTileMap(width, height)
	for row := row1; row <= row2; row++ {
		for col := col1; col <= col2; col++ {
			AddFloor().Command(m, row, col).Execute()
		}
	}

	return m
}

// assertRoundTrip executes the command, runs check against the result, then unexecutes
// the command and asserts that the map is exactly as it was.
func assertRoundTrip(t *testing.T, m *maps.TileMap, command Command, check func(t *testing.T)) {
	t.Helper()

	before := snapshot(m)
	command.Execute()
	check(t)
	command.Unexecute()
	assert.Equal(t, before, snapshot(m), "unexecute did not restore the map")
}

func TestAddFloor(t *testing.T) {
	t.Run("isolated tile is walled on every side", func(t *testing.T) {
		m := maps.NewTileMap(5, 5)
		assertRoundTrip(t, m, AddFloor().Command(m, 2, 2), func(t *testing.T) {
			assert.True(t, m.GetAllBits(2, 2,
				maps.FloorBit,
				maps.InteriorWallNBit,
				maps.InteriorWallSBit,
				maps.InteriorWallEBit,
				maps.InteriorWallWBit,
			))
		})
	})

	t.Run("adjacent tiles share no wall", func(t *testing.T) {
		m := floorMap(6, 5, 2, 2, 2, 2)
		assertRoundTrip(t, m, AddFloor().Command(m, 2, 3), func(t *testing.T) {
			assert.False(t, m.GetBit(2, 2, maps.InteriorWallEBit))
			assert.False(t, m.GetBit(2, 3, maps.InteriorWallWBit))
			assert.True(t, m.GetAllBits(2, 3, maps.FloorBit, maps.InteriorWallNBit, maps.InteriorWallSBit, maps.InteriorWallEBit))
			assert.True(t, m.GetAllBits(2, 2, maps.FloorBit, maps.InteriorWallNBit, maps.InteriorWallSBit, maps.InteriorWallWBit))
		})
	})

	t.Run("filling a hole clears all four neighbor walls", func(t *testing.T) {
		m := floorMap(5, 5, 1, 1, 3, 3)
		RemoveFloor(nil).Command(m, 2, 2).Execute()

		assertRoundTrip(t, m, AddFloor().Command(m, 2, 2), func(t *testing.T) {
			assert.Equal(t, int64(1<<maps.FloorBit), m.GetBits(2, 2))
			assert.False(t, m.GetBit(1, 2, maps.InteriorWallSBit))
			assert.False(t, m.GetBit(3, 2, maps.InteriorWallNBit))
			assert.False(t, m.GetBit(2, 1, maps.InteriorWallEBit))
			assert.False(t, m.GetBit(2, 3, maps.InteriorWallWBit))
		})
	})

	factory := AddFloor()
	m := floorMap(5, 5, 2, 2, 2, 2)
	assert.Equal(t, []maps.Tile{{1, 1}}, factory.Affected(m, 1, 1))
	assert.Nil(t, factory.Affected(m, 2, 2))
	assert.NotNil(t, factory.Command(m, 1, 1))
}

func TestRemoveFloor(t *testing.T) {
	t.Run("neighbors gain walls", func(t *testing.T) {
		m := floorMap(5, 5, 1, 1, 3, 3)
		assertRoundTrip(t, m, RemoveFloor(nil).Command(m, 2, 2), func(t *testing.T) {
			assert.Zero(t, m.GetBits(2, 2))
			assert.True(t, m.GetBit(1, 2, maps.InteriorWallSBit))
			assert.True(t, m.GetBit(3, 2, maps.InteriorWallNBit))
			assert.True(t, m.GetBit(2, 1, maps.InteriorWallEBit))
			assert.True(t, m.GetBit(2, 3, maps.InteriorWallWBit))
		})
	})

	t.Run("doors onto the tile are removed", func(t *testing.T) {
		m := floorMap(6, 5, 2, 1, 2, 3)
		AddWall(maps.EastEdge).Command(m, 2, 2).Execute()
		AddDoor(maps.EastEdge).Command(m, 2, 2).Execute()

		assertRoundTrip(t, m, RemoveFloor(nil).Command(m, 2, 3), func(t *testing.T) {
			assert.Zero(t, m.GetBits(2, 3))
			assert.False(t, m.GetBit(2, 2, maps.DoorEBit))
			assert.True(t, m.GetBit(2, 2, maps.InteriorWallEBit))
		})
	})

	t.Run("removing the only tile leaves an empty map", func(t *testing.T) {
		m := floorMap(5, 5, 2, 2, 2, 2)
		RemoveFloor(nil).Command(m, 2, 2).Execute()
		assert.Equal(t, make([]int64, 25), snapshot(m))
	})

	factory := RemoveFloor(nil)
	m := floorMap(5, 5, 2, 2, 2, 2)
	assert.Equal(t, []maps.Tile{{2, 2}}, factory.Affected(m, 2, 2))
	assert.Nil(t, factory.Affected(m, 1, 1))
	assert.NotNil(t, factory.Command(m, 2, 2))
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
		wall: [2]maps.TileBitIndex{maps.InteriorWallSBit, maps.InteriorWallNBit},
		door: [2]maps.TileBitIndex{maps.DoorSBit, maps.DoorNBit},
	},
	{
		name: "vertical", dCol: 1,
		wall: [2]maps.TileBitIndex{maps.InteriorWallEBit, maps.InteriorWallWBit},
		door: [2]maps.TileBitIndex{maps.DoorEBit, maps.DoorWBit},
	},
}

func TestWallCommands(t *testing.T) {
	factories := map[string][2]Edit{
		"horizontal": {AddWall(maps.SouthEdge), RemoveWall(maps.SouthEdge)},
		"vertical":   {AddWall(maps.EastEdge), RemoveWall(maps.EastEdge)},
	}

	for _, testCase := range edgeCases {
		t.Run(testCase.name, func(t *testing.T) {
			add, remove := factories[testCase.name][0], factories[testCase.name][1]
			nRow, nCol := 2+testCase.dRow, 2+testCase.dCol

			m := floorMap(6, 6, 1, 1, 4, 4)

			// Add is offered only between two floor tiles with no wall yet
			assert.Equal(t, []maps.Tile{{2, 2}}, add.Affected(m, 2, 2))
			assert.Nil(t, remove.Affected(m, 2, 2))
			assert.Nil(t, add.Affected(m, 0, 0))

			assertRoundTrip(t, m, add.Command(m, 2, 2), func(t *testing.T) {
				assert.True(t, m.GetBit(2, 2, testCase.wall[0]))
				assert.True(t, m.GetBit(nRow, nCol, testCase.wall[1]))
			})

			add.Command(m, 2, 2).Execute()
			assert.Nil(t, add.Affected(m, 2, 2))
			assert.Equal(t, []maps.Tile{{2, 2}}, remove.Affected(m, 2, 2))

			assertRoundTrip(t, m, remove.Command(m, 2, 2), func(t *testing.T) {
				assert.False(t, m.GetBit(2, 2, testCase.wall[0]))
				assert.False(t, m.GetBit(nRow, nCol, testCase.wall[1]))
			})
		})
	}
}

func TestAddWallReplacesDoor(t *testing.T) {
	m := floorMap(6, 6, 1, 1, 4, 4)
	AddWall(maps.EastEdge).Command(m, 2, 2).Execute()
	AddDoor(maps.EastEdge).Command(m, 2, 2).Execute()

	assertRoundTrip(t, m, AddWall(maps.EastEdge).Command(m, 2, 2), func(t *testing.T) {
		assert.True(t, m.GetBit(2, 2, maps.InteriorWallEBit))
		assert.False(t, m.GetBit(2, 2, maps.DoorEBit))
		assert.True(t, m.GetBit(2, 3, maps.InteriorWallWBit))
		assert.False(t, m.GetBit(2, 3, maps.DoorWBit))
	})

	m = floorMap(6, 6, 1, 1, 4, 4)
	AddWall(maps.SouthEdge).Command(m, 2, 2).Execute()
	AddDoor(maps.SouthEdge).Command(m, 2, 2).Execute()

	assertRoundTrip(t, m, AddWall(maps.SouthEdge).Command(m, 2, 2), func(t *testing.T) {
		assert.True(t, m.GetBit(2, 2, maps.InteriorWallSBit))
		assert.False(t, m.GetBit(2, 2, maps.DoorSBit))
		assert.True(t, m.GetBit(3, 2, maps.InteriorWallNBit))
		assert.False(t, m.GetBit(3, 2, maps.DoorNBit))
	})
}

func TestDoorCommands(t *testing.T) {
	factories := map[string][3]Edit{
		"horizontal": {AddWall(maps.SouthEdge), AddDoor(maps.SouthEdge), RemoveDoor(maps.SouthEdge)},
		"vertical":   {AddWall(maps.EastEdge), AddDoor(maps.EastEdge), RemoveDoor(maps.EastEdge)},
	}

	for _, testCase := range edgeCases {
		t.Run(testCase.name, func(t *testing.T) {
			wall, add, remove := factories[testCase.name][0], factories[testCase.name][1], factories[testCase.name][2]
			nRow, nCol := 2+testCase.dRow, 2+testCase.dCol

			m := floorMap(6, 6, 1, 1, 4, 4)

			// A door can only replace a wall
			assert.Nil(t, add.Affected(m, 2, 2))
			wall.Command(m, 2, 2).Execute()
			assert.Equal(t, []maps.Tile{{2, 2}}, add.Affected(m, 2, 2))
			assert.Nil(t, remove.Affected(m, 2, 2))

			assertRoundTrip(t, m, add.Command(m, 2, 2), func(t *testing.T) {
				assert.True(t, m.GetBit(2, 2, testCase.door[0]))
				assert.True(t, m.GetBit(nRow, nCol, testCase.door[1]))
				assert.False(t, m.GetBit(2, 2, testCase.wall[0]))
				assert.False(t, m.GetBit(nRow, nCol, testCase.wall[1]))
			})

			add.Command(m, 2, 2).Execute()
			assert.Nil(t, add.Affected(m, 2, 2))
			assert.Equal(t, []maps.Tile{{2, 2}}, remove.Affected(m, 2, 2))

			// Removing a door puts the wall back
			assertRoundTrip(t, m, remove.Command(m, 2, 2), func(t *testing.T) {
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
	AddWall(maps.SouthEdge).Command(m, 2, 2).Execute()
	m.SetBit(2, 2, maps.DoorSBit)
	m.SetBit(3, 2, maps.DoorNBit)

	assertRoundTrip(t, m, RemoveWall(maps.SouthEdge).Command(m, 2, 2), func(t *testing.T) {
		assert.False(t, m.GetBit(2, 2, maps.DoorSBit))
		assert.False(t, m.GetBit(3, 2, maps.DoorNBit))
	})
}

func TestAddFixture(t *testing.T) {
	bench := maps.Fixtures[maps.FixtureBench]
	factory := AddFixture(bench, nil)

	t.Run("affected tiles", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		assert.ElementsMatch(t, []maps.Tile{{2, 2}, {3, 2}}, factory.Affected(m, 2, 2))

		// The bench is two tiles tall, so it does not fit on the last floor row
		assert.Nil(t, factory.Affected(m, 4, 2))
		assert.Nil(t, factory.Affected(m, 0, 0))

		AddFixture(maps.Fixtures[maps.FixtureBench], nil).Command(m, 2, 2).Execute()
		assert.Nil(t, factory.Affected(m, 2, 2), "same tiles")
		assert.Nil(t, factory.Affected(m, 1, 2), "overlaps the bench's top tile")
		assert.Nil(t, factory.Affected(m, 3, 2), "overlaps the bench's bottom tile")
		assert.ElementsMatch(t, []maps.Tile{{2, 3}, {3, 3}}, factory.Affected(m, 2, 3), "beside the bench")
	})

	t.Run("execute", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		command := factory.Command(m, 2, 2)
		command.Execute()

		fixture, ok := m.GetFixture(2, 2)
		require.True(t, ok)
		assert.Equal(t, bench, fixture)

		// Fixture walls enclose both tiles of the bench
		assert.True(t, m.GetBit(2, 2, maps.FixtureWallNBit))
		assert.True(t, m.GetBit(1, 2, maps.FixtureWallSBit))
		assert.True(t, m.GetBit(3, 2, maps.FixtureWallSBit))
		assert.True(t, m.GetBit(4, 2, maps.FixtureWallNBit))
		for _, row := range []int{2, 3} {
			assert.True(t, m.GetAllBits(row, 2, maps.FixtureWallEBit, maps.FixtureWallWBit))
			assert.True(t, m.GetBit(row, 1, maps.FixtureWallEBit))
			assert.True(t, m.GetBit(row, 3, maps.FixtureWallWBit))
		}

		command.Unexecute()
		_, ok = m.GetFixture(2, 2)
		assert.False(t, ok)
	})

	t.Run("unexecute restores the map", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		assertRoundTrip(t, m, factory.Command(m, 2, 2), func(t *testing.T) {})
	})

	t.Run("overlaps a fixture under its far columns", func(t *testing.T) {
		// A fixture wider than it is tall must see fixtures under every one of its columns.
		original := maps.Fixtures
		t.Cleanup(func() { maps.Fixtures = original })
		wide := maps.Fixture{TileWidth: 4, TileHeight: 1, Bit: maps.FixtureBit(len(original))}
		maps.Fixtures = append(append([]maps.Fixture{}, original...), wide)

		m := floorMap(6, 6, 1, 1, 4, 4)
		AddFixture(maps.Fixtures[maps.FixtureChair], nil).Command(m, 2, 4).Execute()
		assert.Nil(t, AddFixture(wide, nil).Affected(m, 2, 1))
		assert.Len(t, AddFixture(wide, nil).Affected(m, 3, 1), 4)
	})

	t.Run("not across a wall or a door", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		AddWall(maps.SouthEdge).Command(m, 2, 2).Execute()
		assert.Nil(t, factory.Affected(m, 2, 2), "a wall between its two tiles")
		assert.Len(t, factory.Affected(m, 3, 2), 2, "a wall along its top")
		assert.Len(t, factory.Affected(m, 2, 3), 2, "a wall beside it")

		AddDoor(maps.SouthEdge).Command(m, 2, 2).Execute()
		assert.Nil(t, factory.Affected(m, 2, 2), "a door between its two tiles")

		RemoveDoor(maps.SouthEdge).Command(m, 2, 2).Execute()
		RemoveWall(maps.SouthEdge).Command(m, 2, 2).Execute()
		assert.Len(t, factory.Affected(m, 2, 2), 2, "the wall is gone")
	})

	t.Run("no wall is put through it", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		factory.Command(m, 2, 2).Execute()
		assert.Nil(t, AddWall(maps.SouthEdge).Affected(m, 2, 2), "between its two tiles")
		assert.Len(t, AddWall(maps.SouthEdge).Affected(m, 1, 2), 1, "along its top")
		assert.Len(t, AddWall(maps.SouthEdge).Affected(m, 3, 2), 1, "along its bottom")
		assert.Len(t, AddWall(maps.EastEdge).Affected(m, 2, 2), 1, "along its side")
	})

	t.Run("places the factory's fixture", func(t *testing.T) {
		chair := maps.Fixtures[maps.FixtureChair]
		m := floorMap(6, 6, 1, 1, 4, 4)
		AddFixture(chair, nil).Command(m, 4, 2).Execute()

		fixture, ok := m.GetFixture(4, 2)
		require.True(t, ok)
		assert.Equal(t, chair, fixture)
		assert.True(t, m.GetBit(3, 2, maps.FixtureWallSBit))
		assert.True(t, m.GetBit(4, 2, maps.FixtureWallNBit))
	})
}

func TestRemoveFixture(t *testing.T) {
	bench := maps.Fixtures[maps.FixtureBench]
	factory := RemoveFixture(bench)

	t.Run("affected tiles", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		assert.Nil(t, factory.Affected(m, 2, 2))

		AddFixture(maps.Fixtures[maps.FixtureBench], nil).Command(m, 2, 2).Execute()
		assert.ElementsMatch(t, []maps.Tile{{2, 2}, {3, 2}}, factory.Affected(m, 2, 2))
	})

	t.Run("a fixture of another kind is left", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		AddFixture(maps.Fixtures[maps.FixtureCrate], nil).Command(m, 2, 2).Execute()
		assert.Nil(t, factory.Affected(m, 2, 2))
		assert.Len(t, RemoveFixture(maps.Fixtures[maps.FixtureCrate]).Affected(m, 2, 2), 1)
	})

	t.Run("execute clears the fixture and its walls", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		before := snapshot(m)
		AddFixture(maps.Fixtures[maps.FixtureBench], nil).Command(m, 2, 2).Execute()

		command := factory.Command(m, 2, 2)
		command.Execute()
		assert.Equal(t, before, snapshot(m))

		command.Unexecute()
		fixture, ok := m.GetFixture(2, 2)
		require.True(t, ok)
		assert.Equal(t, bench, fixture)
	})

	t.Run("execute without a fixture is a no-op", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		assertRoundTrip(t, m, factory.Command(m, 2, 2), func(t *testing.T) {})
	})

	t.Run("unexecute restores the map", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		AddFixture(maps.Fixtures[maps.FixtureBench], nil).Command(m, 2, 2).Execute()
		assertRoundTrip(t, m, factory.Command(m, 2, 2), func(t *testing.T) {})
	})
}

func TestItemCommands(t *testing.T) {
	charge := func(row, col int) maps.Item {
		return maps.Item{Kind: maps.ItemCharge, Tile: maps.Tile{Row: row, Col: col}}
	}

	t.Run("affected tiles", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		items := maps.NewItems()
		add, remove := AddItem(items, maps.ItemCharge), RemoveItem(items, maps.ItemCharge)

		assert.Equal(t, []maps.Tile{{2, 2}}, add.Affected(m, 2, 2))
		assert.Nil(t, add.Affected(m, 0, 0), "no floor")
		assert.Nil(t, remove.Affected(m, 2, 2), "nothing to remove")

		AddFixture(maps.Fixtures[maps.FixtureBench], nil).Command(m, 2, 3).Execute()
		assert.Nil(t, add.Affected(m, 2, 3), "under a bench")
		assert.Nil(t, add.Affected(m, 3, 3), "under the far tile of a bench")

		add.Command(m, 2, 2).Execute()
		assert.Nil(t, add.Affected(m, 2, 2), "one to a tile")
		assert.Equal(t, []maps.Tile{{2, 2}}, remove.Affected(m, 2, 2))
	})

	t.Run("an item changes no tile", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		items := maps.NewItems()

		assertRoundTrip(t, m, AddItem(items, maps.ItemCharge).Command(m, 2, 2), func(t *testing.T) {
			assert.Equal(t, []maps.Item{charge(2, 2)}, items.All())
		})
		assert.Empty(t, items.All(), "undone")

		before := snapshot(m)
		AddItem(items, maps.ItemCharge).Command(m, 2, 2).Execute()
		assert.Equal(t, before, snapshot(m))
	})

	t.Run("remove and undo", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		items := maps.NewItems(charge(2, 2), charge(3, 3))

		command := RemoveItem(items, maps.ItemCharge).Command(m, 2, 2)
		command.Execute()
		assert.Equal(t, []maps.Item{charge(3, 3)}, items.All())

		command.Unexecute()
		assert.ElementsMatch(t, []maps.Item{charge(2, 2), charge(3, 3)}, items.All())
	})

	t.Run("through the executor", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		items := maps.NewItems()
		tool := Toggle{Add: AddItem(items, maps.ItemCharge), Remove: RemoveItem(items, maps.ItemCharge)}
		executor := NewExecutor(m)

		executor.PrepareAction(tool, 2, 2)
		require.True(t, executor.ExecuteAction(2, 2))
		require.Len(t, items.All(), 1)

		_, isRemoveAction := executor.HasAction(tool, 2, 2)
		assert.True(t, isRemoveAction, "a click on a charge takes it away")

		executor.PrepareAction(tool, 2, 2)
		require.True(t, executor.ExecuteAction(2, 2))
		assert.Empty(t, items.All())

		require.True(t, executor.Undo())
		assert.Len(t, items.All(), 1)
		require.True(t, executor.Undo())
		assert.Empty(t, items.All())
		require.True(t, executor.Redo())
		assert.Equal(t, []maps.Item{charge(2, 2)}, items.All())
	})
}

// The ends of a vent are joined as they are placed, in pairs, and taking one away or putting
// it back keeps the joins that it was in.
func TestVentEndsAreJoinedAsTheyArePlaced(t *testing.T) {
	m := floorMap(6, 6, 1, 1, 4, 4)
	items := maps.NewItems()
	add, remove := AddItem(items, maps.ItemVent), RemoveItem(items, maps.ItemVent)
	end := func(row, col int) maps.Item {
		item, ok := items.At(row, col)
		require.True(t, ok)
		return item
	}
	partnerOf := func(row, col int) (maps.Tile, bool) {
		item := end(row, col)
		return item.Link, item.Linked
	}

	first, second, third := add.Command(m, 1, 1), add.Command(m, 2, 2), add.Command(m, 3, 3)
	first.Execute()
	_, joined := partnerOf(1, 1)
	assert.False(t, joined, "an end alone is loose")

	second.Execute()
	assert.Equal(t, maps.Tile{Row: 2, Col: 2}, end(1, 1).Link)
	assert.Equal(t, maps.Tile{Row: 1, Col: 1}, end(2, 2).Link)

	third.Execute()
	_, joined = partnerOf(3, 3)
	assert.False(t, joined, "the third starts another")

	// Taking an end away leaves the one it was joined to loose, and the next end takes its place
	removal := remove.Command(m, 2, 2)
	removal.Execute()
	_, joined = partnerOf(1, 1)
	assert.False(t, joined)

	add.Command(m, 4, 4).Execute()
	assert.Equal(t, maps.Tile{Row: 4, Col: 4}, end(1, 1).Link, "joined to the earliest end that was loose")
	_, joined = partnerOf(3, 3)
	assert.False(t, joined)

	// Putting back the end that was taken away joins it to the one it was joined to, which
	// the end placed since lets go of it
	items.Remove(4, 4)
	removal.Unexecute()
	assert.Equal(t, maps.Tile{Row: 2, Col: 2}, end(1, 1).Link)
	assert.Equal(t, maps.Tile{Row: 1, Col: 1}, end(2, 2).Link)

	// Undoing a placement leaves nothing joined to it, and doing it again is the same
	third.Unexecute()
	assert.Len(t, items.All(), 2)
	third.Execute()
	_, joined = partnerOf(3, 3)
	assert.False(t, joined, "the end alone is loose, and the other two are joined to each other")
	assert.Equal(t, maps.Tile{Row: 2, Col: 2}, end(1, 1).Link)
}

func TestNothingIsTakenFromUnderOrPutOverWhatIsOnTheFloor(t *testing.T) {
	bench := maps.Fixtures[maps.FixtureBench]

	t.Run("floor under a fixture", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		AddFixture(bench, nil).Command(m, 2, 2).Execute()

		assert.Nil(t, RemoveFloor(nil).Affected(m, 2, 2), "under the top of the bench")
		assert.Nil(t, RemoveFloor(nil).Affected(m, 3, 2), "under the bottom of the bench")
		assert.Len(t, RemoveFloor(nil).Affected(m, 2, 3), 1, "beside the bench")

		RemoveFixture(bench).Command(m, 2, 2).Execute()
		assert.Len(t, RemoveFloor(nil).Affected(m, 2, 2), 1, "once the bench is gone")
	})

	t.Run("floor under an item", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		items := maps.NewItems(maps.Item{Kind: maps.ItemNpc, Tile: maps.Tile{Row: 2, Col: 2}})

		assert.Nil(t, RemoveFloor(items).Affected(m, 2, 2))
		assert.Len(t, RemoveFloor(items).Affected(m, 2, 3), 1)

		items.Remove(2, 2)
		assert.Len(t, RemoveFloor(items).Affected(m, 2, 2), 1, "once the npc is gone")
	})

	t.Run("a fixture over an item", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		items := maps.NewItems(maps.Item{Kind: maps.ItemCharge, Tile: maps.Tile{Row: 3, Col: 2}})

		assert.Nil(t, AddFixture(bench, items).Affected(m, 2, 2), "its bottom tile has a charge on it")
		assert.Nil(t, AddFixture(bench, items).Affected(m, 3, 2), "its top tile has a charge on it")
		assert.Len(t, AddFixture(bench, items).Affected(m, 2, 3), 2, "beside the charge")
	})

	t.Run("one player, moved by placing it again", func(t *testing.T) {
		m := floorMap(6, 6, 1, 1, 4, 4)
		items := maps.NewItems()
		add := AddItem(items, maps.ItemPlayer)

		add.Command(m, 2, 2).Execute()
		move := add.Command(m, 3, 3)
		move.Execute()
		assert.Equal(t, []maps.Item{{Kind: maps.ItemPlayer, Tile: maps.Tile{Row: 3, Col: 3}}}, items.All())

		move.Unexecute()
		assert.Equal(t, []maps.Item{{Kind: maps.ItemPlayer, Tile: maps.Tile{Row: 2, Col: 2}}}, items.All())

		assert.Nil(t, RemoveItem(items, maps.ItemNpc).Affected(m, 2, 2), "another tool does not take the player away")
		assert.Len(t, RemoveItem(items, maps.ItemPlayer).Affected(m, 2, 2), 1)
	})
}
