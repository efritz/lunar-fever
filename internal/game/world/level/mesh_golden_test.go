package level

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh/navmeshtest"
)

// The mesh built for the default map must not change silently, for the reason given beside
// the same test of the navmesh package's own maps (maps/navmesh/golden_test.go): the
// simulator's output is compared before and after a change, and the mesh reaches all of it.
// The default map is held here because it belongs to the world, which the navmesh package
// may not import. Setting NAVMESH_GOLDEN_DIR writes the text each hash is taken over.
var defaultMapGoldenHashes = map[string]string{
	"default map": "48e598a44f58e0ee3cfbe37ee8f68c3f8d30f388fd6085080b972e2aa8494128",
	"default map, wall between gallery and hub open":                 "19bcefd36cab576b86d7b9b7429877231588a0150ec4e0d9801cda7642ca59fe",
	"default map, wall between gallery and lab open beside the door": "48e598a44f58e0ee3cfbe37ee8f68c3f8d30f388fd6085080b972e2aa8494128",
	"default map, end of the stub in the hub open":                   "fcf2ca46b9eb447110cc333673ebb05971aa82fc2121631279541c04418df682",
	"default map, middle of the stub in the hub open":                "ee3bc61322aaf0c1a24ce504f129ce81c79ac9e29378385592490a026173d49c",
	"default map, stub in the hub cut from the hull":                 "916dc089b0da07b511293856c9dddf5a21f631f8455b1c5d251b8c09d2e7cdcb",
	"default map, stub in the hangar cut from the hull":              "2e21794b2de5955e8cbfa8f87d16dd96dc5f4c0cd57c83f2af7333f126f51ab7",
	"default map, west hull of the hub open":                         "26417e293e4d0ad48eb88d92062fd7579369e65b0706c4fc47b4b11403663f72",
	"default map, north hull of the gallery open":                    "5290990686b03ae5b3084bee7962baae865489a27d73ac8fe05e98a9ee69d9a5",
	"default map, door from hangar to concourse open":                "6d4ac58aca8f3e191da34d2f445224e86fb5fec46e86f64b2a52f090eec8e3e5",
	"default map, wall between hub and passage corner open":          "ba4204d0fba5632d0cb65588f9ffd33828d54097ecbe92728a0a6b2abac62062",
	"default map, wall between corridor and store open":              "fcc2f682844b7d52eb3f5a5376cbe2ec88c53fb628041537666ae334c7e6e2c7",
	"default map, wall between the two corridors open":               "5f0f71dd0e9cdc938a058e63a9b7f8a1453a9bd6244581883f185e123949adcf",
	"default map, door from hub to corridor open":                    "196f57b53c50f1baf57e5728d17411673cbc5fa9b4c8abe34d6ee0d5981c659f",
	"default map, door from gallery to hub open":                     "607a512c1e6ccfe37e8ee76806b449b3dba8ff8b69b0f1391bb97d058921e8aa",
	"default map, door from store to upper corridor open":            "1ddd2ba5f3aa1ccf5e119bb18ec0dfc76598f72c2910d78d7e5a264f9d4d282e",
	"default map, door from gallery to lab walled up":                "7c867ebda994e6da3c834a6e1137dc4079db32496b62d6457da84825c49993ef",
	"default map, wall between mess hall and wardroom open":          "8a553b41490f3fd2f6fd837561dbba7c2bb151dbff3e05c182c4f7a3f1af8f1c",
	"default map, wall between concourse and workshop open":          "d39d2c0b332eeb1a12a0f94f1d0ac11c18fb7fefa1a3d35f6719d1f41446a7ef",
	"default map, door from workshop to its air lock open":           "4ad2fa8a95758e0b9b933dced627d98c68335275851ba0c1c0df8a0adf2364e3",
	"default map, outer door of the workshop air lock open":          "090a24adb0c256211e92129840679aaf4e3d52023b0d518bf8383fae0e72573f",
	"default map, door from ward to surgery open":                    "2cc9a6e20be2ef11709b9e75c6f8fcdb21272d93890abeb5d6ad80d135432864",
	"default map, hull of the surface sealed":                        "22c5bd5c8ce8c838b31600394e156928d109bfbc3c16229e7e8967ee2a858b7c",
	"default map, every door open":                                   "df660f04a07bd4152fd4f18b6f93b7a6f3a89ec94443fae5ac0651fb5357f3c9",
	"default map, benches in the hub and against the hangar hull":    "603da352973a6dbd3b703311b5ec5fe6e1fa43361a15b5d0c3bedae5e2703568",
}

func TestConstructDefaultMapGolden(t *testing.T) {
	defaultMapWith := func(edit func(m *maps.TileMap)) func() *maps.TileMap {
		return func() *maps.TileMap {
			m := NewDefaultTileMap()
			edit(m)
			return m
		}
	}
	open := func(row, col int, edge maps.TileEdge) func() *maps.TileMap {
		return defaultMapWith(func(m *maps.TileMap) { m.SetEdge(row, col, edge, maps.EdgeOpen) })
	}

	testCases := []struct {
		name  string
		build func() *maps.TileMap
	}{
		{"default map", NewDefaultTileMap},

		// A wall or door taken away, as a breach leaves the map
		{"default map, wall between gallery and hub open", open(3, 12, maps.SouthEdge)},
		{"default map, wall between gallery and lab open beside the door", open(3, 22, maps.SouthEdge)},
		{"default map, end of the stub in the hub open", open(7, 14, maps.EastEdge)},
		{"default map, middle of the stub in the hub open", open(8, 14, maps.EastEdge)},
		{"default map, stub in the hub cut from the hull", open(9, 14, maps.EastEdge)},
		{"default map, stub in the hangar cut from the hull", open(14, 28, maps.EastEdge)},
		{"default map, west hull of the hub open", open(5, 9, maps.EastEdge)},
		{"default map, north hull of the gallery open", open(0, 18, maps.SouthEdge)},
		{"default map, door from hangar to concourse open", open(20, 25, maps.SouthEdge)},
		{"default map, wall between hub and passage corner open", open(9, 12, maps.SouthEdge)},
		{"default map, wall between corridor and store open", open(15, 15, maps.EastEdge)},
		{"default map, wall between the two corridors open", open(16, 18, maps.SouthEdge)},
		{"default map, door from hub to corridor open", open(9, 11, maps.SouthEdge)},
		{"default map, door from gallery to hub open", open(3, 14, maps.SouthEdge)},
		{"default map, door from store to upper corridor open", open(16, 15, maps.EastEdge)},
		{"default map, door from gallery to lab walled up", defaultMapWith(func(m *maps.TileMap) {
			m.SetEdge(3, 23, maps.SouthEdge, maps.EdgeWall)
		})},
		{"default map, wall between mess hall and wardroom open", open(2, 43, maps.EastEdge)},
		{"default map, wall between concourse and workshop open", open(27, 10, maps.SouthEdge)},
		{"default map, door from workshop to its air lock open", open(35, 13, maps.SouthEdge)},
		{"default map, outer door of the workshop air lock open", open(38, 13, maps.SouthEdge)},
		{"default map, door from ward to surgery open", open(31, 23, maps.EastEdge)},
		{"default map, hull of the surface sealed", defaultMapWith(func(m *maps.TileMap) {
			m.SetEdge(43, 5, maps.EastEdge, maps.EdgeWall)
		})},
		{"default map, every door open", defaultMapWith(func(m *maps.TileMap) {
			m.SetEdge(3, 14, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(3, 23, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(9, 11, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(13, 11, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(16, 15, maps.EastEdge, maps.EdgeOpen)
			m.SetEdge(19, 15, maps.EastEdge, maps.EdgeOpen)
			m.SetEdge(6, 28, maps.EastEdge, maps.EdgeOpen)
			m.SetEdge(2, 24, maps.EastEdge, maps.EdgeOpen)
			m.SetEdge(10, 35, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(27, 12, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(35, 13, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(38, 13, maps.SouthEdge, maps.EdgeOpen)
		})},

		{"default map, benches in the hub and against the hangar hull", defaultMapWith(func(m *maps.TileMap) {
			m.PlaceFixture(5, 12, maps.Fixtures[maps.FixtureBench])
			m.PlaceFixture(14, 24, maps.Fixtures[maps.FixtureBench])
			m.PlaceFixture(17, 29, maps.Fixtures[maps.FixtureGiantThing])
		})},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dump := navmeshtest.Dump(navmesh.Construct(testCase.build()))
			navmeshtest.AssertGolden(t, testCase.name, dump, defaultMapGoldenHashes[testCase.name])
		})
	}
}

// A base built again after a breach or a seal is the base built from the whole map, for
// every wall and door of the default map: the rooms it kept are the ones it would have
// been given, so the simulator prints what it printed when every breach built every room.
func TestRebuildDefaultMapIsConstruct(t *testing.T) {
	// The old core of the base is held to every wall and door of it. The whole map has a
	// thousand, and each costs a build of the whole mesh, so it is held to every 23rd of them.
	t.Run("operations sector", func(t *testing.T) {
		t.Parallel()

		m := maps.NewTileMap(33, 23)
		b := builder{m}
		b.operations()
		b.furnishOperations()

		navmeshtest.AssertRebuilds(t, m)
	})

	t.Run("default map", func(t *testing.T) {
		t.Parallel()
		navmeshtest.AssertRebuildsEvery(t, NewDefaultTileMap(), 23)
	})

	t.Run("with benches", func(t *testing.T) {
		t.Parallel()

		m := NewDefaultTileMap()
		m.PlaceFixture(5, 12, maps.Fixtures[maps.FixtureBench])
		m.PlaceFixture(14, 24, maps.Fixtures[maps.FixtureBench])
		m.PlaceFixture(17, 29, maps.Fixtures[maps.FixtureGiantThing])

		navmeshtest.AssertRebuildsEvery(t, m, 23)
	})
}
