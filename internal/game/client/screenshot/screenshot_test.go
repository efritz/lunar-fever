package screenshot

import (
	"image"
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAStepIsATimeAVerbAndWhatTheVerbTakes(t *testing.T) {
	for _, tc := range []struct {
		line     string
		expected []Action
	}{
		{"500 shot /tmp/a.png", []Action{{AtMs: 500, Kind: KindShot, Path: "/tmp/a.png"}}},
		{"  0   SHOT   a b.png  ", []Action{{AtMs: 0, Kind: KindShot, Path: "a b.png"}}},
		{"100 press tab", []Action{{AtMs: 100, Kind: KindPress, Key: glfw.KeyTab}}},
		{"100 release Tab", []Action{{AtMs: 100, Kind: KindRelease, Key: glfw.KeyTab}}},
		{"100 type Hello there, you.", []Action{{AtMs: 100, Kind: KindType, Text: "Hello there, you."}}},
		{"100 type  two  spaces", []Action{{AtMs: 100, Kind: KindType, Text: "two  spaces"}}},
		{"7 mouse 600,300", []Action{{AtMs: 7, Kind: KindMouse, Point: math.Vector{X: 600, Y: 300}}}},
		{"7 mouse 600.5, 300", []Action{{AtMs: 7, Kind: KindMouse, Point: math.Vector{X: 600.5, Y: 300}}}},
		{"7 breach 10,20", []Action{{AtMs: 7, Kind: KindBreach, Point: math.Vector{X: 10, Y: 20}}}},
		{"7 debug none", []Action{{AtMs: 7, Kind: KindDebug}}},
		{"7 debug pressure", []Action{{AtMs: 7, Kind: KindDebug, Displays: client.DebugPressure}}},
		{"7 debug pressure,rooms", []Action{{AtMs: 7, Kind: KindDebug, Displays: client.DebugPressure | client.DebugRooms}}},
		{"7 debug decompression", []Action{{AtMs: 7, Kind: KindDebug, Displays: client.DebugRooms | client.DebugPressure | client.DebugBreach}}},
	} {
		t.Run(tc.line, func(t *testing.T) {
			actions, err := Parse(tc.line)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actions)
		})
	}
}

func TestSomeVerbsAreMoreThanOneAction(t *testing.T) {
	key, err := Parse("200 key escape")
	require.NoError(t, err)
	assert.Equal(t, []Action{
		{AtMs: 200, Kind: KindPress, Key: glfw.KeyEscape},
		{AtMs: 200 + holdMs, Kind: KindRelease, Key: glfw.KeyEscape},
	}, key, "a key is let go after the hold")

	held, err := Parse("200 key w 1000")
	require.NoError(t, err)
	assert.Equal(t, int64(1200), held[1].AtMs, "or after the one it is given")

	click, err := Parse("300 click 10,20 50")
	require.NoError(t, err)
	assert.Equal(t, []Action{
		{AtMs: 300, Kind: KindMouse, Point: math.Vector{X: 10, Y: 20}},
		{AtMs: 300, Kind: KindButton, Button: glfw.MouseButtonLeft},
		{AtMs: 350, Kind: KindButton, Button: glfw.MouseButtonLeft, Release: true},
	}, click, "a click moves the mouse, and presses and lets go of the button")
}

func TestAStepThatIsWrongSaysWhatWouldBeRight(t *testing.T) {
	for _, tc := range []struct{ line, says string }{
		{"", "not a time and a verb"},
		{"500", "not a time and a verb"},
		{"soon shot a.png", "time in milliseconds"},
		{"-5 shot a.png", "time in milliseconds"},
		{"500 dance", "not something a script does"},
		{"500 shot", "path"},
		{"500 key", "name of a key"},
		{"500 key banana", "no key is called"},
		{"500 key a b c", "name of a key"},
		{"500 key a slow", "hold in milliseconds"},
		{"500 type", "text to type"},
		{"500 type café", "printable ASCII"},
		{"500 mouse 5", "not a point"},
		{"500 mouse a,b", "not a point"},
		{"500 click 5,5 slow", "hold in milliseconds"},
		{"500 debug", "names of displays"},
		{"500 debug sparkles", "no display is called"},
	} {
		t.Run(tc.line, func(t *testing.T) {
			_, err := Parse(tc.line)
			if assert.Error(t, err) {
				assert.Contains(t, err.Error(), tc.says)
			}
		})
	}

	_, err := Parse("500 dance")
	assert.Contains(t, err.Error(), "shot key press release type mouse click breach debug", "and a verb that is not one lists those that are")
}

func TestKeysAreCalledByNameWhateverTheCase(t *testing.T) {
	for name, expected := range map[string]glfw.Key{
		"escape": glfw.KeyEscape, "ESC": glfw.KeyEscape, "Enter": glfw.KeyEnter, "tab": glfw.KeyTab,
		"a": glfw.KeyA, "Z": glfw.KeyZ, "0": glfw.Key0, "9": glfw.Key9,
		"up": glfw.KeyUp, "cmd": glfw.KeyLeftSuper, "space": glfw.KeySpace,
	} {
		key, err := lookupKey(name)
		require.NoError(t, err, name)
		assert.Equal(t, expected, key, name)
	}

	assert.Equal(t, "esc", keyName(glfw.KeyEscape), "a key with more than one name has the same one every time")
	assert.Equal(t, "a", keyName(glfw.KeyA))
}

func TestAScriptIsInTheOrderOfTheTimesAndKeepsTheOrderOfStepsAtOneTime(t *testing.T) {
	script := Script{
		{AtMs: 300, Kind: KindShot, Path: "last"},
		{AtMs: 100, Kind: KindPress},
		{AtMs: 100, Kind: KindRelease},
		{AtMs: 200, Kind: KindMouse},
	}

	sorted := script.Sorted()
	assert.Equal(t, []Kind{KindPress, KindRelease, KindMouse, KindShot}, []Kind{sorted[0].Kind, sorted[1].Kind, sorted[2].Kind, sorted[3].Kind})
	assert.Equal(t, int64(300), script[0].AtMs, "and the script given is not changed")
}

func TestAKeyThatIsPressedWhileItIsDownIsNotAPress(t *testing.T) {
	press := func(lines ...string) Script {
		var script Script
		for _, line := range lines {
			actions, err := Parse(line)
			require.NoError(t, err)
			script = append(script, actions...)
		}

		return script
	}

	assert.NoError(t, press("100 key down", "300 key down").Check(), "spaced further than the hold")
	assert.NoError(t, press("100 key down", "100 key up").Check(), "different keys")
	assert.NoError(t, press("100 press w", "500 release w", "600 press w").Check(), "let go and pressed again")

	err := press("100 key down", "150 key down").Check()
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "at 150 ms key down goes down while it has been down since 100 ms")
	}

	err = press("100 press w", "500 press w").Check()
	assert.Error(t, err, "pressed twice with no release")

	err = press("100 click 5,5", "120 click 5,5").Check()
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "the left button")
	}
}

func newEnv(t *testing.T) *Env {
	t.Helper()

	return &Env{Ctx: clienttest.EngineContext()}
}

func TestActionsPressKeysTypeAndMoveTheMouseAsAPlayerDoes(t *testing.T) {
	env := newEnv(t)

	require.NoError(t, env.Do(Action{Kind: KindPress, Key: glfw.KeyTab}))
	env.Ctx.Keyboard.Update()
	assert.True(t, env.Ctx.Keyboard.IsKeyNewlyDown(glfw.KeyTab))

	env.Ctx.Keyboard.Update()
	assert.True(t, env.Ctx.Keyboard.IsKeyDown(glfw.KeyTab))
	assert.False(t, env.Ctx.Keyboard.IsKeyNewlyDown(glfw.KeyTab))

	require.NoError(t, env.Do(Action{Kind: KindRelease, Key: glfw.KeyTab}))
	env.Ctx.Keyboard.Update()
	assert.False(t, env.Ctx.Keyboard.IsKeyDown(glfw.KeyTab))

	require.NoError(t, env.Do(Action{Kind: KindType, Text: "Hi!"}))
	env.Ctx.Keyboard.Update()
	assert.Equal(t, []rune("Hi!"), env.Ctx.Keyboard.Typed())

	require.NoError(t, env.Do(Action{Kind: KindMouse, Point: math.Vector{X: 600, Y: 300}}))
	env.Ctx.Mouse.Update()
	assert.Equal(t, 600.0, env.Ctx.Mouse.X())
	assert.Equal(t, 300.0, env.Ctx.Mouse.Y())

	require.NoError(t, env.Do(Action{Kind: KindButton, Button: glfw.MouseButtonLeft}))
	env.Ctx.Mouse.Update()
	assert.True(t, env.Ctx.Mouse.LeftButton())

	require.NoError(t, env.Do(Action{Kind: KindButton, Button: glfw.MouseButtonLeft, Release: true}))
	env.Ctx.Mouse.Update()
	assert.False(t, env.Ctx.Mouse.LeftButton())
}

func TestDebugDisplaysAreShownOnlyAndNoneHidesThem(t *testing.T) {
	game, _ := clienttest.GameContext(t)
	env := &Env{Ctx: game.Context, Game: game}

	require.NoError(t, env.Do(Action{Kind: KindDebug, Displays: client.DebugPressure | client.DebugColliders}))
	assert.True(t, game.Debug.Shows(client.DebugPressure))
	assert.True(t, game.Debug.Shows(client.DebugColliders))

	require.NoError(t, env.Do(Action{Kind: KindDebug, Displays: client.DebugRooms}))
	assert.True(t, game.Debug.Shows(client.DebugRooms))
	assert.False(t, game.Debug.Shows(client.DebugPressure), "only those that are given")

	require.NoError(t, env.Do(Action{Kind: KindDebug}))
	assert.False(t, game.Debug.Shows(client.DebugAll))
}

func TestABreachTakesTheWallNearestAPointOfTheWindow(t *testing.T) {
	game := clienttest.BreachGameContext(t)
	env := &Env{Ctx: game.Context, Game: game}

	// The wall between the two tiles of the top row of the breach map, at x of 64. The camera is
	// where it begins, so a point of the window is a point of the world.
	require.NoError(t, env.Do(Action{Kind: KindBreach, Point: math.Vector{X: 60, Y: 30}}))
	assert.Equal(t, maps.EdgeRef{Row: 0, Col: 0, Edge: maps.EastEdge}, game.Breaches()[0].EdgeRef)

	// With the wall gone, the nearest of what is left is the hull to the north, which is taken
	// as a wall is: a script that asks again has asked for another
	require.NoError(t, env.Do(Action{Kind: KindBreach, Point: math.Vector{X: 60, Y: 30}}))
	assert.Equal(t, maps.EdgeRef{Row: -1, Col: 0, Edge: maps.SouthEdge}, game.Breaches()[1].EdgeRef)
}

func TestABreachWhereThereIsNoWallSaysSo(t *testing.T) {
	game, _ := clienttest.GameContext(t)
	env := &Env{Ctx: game.Context, Game: game}

	err := env.Do(Action{Kind: KindBreach, Point: math.Vector{X: 100, Y: 100}})
	if assert.Error(t, err, "the map has no floor, and so no wall") {
		assert.Contains(t, err.Error(), "no wall or door")
	}
}

func TestNearestBarrierIsTheNearestOfTheEdgesOfTheTileWhateverTheDistance(t *testing.T) {
	tileMap := maps.NewTestMap()

	// The wall between rooms A and B stands on the east edge of column 5, from row 1 to 5, with
	// a door at row 3
	edge, ok := nearestBarrier(tileMap, math.Vector{X: 6*64 - 3, Y: 1*64 + 20})
	assert.True(t, ok)
	assert.Equal(t, maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}, edge, "close to it")

	edge, ok = nearestBarrier(tileMap, math.Vector{X: 5*64 + 32, Y: 2*64 + 32})
	assert.True(t, ok)
	assert.Equal(t, maps.EdgeRef{Row: 2, Col: 5, Edge: maps.EastEdge}, edge, "from the middle of the tile, where the wall is the only barrier it has")

	edge, ok = nearestBarrier(tileMap, math.Vector{X: 5*64 + 8, Y: 1*64 + 32})
	assert.True(t, ok)
	assert.Equal(t, maps.EdgeRef{Row: 0, Col: 5, Edge: maps.SouthEdge}, edge, "the hull above is nearer than the wall to the side, and the nearer is taken")

	edge, ok = nearestBarrier(tileMap, math.Vector{X: 5*64 + 32, Y: 3*64 + 5})
	assert.True(t, ok)
	assert.Equal(t, maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}, edge, "a door is a barrier, and it is the east edge of its tile")

	_, ok = nearestBarrier(tileMap, math.Vector{X: 3*64 + 32, Y: 4*64 + 32})
	assert.False(t, ok, "the middle of a room with nothing near has no wall in its tile")
}

func TestAnActionThatNeedsAGameSaysSoWhereThereIsNone(t *testing.T) {
	env := newEnv(t)

	for _, a := range []Action{{Kind: KindBreach}, {Kind: KindDebug}} {
		err := env.Do(a)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "needs a game")
		}
	}

	assert.Error(t, env.Do(Action{Kind: KindShot}), "a shot is the runner's")
}

func TestAScreenshotIsOpaque(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 1))
	copy(img.Pix, []uint8{10, 20, 30, 0, 40, 50, 60, 128})

	opaque(img)

	assert.Equal(t, []uint8{10, 20, 30, 255, 40, 50, 60, 255}, img.Pix, "the colors are what is seen, and are kept")
}

func TestEveryScreenCanBeBuiltAndAGameHasAContext(t *testing.T) {
	t.Setenv("LUNAR_FEVER_MAP", "default")
	t.Chdir(t.TempDir())

	assert.Equal(t, []string{"editor", "gameplay", "main", "newgame"}, Screens())

	for _, name := range Screens() {
		inner, game, err := NewScreen(name, clienttest.EngineContext())
		require.NoError(t, err, name)
		assert.NotNil(t, inner, name)
		assert.Equal(t, name == "gameplay" || name == "newgame", game != nil, "only a game has a context to breach and show debug on: %s", name)
	}

	_, _, err := NewScreen("lobby", clienttest.EngineContext())
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "editor gameplay main newgame")
	}
}

// recording is a view that says in what order it was drawn.
type recording struct {
	log *[]string
}

func (r recording) Init()                  {}
func (r recording) Exit()                  {}
func (r recording) Update(int64, bool)     {}
func (r recording) IsOverlay() bool        { return false }
func (r recording) Render(elapsedMs int64) { *r.log = append(*r.log, "view") }

// play runs a script against a game of one view, a millisecond a frame, until it has ended or
// the frames are used, and returns the order in which things were drawn and done.
func play(t *testing.T, script Script, frames int, between func(frame int, manager *view.Manager, log *[]string)) (*Result, []string) {
	t.Helper()

	var log []string

	ctx := clienttest.EngineContext()
	ctx.ViewManager = view.NewManager()
	ctx.ViewManager.Init()

	env := &Env{Ctx: ctx}
	runner, result := Run(env, recording{&log}, script, func(path string) error {
		log = append(log, "shot "+path)
		return nil
	})
	ctx.ViewManager.Add(runner)

	for frame := 0; frame < frames && !result.Finished && result.Err == nil; frame++ {
		if between != nil {
			between(frame, ctx.ViewManager, &log)
		}

		ctx.ViewManager.Update(1)
		ctx.ViewManager.Render(1)
	}

	return result, log
}

func TestAScriptIsDoneAtItsTimesAndEndsTheGame(t *testing.T) {
	script := Script{
		{AtMs: 10, Kind: KindShot, Path: "one"},
		{AtMs: 40, Kind: KindShot, Path: "two"},
	}

	result, log := play(t, script, 1000, nil)

	require.NoError(t, result.Err)
	assert.True(t, result.Finished)
	assert.Equal(t, []string{"one", "two"}, result.Saved)

	// Nothing is taken before its time, and a screenshot is taken after what is under it is drawn
	shots := 0
	for i, entry := range log {
		if strings.HasPrefix(entry, "shot ") {
			shots++
			assert.Equal(t, "view", log[i-1], "the view was drawn before the screenshot of it")
		}
	}
	assert.Equal(t, 2, shots)
}

func TestAScreenshotIsOfEveryViewEvenOneOpenedAfterTheScriptBegan(t *testing.T) {
	script := Script{{AtMs: 30, Kind: KindShot, Path: "all"}}

	// A view is opened above the game, as a menu that a key opens is. It is added after the
	// script's view, which would be drawn first if it stayed where it was and the screenshot
	// would not have the menu in it.
	result, log := play(t, script, 1000, func(frame int, manager *view.Manager, log *[]string) {
		if frame == 10 {
			manager.Add(named{log: log, name: "menu"})
		}
	})

	require.NoError(t, result.Err)
	require.Equal(t, []string{"all"}, result.Saved)

	for i, entry := range log {
		if entry == "shot all" {
			assert.Equal(t, "menu", log[i-1], "the menu is drawn, and then the screenshot is of it")
		}
	}
}

// named is a view that says when it is drawn, under a name.
type named struct {
	log  *[]string
	name string
}

func (n named) Init()                  {}
func (n named) Exit()                  {}
func (n named) Update(int64, bool)     {}
func (n named) IsOverlay() bool        { return false }
func (n named) Render(elapsedMs int64) { *n.log = append(*n.log, n.name) }

func TestAnActionThatCannotBeDoneStopsTheScriptAndSaysWhen(t *testing.T) {
	script := Script{
		{AtMs: 5, Kind: KindMouse},
		{AtMs: 20, Kind: KindBreach},
		{AtMs: 30, Kind: KindShot, Path: "never"},
	}

	result, log := play(t, script, 1000, nil)

	assert.False(t, result.Finished)
	if assert.Error(t, result.Err) {
		assert.Contains(t, result.Err.Error(), "at 20 ms")
		assert.Contains(t, result.Err.Error(), "needs a game")
	}
	assert.Empty(t, result.Saved)
	assert.NotContains(t, strings.Join(log, " "), "never")
}
