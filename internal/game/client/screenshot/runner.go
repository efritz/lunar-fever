package screenshot

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/engine/window/view"
)

const (
	// settleFrames is how many frames a screenshot waits after the view that takes it is on top
	// of the others, so that what was drawn before it moved is not what it sees.
	settleFrames = 3

	// endFrames is how many frames the game goes on for after the last action, so that what
	// the last of them did is drawn before the program ends.
	endFrames = 3
)

// Runner plays a script against a game: it is the view that the game begins with, and it
// adds a view above it that does the script.
type Runner struct {
	view.View

	director *director
	added    bool
}

// Run returns the view to begin a game with, which is the given view played by a script. The result is read when
// the game has ended.
func Run(env *Env, inner view.View, script Script, capture func(path string) error) (*Runner, *Result) {
	result := &Result{}

	return &Runner{View: inner, director: &director{env: env, script: script.Sorted(), capture: capture, result: result}}, result
}

// Result is what a script came to, which is read once the game has ended.
type Result struct {
	// Saved is the path of every screenshot that was taken, in order.
	Saved []string

	// Err is why the script stopped before its end, and nil if it did not.
	Err error

	// Finished is true if the script was done to its end.
	Finished bool
}

// Render draws the game, and the first time puts the director on top of it.
func (r *Runner) Render(elapsedMs int64) {
	r.View.Render(elapsedMs)

	if !r.added {
		r.added = true
		r.director.env.Ctx.ViewManager.Add(r.director)
	}
}

// director is the view that does a script. It is above every other view so that a screenshot
// is of all of them, and puts itself back on top when a view that was opened since is above
// it, such as a menu that a key opened.
type director struct {
	env     *Env
	script  Script
	capture func(path string) error
	result  *Result

	next    int
	elapsed int64

	// waiting is true while a screenshot is due, moved is true once the director has been put
	// on top for it, and frames counts the frames drawn since.
	waiting bool
	moved   bool
	frames  int

	// endFrames counts the frames since the last action, which are the last of the game.
	endFrames int
}

func (d *director) Init()           {}
func (d *director) Exit()           {}
func (d *director) IsOverlay() bool { return true }

// Update puts the director above the views that were opened above it, once a screenshot is
// due. It is on top for the next frame and not this one, as the views are drawn in order.
func (d *director) Update(int64, bool) {
	if d.waiting && !d.moved {
		d.env.Ctx.ViewManager.Remove(d)
		d.env.Ctx.ViewManager.Add(d)
		d.moved, d.frames = true, 0
	}
}

// Render does what is due, takes a screenshot that is due once the director is on top, and ends
// the game when there is nothing left.
func (d *director) Render(elapsedMs int64) {
	d.elapsed += elapsedMs

	if d.waiting {
		if d.moved {
			d.frames++
			if d.frames > settleFrames {
				d.shoot()
			}
		}

		return
	}

	for d.next < len(d.script) && d.script[d.next].AtMs <= d.elapsed {
		action := d.script[d.next]

		if action.Kind == KindShot {
			d.waiting = true
			return
		}

		if err := d.env.Do(action); err != nil {
			d.stop(fmt.Errorf("at %d ms: %w", action.AtMs, err))
			return
		}

		d.next++
	}

	if d.next == len(d.script) {
		if d.endFrames++; d.endFrames > endFrames {
			d.result.Finished = true
			d.env.Ctx.Quit()
		}
	}
}

// shoot takes the screenshot that is due.
func (d *director) shoot() {
	action := d.script[d.next]

	if err := d.capture(action.Path); err != nil {
		d.stop(fmt.Errorf("at %d ms: %w", action.AtMs, err))
		return
	}

	d.result.Saved = append(d.result.Saved, action.Path)
	d.waiting, d.moved = false, false
	d.next++
}

// stop ends the game, with the reason that the script did not get to its end.
func (d *director) stop(err error) {
	d.result.Err = err
	d.env.Ctx.Quit()
}
