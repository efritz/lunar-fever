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
	"default map": "bcd7feeb678d330190231e42033b2d4ea36f494854ae466317e226834607a0fd",
	"default map, wall between gallery and hub open":                 "e234027b46f54fed5ffc35a5e8729f2e7b4e7c78f995acc2f4ab9bff2650f562",
	"default map, wall between gallery and lab open beside the door": "bcd7feeb678d330190231e42033b2d4ea36f494854ae466317e226834607a0fd",
	"default map, end of the stub in the hub open":                   "46c362051b37142c7b7421659b4c5fd2d1700a6839fc155a0516a514416828cb",
	"default map, middle of the stub in the hub open":                "610d314ccfa7463373f1550e800ad83343719d23c28aeb84b859dbfa4ae5d6dd",
	"default map, stub in the hub cut from the hull":                 "10065289f0c772b19cac8fd0a183356dec6c1699498764a0f18f36a86d7b00d1",
	"default map, stub in the hangar cut from the hull":              "3c5fa3bec7f9a035eb5631104b6ae0b9c0cd755e88f78563de1c39a7a37b2fb3",
	"default map, west hull of the hub open":                         "1ee38ece241f4154cc00a9b0652d146421417be6c3816705cd57f0be7bab490f",
	"default map, north hull of the gallery open":                    "810826bcc2fc6bdbdf608b05da24582c85585cbb60122c5af08f6df38cf8c19e",
	"default map, door from hangar to concourse open":                "1440f6e87671182dfeed92ec46fe7c4c9c461fa7526c8db06302547f922220d8",
	"default map, wall between hub and passage corner open":          "8aa6307237004c2ddcbb4b72a2257430d23b534a6c4297d12199acddfaac073c",
	"default map, wall between corridor and store open":              "ba8a093a69cc0598b91e2113f7e081d7f52f0c0a54e7392da039a6a80aec9bc3",
	"default map, wall between the two corridors open":               "31fb867a6a7fd1034e8b53b7eefe845bc41541206f9a06ccbace0a331c550248",
	"default map, door from hub to corridor open":                    "8c183d358bf4067192ad42c542d83870f9f6ba8d35f59ea04df2c9dc60550a28",
	"default map, door from gallery to hub open":                     "7837a89697b5bec2b02df2d301e447820c4d6fabc98471a080a3d542e056903f",
	"default map, door from store to upper corridor open":            "3eab45563200b7e01d62ae187fe971b6e5f78b855db2491c4f6b8de2b7127525",
	"default map, door from gallery to lab walled up":                "559bb6d2ccee3b68d4578cb0cf4c18f4d29f7803766e105c8b42dca493ae9ec7",
	"default map, wall between mess hall and wardroom open":          "5e1ed922b69240f3d7d4231130cca18ae044f57b1c50c2bec7cdf704ba6c8137",
	"default map, wall between concourse and workshop open":          "804b0a2422506be1e2c1b4de8d9438830677d5bbb589de0fe7807c54c79147be",
	"default map, door from workshop to its air lock open":           "40a16376cb90b691058ac04077f03add67f576c9243efd9b3c7a705e89fea2ad",
	"default map, outer door of the workshop air lock open":          "0b9836741ed9f45dd322a1e899868783d3f5274c192c6fcf0285c483fac56749",
	"default map, door from ward to surgery open":                    "6daa041fc6c5aa22446ec7dc270108436dbe8d2b16fdda7a73d9803dd5c88b8f",
	"default map, hull of the surface sealed":                        "ec285d65f03bc26c982a073a05bf540cddae2af123359c3721106f90091058b3",
	"default map, every door open":                                   "faecaecfe494d8c6c717af9da22c74ce373d857af0905637c7df5f3955f8c694",
	"default map, benches in the hub and against the hangar hull":    "2cde96439b7fca562dfa04e038f0818bf93d7c3621df190a352ebb34cdf49905",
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
