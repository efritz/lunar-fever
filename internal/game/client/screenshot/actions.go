package screenshot

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// holdMs is how long a key or a button that a script presses is held for unless it says.
const holdMs = 80

// Kind is what an action does.
type Kind int

const (
	// KindShot saves a screenshot to Path, which is of the window as it is drawn when every view
	// that is there is on it.
	KindShot Kind = iota

	// KindPress and KindRelease put a key down and let it go.
	KindPress
	KindRelease

	// KindButton puts a mouse button down, or lets it go if Release is true.
	KindButton

	// KindType types Text, as the keyboard does for what a box takes.
	KindType

	// KindMouse moves the mouse to Point, in the window.
	KindMouse

	// KindBreach breaches the wall or door nearest Point, in the window.
	KindBreach

	// KindDebug shows only the displays of the debug overlay in Displays, which is none of
	// them for none.
	KindDebug
)

// Action is one thing that a script does at a time.
type Action struct {
	// AtMs is when, in milliseconds of the frames that have been drawn since the first.
	AtMs int64
	Kind Kind

	Path     string
	Key      glfw.Key
	Button   glfw.MouseButton
	Release  bool
	Text     string
	Point    math.Vector
	Displays client.DebugDisplay
}

// Script is what to do, in the order of the times.
type Script []Action

// Verbs is every action a script can have, with what it takes and does, for a message and for
// the help of the program.
var Verbs = []struct{ Name, Takes, Does string }{
	{"shot", "PATH", "save a screenshot"},
	{"key", "NAME [HOLD_MS]", "press a key and let it go after the hold, 80 unless said"},
	{"press", "NAME", "put a key down and keep it there"},
	{"release", "NAME", "let a key go"},
	{"type", "TEXT", "type text, as into a box"},
	{"mouse", "X,Y", "move the mouse to a point of the window"},
	{"click", "X,Y [HOLD_MS]", "move the mouse there and press the left button for the hold"},
	{"breach", "X,Y", "breach the wall or door nearest a point of the window"},
	{"debug", "NAME[,NAME...]|none", "show only those displays of the debug overlay"},
}

// Parse reads a step of a script: a time in milliseconds, a verb, and what the verb takes.
// Some verbs are more than one action, such as a key that is pressed and let go.
func Parse(line string) ([]Action, error) {
	timeText, afterTime, ok := cutField(line)
	verb, rest, hasVerb := cutField(afterTime)

	if !ok || !hasVerb {
		return nil, fmt.Errorf("%q is not a time and a verb: such as \"500 shot /tmp/a.png\"", line)
	}

	at, err := strconv.ParseInt(timeText, 10, 64)
	if err != nil || at < 0 {
		return nil, fmt.Errorf("%q does not begin with a time in milliseconds", line)
	}

	return parseVerb(at, strings.ToLower(verb), rest)
}

// cutField returns the first word of the text, which has no space in it, and what follows it
// without the spaces before. It says whether there was a word.
func cutField(text string) (field, rest string, ok bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", "", false
	}

	field, rest, _ = strings.Cut(text, " ")
	return field, strings.TrimLeft(rest, " "), true
}

func parseVerb(at int64, verb, rest string) ([]Action, error) {
	switch verb {
	case "shot":
		if rest == "" {
			return nil, fmt.Errorf("shot takes the path of the file to save")
		}

		return []Action{{AtMs: at, Kind: KindShot, Path: strings.TrimSpace(rest)}}, nil

	case "key":
		name, hold, err := keyAndHold(rest)
		if err != nil {
			return nil, err
		}

		key, err := lookupKey(name)
		if err != nil {
			return nil, err
		}

		return []Action{{AtMs: at, Kind: KindPress, Key: key}, {AtMs: at + hold, Kind: KindRelease, Key: key}}, nil

	case "press", "release":
		key, err := lookupKey(strings.TrimSpace(rest))
		if err != nil {
			return nil, err
		}

		kind := KindPress
		if verb == "release" {
			kind = KindRelease
		}

		return []Action{{AtMs: at, Kind: kind, Key: key}}, nil

	case "type":
		if rest == "" {
			return nil, fmt.Errorf("type takes the text to type")
		}

		for _, r := range rest {
			if r < ' ' || r > '~' {
				return nil, fmt.Errorf("type takes printable ASCII, and %q is not", r)
			}
		}

		return []Action{{AtMs: at, Kind: KindType, Text: rest}}, nil

	case "mouse", "breach":
		point, err := parsePoint(rest)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", verb, err)
		}

		kind := KindMouse
		if verb == "breach" {
			kind = KindBreach
		}

		return []Action{{AtMs: at, Kind: kind, Point: point}}, nil

	case "click":
		spot, hold := rest, int64(holdMs)
		if fields := strings.Fields(rest); len(fields) == 2 {
			spot = fields[0]

			var err error
			if hold, err = strconv.ParseInt(fields[1], 10, 64); err != nil || hold < 0 {
				return nil, fmt.Errorf("click: %q is not a hold in milliseconds", fields[1])
			}
		}

		point, err := parsePoint(spot)
		if err != nil {
			return nil, fmt.Errorf("click: %w", err)
		}

		return []Action{
			{AtMs: at, Kind: KindMouse, Point: point},
			{AtMs: at, Kind: KindButton, Button: glfw.MouseButtonLeft},
			{AtMs: at + hold, Kind: KindButton, Button: glfw.MouseButtonLeft, Release: true},
		}, nil

	case "debug":
		displays, err := parseDisplays(rest)
		if err != nil {
			return nil, err
		}

		return []Action{{AtMs: at, Kind: KindDebug, Displays: displays}}, nil
	}

	names := make([]string, len(Verbs))
	for i, v := range Verbs {
		names[i] = v.Name
	}

	return nil, fmt.Errorf("%q is not something a script does, and those that are are %s", verb, strings.Join(names, " "))
}

// keyAndHold reads the name of a key and, if there is one, how long to hold it.
func keyAndHold(rest string) (string, int64, error) {
	fields := strings.Fields(rest)

	switch len(fields) {
	case 1:
		return fields[0], holdMs, nil

	case 2:
		hold, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || hold < 0 {
			return "", 0, fmt.Errorf("key: %q is not a hold in milliseconds", fields[1])
		}

		return fields[0], hold, nil
	}

	return "", 0, fmt.Errorf("key takes the name of a key and, if wanted, how long to hold it")
}

// parsePoint reads "x,y".
func parsePoint(text string) (math.Vector, error) {
	xs, ys, ok := strings.Cut(strings.TrimSpace(text), ",")
	x, errX := strconv.ParseFloat(strings.TrimSpace(xs), 32)
	y, errY := strconv.ParseFloat(strings.TrimSpace(ys), 32)

	if !ok || errX != nil || errY != nil {
		return math.Vector{}, fmt.Errorf("%q is not a point such as 600,300", text)
	}

	return math.Vector{X: float32(x), Y: float32(y)}, nil
}

// parseDisplays reads the names of displays of the debug overlay, with commas between, or
// "none".
func parseDisplays(text string) (client.DebugDisplay, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, fmt.Errorf("debug takes the names of displays, or none")
	}

	var displays client.DebugDisplay
	if text == "none" {
		return displays, nil
	}

	for _, name := range strings.Split(text, ",") {
		found, ok := client.LookupDebugDisplays(strings.TrimSpace(name))
		if !ok {
			return 0, fmt.Errorf("no display is called %q", name)
		}

		displays |= found
	}

	return displays, nil
}

// Sorted returns the actions in the order of their times. Those at the same time keep the
// order they were given in, so that a press is before its release when the hold is nothing.
func (s Script) Sorted() Script {
	sorted := append(Script(nil), s...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].AtMs < sorted[j].AtMs })

	return sorted
}

// held is a key or a mouse button, to say which is down.
type held struct {
	key    glfw.Key
	button glfw.MouseButton
	isKey  bool
}

// name is what a script calls a key, or the button.
func (h held) name() string {
	if h.isKey {
		return "key " + keyName(h.key)
	}

	return "the left button"
}

// Check returns an error if the script presses a key or a button that is already down, which
// the game does not see: a key that goes down twice without going up is down once, so a second
// press of a key within the hold of the first is a press that did nothing. It says which.
func (s Script) Check() error {
	downSince := map[held]int64{}

	for _, a := range s.Sorted() {
		var h held

		switch a.Kind {
		case KindPress, KindRelease:
			h = held{key: a.Key, isKey: true}
		case KindButton:
			h = held{button: a.Button}
		default:
			continue
		}

		if a.Kind == KindRelease || (a.Kind == KindButton && a.Release) {
			delete(downSince, h)
			continue
		}

		if since, ok := downSince[h]; ok {
			return fmt.Errorf("at %d ms %s goes down while it has been down since %d ms, and the game would see one press: space the steps further apart than the hold, which is %d ms unless a step says", a.AtMs, h.name(), since, holdMs)
		}

		downSince[h] = a.AtMs
	}

	return nil
}
