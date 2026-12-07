package report

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world/simulation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// renderedScenario is an npc that walks the length of room A past a scripted body standing
// in its way, which it touches or steps around.
func renderedScenario() simulation.Scenario {
	return simulation.Scenario{
		Name:       "rendered",
		Start:      maps.TileCenter(1, 1),
		Inputs:     []simulation.Input{click(0, 1, 5)},
		DurationMs: 6000,
		Others:     []simulation.Actor{{Name: "player", Start: maps.TileCenter(1, 3), Scripted: true}},
	}
}

func readImage(t *testing.T, path string) image.Image {
	t.Helper()

	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close()

	img, err := png.Decode(f)
	require.NoError(t, err)
	return img
}

// countPixels returns how many pixels of an image are of each color.
func countPixels(img image.Image) map[color.RGBA]int {
	counts := map[color.RGBA]int{}
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			counts[color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}]++
		}
	}

	return counts
}

func TestRenderDrawsTheRun(t *testing.T) {
	tileMap := maps.NewTestMap()
	sim := simulation.OnMap(tileMap)
	result := sim.Run(renderedScenario())

	view := View{
		MaxX:         float32(tileMap.Width() * constants.TileSize),
		MaxY:         float32(tileMap.Height() * constants.TileSize),
		Scale:        1,
		GhostEveryMs: 250,
		LabelEveryMs: 1000,
	}
	path := filepath.Join(t.TempDir(), "overview.png")
	require.NoError(t, Render(path, sim, result, view, "rendered", Metrics(result.Tracks[0].Metrics())))

	img := readImage(t, path)
	assert.Equal(t, tileMap.Width()*constants.TileSize, img.Bounds().Dx())
	assert.Equal(t, tileMap.Height()*constants.TileSize+headerHeight, img.Bounds().Dy(), "the map with the header above it")

	counts := countPixels(img)
	for name, col := range map[string]color.RGBA{
		"the background":            simColorBackground,
		"the navigation mesh":       simColorMesh,
		"a doorway of the mesh":     simColorDoorNode,
		"the walls":                 simColorWall,
		"the doors":                 simColorDoor,
		"the planned path":          simColorPlan,
		"the npc's trail":           simColorsTrail[0],
		"the scripted body's ghost": simColorsGhost[1],
		"where each body started":   simColorStart,
		"where the npc was sent":    simColorTarget,
		"the title and the metrics": simColorText,
	} {
		assert.NotZero(t, counts[col], "%s is drawn", name)
	}
	assert.Greater(t, counts[simColorBackground], img.Bounds().Dx()*img.Bounds().Dy()/2, "most of the image is empty")
	assert.Greater(t, counts[simColorsTrail[0]], 4*constants.TileSize, "the trail is as long as the walk")
}

// A closeup shows a part of the map over a part of the run, at a larger scale.
func TestRenderCloseup(t *testing.T) {
	sim := simulation.OnMap(maps.NewTestMap())
	result := sim.Run(renderedScenario())
	dir := t.TempDir()

	center := maps.TileCenter(1, 3)
	view := View{MinX: center.X - 110, MinY: center.Y - 110, MaxX: center.X + 110, MaxY: center.Y + 110, Scale: 4, GhostEveryMs: 100}

	whole := filepath.Join(dir, "whole.png")
	require.NoError(t, Render(whole, sim, result, view, "closeup", "all of the run"))
	img := readImage(t, whole)
	assert.Equal(t, image.Rect(0, 0, 880, 880+headerHeight), img.Bounds())
	trail := countPixels(img)[simColorsTrail[0]]
	require.NotZero(t, trail)

	// Before the npc has set off there is no trail to draw, and nothing is lettered
	view.FromMs, view.ToMs = 5900, 6000
	late := filepath.Join(dir, "late.png")
	require.NoError(t, Render(late, sim, result, view, "closeup", "the end of the run"))
	assert.Less(t, countPixels(readImage(t, late))[simColorsTrail[0]], trail/4, "only the frames of the view are drawn")
}

func TestRenderFailsWhereItCannotWrite(t *testing.T) {
	sim := simulation.OnMap(maps.NewTestMap())
	result := sim.Run(simulation.Scenario{Name: "still", Start: maps.TileCenter(1, 1), DurationMs: 100})

	path := filepath.Join(t.TempDir(), "missing", "image.png")
	assert.Error(t, Render(path, sim, result, View{MaxX: 100, MaxY: 100, Scale: 1}, "still", ""))
}

func TestRenderDrawsABreach(t *testing.T) {
	tileMap := maps.NewTestMap()
	sim := simulation.OnMap(tileMap)
	view := View{
		MaxX:         float32(tileMap.Width() * constants.TileSize),
		MaxY:         float32(tileMap.Height() * constants.TileSize),
		Scale:        1,
		GhostEveryMs: 250,
	}
	dir := t.TempDir()

	render := func(name string, scenario simulation.Scenario) map[[4]uint8]int {
		path := filepath.Join(dir, name+".png")
		require.NoError(t, Render(path, sim, sim.Run(scenario), view, name, ""))

		counts := map[[4]uint8]int{}
		for col, count := range countPixels(readImage(t, path)) {
			counts[[4]uint8{col.R, col.G, col.B, col.A}] = count
		}
		return counts
	}
	key := func(r, g, b, a uint8) [4]uint8 { return [4]uint8{r, g, b, a} }
	breach := key(simColorBreach.R, simColorBreach.G, simColorBreach.B, simColorBreach.A)
	wall := key(simColorWall.R, simColorWall.G, simColorWall.B, simColorWall.A)
	door := key(simColorDoorNode.R, simColorDoorNode.G, simColorDoorNode.B, simColorDoorNode.A)

	scenario := breachScenario(t, "breach-door-walking")
	breached := render("breached", scenario)
	scenario.Breaches = nil
	whole := render("whole", scenario)

	assert.Zero(t, whole[breach], "a run without a breach is drawn as it always was")
	assert.Greater(t, breached[breach], constants.TileSize, "the edge that went is marked along its length")
	assert.Less(t, breached[wall], whole[wall], "the door's own walls are gone")
	assert.Less(t, breached[door], whole[door], "the mesh is the one without that doorway")
}
