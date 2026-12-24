package gameplay

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/client/menu"
	"github.com/efritz/lunar-fever/internal/game/client/playstats"
	"github.com/efritz/lunar-fever/internal/game/client/savedmap"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A game is built over a level without a window: nothing is drawn until it is initialized.
// Its updates then run every system of the world and of the game over what the level placed.
func TestNewGameplayPlaysItsLevel(t *testing.T) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}
	level := level.Default()
	g := newGameplay(engineCtx, nil, level)

	require.Len(t, g.PlayerCollection.Entities(), 1)
	assert.Len(t, g.NpcCollection.Entities(), len(level.Npcs)+len(level.Robots), "the npcs and the robots")
	assert.Len(t, g.RobotCollection.Entities(), len(level.Robots))
	assert.Len(t, g.RoverCollection.Entities(), len(level.Rovers))
	assert.Same(t, level.TileMap, g.TileMap)

	player, ok := g.PhysicsComponentManager.GetComponent(g.PlayerCollection.Entities()[0])
	require.True(t, ok)
	assert.Equal(t, level.Player, player.Body.Position)

	for range 10 {
		g.Update(8, true)
	}
	assert.InDelta(t, level.Player.X, player.Body.Position.X, 1, "nobody is at the keys, so the player stays put")
	assert.InDelta(t, level.Player.Y, player.Body.Position.Y, 1)
}

// A gameplay view with no context panics as soon as it reads a key or runs a system, so an
// update that returns normally did neither.
func TestGameplayUpdateWithoutFocusDoesNothing(t *testing.T) {
	g := &Gameplay{}
	assert.NotPanics(t, func() { g.Update(8, false) })
	assert.Panics(t, func() { g.Update(8, true) })
}

// The systems of a game are wired so that the key breaches and the breach shakes.
func TestGameplayBreachesWithTheKey(t *testing.T) {
	tileMap := clienttest.BreachMap()
	g := newGameplay(clienttest.EngineContext(), nil, clienttest.BreachLevel(tileMap))
	g.updateSystemManager.Init()

	// The camera follows the player, so the point to breach is found in the window once it has
	// settled on them
	g.Update(8, true)
	view := g.Camera.Bounds()

	g.Debug.Show(client.DebugBreach)
	g.Mouse.OnPositionChange(float64(61-view.Min.X), float64(32-view.Min.Y))
	g.Mouse.Update()
	g.Keyboard.OnKeyChange(glfw.KeyX, glfw.Press)
	g.Keyboard.Update()

	base := g.Base
	g.Update(8, true)

	assert.True(t, tileMap.EdgeIs(0, 0, maps.EastEdge, maps.EdgeOpen))
	assert.NotSame(t, base, g.Base)
	assert.Greater(t, g.CameraDirector.Shake(), float32(0))
}

// doorLevel is a level over the map with a door (clienttest.DoorMap) with the player beside
// the door. The rover is put far from the map: where a level names no place for it, it is
// at the corner of the map, against the player, and is the nearest thing to work at for as
// long as the two take to be pushed apart.
func doorLevel(tileMap *maps.TileMap) level.Level {
	return level.Level{TileMap: tileMap, Player: maps.TileCenter(1, 1), Rovers: []math.Vector{maps.TileCenter(15, 15)}}
}

// The world runs slowly while the interaction menu is open, and the menu does not outlast
// the game losing the focus.
func TestGameplaySlowsTheWorldWhileTheInteractionMenuIsOpen(t *testing.T) {
	tileMap := clienttest.DoorMap()
	g := newGameplay(clienttest.EngineContext(), nil, doorLevel(tileMap))
	g.updateSystemManager.Init()

	player := g.PlayerCollection.Entities()[0]
	interaction, ok := g.InteractionComponentManager.GetComponent(player)
	require.True(t, ok)

	// The timer runs on the time the systems are handed
	g.Update(8, true)
	require.Equal(t, int64(-8), interaction.CooldownTimer)

	g.Keyboard.OnKeyChange(glfw.KeyE, glfw.Press)
	g.Keyboard.Update()
	g.Update(8, true)
	require.True(t, g.InteractionMenu.Open())
	require.Equal(t, int64(-16), interaction.CooldownTimer, "the update that opens it is a whole one")

	g.Keyboard.Update()
	g.Update(8, true)
	assert.Equal(t, int64(-16-8/client.InteractionMenuSlowdown), interaction.CooldownTimer)

	g.Update(8, false)
	assert.False(t, g.InteractionMenu.Open())

	g.Update(8, true)
	assert.Equal(t, int64(-24-8/client.InteractionMenuSlowdown), interaction.CooldownTimer, "back to full speed")
}

// The console opens on the backtick and takes every key: the player does not walk, and a
// letter typed is not the key of a command. A line typed turns a display on or off, and the
// keys are the game's again once it is closed.
func TestGameplayConsoleTakesTheKeys(t *testing.T) {
	// The game has no screens to open the pause menu from, so escape reaching the game
	// would panic
	g := newGameplay(clienttest.EngineContext(), nil, clienttest.BreachLevel(clienttest.BreachMap()))
	g.updateSystemManager.Init()

	player := g.PlayerCollection.Entities()[0]
	physics, ok := g.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	// step is one update of the window: the keys that arrived, then the game
	step := func() {
		g.Keyboard.Update()
		g.Update(8, true)
	}
	press := func(key glfw.Key) {
		g.Keyboard.OnKeyChange(key, glfw.Press)
		step()
		g.Keyboard.OnKeyChange(key, glfw.Release)
		step()
	}
	typeText := func(text string) {
		for _, char := range text {
			g.Keyboard.OnChar(char)
		}
		step()
	}

	// The key is held for a few updates, as a hand holds it, and does not close the console
	g.Keyboard.OnKeyChange(glfw.KeyGraveAccent, glfw.Press)
	for range 5 {
		step()
	}
	require.True(t, g.console.Open())
	g.Keyboard.OnKeyChange(glfw.KeyGraveAccent, glfw.Release)
	step()
	require.True(t, g.console.Open())

	g.Keyboard.OnKeyChange(glfw.KeyW, glfw.Press)
	g.Keyboard.OnChar('w')
	step()
	step()
	assert.Zero(t, physics.Body.LinearVelocity.Len(), "w does not walk the player")
	g.Keyboard.OnKeyChange(glfw.KeyW, glfw.Release)
	step()

	// The w is in the line, where it was typed
	line, _ := g.console.Line()
	assert.Equal(t, "w", line)
	press(glfw.KeyBackspace)

	g.Debug.Show(client.DebugColliders)
	press(glfw.KeyP)
	assert.True(t, g.Debug.Shows(client.DebugColliders), "p does not hide the overlay")
	g.Debug.Hide(client.DebugColliders)

	typeText("on pressure")
	assert.False(t, g.Debug.Shows(client.DebugPressure), "a line is not run until enter")
	press(glfw.KeyEnter)
	assert.True(t, g.Debug.Shows(client.DebugPressure))
	assert.Equal(t, []string{"> on pressure", "showing pressure"}, g.console.Log(2))

	typeText("off pressure")
	press(glfw.KeyEnter)
	assert.False(t, g.Debug.Shows(client.DebugPressure))

	press(glfw.KeyEscape)
	assert.False(t, g.console.Open())

	g.Keyboard.OnKeyChange(glfw.KeyW, glfw.Press)
	step()
	step()
	assert.Greater(t, physics.Body.LinearVelocity.Len(), float32(0), "w walks the player again")
}

// Escape is the way out of the console, in every state it can be in, and the press that closes
// it does not also open the pause menu (the game has no screens, so reaching it would panic).
// The console says so when it is opened.
func TestGameplayEscapeClosesTheConsole(t *testing.T) {
	g := newGameplay(clienttest.EngineContext(), nil, clienttest.BreachLevel(clienttest.BreachMap()))
	g.updateSystemManager.Init()

	step := func() {
		g.Keyboard.Update()
		g.Update(8, true)
	}
	press := func(key glfw.Key) {
		g.Keyboard.OnKeyChange(key, glfw.Press)
		step()
		g.Keyboard.OnKeyChange(key, glfw.Release)
		step()
	}
	typeLine := func(text string) {
		for _, char := range text {
			g.Keyboard.OnChar(char)
		}
		step()
		press(glfw.KeyEnter)
	}

	press(glfw.KeyGraveAccent)
	require.True(t, g.console.Open())
	assert.Contains(t, g.console.Log(1)[0], "Escape", "the console says how to leave it")

	// While typing
	g.Keyboard.OnChar('o')
	step()
	press(glfw.KeyEscape)
	assert.False(t, g.console.Open())

	// While looking back through the history, with the log scrolled
	press(glfw.KeyGraveAccent)
	typeLine("list")
	typeLine("help")
	press(glfw.KeyUp)
	press(glfw.KeyPageUp)
	press(glfw.KeyEscape)
	assert.False(t, g.console.Open())

	// The backtick still opens and closes it
	press(glfw.KeyGraveAccent)
	require.True(t, g.console.Open())
	press(glfw.KeyGraveAccent)
	assert.False(t, g.console.Open())
}

// A real press lasts several updates (about a tenth of a second against steps of 8 ms), which
// the helper above does not: the key that shuts the console is still held when the game has the
// keyboard back, and must not be read again by it (escape opening the pause menu, which this game
// has no screens for and would panic at, and the backtick opening the console again).
func TestGameplayAKeyHeldOverTheConsoleClosingDoesNotActOnTheGame(t *testing.T) {
	g := newGameplay(clienttest.EngineContext(), nil, clienttest.BreachLevel(clienttest.BreachMap()))
	g.updateSystemManager.Init()

	step := func() {
		g.Keyboard.Update()
		g.Update(8, true)
	}
	hold := func(key glfw.Key, updates int) {
		g.Keyboard.OnKeyChange(key, glfw.Press)
		for range updates {
			step()
		}
		g.Keyboard.OnKeyChange(key, glfw.Release)
		step()
		step()
	}

	hold(glfw.KeyGraveAccent, 12)
	require.True(t, g.console.Open(), "the backtick that opens it does not close it")

	hold(glfw.KeyGraveAccent, 12)
	assert.False(t, g.console.Open(), "the backtick that closes it does not open it again")

	hold(glfw.KeyGraveAccent, 12)
	require.True(t, g.console.Open())

	hold(glfw.KeyEscape, 12)
	assert.False(t, g.console.Open(), "escape closed it, and did not also pause the game")
}

// The panel of a locker's slots opens from the radial menu, and escape shuts it: the press that
// shuts it does not also open the pause menu (the game has no screens, so reaching it would
// panic), and the next one does.
func TestGameplayEscapeClosesTheLockerPanelAndNotThePauseMenu(t *testing.T) {
	g := newGameplay(clienttest.EngineContext(), nil, clienttest.BreachLevel(clienttest.BreachMap()))
	g.updateSystemManager.Init()
	require.NoError(t, g.AddLocker(maps.Tile{Row: 1, Col: 1}))

	step := func() {
		g.Keyboard.Update()
		g.Update(8, true)
	}
	press := func(key glfw.Key) {
		g.Keyboard.OnKeyChange(key, glfw.Press)
		step()
		g.Keyboard.OnKeyChange(key, glfw.Release)
		step()
	}

	step()
	g.SlotPanel.Show(world.Interactable{Kind: world.InteractableLocker, Tile: maps.Tile{Row: 1, Col: 1}}, 0, math.Vector{})
	require.True(t, g.SlotPanel.Open())

	press(glfw.KeyEscape)
	assert.False(t, g.SlotPanel.Open(), "escape shuts it, and did not open the pause menu")

	assert.Panics(t, func() { press(glfw.KeyEscape) }, "with it shut, escape opens the pause menu")
}

func TestLoadLevelPlaysTheDefaultLevelWithoutASavedMap(t *testing.T) {
	t.Chdir(t.TempDir())

	played, mapName, err := loadLevel()
	require.NoError(t, err)
	assert.Equal(t, level.Default().TileMap, played.TileMap)
	assert.Equal(t, playstats.MapBuiltin, mapName)
}

func TestLoadLevelPlaysTheSavedMap(t *testing.T) {
	t.Chdir(t.TempDir())
	tileMap := clienttest.DoorMap()
	charge := maps.Item{Kind: maps.ItemCharge, Tile: maps.Tile{Row: 1, Col: 2}}
	require.NoError(t, savedmap.Write(tileMap, maps.NewItems(charge)))

	played, mapName, err := loadLevel()
	require.NoError(t, err)
	assert.Equal(t, tileMap, played.TileMap)
	assert.Equal(t, playstats.MapSaved, mapName, "play stats say the map was saved, and nothing of it")
	assert.Equal(t, []level.ObjectSpawn{{Kind: world.ObjectCharge, Position: maps.TileCenter(1, 2)}}, played.Objects)

	t.Setenv(defaultMapEnvVar, "default")
	played, mapName, err = loadLevel()
	require.NoError(t, err)
	assert.Equal(t, level.Default().TileMap, played.TileMap, "the default map is played when asked for")
	assert.Equal(t, playstats.MapBuiltin, mapName)
}

// A saved map that cannot be read is not replaced by the default level: New returns the main
// menu, which says in its notices what could not be read, and the game goes on.
func TestNewShowsTheMainMenuOnASavedMapItCannotRead(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile(savedmap.Path, []byte{0x04}, 0o644))

	_, _, err := loadLevel()
	require.Error(t, err)

	engineCtx := clienttest.EngineContext()
	screens := menu.NewScreens(engineCtx, nil)
	v := New(engineCtx, screens, true)
	assert.NotNil(t, v)
	assert.NoError(t, engineCtx.Err(), "the game is not ended by a map it cannot read")

	notices := screens.Notices()
	require.Len(t, notices, 1)
	assert.True(t, notices[0].Error)
	assert.Contains(t, notices[0].Text, savedmap.Path)

	// The default map is still playable beside a file that cannot be read.
	t.Setenv(defaultMapEnvVar, "default")
	_, _, err = loadLevel()
	assert.NoError(t, err)
}

// The game is updated as fast as the machine allows, so an update may be a millisecond
// long. The world still runs at a quarter of its speed while the interaction menu is open:
// most of those updates hand it no time, and none of the time is lost.
func TestGameplaySlowsTheWorldAtAnyUpdateRate(t *testing.T) {
	for _, elapsedMs := range []int64{1, 3, 8} {
		tileMap := clienttest.DoorMap()
		g := newGameplay(clienttest.EngineContext(), nil, doorLevel(tileMap))
		g.updateSystemManager.Init()

		player := g.PlayerCollection.Entities()[0]
		interaction, ok := g.InteractionComponentManager.GetComponent(player)
		require.True(t, ok)

		g.Keyboard.OnKeyChange(glfw.KeyE, glfw.Press)
		g.Keyboard.Update()
		g.Update(elapsedMs, true)
		require.True(t, g.InteractionMenu.Open())
		opened := interaction.CooldownTimer

		g.Keyboard.Update()
		for range 100 * client.InteractionMenuSlowdown {
			g.Update(elapsedMs, true)
		}
		require.True(t, g.InteractionMenu.Open())
		assert.Equal(t, opened-100*elapsedMs, interaction.CooldownTimer, "updates of %dms", elapsedMs)
	}
}

// A file of tuning is read by a game that names one in the environment, and by no other: a
// player who has not asked for it never has a file read.
func TestGameplayReadsAFileOfTuningOnlyWhenAskedFor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tuning.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"motes": {"dust_density": 5}}`), 0o644))

	update := func() *Gameplay {
		tileMap := clienttest.BreachMap()
		g := newGameplay(clienttest.EngineContext(), nil, clienttest.BreachLevel(tileMap))
		g.updateSystemManager.Init()
		g.Update(8, true)

		return g
	}

	t.Setenv(tuningEnvVar, "")
	assert.Equal(t, world.DefaultTuning(), update().World.Tuning, "no file is named")

	t.Setenv(tuningEnvVar, path)
	assert.Equal(t, float32(5), update().World.Tuning.Motes.DustDensity, "the file that is named is read in the first update")
}
