package editor

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/go-gl/glfw/v3.3/glfw"
)

const (
	// checkDelayMs is how long the map is left alone after an edit before it is checked: the
	// check is not made on every edit of a drag, but once the hand stops.
	checkDelayMs = 1000

	// maxProblemLines is how many problems the panel lists before it says how many more there are.
	maxProblemLines = 8

	panelGap     = float32(8)
	panelPadding = float32(8)
	lineHeight   = float32(18)
)

// problemColor is the color of the count and of the list of problems: the same yellow as a warning
// about a vent end that is joined to none.
var problemColor = iconDoorColor

// Check asks what is wrong with the map as it is drawn, by the one check that the game and the
// simulator make of a level (level.Problems), and keeps the answer for the status bar and the
// panel. It warns and never refuses: the map is saved with its problems. The mesh is not built,
// so it costs a millisecond or two on a map the size of the default one, not tens.
func (e *Editor) Check() {
	e.checkPending = false
	e.sinceEditMs = 0

	if e.tileMap == nil {
		e.problems = nil
		return
	}

	e.problems = level.Problems(level.Edited(e.tileMap, e.items))
}

// Problems says what the last check found, one line each, in the order the check found them.
func (e *Editor) Problems() []string {
	lines := make([]string, len(e.problems))
	for i, problem := range e.problems {
		lines[i] = problem.Error()
	}

	return lines
}

// edited notes that the map changed, so that it is checked when the edits pause.
func (e *Editor) edited() {
	e.dirty = true
	e.checkPending = true
	e.sinceEditMs = 0
}

// checkWhenIdle makes the check that an edit asked for once nothing has been edited for
// checkDelayMs.
func (e *Editor) checkWhenIdle(elapsedMs int64) {
	if !e.checkPending {
		return
	}

	e.sinceEditMs += elapsedMs
	if e.sinceEditMs >= checkDelayMs && !e.performingAction {
		e.Check()
	}
}

// checkOnRequest checks the map now and shows the list of problems on command-K, and hides it on
// the next.
func (e *Editor) checkOnRequest() {
	if !e.Keyboard.IsKeyDown(glfw.KeyLeftSuper) || !e.Keyboard.IsKeyNewlyDown(glfw.KeyK) {
		return
	}

	e.Check()
	e.showProblems = !e.showProblems
}

// problemNotice says how many problems the map has, for the status bar, and is empty when it
// has none.
func (e *Editor) problemNotice() string {
	switch len(e.problems) {
	case 0:
		return ""
	case 1:
		return "1 problem with the map: Cmd+K lists it"
	default:
		return fmt.Sprintf("%d problems with the map: Cmd+K lists them", len(e.problems))
	}
}

// problemLines returns what the panel says: a heading and each problem, cut to the width and
// the number of lines that fit, and nothing when the panel is closed.
func (e *Editor) problemLines(width float32) []string {
	if !e.showProblems {
		return nil
	}

	heading := "No problems with the map"
	switch {
	case len(e.problems) == 1:
		heading = "1 problem with the map (saving is still allowed)"
	case len(e.problems) > 1:
		heading = fmt.Sprintf("%d problems with the map (saving is still allowed)", len(e.problems))
	}
	if e.checkPending {
		heading += ", as it was before the last edit"
	}

	lines := []string{heading}
	for i, text := range e.Problems() {
		if i == maxProblemLines {
			lines = append(lines, fmt.Sprintf("and %d more", len(e.problems)-maxProblemLines))
			break
		}
		lines = append(lines, text)
	}

	return lines
}

// renderProblems draws the panel of problems over the map, above the status bar and beside the
// toolbar, if it is open.
func (e *Editor) renderProblems(fill func(x, y, w, h float32, color rendering.Color)) {
	x := toolbarX + toolbarWidth() + panelGap
	width := constants.DisplayWidth - x - panelGap
	lines := e.problemLines(width - 2*panelPadding)
	if len(lines) == 0 {
		return
	}

	height := 2*panelPadding + float32(len(lines))*lineHeight
	y := statusBarY - panelGap - height
	fill(x, y, width, height, panelColor)

	for i, line := range lines {
		color := problemColor
		if i == 0 && len(e.problems) == 0 {
			color = dimTextColor
		}
		line = fitText(e.Font, line, statusTextScale, width-2*panelPadding)
		e.SpriteBatch.DrawText(e.Font, x+panelPadding, y+panelPadding+float32(i+1)*lineHeight-4, line, rendering.WithTextColor(color), rendering.WithTextScale(statusTextScale))
	}
}
