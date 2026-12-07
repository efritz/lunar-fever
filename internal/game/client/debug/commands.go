package debug

import (
	"fmt"
	"strings"

	"github.com/efritz/lunar-fever/internal/game/client"
)

// execute runs one line typed in the console and returns what to answer it with. A line is
// a command and the names of displays or sets it applies to, and a line of names alone flips
// each of them.
func execute(overlay *client.DebugOverlay, line string) string {
	fields := strings.Fields(strings.ToLower(line))
	if len(fields) == 0 {
		return ""
	}

	apply, names := overlay.Flip, fields
	switch fields[0] {
	case "list", "ls":
		return listDisplays(overlay)
	case "on":
		apply, names = overlay.Show, fields[1:]
	case "off":
		apply, names = overlay.Hide, fields[1:]
	case "toggle":
		apply, names = overlay.Flip, fields[1:]
	case "only":
		apply, names = overlay.Only, fields[1:]
	}

	if len(names) == 0 {
		return fmt.Sprintf("%s what? list names the displays and sets", fields[0])
	}

	// Nothing is changed by a line with a name in it that is not known.
	var displays client.DebugDisplay
	for _, name := range names {
		named, ok := client.LookupDebugDisplays(name)
		if !ok {
			return fmt.Sprintf("no display or set is called %q: list names them", name)
		}

		displays |= named
	}

	apply(displays)
	return showing(overlay)
}

const consoleHelp = `on <name>...      show these displays
off <name>...     hide them
toggle <name>...  hide them if they are all shown, and show them otherwise
<name>...         the same as toggle
only <name>...    show these and hide every other
list              every display and set, and which are shown
get [path]...     the numbers that tune the world: every one, or those
set <path> <n>    change one, as the world runs: get lists the paths`

// consoleNote ends the help.
const consoleNote = "A name is a display or a set of them. In the game, p hides and shows the overlay. Escape or the backtick closes the console."

// showing names the displays that are shown, on one line.
func showing(overlay *client.DebugOverlay) string {
	var names []string
	for _, named := range client.DebugDisplayNames {
		if overlay.Shows(named.Displays) {
			names = append(names, named.Name)
		}
	}

	if len(names) == 0 {
		return "showing nothing"
	}

	return "showing " + strings.Join(names, ", ")
}

// listDisplays names every display and set, what each shows, and whether it is shown: x for
// shown, ~ for a set shown in part.
func listDisplays(overlay *client.DebugOverlay) string {
	var b strings.Builder

	for _, table := range []struct {
		title string
		rows  []client.NamedDebugDisplays
	}{
		{"displays", client.DebugDisplayNames},
		{"sets", client.DebugDisplaySets},
	} {
		fmt.Fprintln(&b, table.title)

		for _, named := range table.rows {
			mark := " "
			if overlay.ShowsAll(named.Displays) {
				mark = "x"
			} else if overlay.Shows(named.Displays) {
				mark = "~"
			}

			fmt.Fprintf(&b, "  [%s] %-14s %s\n", mark, named.Name, named.Shows)
		}
	}

	return strings.TrimRight(b.String(), "\n")
}
