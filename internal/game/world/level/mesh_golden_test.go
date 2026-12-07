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
	"default map": "3e25bad98bff31e27d5df67dd77e0e287c0fd6541e762d44efa87dd779180acf",
	"default map, wall between gallery and hub open":                 "7b0830601b04328eda787ec3d4e9504e6ac4d936a101c63a708611df4006e89b",
	"default map, wall between gallery and lab open beside the door": "3e25bad98bff31e27d5df67dd77e0e287c0fd6541e762d44efa87dd779180acf",
	"default map, end of the stub in the hub open":                   "79ef28c97789d2aef1efde09a199c16cf86ee0e19bd148d9f491d547a1ad9b7d",
	"default map, middle of the stub in the hub open":                "d6e4cead1ed03842d8e4acf93ffa4673aa0d1131521850bc0d9517d084080295",
	"default map, stub in the hub cut from the hull":                 "443ad6d12413923ce17402b74f5dede3f250f284327f132132b101a3f7952a8d",
	"default map, stub in the hangar cut from the hull":              "82efbae374f698070d308dd01bd551ccf072fab48693be2b373dffc47671afee",
	"default map, west hull of the hub open":                         "12088604d2072640b484583084e6b2b61a35dbfd39e777cd87f4e43eb5030f3a",
	"default map, north hull of the gallery open":                    "a7ed98508467cf3b92f9f9fc6bc7daa31d187a3ade3e7c2b6d754230c23c5187",
	"default map, door from hangar to concourse open":                "b9329b57a3a1a43337582426b6fd4fa4cd09063cb26a3ac209699ac8c93308ce",
	"default map, wall between hub and passage corner open":          "46fb3746c28f928cea3dffc20389566f981a186799d6ca317bd1d12cc0584cb7",
	"default map, wall between corridor and store open":              "3a565800dea54a8b271d03252f1efb828065e4a29cb7668f54f79359ce6d99b4",
	"default map, wall between the two corridors open":               "61e00f99aeeab55cbbcfd941b1cfbd1dd325733412058a81d3987e31daaea5cc",
	"default map, door from hub to corridor open":                    "9ebcfcbc8f8da9de2b5386500dbc5b71da925db5a1c5380b44b477ef7ab5b0b6",
	"default map, door from gallery to hub open":                     "31f85b2b4168623e45863d0ea3c3cea125a6e4d54d619526b90acb4fabc289a4",
	"default map, door from store to upper corridor open":            "b737bfa76e6edb6227cc8bf0e4bed46903670ab43a59a57393473b318ea5b9a5",
	"default map, door from gallery to lab walled up":                "017d5d03c286b16f9fbb589b5d936f0e4f2794fcacbc21c902d5c5067ca7e4e6",
	"default map, wall between mess hall and wardroom open":          "dc026cb0828e9d6f3bcf5311be7b0a92a27e20e809a187d6a7c6a019a65fff04",
	"default map, wall between concourse and workshop open":          "f20d4b32eaafc7eab6c015d1630d7c4f29c0d8ebb382ae7882120610ce2d81a6",
	"default map, door from workshop to its air lock open":           "7cca8ad51da90b321fd156f3d77431a9ea89a3576fe65332a472e41a8b1a96b7",
	"default map, outer door of the workshop air lock open":          "e64f78c27a7f6c5a3063b1ea4e27147de6d523e6ea8383b2b684ef9bb3658b86",
	"default map, door from ward to surgery open":                    "bf2f3228034045d5e85ac60c1bfdd6f27a631aa3921f412e94e746e204a4d58a",
	"default map, hull of the surface sealed":                        "dddce71e2d7a67dec1548628b2e38f1b241a14804f9b7e4cdbe8559bc0fa7d06",
	"default map, every door open":                                   "7b5f978652308ada2cddb622c9c7503a12175aa193f9cde45914663d1a74b87e",
	"default map, benches in the hub and against the hangar hull":    "7746b8139048d5312e5457a815b90b831631c2945242f974b8b375f0e6ccd74b",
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
