// Package navmeshtest holds the mesh built for a map to a hash, for the tests of the
// packages that have maps whose mesh must not change silently.
package navmeshtest

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// GoldenDirEnv names the environment variable that, when set, is the directory the text
// behind each hash is written to, one file per name, so that a hash that moved can be
// diffed against the text from before the change.
const GoldenDirEnv = "NAVMESH_GOLDEN_DIR"

// Dump writes out everything a base holds, in the order it holds it, with every coordinate
// printed exactly. Two bases with the same dump are the same mesh.
func Dump(base *navmesh.Base) string {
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

// AssertGolden fails the test when the sha256 of a dump is not the hash it is held to. It
// writes the dump first when GoldenDirEnv is set.
func AssertGolden(t *testing.T, name, dump, expectedHash string) {
	t.Helper()

	WriteGolden(t, name, dump)

	sum := sha256.Sum256([]byte(dump))
	assert.Equal(t, expectedHash, hex.EncodeToString(sum[:]), "the mesh of %q changed (set %s to see it)", name, GoldenDirEnv)
}

// WriteGolden writes a dump to the file of its name in the directory GoldenDirEnv names,
// and does nothing when it names none.
func WriteGolden(t *testing.T, name, dump string) {
	t.Helper()

	dir := os.Getenv(GoldenDirEnv)
	if dir == "" {
		return
	}

	fileName := strings.NewReplacer(" ", "-", ",", "").Replace(name) + ".txt"
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, fileName), []byte(dump), 0o644))
}

// AssertRebuilds fails the test unless a base built again after one edge of a map changed
// is the base built from the whole map as it then is, for every edge of the map with a wall
// or a door on it: with the edge opened, with what stood on it put back, and with the edge
// opened after another already has been. It is run over a copy of the map.
//
// It builds the whole map once for each wall or door, so its cost grows with the square of
// the map: seconds for a few dozen walls, minutes for a thousand. For a large map use
// AssertRebuildsEvery.
func AssertRebuilds(t *testing.T, tileMap *maps.TileMap) {
	t.Helper()

	AssertRebuildsEvery(t, tileMap, 1)
}

// AssertRebuildsEvery is AssertRebuilds for every nth wall or door of the map, in the order
// that AssertRebuilds goes through them, with the first of them always one. A map of a
// thousand walls costs a build of the whole map for each, so a large map is held to a part of
// them that does not move when the map does not.
func AssertRebuildsEvery(t *testing.T, tileMap *maps.TileMap, n int) {
	t.Helper()

	type barrier struct {
		edge  maps.EdgeRef
		stood maps.EdgeKind
	}

	var barriers []barrier
	seen := 0
	for row := -1; row <= tileMap.Height(); row++ {
		for col := -1; col <= tileMap.Width(); col++ {
			for _, edge := range []maps.TileEdge{maps.SouthEdge, maps.EastEdge} {
				if !tileMap.HasBarrier(row, col, edge.Side()) {
					continue
				}
				if seen++; (seen-1)%n != 0 {
					continue
				}

				stood := maps.EdgeWall
				if tileMap.EdgeIs(row, col, edge, maps.EdgeDoor) {
					stood = maps.EdgeDoor
				}
				barriers = append(barriers, barrier{maps.EdgeRef{Row: row, Col: col, Edge: edge}, stood})
			}
		}
	}
	if len(barriers) == 0 {
		t.Skip("the map has nothing to breach")
	}

	// same compares what two bases hold, which says where they differ in a line and not
	// in the whole of both
	same := func(want, got *navmesh.Base, what string, edge maps.EdgeRef) {
		t.Helper()
		if !reflect.DeepEqual(want, got) {
			require.Equal(t, Dump(want), Dump(got), "%s on %+v", what, edge)
			t.Fatalf("%s on %+v: the bases hold the same and are not equal", what, edge)
		}
	}

	// A map that no mesh can be built for is one that building panics for, whichever way
	// it is built, and nothing is asked of it
	build := func(build func() *navmesh.Base) (base *navmesh.Base) {
		defer func() {
			if recover() != nil {
				base = nil
			}
		}()

		return build()
	}

	whole := tileMap.Clone()
	base := build(func() *navmesh.Base { return navmesh.Construct(whole) })
	if base == nil {
		t.Skip("no mesh can be built for the map")
	}

	for _, b := range barriers {
		m := whole.Clone()

		m.SetEdge(b.edge.Row, b.edge.Col, b.edge.Edge, maps.EdgeOpen)
		want := build(func() *navmesh.Base { return navmesh.Construct(m) })
		if want == nil {
			continue
		}
		opened := base.Rebuild(m, b.edge)
		same(want, opened, "opened", b.edge)

		m.SetEdge(b.edge.Row, b.edge.Col, b.edge.Edge, b.stood)
		same(navmesh.Construct(m), opened.Rebuild(m, b.edge), "closed again", b.edge)
	}
	same(navmesh.Construct(whole), base, "the base that was built from", maps.EdgeRef{})

	// One edge after another of the same map, so that each is opened beside those that
	// already are, until every one is
	m := whole.Clone()
	rebuilt := base
	for _, b := range barriers {
		m.SetEdge(b.edge.Row, b.edge.Col, b.edge.Edge, maps.EdgeOpen)

		want := build(func() *navmesh.Base { return navmesh.Construct(m) })
		if want == nil {
			return
		}

		rebuilt = rebuilt.Rebuild(m, b.edge)
		same(want, rebuilt, "opened after others", b.edge)
	}
}
