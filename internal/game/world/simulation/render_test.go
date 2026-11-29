package simulation

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// touching returns a track with a frame every hundred milliseconds from zero, each touching
// an obstacle ('o'), another body ('b'), or nothing ('.'), as the letters say in order.
func touching(frames string) Track {
	var track Track
	for i, kind := range frames {
		frame := Frame{TimeMs: int64(i) * 100, Position: math.Vector{X: float32(i)}}
		switch kind {
		case 'o':
			frame.Touching = []string{constants.KindWall}
		case 'b':
			frame.TouchingBodies = []string{"npc-2"}
		}
		track.Frames = append(track.Frames, frame)
	}

	return track
}

func TestContactEpisodes(t *testing.T) {
	at := func(fromMs, toMs int64) ContactEpisode {
		return ContactEpisode{FromMs: fromMs, ToMs: toMs, Center: math.Vector{X: float32(fromMs / 100)}}
	}

	for _, tc := range []struct {
		name     string
		frames   string
		expected []ContactEpisode
	}{
		{"no frames", "", nil},
		{"never touching", "....", nil},
		{"one frame", ".o...", []ContactEpisode{at(100, 100)}},
		{"a run of frames", ".ooo....", []ContactEpisode{at(100, 300)}},
		{"an obstacle and then a body are one episode", ".obb....", []ContactEpisode{at(100, 300)}},
		{"a gap of a quarter of a second does not end an episode", ".o..o....", []ContactEpisode{at(100, 400)}},
		{"a longer gap does", ".o...o....", []ContactEpisode{at(100, 100), at(500, 500)}},
		{"touching from the first frame", "oo....", []ContactEpisode{at(0, 100)}},
		{"still touching at the end", "...oo", []ContactEpisode{at(300, 400)}},
		{"ended just before the run did", "...oo.", []ContactEpisode{at(300, 400)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, touching(tc.frames).ContactEpisodes())
		})
	}
}

// The text of a simulator run is compared before and after a change to npc movement, so
// what a line says of an npc is part of what the simulator is for.
func TestMetricsString(t *testing.T) {
	metrics := Metrics{
		ArrivedAtMs:         4200,
		ContactFrames:       map[string]int{constants.KindWall: 3, constants.KindDoor: 2},
		ContactEpisodes:     2,
		BodyContactFrames:   map[string]int{"npc-2": 7},
		BodyContactEpisodes: 1,
		StuckMs:             250,
		MaxBlockedMs:        1500,
		Reroutes:            2,
		OffMeshFrames:       4,
		MaxOffMeshDist:      1.26,
		DistanceTraveled:    410.4,
		PlannedDistance:     399.6,
	}
	assert.Equal(t,
		"arrived 4200ms | obstacle contact 5 frames in 2 episodes | body contact 7 frames in 1 episodes | stuck 250ms | blocked up to 1500ms, rerouted 2 times | 4 off-mesh frames (max 1.3) | traveled 410, planned 400",
		metrics.String(),
	)

	metrics.ArrivedAtMs = -1
	metrics.RemainingDist = 87.6
	assert.Contains(t, metrics.String(), "never arrived (ended 88 away) | obstacle contact 5 frames")

	// An npc that arrives the moment the run begins has arrived
	metrics.ArrivedAtMs = 0
	assert.Contains(t, metrics.String(), "arrived 0ms | ")
}

func TestMetricsScriptedString(t *testing.T) {
	metrics := Metrics{Stationary: true, ArrivedAtMs: -1, Displacement: 12.4, StuckMs: 0, DistanceTraveled: 3.2}
	assert.Equal(t, "standing | pushed up to 12 off its route | stuck 0ms | traveled 3", metrics.ScriptedString())

	metrics = Metrics{ArrivedAtMs: 2500, Displacement: 0.2, StuckMs: 500, DistanceTraveled: 192}
	assert.Equal(t, "arrived 2500ms | pushed up to 0 off its route | stuck 500ms | traveled 192", metrics.ScriptedString())

	metrics = Metrics{ArrivedAtMs: -1, RemainingDist: 64.2, DistanceTraveled: 100}
	assert.Equal(t, "never arrived (ended 64 away) | pushed up to 0 off its route | stuck 0ms | traveled 100", metrics.ScriptedString())
}

func TestBlockString(t *testing.T) {
	names := map[Block]string{BlockNone: "none", BlockMoving: "moving", BlockIdle: "idle", BlockDeadlock: "deadlock", BlockBusy: "busy"}
	for block, name := range names {
		assert.Equal(t, name, block.String())
	}
}

// renderedScenario is an npc that walks the length of room A past a scripted body standing
// in its way, which it touches or steps around.
func renderedScenario() Scenario {
	return Scenario{
		Name:       "rendered",
		Start:      maps.TileCenter(1, 1),
		Inputs:     []Input{click(0, 1, 5)},
		DurationMs: 6000,
		Others:     []Actor{{Name: "player", Start: maps.TileCenter(1, 3), Scripted: true}},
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
	sim := New(tileMap)
	result := sim.Run(renderedScenario())

	view := View{
		MaxX:         float32(tileMap.Width() * constants.TileSize),
		MaxY:         float32(tileMap.Height() * constants.TileSize),
		Scale:        1,
		GhostEveryMs: 250,
		LabelEveryMs: 1000,
	}
	path := filepath.Join(t.TempDir(), "overview.png")
	require.NoError(t, Render(path, sim, result, view, "rendered", result.Tracks[0].Metrics().String()))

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
	sim := New(maps.NewTestMap())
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
	sim := New(maps.NewTestMap())
	result := sim.Run(Scenario{Name: "still", Start: maps.TileCenter(1, 1), DurationMs: 100})

	path := filepath.Join(t.TempDir(), "missing", "image.png")
	assert.Error(t, Render(path, sim, result, View{MaxX: 100, MaxY: 100, Scale: 1}, "still", ""))
}
