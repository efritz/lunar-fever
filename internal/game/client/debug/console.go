package debug

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"golang.org/x/term"
)

// Terminal is the terminal the game was started in: the lines typed there, and somewhere to
// answer them. The program makes one and every game reads it, so that it outlasts a game.
//
// It is one of two things. Opened on a real terminal it is a panel (panel.go): a list of the
// displays that keys move over and flip, each key becoming the line it stands for. Over
// anything else (a pipe, a file, a test) it reads the lines themselves and prints an answer
// to each.
type Terminal struct {
	// lines is nil once the input has ended, and a nil channel is never ready.
	lines <-chan string
	out   io.Writer

	// panel is nil where lines are typed and answered.
	panel *panel

	// send sends the release server what the player wrote as feedback. It waits on the
	// network, so it is never called on the game's thread. A nil one sends nothing.
	send func(text string) error

	// restore puts the terminal back as it was found, once.
	restore func()
}

// OpenTerminal returns the terminal behind the given files. If both are a terminal it is put
// in raw mode and drawn as a panel, and Close puts it back. Otherwise, and if raw mode is
// refused, lines are read from in as NewTerminal reads them. Feedback written in either is
// handed to send.
func OpenTerminal(in, out *os.File, send func(text string) error) *Terminal {
	inFd, outFd := int(in.Fd()), int(out.Fd())
	if !term.IsTerminal(inFd) || !term.IsTerminal(outFd) {
		return NewTerminal(in, out, send)
	}

	state, err := term.MakeRaw(inFd)
	if err != nil {
		return NewTerminal(in, out, send)
	}

	lines := make(chan string, terminalBacklog)
	panel := newPanel(out, func() int {
		width, _, err := term.GetSize(outFd)
		if err != nil {
			return 0
		}

		return width
	})

	t := &Terminal{
		lines: lines,
		out:   out,
		panel: panel,
		send:  send,
		restore: sync.OnceFunc(func() {
			_ = term.Restore(inFd, state)
			fmt.Fprint(out, ansiShowCursor)
		}),
	}

	go func() {
		read := make([]byte, 32)

		for {
			n, err := in.Read(read)
			if err != nil {
				return
			}

			// While feedback is being written, what is typed is its text and not keys. It
			// is sent from here and not by the game, so it can be written in a menu too.
			if panel.isTyping() {
				text, interrupted := panel.write(read[:n])
				if interrupted {
					t.Close()
					interrupt()

					return
				}
				if text != "" {
					go func() { panel.sent(t.sendFeedback(text)) }()
				}

				panel.draw()
				continue
			}

			for _, key := range parseKeys(read[:n]) {
				// Raw mode takes control-C from the terminal's driver, so it is a key like
				// any other, and the interrupt it used to send is sent here.
				if key == keyInterrupt {
					t.Close()
					interrupt()

					return
				}

				line := panel.press(key)
				if line == "" {
					continue
				}

				// With no game running nothing takes the lines. One more than the backlog
				// holds is dropped, where waiting would stop control-C from being read.
				select {
				case lines <- line:
				default:
					panel.dropped()
				}
			}

			panel.draw()
		}
	}()

	panel.draw()
	return t
}

// interrupt sends the program the signal control-C would have, which ends the game the way
// it always has. Where a signal cannot be sent, the program ends here.
func interrupt() {
	process, err := os.FindProcess(os.Getpid())
	if err == nil {
		err = process.Signal(os.Interrupt)
	}
	if err != nil {
		os.Exit(1)
	}
}

// Close puts the terminal back as it was found. The program calls it before it ends: a
// shell handed a terminal in raw mode echoes nothing that is typed.
func (t *Terminal) Close() {
	if t != nil && t.restore != nil {
		t.restore()
	}
}

// report tells the panel how many lines the game ran and what is shown after them.
func (t *Terminal) report(ran int, shown client.DebugDisplay) {
	if t != nil && t.panel != nil {
		t.panel.report(ran, shown)
	}
}

// terminalBacklog is how many lines may be typed between two updates before the reader waits
// for the game.
const terminalBacklog = 16

// errNoFeedback is why feedback is not sent from a terminal that was given nothing to send
// it with.
var errNoFeedback = errors.New("there is nowhere to send it from here")

// sendFeedback sends what the player wrote, and waits for the server.
func (t *Terminal) sendFeedback(text string) error {
	if t.send == nil {
		return errNoFeedback
	}

	return t.send(text)
}

// feedbackCommand is the line that sends feedback: the word, and then what to send.
const feedbackCommand = "feedback"

// feedbackText returns what a line asks to have sent as feedback. The flag is false for a
// line that is some other command.
func feedbackText(line string) (text string, _ bool) {
	word, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
	if !strings.EqualFold(word, feedbackCommand) {
		return "", false
	}

	return strings.TrimSpace(rest), true
}

// NewTerminal returns a terminal that reads commands from in, a line at a time, and writes
// the answers to out. Reading blocks, so it is done on a goroutine of its own, and the lines
// are handed to the game's thread, which takes them when it updates and never waits for one.
// A line of feedback is not handed on: it is sent by the goroutine that read it, which may
// wait for the server and needs no game to be running.
func NewTerminal(in io.Reader, out io.Writer, send func(text string) error) *Terminal {
	lines := make(chan string, terminalBacklog)
	t := &Terminal{lines: lines, out: out, send: send}

	go func() {
		defer close(lines)

		scanner := bufio.NewScanner(in)
		for scanner.Scan() {
			text, ok := feedbackText(scanner.Text())
			if !ok {
				lines <- scanner.Text()
				continue
			}

			if text == "" {
				fmt.Fprintln(out, "feedback what? write it after the word")
			} else if err := t.sendFeedback(text); err != nil {
				fmt.Fprintln(out, "feedback not sent:", err)
			} else {
				fmt.Fprintln(out, "feedback sent, thank you")
			}
		}

		// The end of the input is not an error: a game started with none is still a game.
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(out, "debug console:", err)
		}
	}()

	fmt.Fprintln(out, "debug console: type help for the commands")
	return t
}

// next returns a line that has been typed and not yet read, without waiting for one. A game
// with no terminal has a nil one, which has no lines.
func (t *Terminal) next() (string, bool) {
	if t == nil {
		return "", false
	}

	select {
	case line, ok := <-t.lines:
		if !ok {
			t.lines = nil
		}

		return line, ok

	default:
		return "", false
	}
}

// consoleSystem runs the commands typed in the terminal against the debug overlay. It runs
// among the controllers, on the game's thread, so nothing a command changes is changed
// under a system that is reading it. A game that is paused is not updated, so what is typed
// then is run when it resumes.
type consoleSystem struct {
	*client.GameContext
	terminal *Terminal
}

func NewConsoleSystem(ctx *client.GameContext, terminal *Terminal) system.System {
	return &consoleSystem{GameContext: ctx, terminal: terminal}
}

func (s *consoleSystem) Process(elapsedMs int64) {
	ran := 0

	for {
		line, ok := s.terminal.next()
		if !ok {
			break
		}

		// A panel shows what a line did, and an answer printed over it would spoil it.
		reply := execute(&s.Debug, line)
		if reply != "" && s.terminal.panel == nil {
			fmt.Fprintln(s.terminal.out, reply)
		}

		ran++
	}

	// The panel is told on every update, and not only after a line: p changes what is
	// shown too.
	s.terminal.report(ran, s.Debug.Shown())
}

// execute runs one line typed in the terminal and returns what to answer it with. A line is
// a command and the names of displays or sets it applies to, and a line of names alone flips
// each of them.
func execute(overlay *client.DebugOverlay, line string) string {
	fields := strings.Fields(strings.ToLower(line))
	if len(fields) == 0 {
		return ""
	}

	apply, names := overlay.Flip, fields
	switch fields[0] {
	case "help", "?":
		return consoleHelp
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
feedback <text>   send the makers of the game what you have to say
help              this
A name is a display or a set of them. In the game, p hides and shows the overlay.`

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
