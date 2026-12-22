package menu

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client/playstats"
	"github.com/efritz/lunar-fever/internal/game/client/settings"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// StartPlayStats reads whether the player chose to share play stats from the store, and turns
// them on if they did, unless env, the value of LUNAR_FEVER_STATS, says otherwise: "off" keeps
// them off whatever the file says, and "on" turns them on without it. Either is then a choice
// the menus show and cannot change. It is called once, where the program starts; screens that
// are offline keep play stats off.
func (s *Screens) StartPlayStats(store settings.Store, env string) {
	s.settings = store

	if s.statsForced == "" {
		switch env {
		case "on", "off":
			s.statsForced = fmt.Sprintf("play stats are %s for this run: %s=%s", env, playstats.EnvVar, env)
			s.playStats.SetOn(env == "on")
			return
		}
	}

	if s.statsForced != "" {
		return
	}

	s.playStats.SetOn(store.Read().SharePlayStats)
}

// playStatsLabel is the text of the entry of the main and pause menus that turns play stats on
// and off.
func (s *Screens) playStatsLabel() string {
	if s.playStats.On() {
		return "Share play stats: on"
	}

	return "Share play stats: off"
}

// choosePlayStats is what the entry does: play stats that are on are turned off at once, and
// ones that are off open the screen that says what they send, where they are turned on. Play
// stats that the environment or the screens being offline decided are not changed, and the
// notices say why.
func (s *Screens) choosePlayStats() {
	if s.statsForced != "" {
		s.Note(s.statsForced)
		return
	}

	if s.playStats.On() {
		s.SetSharePlayStats(false)
		return
	}

	s.engineCtx.ViewManager.Add(s.PlayStatsMenu())
}

// SetSharePlayStats keeps the player's choice in the settings file and turns play stats on or
// off for this run. A choice that cannot be kept still holds for the run, and the notices say
// that it was not kept.
func (s *Screens) SetSharePlayStats(on bool) {
	if s.statsForced != "" {
		return
	}

	saved := s.settings.Read()
	saved.SharePlayStats = on
	if err := s.settings.Write(saved); err != nil {
		s.Report(err)
	}

	s.playStats.SetOn(on)
}

// playStatsText is what the screen that turns play stats on says, a paragraph a string. It is
// what a player agrees to, so it says all that is sent and is changed with what is sent
// (releases.md, play stats).
func playStatsText() []string {
	return []string{
		"If you turn this on, the game sends its makers a few numbers about the game, about once a minute while you play.",
		"Sent: counts of the game (how far the fever spread, how suspicious the scientists were, the alarms, deaths, and breaches), how smooth the frames were, whether the map is the built-in one or your own, the game's version, and your platform, such as windows amd64.",
		"Not sent: anything about you or your machine, what is on your map, or anything you type. Your network address is not kept.",
		"You can turn it off here at any time.",
	}
}

const (
	// The paragraphs are a column at the right of the window, beside the entries, as the list
	// of the controls is.
	playStatsTextX     = controlsKeysX
	playStatsTextTop   = controlsTop + 20
	playStatsTextWidth = constants.DisplayWidth - playStatsTextX - 48
	playStatsLineStep  = 22
	playStatsGap       = 12
	playStatsScale     = 0.28
)

// playStatsDelegate is what is particular to the screen that turns play stats on: the text of
// what is sent, and escape, which leaves them off.
type playStatsDelegate struct {
	*window.Context
	transition *view.Transition

	// close is set when an entry is chosen or escape struck, and the screen closes on the next
	// update, as the Controls panel does.
	close bool

	// lines are the paragraphs broken to the width of the column, and nil until first drawn.
	lines [][]string
}

// PlayStatsMenu returns the screen that says what play stats send, over the menu that opened
// it. Turn on, which enter chooses at first, turns them on and keeps the choice; Leave off and
// escape close it and change nothing.
func (s *Screens) PlayStatsMenu() view.View {
	return s.transition(func(transition *view.Transition) view.View {
		return s.playStatsMenu(transition)
	})
}

func (s *Screens) playStatsMenu(transition *view.Transition) *Menu {
	delegate := &playStatsDelegate{Context: s.engineCtx, transition: transition}

	menu := NewMenu(s.engineCtx, transition, delegate)
	menu.SetTitle("PLAY STATS", "Help make the game better. Escape leaves it off.")
	menu.AddEntry("Turn on", func() {
		s.SetSharePlayStats(true)
		delegate.close = true
	})
	menu.AddEntry("Leave off", func() { delegate.close = true })

	return menu
}

func (d *playStatsDelegate) Init() {}

func (d *playStatsDelegate) Exit() {}

func (d *playStatsDelegate) Update(elapsedMs int64, hasFocus bool) {
	if d.close {
		d.transition.Close()
		return
	}

	if hasFocus && d.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) {
		d.close = true
	}
}

func (d *playStatsDelegate) Render(elapsedMs int64) {
	if d.lines == nil {
		for _, paragraph := range playStatsText() {
			d.lines = append(d.lines, wrapText([]rune(paragraph), func(line string) bool {
				return d.Font.Width(line, playStatsScale) <= playStatsTextWidth
			}))
		}
	}

	alpha := d.transition.Alpha()
	y := float32(playStatsTextTop)

	d.SpriteBatch.Begin()
	for i, paragraph := range d.lines {
		color := TextColor(alpha)
		if i == 0 {
			color = FeverColor(alpha)
		}

		for _, line := range paragraph {
			d.SpriteBatch.DrawText(d.Font, playStatsTextX, y, line, rendering.WithTextScale(playStatsScale), rendering.WithTextColor(color))
			y += playStatsLineStep
		}
		y += playStatsGap
	}
	d.SpriteBatch.End()
}
