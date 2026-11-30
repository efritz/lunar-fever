package level

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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

// The mesh built for the default map must not change silently, for the reason given beside
// the same test of the navmesh package's own maps (maps/navmesh/golden_test.go): the
// simulator's output is compared before and after a change, and the mesh reaches all of it.
// The default map is held here because it belongs to the world, which the navmesh package
// may not import. Setting NAVMESH_GOLDEN_DIR writes the text each hash is taken over.
var defaultMapGoldenHashes = map[string]string{
	"default map": "2d7f14a8e7c5f3035835474d378189590556f7f61ddee43a6580c4f93a8b9674",
	"default map, wall between gallery and hub open":                 "aa09aef4f865758ba229212abec9f619fd21263a5a495ebd238d68f201962f86",
	"default map, wall between gallery and lab open beside the door": "53c84dc2ee09bc14a570a7262ee65ba38a943cc2d476788b065a4d5a590acb9f",
	"default map, end of the stub in the hub open":                   "6c40576d84151c09db856fd3c6219f6118ca79a6859906a49e34938f6e637170",
	"default map, middle of the stub in the hub open":                "e08900a1da5c60ae0b37e5a928db0ed8274f882d39d5e5f1926fbdce18747390",
	"default map, stub in the hub cut from the hull":                 "5a158eea264bdcd20212565863570edcfc3b4527aa064e34bc35537e80257a96",
	"default map, stub in the hangar cut from the hull":              "2ae371ce908e22f9e038d02f42776db8e695c58925104a29908a4050b5676c4e",
	"default map, west hull of the hub open":                         "76a77f6331a7f2764d3f9f2e56831c06cb65d03fdc681d736d3d7697f827a628",
	"default map, north hull of the gallery open":                    "0f65b1192f6240080fde983fb73eba313a2ff00d2af30be84f1bbccdb6a681f9",
	"default map, south hull of the hangar open":                     "c1ea076190cd6da737ddf6ca364dfc32463f9b4ef331beb3bafb839c47f03abb",
	"default map, wall between hub and passage corner open":          "669f9424b4bd102ce655bce96eac022a679469704a47280223db45ba135128a8",
	"default map, wall between corridor and store open":              "a0dd51212cc1033bd11e7d238b970b8ed1d1f8667380581a94f1fb9ca3058c4f",
	"default map, wall between the two corridors open":               "ccd498cd061ec8a4aef37a30940accec331a7da85b48dff87cdb10c25beeb105",
	"default map, door from hub to corridor open":                    "ab51a8a594ee631352d4fd97543a458c330496fecc3284003843f4ac90377b17",
	"default map, door from gallery to hub open":                     "0c5957834bb4ca21492b34e5e65efdb79846e0ffbaf02ce7c11739f4bb665d4b",
	"default map, door from store to upper corridor open":            "4e170d68d0f8525d6985406798e2ac6c1d6e156d6572bfe21d93cb6925d5eef4",
	"default map, door from gallery to lab walled up":                "872c9bb4ba67ea259e6e3be186acd1b50ded91cc15ecfd2d1f948e5571c67e62",
	"default map, every door open":                                   "3d25129f62ac0636404e1e56c2f69e4281b99fe9e708a982e19f635d26648654",
	"default map, benches in the hub and against the hangar hull":    "e096b650332371c2d426a9807915b0ec03ee46cfe992db405c289ba6b487d44d",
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

	dir := os.Getenv("NAVMESH_GOLDEN_DIR")

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dump := dumpMeshBase(navmesh.Construct(testCase.build()))

			if dir != "" {
				name := strings.NewReplacer(" ", "-", ",", "").Replace(testCase.name) + ".txt"
				require.NoError(t, os.MkdirAll(dir, 0o755))
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(dump), 0o644))
			}

			sum := sha256.Sum256([]byte(dump))
			assert.Equal(t, defaultMapGoldenHashes[testCase.name], hex.EncodeToString(sum[:]), "the mesh of %q changed (set NAVMESH_GOLDEN_DIR to see it)", testCase.name)
		})
	}
}

// dumpMeshBase writes out everything a base holds, in the order it holds it, with every
// coordinate printed exactly. Two bases with the same dump are the same mesh.
func dumpMeshBase(base *navmesh.Base) string {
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
