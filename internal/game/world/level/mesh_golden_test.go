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
	"default map": "19736c9aba9bd646c969d49a61ef66fd4a531ffe89414dca771c3fa3cd49f54b",
	"default map, wall between gallery and hub open":                 "cb8898067e09aaae594bf3ce7375a671d5eedb131f2b5cb79c6184790dc17d87",
	"default map, wall between gallery and lab open beside the door": "19736c9aba9bd646c969d49a61ef66fd4a531ffe89414dca771c3fa3cd49f54b",
	"default map, end of the stub in the hub open":                   "e3cc7b144c6d5afb26ef41fd6a37be21b8e236918e259a0599cdadc8abd0eb6c",
	"default map, middle of the stub in the hub open":                "7e30ea0b779082cc3a98a2e43c27f44a44aa4bbfdd8668590e2326bce430bca9",
	"default map, stub in the hub cut from the hull":                 "c57413b0bf151a16a90796850dfa1ab829596e5547e271a4546c0ac64ad498f9",
	"default map, stub in the hangar cut from the hull":              "defc5fdcedd219d5990433e5d1e85b3c30c1ab3db982ffa51f43175c157dbaae",
	"default map, west hull of the hub open":                         "15b377c25c7770249c75954e04fabf98288c090f3c3a6b9c4b6fd6a0e183d117",
	"default map, north hull of the gallery open":                    "49bc62ccbe1386fdd60059cb15a7ae1a494fbf0888c56aa81b486927f7ec4681",
	"default map, south hull of the hangar open":                     "3990d7f3cbd0cbd4d868efbcc7bfcb30a0c1cca31ecfbebf4f77f896a829bb2d",
	"default map, wall between hub and passage corner open":          "d6ef5182688db7eafed2be30282e13654ef0e7656b50346023be889b71e23574",
	"default map, wall between corridor and store open":              "d5955beda379628ae552456e81e783788b94a47fecd395f48d800383575d13f2",
	"default map, wall between the two corridors open":               "335253087700500f398b3f4a4586ca1d7fc7a7a1ae2b6b41f06901fd807a93ff",
	"default map, door from hub to corridor open":                    "24b4663f4c4d698b9f6d9ea3bf2c49d60d098da475d25f234ededbe72aec9ac6",
	"default map, door from gallery to hub open":                     "9dbe6ed0b8f8e3951e692f344935d8f37653a2fadee1c2f568617973b5f8b3fe",
	"default map, door from store to upper corridor open":            "ddca0e42cb04755a7c3fec4d991a67388e4358d4ab6c808a071427236e9a2393",
	"default map, door from gallery to lab walled up":                "c106b35f313e67e320221c48f59d71ff3528980379d6c658e5c0dd17b1720fa1",
	"default map, every door open":                                   "05acf6964d7cedbfa3097da0d8032ad6c0bfa1e2a3f79586528b5f2d691b2b63",
	"default map, benches in the hub and against the hangar hull":    "ed97629d48f97f974700ac76bd2b88821ca257694cf81fefafdc88bcf5f68cc3",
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
		{"default map, south hull of the hangar open", open(20, 25, maps.SouthEdge)},
		{"default map, wall between hub and passage corner open", open(9, 12, maps.SouthEdge)},
		{"default map, wall between corridor and store open", open(15, 15, maps.EastEdge)},
		{"default map, wall between the two corridors open", open(16, 18, maps.SouthEdge)},
		{"default map, door from hub to corridor open", open(9, 11, maps.SouthEdge)},
		{"default map, door from gallery to hub open", open(3, 14, maps.SouthEdge)},
		{"default map, door from store to upper corridor open", open(16, 15, maps.EastEdge)},
		{"default map, door from gallery to lab walled up", defaultMapWith(func(m *maps.TileMap) {
			m.SetEdge(3, 23, maps.SouthEdge, maps.EdgeWall)
		})},
		{"default map, every door open", defaultMapWith(func(m *maps.TileMap) {
			m.SetEdge(3, 14, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(3, 23, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(9, 11, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(13, 11, maps.SouthEdge, maps.EdgeOpen)
			m.SetEdge(16, 15, maps.EastEdge, maps.EdgeOpen)
			m.SetEdge(19, 15, maps.EastEdge, maps.EdgeOpen)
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
	t.Run("default map", func(t *testing.T) {
		t.Parallel()
		navmeshtest.AssertRebuilds(t, NewDefaultTileMap())
	})

	t.Run("with benches", func(t *testing.T) {
		t.Parallel()

		m := NewDefaultTileMap()
		m.PlaceFixture(5, 12, maps.Fixtures[maps.FixtureBench])
		m.PlaceFixture(14, 24, maps.Fixtures[maps.FixtureBench])
		m.PlaceFixture(17, 29, maps.Fixtures[maps.FixtureGiantThing])

		navmeshtest.AssertRebuilds(t, m)
	})
}
