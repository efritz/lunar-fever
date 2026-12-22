package menu

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/client/settings"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// playStatsEntry is the index of Share play stats in the main menu.
const playStatsEntry = 3

// choosePlayStatsEntry opens the main menu and chooses Share play stats.
func choosePlayStatsEntry(t *testing.T, screens *Screens) {
	t.Helper()

	engineCtx := screens.engineCtx
	for range playStatsEntry {
		tapKey(engineCtx, glfw.KeyDown)
	}
	tapKey(engineCtx, glfw.KeyEnter)
	engineCtx.ViewManager.Update(fadeMs)
}

func mainMenuOver(t *testing.T, store settings.Store, env string) *Screens {
	t.Helper()

	screens, engineCtx, _, _ := testScreens()
	screens.StartPlayStats(store, env)
	t.Cleanup(func() { screens.PlayStats().SetOn(false) })

	engineCtx.ViewManager.Add(screens.MainMenu())
	engineCtx.ViewManager.Update(fadeMs)

	return screens
}

func TestSharePlayStatsIsTurnedOnFromTheScreenThatSaysWhatIsSentAndOffAtOnce(t *testing.T) {
	store := settings.At(filepath.Join(t.TempDir(), "lunar-fever"))
	screens := mainMenuOver(t, store, "")
	engineCtx := screens.engineCtx
	require.False(t, screens.PlayStats().On(), "off with no settings file")
	assert.Equal(t, "Share play stats: off", screens.playStatsLabel())

	// Escape leaves it off
	choosePlayStatsEntry(t, screens)
	require.Equal(t, 2, engineCtx.ViewManager.NumViews(), "the screen of what is sent is up")
	tapKey(engineCtx, glfw.KeyEscape)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	assert.Equal(t, 1, engineCtx.ViewManager.NumViews())
	assert.False(t, screens.PlayStats().On())
	assert.NoFileExists(t, store.Path(), "nothing was chosen, so nothing is kept")

	// Enter, on Turn on, turns it on and keeps the choice. The entry is still selected.
	tapKey(engineCtx, glfw.KeyEnter)
	engineCtx.ViewManager.Update(fadeMs)
	require.Equal(t, 2, engineCtx.ViewManager.NumViews())
	tapKey(engineCtx, glfw.KeyEnter)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	assert.Equal(t, 1, engineCtx.ViewManager.NumViews())
	assert.True(t, screens.PlayStats().On())
	assert.Equal(t, settings.Settings{SharePlayStats: true}, store.Read())
	assert.Equal(t, "Share play stats: on", screens.playStatsLabel())

	// Chosen again, it is turned off at once
	tapKey(engineCtx, glfw.KeyEnter)
	assert.Equal(t, 1, engineCtx.ViewManager.NumViews(), "turning it off asks nothing")
	assert.False(t, screens.PlayStats().On())
	assert.Equal(t, settings.Settings{}, store.Read())
}

func TestAChoiceKeptIsReadAtStart(t *testing.T) {
	store := settings.At(t.TempDir())
	require.NoError(t, store.Write(settings.Settings{SharePlayStats: true}))

	screens := mainMenuOver(t, store, "")
	assert.True(t, screens.PlayStats().On())
}

func TestTheEnvironmentDecidesPlayStatsOverTheFileAndTheMenus(t *testing.T) {
	store := settings.At(t.TempDir())
	require.NoError(t, store.Write(settings.Settings{SharePlayStats: true}))

	screens := mainMenuOver(t, store, "off")
	assert.False(t, screens.PlayStats().On(), "off whatever the file says")

	choosePlayStatsEntry(t, screens)
	assert.Equal(t, 1, screens.engineCtx.ViewManager.NumViews(), "the menus cannot change it")
	assert.False(t, screens.PlayStats().On())
	assert.Contains(t, screens.Notices()[0].Text, "LUNAR_FEVER_STATS=off")
	assert.Equal(t, settings.Settings{SharePlayStats: true}, store.Read(), "and the file is left as it was")

	empty := settings.At(t.TempDir())
	screens = mainMenuOver(t, empty, "on")
	assert.True(t, screens.PlayStats().On(), "on without a file")
	assert.NoFileExists(t, empty.Path())
}

func TestOfflineScreensKeepPlayStatsOff(t *testing.T) {
	store := settings.At(t.TempDir())
	require.NoError(t, store.Write(settings.Settings{SharePlayStats: true}))

	screens, _, _, _ := testScreens()
	screens.Offline()
	screens.StartPlayStats(store, "on")
	assert.False(t, screens.PlayStats().On())

	screens.SetSharePlayStats(true)
	assert.False(t, screens.PlayStats().On())
}

func TestAChoiceThatCannotBeKeptHoldsForTheRunAndSaysSo(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o644))

	screens := mainMenuOver(t, settings.At(filepath.Join(blocker, "lunar-fever")), "")
	screens.SetSharePlayStats(true)

	assert.True(t, screens.PlayStats().On())
	require.NotEmpty(t, screens.Notices())
	assert.Contains(t, screens.Notices()[0].Text, "write settings")
}
