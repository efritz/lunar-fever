package navmesh_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The mesh built for a map must not change silently. The simulator's output is compared
// before and after a change, and which triangle a point falls in, how the triangles are
// numbered, and the order of their vertices all reach that output. A change that makes the
// mesh faster to build, or that tidies how it is built, has to leave every hash here as it
// is. A change that is meant to alter the mesh replaces the hashes it alters, and each of
// those is a map whose simulator output is expected to move.
//
// Setting goldenDirEnv writes the text each hash is taken over, one file per map, so that a
// hash that moved can be diffed against the text from before the change.
const goldenDirEnv = "NAVMESH_GOLDEN_DIR"

// randomGoldenMaps is how many seeded random maps are hashed together under one name.
const randomGoldenMaps = 300

type goldenMap struct {
	name  string
	build func() *maps.TileMap
}

// openRoom returns a builder holding one room of the given number of tiles on each side.
func openRoom(size int) *mapBuilder {
	return newMapBuilder(size+2, size+2).floor(1, 1, size, size)
}

func (b *mapBuilder) fixture(row, col int, bit maps.FixtureBit) *mapBuilder {
	b.m.PlaceFixture(row, col, maps.Fixtures[bit])
	return b
}

func (b *mapBuilder) open(row, col int, edge maps.TileEdge) *mapBuilder {
	b.m.SetEdge(row, col, edge, maps.EdgeOpen)
	return b
}

func testMapWith(edit func(m *maps.TileMap)) func() *maps.TileMap {
	return func() *maps.TileMap {
		m := maps.NewTestMap()
		edit(m)
		return m
	}
}

func goldenMaps() []goldenMap {
	built := func(name string, b func() *mapBuilder) goldenMap {
		return goldenMap{name, func() *maps.TileMap { return b().m }}
	}

	return []goldenMap{
		{"test map", maps.NewTestMap},

		// The maps of the tests in navmesh_test.go
		{"empty", func() *maps.TileMap { return maps.NewTileMap(4, 4) }},
		built("one room", func() *mapBuilder { return newMapBuilder(5, 5).floor(1, 1, 3, 3) }),
		built("wall stub", func() *mapBuilder { return newMapBuilder(6, 6).floor(1, 1, 4, 4).verticalWall(1, 2, 2) }),
		built("vertical door", func() *mapBuilder {
			return newMapBuilder(8, 5).floor(1, 1, 3, 6).verticalWall(1, 3, 3).verticalDoor(2, 3)
		}),
		built("horizontal door", func() *mapBuilder {
			return newMapBuilder(5, 8).floor(1, 1, 6, 3).horizontalWall(3, 1, 3).horizontalDoor(3, 2)
		}),
		built("two rooms without door", func() *mapBuilder {
			return newMapBuilder(8, 5).floor(1, 1, 3, 6).verticalWall(1, 3, 3)
		}),
		built("wide doorway", func() *mapBuilder {
			return newMapBuilder(8, 6).floor(1, 1, 4, 6).verticalWall(1, 4, 3).verticalDoor(2, 3).verticalDoor(3, 3)
		}),
		built("vertical corridor", func() *mapBuilder { return newMapBuilder(3, 7).floor(1, 1, 5, 1) }),
		built("horizontal corridor", func() *mapBuilder { return newMapBuilder(7, 3).floor(1, 1, 1, 5) }),
		built("corridor between rooms", func() *mapBuilder {
			return newMapBuilder(5, 11).
				floor(1, 1, 3, 3).
				floor(4, 2, 6, 2).
				floor(7, 1, 9, 3).
				horizontalWall(3, 1, 3).
				horizontalDoor(3, 2).
				horizontalWall(6, 1, 3).
				horizontalDoor(6, 2)
		}),
		built("fixture", func() *mapBuilder {
			return newMapBuilder(6, 6).floor(1, 1, 4, 4).fixture(2, 2, maps.FixtureBench)
		}),
		built("free-standing wall", func() *mapBuilder {
			return newMapBuilder(7, 7).floor(1, 1, 5, 5).verticalWall(3, 3, 2)
		}),
		built("rooms and a closet", func() *mapBuilder {
			return newMapBuilder(12, 8).
				floor(1, 1, 5, 4).
				floor(1, 5, 5, 9).
				floor(6, 2, 6, 2).
				verticalWall(1, 5, 4).
				verticalDoor(3, 4).
				horizontalWall(5, 1, 4).
				horizontalDoor(5, 2)
		}),

		// Fixtures, whose sides are walls
		built("bench in the middle", func() *mapBuilder { return openRoom(7).fixture(3, 4, maps.FixtureBench) }),
		built("bench in a corner", func() *mapBuilder { return openRoom(7).fixture(1, 1, maps.FixtureBench) }),
		built("bench against the hull", func() *mapBuilder { return openRoom(7).fixture(6, 4, maps.FixtureBench) }),
		built("bench against a wall", func() *mapBuilder {
			return openRoom(7).verticalWall(2, 5, 3).fixture(3, 4, maps.FixtureBench)
		}),
		built("bench one tile from the hull", func() *mapBuilder { return openRoom(7).fixture(3, 2, maps.FixtureBench) }),
		built("two benches end to end", func() *mapBuilder {
			return openRoom(7).fixture(2, 4, maps.FixtureBench).fixture(4, 4, maps.FixtureBench)
		}),
		built("chair and giant thing", func() *mapBuilder {
			return openRoom(8).fixture(2, 2, maps.FixtureChair).fixture(4, 5, maps.FixtureGiantThing)
		}),

		// Walls that touch no other wall
		built("free-standing vertical run", func() *mapBuilder { return openRoom(8).verticalWall(3, 6, 4) }),
		built("free-standing horizontal run", func() *mapBuilder { return openRoom(8).horizontalWall(4, 2, 6) }),
		built("free-standing L", func() *mapBuilder {
			return openRoom(8).verticalWall(2, 4, 4).horizontalWall(4, 5, 7)
		}),
		built("free-standing T", func() *mapBuilder {
			return openRoom(8).horizontalWall(3, 2, 6).verticalWall(4, 6, 4)
		}),
		built("free-standing plus", func() *mapBuilder {
			return openRoom(8).horizontalWall(4, 2, 6).verticalWall(2, 6, 4)
		}),
		built("free-standing parallel runs", func() *mapBuilder {
			return openRoom(8).verticalWall(2, 6, 3).verticalWall(3, 5, 4)
		}),
		built("free-standing runs in a line", func() *mapBuilder {
			return openRoom(9).verticalWall(1, 2, 4).verticalWall(4, 5, 4).verticalWall(8, 9, 4)
		}),
		built("free-standing zigzag", func() *mapBuilder {
			return openRoom(8).
				verticalWall(2, 3, 2).
				horizontalWall(3, 3, 4).
				verticalWall(4, 5, 4).
				horizontalWall(5, 5, 6)
		}),
		built("free-standing door", func() *mapBuilder { return openRoom(7).verticalDoor(4, 3) }),
		built("free-standing run ending at a door", func() *mapBuilder {
			return openRoom(8).verticalWall(2, 4, 4).verticalDoor(5, 4)
		}),
		built("free-standing run with a door in it", func() *mapBuilder {
			return openRoom(8).horizontalWall(4, 2, 6).horizontalDoor(4, 4)
		}),
		built("free-standing run meeting a door side on", func() *mapBuilder {
			return openRoom(8).horizontalWall(4, 2, 6).verticalDoor(5, 3)
		}),

		// Walls that reach the hull or close a loop
		built("stub from each side of the hull", func() *mapBuilder {
			return openRoom(9).
				verticalWall(1, 3, 4).
				verticalWall(7, 9, 5).
				horizontalWall(4, 1, 2).
				horizontalWall(6, 8, 9)
		}),
		built("wall run ending at a door", func() *mapBuilder {
			return openRoom(8).verticalWall(1, 8, 4).verticalDoor(8, 4)
		}),
		built("wall run with doors along it", func() *mapBuilder {
			return openRoom(9).
				verticalWall(1, 9, 4).
				verticalDoor(2, 4).
				verticalDoor(5, 4).
				verticalDoor(6, 4).
				verticalDoor(9, 4)
		}),
		built("pillar of one tile", func() *mapBuilder {
			return openRoom(7).verticalWall(4, 4, 3).verticalWall(4, 4, 4).horizontalWall(3, 4, 4).horizontalWall(4, 4, 4)
		}),
		built("pillar of four tiles", func() *mapBuilder {
			return openRoom(8).verticalWall(4, 5, 3).verticalWall(4, 5, 5).horizontalWall(3, 4, 5).horizontalWall(5, 4, 5)
		}),
		built("pillar with a door", func() *mapBuilder {
			return openRoom(8).
				verticalWall(4, 5, 3).
				verticalWall(4, 5, 5).
				horizontalWall(3, 4, 5).
				horizontalWall(5, 4, 5).
				verticalDoor(4, 5)
		}),
		built("pillar open on one side", func() *mapBuilder {
			return openRoom(7).verticalWall(4, 4, 3).horizontalWall(3, 4, 4).horizontalWall(4, 4, 4)
		}),
		built("two rooms sharing a long wall", func() *mapBuilder {
			return newMapBuilder(14, 9).floor(1, 1, 7, 12).horizontalWall(4, 1, 12)
		}),
		built("two rooms sharing a long wall with a gap", func() *mapBuilder {
			return newMapBuilder(14, 9).floor(1, 1, 7, 12).horizontalWall(4, 1, 12).open(4, 7, maps.SouthEdge)
		}),
		built("four rooms around a crossing", func() *mapBuilder {
			return openRoom(8).
				verticalWall(1, 8, 4).
				horizontalWall(4, 1, 8).
				verticalDoor(2, 4).
				verticalDoor(7, 4).
				horizontalDoor(4, 2)
		}),
		built("hull open to the outside", func() *mapBuilder {
			return openRoom(5).open(0, 3, maps.SouthEdge).open(3, 5, maps.EastEdge)
		}),
		{"wall recorded on one tile only", func() *maps.TileMap {
			m := openRoom(6).m
			m.SetBit(3, 3, maps.InteriorWallEBit)
			m.SetBit(4, 4, maps.InteriorWallNBit)
			return m
		}},

		// The test map with a wall or door taken away, as a breach leaves it
		{"test map, wall between rooms A and B open", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(1, 5, maps.EastEdge, maps.EdgeOpen)
		})},
		{"test map, middle of the wall between rooms A and B open", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(4, 5, maps.EastEdge, maps.EdgeOpen)
		})},
		{"test map, end of the stub in room A open", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(2, 3, maps.SouthEdge, maps.EdgeOpen)
		})},
		{"test map, middle of the stub in room A open", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(2, 2, maps.SouthEdge, maps.EdgeOpen)
		})},
		{"test map, stub in room C cut from the hull", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(9, 6, maps.EastEdge, maps.EdgeOpen)
		})},
		{"test map, north hull of room A open", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(0, 2, maps.SouthEdge, maps.EdgeOpen)
		})},
		{"test map, east hull of room B open", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(3, 10, maps.EastEdge, maps.EdgeOpen)
		})},
		{"test map, wall between corridor and room C open", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(8, 3, maps.SouthEdge, maps.EdgeOpen)
		})},
		{"test map, door between rooms A and B open", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(3, 5, maps.EastEdge, maps.EdgeOpen)
		})},
		{"test map, door into the corridor open", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(5, 8, maps.SouthEdge, maps.EdgeOpen)
		})},
		{"test map, door between rooms A and B walled up", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(3, 5, maps.EastEdge, maps.EdgeWall)
		})},
		{"test map, closet open", testMapWith(func(m *maps.TileMap) {
			m.SetEdge(11, 1, maps.EastEdge, maps.EdgeOpen)
		})},
	}
}

// goldenHashes holds the sha256 of dumpBase for each of goldenMaps, and of the dumps of the
// random maps one after another.
var goldenHashes = map[string]string{
	"test map":                                  "72ced415098d991ee515f0a03a07a87b61735cfebcca38d83a25d2de23ffdcbe",
	"empty":                                     "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
	"one room":                                  "a3b76186cf07ecad2dae2470f30dc201ac6fb61f49a7f5fcc6ff8fdfebe6b50c",
	"wall stub":                                 "a38241971feff11983b7efc1134846d7bcfe98084bd8fc8b548cdf0ebf4c80d4",
	"vertical door":                             "495c64f7f9ec2447e79f9e28ef79894201ed4a8153989677712aa59811417e0c",
	"horizontal door":                           "9c477fed3383f214629be998a7f6f0e1686afdb3aa98e97b560422f26e30f916",
	"two rooms without door":                    "c42cefdfbd6f50db665b00bd1fb71f183a28874766fbda3102729cf26f3fb124",
	"wide doorway":                              "261302702c580165bf3ff240680c9eb47a6e2642e01e79638c8480c3a8f36c9a",
	"vertical corridor":                         "8db1fb1ed60e5e0058a0c442ec22abacf2dc70660da04f75355821716c0b5c6a",
	"horizontal corridor":                       "bf27bdcf52b9b45c6798c4c0c58aff4f74bcbf131db806321dd49227d48cfa14",
	"corridor between rooms":                    "e73ae24f38fbdb6462c3047783ab1ad0b4cecc96a2de39878a4730ce49ce6a27",
	"fixture":                                   "43cfcb664229491ff6dc3c7a7d25307aeedefb9c409809eda288fe0ccf0d1e13",
	"free-standing wall":                        "8ebc20a5f2080d5bb7d45cf2793221a5440c879f1f51e747f3d21eb07a8e75de",
	"rooms and a closet":                        "bdbec86775e0c5dab7ed76da5fe45fac71147a0a291af720e5af8eef455ab683",
	"bench in the middle":                       "544fb4b760d7030396f3d0d4e8b60a805d34ce7203270eb2b792d941d988573d",
	"bench in a corner":                         "9f967f5e3bf8e1e8ce532f2e17005e1f8644965a217f1862eabe4e0b1ba9cb6d",
	"bench against the hull":                    "6e9217039347b4aeed629b8b62fb554a6e93b38e2fad5e1cdb1d11b57f37997c",
	"bench against a wall":                      "231079872d9ab69267dfd3c4bfad494cdb1e2663de30c2f63002505dd1ec05de",
	"bench one tile from the hull":              "9567f925865663d46d169c518b6690c449ae425938251b78301b542c12bc60a4",
	"two benches end to end":                    "8755e5f55f14eb7d7d504fd5742a13038879f3fd1f7b5aa85411ab50556659aa",
	"chair and giant thing":                     "b55dd3ce1a60e533517d13150e37f52c30ded8bd9ab10263868a08ead6e290d6",
	"free-standing vertical run":                "84b39b8d4a2da429f40b633d0ada0f59614c1909c1b39dc7482e23ffaf71d23c",
	"free-standing horizontal run":              "1f92abec7d119f2473d725e4c513c4b4e5345a6848620cad2fb9b0ae7c68bb20",
	"free-standing L":                           "0cb1114057114f085fc6314727cf2ada4a3b50e2c1409b3e353f3064d6f8397c",
	"free-standing T":                           "6595394a01638605216d8c70abed3e16d27dce3afee893844268211becf294e6",
	"free-standing plus":                        "a75cd303e1e7b36e14aa3a93f9c4d2162014b08c50a102dc792c85649f2983ff",
	"free-standing parallel runs":               "d096f1704a828625c29711b1aa890caa57bf97800d9230801fc0b0b9039e108f",
	"free-standing runs in a line":              "d43a390d07b3b190ae97e1dfb4a574e2092caa65983d1db225c03d67d726fee3",
	"free-standing zigzag":                      "a572a0c1d8bbf1e3ca0c0a18e269ff99adb237938b7505263ddf4771e1310689",
	"free-standing door":                        "cfe18be99ebb9237dd130d366409f8addb37cb51e5170814926107ce0ab6ebb1",
	"free-standing run ending at a door":        "19bb4d7c9987fed4898493dd0d71c1e9fb0af8348aa92881e0003b7c69b79e0b",
	"free-standing run with a door in it":       "200bdc2d9e0915fd20e02dd772a41b6bbe5e7b7bcb4505ba8546d243fc0ee43c",
	"free-standing run meeting a door side on":  "03d9cbbf9ecd07dcc15fa2616bc5e57c1455700c9c411d11a0861b7eb98b1e07",
	"stub from each side of the hull":           "04041f47c7d72b58cf1c9c7c12b9eda3709cca55919c91007b3e5d3fbcb4a62c",
	"wall run ending at a door":                 "eb17e9e5cfaeb2116b218b4924815cf075d1c9a70cf987aa9210ebe866beafa4",
	"wall run with doors along it":              "9b86bb6aff57cfef54731a052c2fb5a7ac0c5de83392be76b20bd7b3b750df6f",
	"pillar of one tile":                        "a7149e5163c547b5e0bde1464d0729637879cc95467ffa0c850e8f9b61ad8bc7",
	"pillar of four tiles":                      "5d45d3ae330400e49992c6589881520f1c49180bcd678fe39c3d848d93fad0db",
	"pillar with a door":                        "8bd371637e56c5232e97ecf5207ff937b5f0a16ebbe7f326af5f540ecc3b3c27",
	"pillar open on one side":                   "a8bb1a411733c39c8dbfd3c5379db4ca148bb508ee89c14d08e200a698b35c2a",
	"two rooms sharing a long wall":             "819ea8b13002bf86e036d4af92faee20d92ec729447ff15bcf6be0de03ddaf5c",
	"two rooms sharing a long wall with a gap":  "63a69def93d6461e748e15c43d5b49216fbe1c965272bcb6e3746c709275bd1e",
	"four rooms around a crossing":              "8983822e91ee0c4dd5878f9ec12f5f14834218f6f70cb824a51310c0c9b3e3b2",
	"hull open to the outside":                  "42d169cc1bc39c5ba34f5fe49fb4b1cfeaff98d9871e116b5ed850be347cd4f5",
	"wall recorded on one tile only":            "7a90eb17a94ff1d6379d5918875c7f9a5177de816abfce1837559ba666c24698",
	"test map, wall between rooms A and B open": "f080004d4c94114867db6be6adc37e433a3fc1620fb473763951742574bbaca6",
	"test map, middle of the wall between rooms A and B open": "fc5ec30647eec26f57d67fb7e32a46fc01c552ccf4d840357fc943f0e1303576",
	"test map, end of the stub in room A open":                "7637c0a4698f7a7ba0261af3371c7e4e399dc0c1830dc5b0d0ee0cb2b1a70414",
	"test map, middle of the stub in room A open":             "eb0f813b0cb04bb3da8a4d76367224815eaa32dabac3f05a5b35f08241eac03b",
	"test map, stub in room C cut from the hull":              "c4a9da5f58101f473bce86f4a7a7c76120cf4dea23532b69f21623333fa319db",
	"test map, north hull of room A open":                     "aabc54cb5a6dc7d2a5609d1d0b2043134ca44d84c5fce6781ca9ef9c11a9239f",
	"test map, east hull of room B open":                      "6325f371e70bcbf500bad771def19ac2af77a56766f41636fb4101ca264daca2",
	"test map, wall between corridor and room C open":         "72ced415098d991ee515f0a03a07a87b61735cfebcca38d83a25d2de23ffdcbe",
	"test map, door between rooms A and B open":               "a2f3275fe949d40a1b53be3a02ede1740f4e54f15a1698f05085219188d39a65",
	"test map, door into the corridor open":                   "0286504d68d3250e5724b59512b8ffde7c6cc339bf7fe4633b4b16af2edc730b",
	"test map, door between rooms A and B walled up":          "0259b7e95938b969ee83ec85c34cf7752d76726f35d3b92c7637f84401a95a10",
	"test map, closet open":                                   "9efb24728d44d54cc85f3ca7d265d5d47f3ae845fc5d55ea387da053bbc78afe",
	"random maps":                                             "adb931351abd9023799e8e2df4b0c5efd695d23aefd8affd3cde9cca617c80f0",
}

func TestConstructGolden(t *testing.T) {
	dir := os.Getenv(goldenDirEnv)

	check := func(t *testing.T, name, dump string) {
		t.Helper()

		if dir != "" {
			require.NoError(t, os.MkdirAll(dir, 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(dir, goldenFileName(name)), []byte(dump), 0o644))
		}

		assert.Equal(t, goldenHashes[name], goldenHash(dump), "the mesh of %q changed (set %s to see it)", name, goldenDirEnv)
	}

	for _, goldenMap := range goldenMaps() {
		t.Run(goldenMap.name, func(t *testing.T) {
			check(t, goldenMap.name, dumpBase(navmesh.Construct(goldenMap.build())))
		})
	}

	t.Run("random maps", func(t *testing.T) {
		var dumps strings.Builder
		for seed := range int64(randomGoldenMaps) {
			fmt.Fprintf(&dumps, "seed %d\n%s", seed, dumpRandomMap(seed))
		}

		check(t, "random maps", dumps.String())
	})
}

// TestConstructGoldenLocalMap writes the dump of the map the editor saved, which is not in
// the repository and so has no hash to hold it to.
func TestConstructGoldenLocalMap(t *testing.T) {
	dir := os.Getenv(goldenDirEnv)
	if dir == "" {
		t.Skipf("%s is not set", goldenDirEnv)
	}

	f, err := os.Open(filepath.Join("..", "..", "..", "..", "map.dat"))
	if err != nil {
		t.Skipf("no local map: %s", err)
	}
	defer f.Close()

	tileMap, err := maps.ReadTileMap(f)
	require.NoError(t, err)

	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, goldenFileName("local map")), []byte(dumpBase(navmesh.Construct(tileMap))), 0o644))
}

func goldenFileName(name string) string {
	return strings.NewReplacer(" ", "-", ",", "").Replace(name) + ".txt"
}

func goldenHash(dump string) string {
	sum := sha256.Sum256([]byte(dump))
	return hex.EncodeToString(sum[:])
}

// dumpBase writes out everything a base holds, in the order it holds it, with every
// coordinate printed exactly. Two bases with the same dump are the same mesh.
func dumpBase(base *navmesh.Base) string {
	number := func(f float32) string { return strconv.FormatFloat(float64(f), 'g', -1, 32) }
	point := func(v math.Vector) string { return "(" + number(v.X) + "," + number(v.Y) + ")" }
	edge := func(e navmesh.Edge) string { return point(e.From) + "-" + point(e.To) }
	bound := func(b navmesh.Bound) string {
		parts := []string{strconv.Itoa(b.ID) + ":"}
		for _, v := range b.Vertices {
			parts = append(parts, point(v))
		}
		return strings.Join(parts, " ")
	}

	var dump strings.Builder
	for i, room := range base.Rooms {
		fmt.Fprintf(&dump, "room %d\n", i)
		for _, b := range room.Bounds {
			fmt.Fprintf(&dump, "  bound %s\n", bound(b))
		}
	}
	for i, node := range base.NavigationGraph.Nodes {
		fmt.Fprintf(&dump, "node %d door=%t center=%s bound %s\n", i, node.Door, point(node.Center), bound(node.Bound))
	}
	for _, e := range base.NavigationGraph.Edges {
		fmt.Fprintf(&dump, "edge %d %d crossing %s\n", e.From, e.To, edge(e.Crossing))
	}
	for _, obstacle := range base.NavigationGraph.Obstacles {
		fmt.Fprintf(&dump, "obstacle %s\n", edge(obstacle))
	}

	return dump.String()
}

// dumpRandomMap returns the dump of the mesh of a random map. A random map can be one that
// no mesh can be built for, and then the dump is what building it panicked with.
func dumpRandomMap(seed int64) (dump string) {
	defer func() {
		if r := recover(); r != nil {
			dump = fmt.Sprintf("panic: %v\n", r)
		}
	}()

	return dumpBase(navmesh.Construct(randomMap(seed)))
}

// randomMap returns a map of a few overlapping rooms with walls, doors, and fixtures put
// down and taken away wherever the seed says, including where an editor would not allow.
func randomMap(seed int64) *maps.TileMap {
	random := rand.New(rand.NewSource(seed))

	width, height := 6+random.Intn(8), 6+random.Intn(8)
	m := maps.NewTileMap(width, height)

	between := func(lo, hi int) int { return lo + random.Intn(hi-lo+1) }
	edge := func() maps.TileEdge { return []maps.TileEdge{maps.SouthEdge, maps.EastEdge}[random.Intn(2)] }

	for range between(1, 4) {
		row1, col1 := between(1, height-2), between(1, width-2)
		row2, col2 := min(row1+between(0, 6), height-2), min(col1+between(0, 6), width-2)

		for row := row1; row <= row2; row++ {
			for col := col1; col <= col2; col++ {
				m.AddFloor(row, col)
			}
		}
	}

	// Runs of walls, mostly between two floor tiles
	for range between(0, 8) {
		row, col, e, length := between(1, height-2), between(1, width-2), edge(), between(1, 5)
		anywhere := random.Intn(8) == 0

		for range length {
			if anywhere || m.EdgeIs(row, col, e, maps.EdgeOpen) {
				m.SetEdge(row, col, e, maps.EdgeWall)
			}

			// A wall on a south edge runs along the row, and one on an east edge down the column
			if e == maps.SouthEdge {
				col++
			} else {
				row++
			}
		}
	}

	// Doors, one or two tiles wide, mostly in place of a wall
	for range between(0, 4) {
		row, col, e := between(1, height-2), between(1, width-2), edge()
		anywhere := random.Intn(4) == 0

		for range between(1, 2) {
			if (anywhere && m.EdgeIs(row, col, e, maps.EdgeOpen)) || m.EdgeIs(row, col, e, maps.EdgeWall) {
				m.SetEdge(row, col, e, maps.EdgeDoor)
			}

			if e == maps.SouthEdge {
				col++
			} else {
				row++
			}
		}
	}

	for range between(0, 2) {
		row, col := between(1, height-2), between(1, width-2)
		fixture := maps.Fixtures[between(1, len(maps.Fixtures)-1)]

		fits := true
		for r := row; r < row+fixture.TileHeight; r++ {
			for c := col; c < col+fixture.TileWidth; c++ {
				_, taken := m.GetFixture(r, c)
				fits = fits && m.GetBit(r, c, maps.FloorBit) && !taken
			}
		}
		if fits {
			m.PlaceFixture(row, col, fixture)
		}
	}

	// Breaches, of whatever is on the edge
	for range between(0, 3) {
		m.SetEdge(between(0, height-2), between(0, width-2), edge(), maps.EdgeOpen)
	}

	return m
}
