package menu

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/go-gl/glfw/v3.3/glfw"
)

// pauseGame opens the pause menu over a game and lets it fade in.
func pauseGame(t *testing.T) *window.Context {
	t.Helper()

	screens, engineCtx, _, _ := testScreens()
	engineCtx.ViewManager.Add(screens.Gameplay())
	engineCtx.ViewManager.Add(screens.PauseMenu(nil))
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	require.Equal(t, 2, engineCtx.ViewManager.NumViews())

	return engineCtx
}

// pauseControlsRow is the row of the Controls entry in the pause menu.
const pauseControlsRow = 3

func TestControlsEntryOpensThePanelAndEscapeReturns(t *testing.T) {
	engineCtx := pauseGame(t)

	x, y := rowPoint(pauseControlsRow)
	clickView(engineCtx, x, y)
	assert.Equal(t, 3, engineCtx.ViewManager.NumViews(), "the panel is over the pause menu")

	// The panel is the one that reads keys: escape closes it and not the pause menu.
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	tapKey(engineCtx, glfw.KeyEscape)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	assert.Equal(t, 2, engineCtx.ViewManager.NumViews(), "back at the pause menu")
}

func TestControlsEntryIsChosenByTheKeys(t *testing.T) {
	engineCtx := pauseGame(t)

	for i := 0; i < pauseControlsRow; i++ {
		tapKey(engineCtx, glfw.KeyDown)
	}
	tapKey(engineCtx, glfw.KeyEnter)
	assert.Equal(t, 3, engineCtx.ViewManager.NumViews())
}

func TestBackReturnsAndChoosesNothingBeneath(t *testing.T) {
	engineCtx := pauseGame(t)

	x, y := rowPoint(pauseControlsRow)
	clickView(engineCtx, x, y)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	require.Equal(t, 3, engineCtx.ViewManager.NumViews())

	// Back is the first row of the panel, where the pause menu has Resume.
	x, y = rowPoint(0)
	clickView(engineCtx, x, y)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	assert.Equal(t, 2, engineCtx.ViewManager.NumViews(), "the panel closed and the pause menu stayed")
}

func TestKeysOfThePanelAreNotKeysOfThePauseMenuBeneath(t *testing.T) {
	engineCtx := pauseGame(t)

	x, y := rowPoint(pauseControlsRow)
	clickView(engineCtx, x, y)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)

	// Space resumes the pause menu, and enter chooses its selected entry (Controls).
	tapKey(engineCtx, glfw.KeySpace)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	assert.Equal(t, 3, engineCtx.ViewManager.NumViews(), "space does nothing in the panel")
}

func TestMainMenuOpensTheControlsToo(t *testing.T) {
	screens, engineCtx, _, _ := testScreens()
	engineCtx.ViewManager.Add(screens.MainMenu())
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)

	assert.Contains(t, entryLabels(screens.mainMenu(nil)), "Controls")

	x, y := rowPoint(2)
	clickView(engineCtx, x, y)
	assert.Equal(t, 2, engineCtx.ViewManager.NumViews())

	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	tapKey(engineCtx, glfw.KeyEscape)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	assert.Equal(t, 1, engineCtx.ViewManager.NumViews())
}

// The table is for the player: each line says what it does, and the debug ones come last.
func TestControlsTableIsWellFormed(t *testing.T) {
	seenDebug := false
	docs := map[string]bool{}

	for _, control := range controlsTable {
		assert.NotEmpty(t, control.Keys)
		assert.NotEmpty(t, control.Does, control.Keys)
		assert.False(t, docs[control.Doc], "%s is there twice", control.Doc)
		docs[control.Doc] = true

		if seenDebug {
			assert.True(t, control.Debug, "%s: the debug controls are set apart, after the others", control.Keys)
		}
		seenDebug = seenDebug || control.Debug
	}

	assert.True(t, seenDebug, "some control is debug only")
}

// The Playing table of docs/reference/controls.md and controlsTable say the same.
func TestControlsTableMatchesTheDocument(t *testing.T) {
	contents, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "docs", "reference", "controls.md"))
	require.NoError(t, err)

	var inputs []string
	inPlaying := false

	for _, line := range strings.Split(string(contents), "\n") {
		switch {
		case strings.HasPrefix(line, "## "):
			inPlaying = line == "## Playing"
		case inPlaying && strings.HasPrefix(line, "| "):
			cells := strings.Split(line, "|")
			input := strings.TrimSpace(cells[1])

			if input != "Input" && !strings.HasPrefix(input, "---") {
				inputs = append(inputs, input)
			}
		}
	}

	var table []string
	for _, control := range controlsTable {
		table = append(table, control.Doc)
	}

	assert.ElementsMatch(t, inputs, table, "docs/reference/controls.md (Playing) and controlsTable list the same inputs")
}

// Every key that the controls systems, the camera controller, and the view of the game read is
// in the table.
func TestControlsTableHasEveryKeyTheGameReads(t *testing.T) {
	sources := []string{
		"../controls/*.go",
		"../gameplay/gameplay.go",
		"../debug/breach_key_system.go",
		"../debug/console_system.go",
		"../../../engine/window/camera/controller.go",
	}

	pattern := regexp.MustCompile(`glfw\.(Key[A-Za-z0-9]+)`)
	read := map[string]bool{}

	for _, source := range sources {
		paths, err := filepath.Glob(source)
		require.NoError(t, err)
		require.NotEmpty(t, paths, source)

		for _, path := range paths {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}

			contents, err := os.ReadFile(path)
			require.NoError(t, err)

			for _, match := range pattern.FindAllStringSubmatch(string(contents), -1) {
				read[match[1]] = true
			}
		}
	}

	listed := map[string]bool{}
	for _, control := range controlsTable {
		for _, key := range control.Reads {
			listed[key] = true
		}
	}

	// The console holds a key of its own in its own section of the document.
	for _, key := range []string{
		"KeyBackspace", "KeyDelete", "KeyHome", "KeyEnd", "KeyPageUp", "KeyPageDown", "KeyEnter", "KeyKPEnter",
	} {
		delete(read, key)
	}

	for key := range read {
		assert.True(t, listed[key], "%s is read by the game and is not in controlsTable", key)
	}
	for key := range listed {
		assert.True(t, read[key], "%s is in controlsTable and no system reads it", key)
	}
}

// Escape resumes from the pause menu, as space does.
func TestEscapeResumesFromThePauseMenu(t *testing.T) {
	engineCtx := pauseGame(t)

	tapKey(engineCtx, glfw.KeyEscape)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	assert.Equal(t, 1, engineCtx.ViewManager.NumViews(), "only the game is left")
}
