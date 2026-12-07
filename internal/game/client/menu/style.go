package menu

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
)

// The look of every menu that lists entries is here, so that the main, pause, end, and editor
// menus are one style and not four. It is drawn with rectangles and the game's font, which is
// all a placeholder needs: a menu has no art of its own.
//
// The layout is a column at the left of the window: the title, then the entries one under the
// other, and what the screen has to say at the bottom.
const (
	// menuLeft is where the title, the entries, and the notices begin.
	menuLeft = 96

	// titleBaseline is the baseline of the title, and subtitleBaseline of the line under it.
	titleBaseline    = 150
	subtitleBaseline = 190

	// entriesTop is the baseline of the first entry and entryStep the distance to the next.
	entriesTop = 270
	entryStep  = 46

	// entryWidth and entryHeight are the size of the row an entry is highlighted in, and of
	// the place where the mouse chooses it. A row reaches entryAbove above the baseline.
	entryWidth  = 400
	entryHeight = 38
	entryAbove  = 28

	entryScale    = 0.45
	titleScale    = 1.3
	subtitleScale = 0.3
	noticeScale   = 0.28

	// noticeStep is the distance between the lines of the notices, the last of which has
	// its baseline at noticeBottom.
	noticeStep   = 22
	noticeBottom = constants.DisplayHeight - 28

	// maxNotices is how many lines of notices are drawn: the newest.
	maxNotices = 3

	// entryFadeMs is how long an entry that is added to a menu that is already up takes to
	// appear.
	entryFadeMs = 400
)

// The palette. The game is a dark station and the fever is green, so the screens are a cold
// near-black with the fever as the one bright color.
func backdropColor(alpha float32) rendering.Color { return rendering.Color{0.03, 0.04, 0.06, alpha} }
func feverColor(alpha float32) rendering.Color    { return rendering.Color{0.45, 0.9, 0.5, alpha} }
func textColor(alpha float32) rendering.Color     { return rendering.Color{0.86, 0.9, 0.88, alpha} }
func dimTextColor(alpha float32) rendering.Color  { return rendering.Color{0.55, 0.6, 0.58, alpha} }
func noteColor(alpha float32) rendering.Color     { return rendering.Color{0.95, 0.75, 0.35, alpha} }
func errorColor(alpha float32) rendering.Color    { return rendering.Color{1, 0.45, 0.4, alpha} }
func highlightColor(alpha float32) rendering.Color {
	return rendering.Color{0.45, 0.9, 0.5, 0.12 * alpha}
}

// drawBackdrop fills the window with the backdrop of a menu: the dark ground, scanlines,
// a faint glow rising from the bottom, and a rule down the left that the column hangs from.
// It is for between Begin and End.
func drawBackdrop(sb *rendering.SpriteBatch, alpha float32) {
	sb.FillRect(0, 0, constants.DisplayWidth, constants.DisplayHeight, backdropColor(alpha))

	// The glow is bands that get fainter upward.
	const bands = 12
	for i := 0; i < bands; i++ {
		h := float32(constants.DisplayHeight) / 2 / bands
		y := float32(constants.DisplayHeight) - h*float32(i+1)
		glow := feverColor(0.035 * alpha * float32(bands-i) / bands)
		sb.FillRect(0, y, constants.DisplayWidth, h, glow)
	}

	scanline := rendering.Color{0, 0, 0, 0.18 * alpha}
	for y := float32(0); y < constants.DisplayHeight; y += 4 {
		sb.FillRect(0, y, constants.DisplayWidth, 1, scanline)
	}

	sb.FillRect(menuLeft-32, 72, 2, constants.DisplayHeight-144, feverColor(0.5*alpha))
}

// drawTitle draws a title with a darker copy of it under and to the side, as if it were
// lit from within, and the line that says more of it. Either may be empty. It is for between
// Begin and End.
func drawTitle(sb *rendering.SpriteBatch, font *rendering.Font, title, subtitle string, alpha float32) {
	if title != "" {
		sb.DrawText(font, menuLeft+3, titleBaseline+3, title,
			rendering.WithTextScale(titleScale), rendering.WithTextColor(rendering.Color{0.1, 0.35, 0.15, alpha}))
		sb.DrawText(font, menuLeft, titleBaseline, title,
			rendering.WithTextScale(titleScale), rendering.WithTextColor(textColor(alpha)))

		// A rule under the title as long as the title is.
		sb.FillRect(menuLeft, titleBaseline+14, font.Width(title, titleScale), 3, feverColor(alpha))
	}

	if subtitle != "" {
		sb.DrawText(font, menuLeft, subtitleBaseline, subtitle,
			rendering.WithTextScale(subtitleScale), rendering.WithTextColor(dimTextColor(alpha)))
	}
}

// drawNotices draws the newest of the notices in the lower left corner, the oldest first, so
// that the newest is the lowest. It is for between Begin and End.
func drawNotices(sb *rendering.SpriteBatch, font *rendering.Font, notices []Notice, alpha float32) {
	if len(notices) > maxNotices {
		notices = notices[len(notices)-maxNotices:]
	}

	for i, notice := range notices {
		color := noteColor(alpha)
		if notice.Error {
			color = errorColor(alpha)
		}

		y := float32(noticeBottom - noticeStep*(len(notices)-1-i))
		sb.DrawText(font, menuLeft, y, fit(font, notice.Text, noticeScale, constants.DisplayWidth-2*menuLeft),
			rendering.WithTextScale(noticeScale), rendering.WithTextColor(color))
	}
}

// fit returns text cut short, with an ellipsis in ASCII, so that it is no wider than the
// given width when drawn at the scale.
func fit(font *rendering.Font, text string, scale, width float32) string {
	if font.Width(text, scale) <= width {
		return text
	}

	runes := []rune(text)
	for len(runes) > 0 && font.Width(string(runes)+"...", scale) > width {
		runes = runes[:len(runes)-1]
	}

	return string(runes) + "..."
}
