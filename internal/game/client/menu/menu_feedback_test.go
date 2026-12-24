package menu

import (
	"strings"
	"testing"
	"time"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openFeedback pauses a game and opens the feedback box over the pause menu, and returns
// the box.
func openFeedback(t *testing.T, screens *Screens, engineCtx *window.Context) *FeedbackMenu {
	t.Helper()

	engineCtx.ViewManager.Add(screens.Gameplay())
	engineCtx.ViewManager.Add(screens.PauseMenu(nil))
	engineCtx.ViewManager.Update(fadeMs)

	box := screens.FeedbackMenu()
	engineCtx.ViewManager.Add(box)
	engineCtx.ViewManager.Update(fadeMs)

	return box.(view.ViewWrapper).InnerView().(*FeedbackMenu)
}

func TestPauseMenuOpensTheFeedbackBox(t *testing.T) {
	screens, engineCtx, _, _ := testScreens()
	engineCtx.ViewManager.Add(screens.Gameplay())
	engineCtx.ViewManager.Add(screens.PauseMenu(nil))
	engineCtx.ViewManager.Update(fadeMs)

	// The third entry of the pause menu is the feedback box.
	tapKey(engineCtx, glfw.KeyDown)
	tapKey(engineCtx, glfw.KeyDown)
	tapKey(engineCtx, glfw.KeyEnter)
	assert.Equal(t, 3, engineCtx.ViewManager.NumViews())

	// The menu beneath the box has no focus: enter does not open a second.
	tapKey(engineCtx, glfw.KeyEnter)
	assert.Equal(t, 3, engineCtx.ViewManager.NumViews())
}

// typeText types the characters, with an update of every view once they are typed.
func typeText(engineCtx *window.Context, text string) {
	for _, char := range text {
		engineCtx.Keyboard.OnChar(char)
	}

	engineCtx.Keyboard.Update()
	engineCtx.ViewManager.Update(0)
	engineCtx.Keyboard.Update()
}

// awaitStatus updates the views until the box says something else than that it is sending.
func awaitStatus(t *testing.T, engineCtx *window.Context, box *FeedbackMenu) {
	t.Helper()

	require.Eventually(t, func() bool {
		engineCtx.ViewManager.Update(0)
		return box.result == nil
	}, time.Second, time.Millisecond, "the answer is read on an update of the game")
}

func TestFeedbackBoxSendsWhatIsWritten(t *testing.T) {
	screens, engineCtx, _, _ := testScreens()

	sent := make(chan string, 1)
	screens.sendFeedback = func(text string) error {
		sent <- text
		return nil
	}

	box := openFeedback(t, screens, engineCtx)

	// A space is a character of the feedback and does not resume the game, and backspace
	// takes the last character.
	typeText(engineCtx, " The doors are slow!x ")
	tapKey(engineCtx, glfw.KeyBackspace)
	tapKey(engineCtx, glfw.KeyBackspace)
	engineCtx.ViewManager.Update(fadeMs)
	require.Equal(t, 3, engineCtx.ViewManager.NumViews())
	assert.Equal(t, " The doors are slow!", string(box.typed))

	tapKey(engineCtx, glfw.KeyEnter)
	assert.Equal(t, "Sending feedback...", box.status)

	// Nothing is changed in the box while it is on its way.
	typeText(engineCtx, "more")
	assert.Equal(t, " The doors are slow!", string(box.typed))

	awaitStatus(t, engineCtx, box)
	assert.Equal(t, "The doors are slow!", <-sent)
	assert.Equal(t, "Feedback sent, thank you", box.status)
	assert.Empty(t, box.typed, "the box is empty for the next")

	// Escape closes the box and leaves the pause menu, which that same tap does not also close.
	tapKey(engineCtx, glfw.KeyEscape)
	engineCtx.ViewManager.Update(fadeMs)
	engineCtx.ViewManager.Update(fadeMs)
	assert.Equal(t, 2, engineCtx.ViewManager.NumViews())
}

func TestFeedbackBoxKeepsWhatWasNotSent(t *testing.T) {
	screens, engineCtx, _, _ := testScreens()

	attempts := make(chan string, 2)
	screens.sendFeedback = func(text string) error {
		attempts <- text
		if len(attempts) == 1 {
			return assert.AnError
		}

		return nil
	}

	box := openFeedback(t, screens, engineCtx)
	typeText(engineCtx, "hello")

	tapKey(engineCtx, glfw.KeyEnter)
	awaitStatus(t, engineCtx, box)
	assert.Contains(t, box.status, "Feedback not sent: ")
	assert.Equal(t, "hello", string(box.typed))

	// Enter tries again.
	tapKey(engineCtx, glfw.KeyEnter)
	awaitStatus(t, engineCtx, box)
	assert.Equal(t, "Feedback sent, thank you", box.status)
	assert.Len(t, attempts, 2)
}

func TestFeedbackBoxTakesOnlyWhatItCanShowAndSend(t *testing.T) {
	screens, engineCtx, _, _ := testScreens()

	sent := make(chan string, 1)
	screens.sendFeedback = func(text string) error {
		sent <- text
		return nil
	}

	box := openFeedback(t, screens, engineCtx)

	// Enter on nothing, or on spaces alone, sends nothing.
	tapKey(engineCtx, glfw.KeyEnter)
	typeText(engineCtx, "   ")
	tapKey(engineCtx, glfw.KeyEnter)
	assert.Nil(t, box.result)
	assert.Equal(t, "Nothing to send yet", box.status)
	assert.Empty(t, sent)

	// Backspace on an empty box takes nothing, and a character the font does not hold is
	// not written.
	box.setTyped(nil)
	tapKey(engineCtx, glfw.KeyBackspace)
	typeText(engineCtx, "café\t\x7f→!")
	assert.Equal(t, "caf!", string(box.typed))

	// No more is taken than the box sends.
	typeText(engineCtx, strings.Repeat("a", maxFeedbackTyped+50))
	assert.Len(t, box.typed, maxFeedbackTyped)
}

// A key held down is repeated by the system, and backspace takes a character each time.
func TestFeedbackBoxBackspaceRepeats(t *testing.T) {
	screens, engineCtx, _, _ := testScreens()
	box := openFeedback(t, screens, engineCtx)
	typeText(engineCtx, "abcd")

	engineCtx.Keyboard.OnKeyChange(glfw.KeyBackspace, glfw.Press)
	engineCtx.Keyboard.Update()
	engineCtx.ViewManager.Update(0)
	engineCtx.Keyboard.Update()
	engineCtx.ViewManager.Update(0)
	assert.Equal(t, "abc", string(box.typed), "held, and not repeated yet")

	engineCtx.Keyboard.OnKeyChange(glfw.KeyBackspace, glfw.Repeat)
	engineCtx.Keyboard.Update()
	engineCtx.ViewManager.Update(0)
	assert.Equal(t, "ab", string(box.typed))
}

func TestWrapText(t *testing.T) {
	fits := func(line string) bool { return len(line) <= 10 }

	for _, tc := range []struct {
		name, text string
		expected   []string
	}{
		{"nothing", "", []string{""}},
		{"a line that fits", "the doors", []string{"the doors"}},
		{"a line ends after a space", "the doors are slow", []string{"the doors ", "are slow"}},
		{"a word longer than a line is cut", "abcdefghijklmno pq", []string{"abcdefghij", "klmno pq"}},
		{"spaces are kept", "ab  cd  ef  gh", []string{"ab  cd  ", "ef  gh"}},
		{"a space at the end is on a line", "abcdefghi ", []string{"abcdefghi "}},
		{"several lines", "one two three four five six", []string{"one two ", "three ", "four five ", "six"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines := wrapText([]rune(tc.text), fits)
			assert.Equal(t, tc.expected, lines)
			assert.Equal(t, tc.text, strings.Join(lines, ""), "every character is on a line")
		})
	}
}
