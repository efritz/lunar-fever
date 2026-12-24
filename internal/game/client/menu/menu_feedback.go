package menu

import (
	"strings"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// FeedbackMenu is the box a player writes feedback in, over the pause menu. It takes the
// focus, so nothing typed in it is a key of the menu or of the game beneath.
type FeedbackMenu struct {
	*window.Context
	transition *view.Transition

	// closing is true from escape until the update after, which closes the box.
	closing bool

	// send sends the release server what was written. It waits on the network, so it is
	// called on a goroutine of its own and never on the game's thread.
	send func(text string) error

	// typed is what has been written so far, and status what the box last had to say of
	// sending it.
	typed  []rune
	status string

	// result is where the goroutine that sends leaves how that went, and nil while
	// nothing is being sent. It holds one, so the goroutine never waits for a box that
	// was closed meanwhile.
	result chan error

	// lines is what is typed and the caret after it as the lines of the box, and nil once
	// what is typed has changed since they were worked out.
	lines []string
}

const (
	// maxFeedbackTyped is how many characters of feedback the box takes. The server takes
	// four times as many.
	maxFeedbackTyped = 1000

	feedbackTextScale  = 0.3
	feedbackLineHeight = 22
	feedbackBoxLines   = 10
	feedbackBoxPadding = 12
	feedbackBoxX       = 128
	feedbackBoxY       = 176
	feedbackBoxWidth   = constants.DisplayWidth - 2*feedbackBoxX
	feedbackBoxHeight  = feedbackBoxLines*feedbackLineHeight + 2*feedbackBoxPadding
)

// FeedbackMenu returns the box that the pause menu opens for a player to write feedback
// in. Enter sends what is written and escape closes the box.
func (s *Screens) FeedbackMenu() view.View {
	return s.transition(func(transition *view.Transition) view.View {
		return &FeedbackMenu{Context: s.engineCtx, transition: transition, send: s.sendFeedback}
	})
}

func (m *FeedbackMenu) Init() {}

func (m *FeedbackMenu) Exit() {}

func (m *FeedbackMenu) Update(elapsedMs int64, hasFocus bool) {
	// Closing on the update after the key, as the pause menu does: the menu beneath is given the
	// focus at once by a view that closes, and would read the same escape.
	if m.closing {
		m.transition.Close()
		return
	}

	if m.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) {
		m.closing = true
		return
	}

	select {
	case err := <-m.result:
		m.result = nil

		// What could not be sent stays in the box, where enter tries again.
		if err != nil {
			m.status = "Feedback not sent: " + err.Error()
		} else {
			m.status = "Feedback sent, thank you"
			m.setTyped(nil)
		}

	default:
	}

	// What is in the box is on its way, so it is not changed until that is over.
	if m.result != nil {
		return
	}

	for _, char := range m.Keyboard.Typed() {
		// The font holds the printable characters of ASCII, and a character it cannot
		// draw would be sent without the player having seen it.
		if char >= ' ' && char <= '~' && len(m.typed) < maxFeedbackTyped {
			m.setTyped(append(m.typed, char))
		}
	}

	if m.Keyboard.IsKeyStruck(glfw.KeyBackspace) && len(m.typed) > 0 {
		m.setTyped(m.typed[:len(m.typed)-1])
	}

	if m.Keyboard.IsKeyNewlyDown(glfw.KeyEnter) || m.Keyboard.IsKeyNewlyDown(glfw.KeyKPEnter) {
		m.submit()
	}
}

// setTyped replaces what is written in the box.
func (m *FeedbackMenu) setTyped(typed []rune) {
	m.typed, m.lines = typed, nil
}

// submit begins sending what is written, unless that is nothing.
func (m *FeedbackMenu) submit() {
	text := strings.TrimSpace(string(m.typed))
	if text == "" {
		m.status = "Nothing to send yet"
		return
	}

	result := make(chan error, 1)
	m.result, m.status = result, "Sending feedback..."

	go func() { result <- m.send(text) }()
}

func (m *FeedbackMenu) Render(elapsedMs int64) {
	alpha := m.transition.Alpha()

	m.SpriteBatch.Begin()
	m.SpriteBatch.FillRect(0, 0, constants.DisplayWidth, constants.DisplayHeight, rendering.Color{0, 0, 0, 0.85 * alpha})
	m.SpriteBatch.FillRect(feedbackBoxX, feedbackBoxY, feedbackBoxWidth, feedbackBoxHeight, rendering.Color{1, 1, 1, 0.1 * alpha})

	white := rendering.Color{1, 1, 1, alpha}
	dim := rendering.Color{1, 1, 1, 0.5 * alpha}

	m.SpriteBatch.DrawText(m.Font, feedbackBoxX, 128, "FEEDBACK", rendering.WithTextScale(0.4), rendering.WithTextColor(white))
	m.SpriteBatch.DrawText(
		m.Font,
		feedbackBoxX, 156,
		"Tell the makers of the game what you think. Enter sends it, escape goes back.",
		rendering.WithTextScale(0.25), rendering.WithTextColor(dim),
	)

	if m.lines == nil {
		m.lines = wrapText(append(append([]rune{}, m.typed...), '_'), func(line string) bool {
			return m.Font.Width(line, feedbackTextScale) <= feedbackBoxWidth-2*feedbackBoxPadding
		})
	}

	// What does not fit the box is cut from its start, so that what is being typed stays
	// in view.
	lines := m.lines[max(0, len(m.lines)-feedbackBoxLines):]
	for i, line := range lines {
		m.SpriteBatch.DrawText(
			m.Font,
			feedbackBoxX+feedbackBoxPadding,
			float32(feedbackBoxY+feedbackBoxPadding+feedbackLineHeight*(i+1)-6),
			line,
			rendering.WithTextScale(feedbackTextScale), rendering.WithTextColor(white),
		)
	}

	m.SpriteBatch.DrawText(
		m.Font,
		feedbackBoxX, feedbackBoxY+feedbackBoxHeight+28,
		m.status,
		rendering.WithTextScale(0.25), rendering.WithTextColor(dim),
	)
	m.SpriteBatch.End()
}

func (m *FeedbackMenu) IsOverlay() bool {
	return false
}

// wrapText breaks text into lines that each fit, as fits says of a line. A line ends after
// the last space that fits on it, and where it has none, after the last character that
// does. Every character of the text is on some line, spaces included, so a caret at the
// end of the text is where the next character goes.
func wrapText(text []rune, fits func(line string) bool) []string {
	var lines []string
	start, space := 0, -1

	for i := range text {
		if i > start && !fits(string(text[start:i+1])) {
			end := i
			if space >= start {
				end = space + 1
			}

			lines = append(lines, string(text[start:end]))
			start = end
		}

		if text[i] == ' ' {
			space = i
		}
	}

	return append(lines, string(text[start:]))
}
