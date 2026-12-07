package level

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func messages(problems []error) []string {
	var texts []string
	for _, problem := range problems {
		texts = append(texts, problem.Error())
	}

	return texts
}

func TestProblemsOfTheDefaultLevelAreNone(t *testing.T) {
	assert.Empty(t, Problems(Default()))
}

// The check says what the game says as it starts, for a map with a problem of each kind, and
// does so without the mesh the game builds.
func TestProblemsAreThoseOfPlaceBase(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	at := func(kind maps.ItemKind, row, col int) maps.Item {
		return maps.Item{Kind: kind, Tile: maps.Tile{Row: row, Col: col}}
	}

	items := maps.NewItems(
		at(maps.ItemAirLock, 2, 4), at(maps.ItemAirLock, 2, 1),
		at(maps.ItemSwitch, 1, 3),
		at(maps.ItemSurface, 1, 1),
		at(maps.ItemVent, 2, 2),
	)
	level := Edited(tileMap, items)

	problems := Problems(level)
	require.NotEmpty(t, problems)

	w := world.New(tileMap, navmesh.Construct(tileMap))
	assert.Equal(t, messages(PlaceBase(w, level)), messages(problems))
}

func TestProblemsNameEachKindOfPlacement(t *testing.T) {
	sealed := maps.NewTestMap()
	surface := Edited(sealed, maps.NewItems(maps.Item{Kind: maps.ItemSurface, Tile: maps.Tile{Row: 1, Col: 1}}))

	problems := Problems(surface)
	require.Len(t, problems, 1)
	assert.ErrorAs(t, problems[0], &world.OutdoorsProblem{})

	loose := Edited(sealed, maps.NewItems(maps.Item{Kind: maps.ItemVent, Tile: maps.Tile{Row: 1, Col: 1}}))
	problems = Problems(loose)
	require.Len(t, problems, 1)
	assert.ErrorContains(t, problems[0], "row 1 and column 1")

	assert.Empty(t, Problems(Edited(sealed, maps.NewItems())))
}

// Asking changes nothing of the map, so it can be asked of the map being drawn as often as wanted.
func TestProblemsLeaveTheMapAsItWas(t *testing.T) {
	tileMap := maps.NewAirLockTestMap()
	before := tileMap.Width() * tileMap.Height()
	bits := make([]any, 0, before)
	for row := 0; row < tileMap.Height(); row++ {
		for col := 0; col < tileMap.Width(); col++ {
			bits = append(bits, tileMap.GetBits(row, col))
		}
	}

	level := Edited(tileMap, maps.NewItems(maps.Item{Kind: maps.ItemAirLock, Tile: maps.Tile{Row: 2, Col: 4}}))
	first := messages(Problems(level))
	assert.Equal(t, first, messages(Problems(level)))

	var after []any
	for row := 0; row < tileMap.Height(); row++ {
		for col := 0; col < tileMap.Width(); col++ {
			after = append(after, tileMap.GetBits(row, col))
		}
	}
	assert.Equal(t, bits, after)
}
