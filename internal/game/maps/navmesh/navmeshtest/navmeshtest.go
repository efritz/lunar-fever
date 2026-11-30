// Package navmeshtest holds the mesh built for a map to a hash, for the tests of the
// packages that have maps whose mesh must not change silently.
package navmeshtest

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
