// Command screenshot plays the real game by script and saves what it draws as PNGs, so that
// something other than a person can see the game. The window is not shown, and the game has no
// sound and no network. See docs/explanation/client.md.
package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/efritz/lunar-fever/assets"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/audio"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/screenshot"
)

// stepFlags collects the steps of a script, which are given with a flag each.
type stepFlags []string

func (s *stepFlags) String() string     { return strings.Join(*s, "; ") }
func (s *stepFlags) Set(v string) error { *s = append(*s, v); return nil }

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	flags := flag.NewFlagSet("screenshot", flag.ContinueOnError)
	flags.Usage = func() { usage(flags) }

	var (
		screen  = flags.String("screen", "gameplay", "the screen to begin at")
		useMap  = flags.String("map", "default", "the map a game is played on: default, or saved for the one the editor saved")
		visible = flags.Bool("visible", false, "show the window")
		out     = flags.String("out", "", "save one screenshot to this path, after -at")
		at      = flags.Int("at", 500, "milliseconds to wait before the screenshot of -out")
		timeout = flags.Duration("timeout", time.Minute, "how long the whole run may take of the clock, which ends it if a step has replaced the views that run the script")
		steps   stepFlags
	)
	flags.Var(&steps, "do", "a step of the script: \"TIME_MS VERB ARGS\", given as often as there are steps")

	if err := flags.Parse(args); err != nil {
		return 2
	}

	script, err := buildScript(*out, *at, steps)
	if err != nil {
		fmt.Fprintln(os.Stderr, "screenshot:", err)
		return 2
	}

	if !slices.Contains(screenshot.Screens(), *screen) {
		fmt.Fprintf(os.Stderr, "screenshot: no screen is called %q, and those that are are %s\n", *screen, strings.Join(screenshot.Screens(), " "))
		return 2
	}

	// The game that the editor saved would make a screenshot of one machine differ from that of
	// another, so the default map is played unless the saved one is asked for.
	if *useMap == "default" {
		os.Setenv("LUNAR_FEVER_MAP", "default")
	} else if *useMap != "saved" {
		fmt.Fprintf(os.Stderr, "screenshot: -map is default or saved, and not %q\n", *useMap)
		return 2
	}

	result, err := play(*screen, script, *visible, *timeout)
	for _, path := range result.Saved {
		fmt.Println(path)
	}

	switch {
	case err != nil:
		fmt.Fprintln(os.Stderr, "screenshot:", err)
		return 1

	case result.Err != nil:
		fmt.Fprintln(os.Stderr, "screenshot:", result.Err)
		return 1

	case !result.Finished:
		fmt.Fprintln(os.Stderr, "screenshot: the game ended before the script did")
		return 1
	}

	return 0
}

// buildScript returns the script of the flags: the steps, and the one screenshot of -out.
func buildScript(out string, at int, steps stepFlags) (screenshot.Script, error) {
	lines := append([]string(nil), steps...)
	if out != "" {
		lines = append(lines, fmt.Sprintf("%d shot %s", at, out))
	}

	if len(lines) == 0 {
		return nil, fmt.Errorf("there is nothing to do: give -out, or steps with -do (see -help)")
	}

	var script screenshot.Script
	for _, line := range lines {
		actions, err := screenshot.Parse(line)
		if err != nil {
			return nil, fmt.Errorf("step %q: %w", line, err)
		}

		script = append(script, actions...)
	}

	if err := script.Check(); err != nil {
		return nil, err
	}

	return script, nil
}

// play opens the window, plays the script against the screen, and returns what came of it.
func play(screen string, script screenshot.Script, visible bool, timeout time.Duration) (*screenshot.Result, error) {
	// A step can replace every view, as "Main menu" in the pause menu does, and the script that
	// was playing is then gone with them and nothing ends the game. The clock does.
	watchdog := time.AfterFunc(timeout, func() {
		fmt.Fprintf(os.Stderr, "screenshot: the script did not finish in %v of the clock. A step may have replaced the views that run it, as \"Main menu\" in the pause menu does\n", timeout)
		os.Exit(1)
	})
	defer watchdog.Stop()

	config := window.Config{
		Window: rendering.Config{
			Title:  constants.WindowTitle,
			Width:  constants.DisplayWidth,
			Height: constants.DisplayHeight,
			Font:   "Roboto-Light",
			Assets: assets.Source{},
			Hidden: !visible,
		},

		// No sounds are given, so the game is silent and does not open a device
		Audio: audio.Config{},
	}

	result := &screenshot.Result{}

	err := window.Run(config, func(ctx *window.Context) view.View {
		inner, game, err := screenshot.NewScreen(screen, ctx, nil)
		if err != nil {
			// Checked before, so this is not reached
			panic(err)
		}

		runner, r := screenshot.Run(&screenshot.Env{Ctx: ctx, Game: game}, inner, script, func(path string) error {
			return screenshot.Capture(ctx, path)
		})
		result = r

		return runner
	})

	return result, err
}

func usage(flags *flag.FlagSet) {
	out := flags.Output()

	fmt.Fprintln(out, "usage: screenshot -out PATH [-at MS] [-screen NAME]")
	fmt.Fprintln(out, "       screenshot [-screen NAME] -do \"TIME_MS VERB ARGS\" [-do ...]")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Plays the real game by script and saves what it draws as PNGs. The window is not shown,")
	fmt.Fprintln(out, "and the game has no sound and sends nothing to the network. Times are milliseconds of the")
	fmt.Fprintln(out, "frames drawn since the first, so the game goes at its own speed and what moves is not the")
	fmt.Fprintln(out, "same to the pixel twice. Each path that is saved is printed.")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "flags:")
	flags.PrintDefaults()

	fmt.Fprintln(out)
	fmt.Fprintln(out, "screens:", strings.Join(screenshot.Screens(), " "), "(the others are reached with keys)")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "verbs:")
	for _, v := range screenshot.Verbs {
		fmt.Fprintf(out, "  %-8s %-22s %s\n", v.Name, v.Takes, v.Does)
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, "debug displays:")
	for _, d := range client.DebugDisplayNames {
		fmt.Fprintf(out, "  %-10s %s\n", d.Name, d.Shows)
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, "example: the pause menu, and then the feedback box (the third entry) with text in it")
	fmt.Fprintln(out, "  screenshot -do '300 key escape' -do '700 shot /tmp/pause.png' \\")
	fmt.Fprintln(out, "             -do '800 key down' -do '1000 key down' -do '1200 key enter' \\")
	fmt.Fprintln(out, "             -do '1500 type Hello there' -do '1900 shot /tmp/feedback.png'")
}
