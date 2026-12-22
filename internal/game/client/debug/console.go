package debug

import "strings"

const (
	// consoleHistory is how many lines typed are kept to go back to, and consoleLog how many
	// lines of what was typed and answered are kept to scroll back to.
	consoleHistory = 100
	consoleLog     = 500
)

// Console is the state of the REPL: the line being typed and the cursor in it, the lines
// that were typed before, and the log of those and their answers. It reads no keys and draws
// nothing, so that its editing is tested without a window (consoleSystem reads the keys and
// consoleRenderSystem draws).
type Console struct {
	line   []rune
	cursor int

	// history is the lines entered, oldest first. back is how many lines before the end of
	// it the line is, with 0 for a line being typed, and draft is that line while it is set
	// aside to look at an older one.
	history []string
	back    int
	draft   []rune

	// log is what is shown above the line: each line entered, after "> ", and each line of
	// its answer. scrolled is how many lines of it, from the end, are below the window.
	log      []string
	scrolled int

	open bool

	// stats is what the stats command asks of play stats, and nil in a game without them.
	stats PlayStats
}

// PlayStats is what the console asks of play stats (client/playstats.StatsSystem): a line of
// what they are doing, and to send what is held at once.
type PlayStats interface {
	Describe() string
	Flush()
}

// SetPlayStats gives the console the play stats its stats command asks.
func (c *Console) SetPlayStats(stats PlayStats) {
	c.stats = stats
}

// NewConsole returns a closed console with nothing typed.
func NewConsole() *Console {
	return &Console{}
}

// Open reports whether the console is open.
func (c *Console) Open() bool {
	return c.open
}

// SetOpen opens or closes the console. What is typed is kept while it is closed.
func (c *Console) SetOpen(open bool) {
	c.open = open
}

// Line returns the line being typed and the place of the cursor in it, in characters.
func (c *Console) Line() (string, int) {
	return string(c.line), c.cursor
}

// Type inserts a character at the cursor. The font holds the printable characters of ASCII
// and a character it cannot draw would be run without having been seen, so no other is taken.
func (c *Console) Type(char rune) {
	if char < ' ' || char > '~' {
		return
	}

	c.edited()
	c.line = append(c.line, 0)
	copy(c.line[c.cursor+1:], c.line[c.cursor:])
	c.line[c.cursor] = char
	c.cursor++
}

// Backspace deletes the character before the cursor, and Delete the one after it.
func (c *Console) Backspace() {
	if c.cursor == 0 {
		return
	}

	c.edited()
	c.line = append(c.line[:c.cursor-1], c.line[c.cursor:]...)
	c.cursor--
}

func (c *Console) Delete() {
	if c.cursor == len(c.line) {
		return
	}

	c.edited()
	c.line = append(c.line[:c.cursor], c.line[c.cursor+1:]...)
}

// Left and Right move the cursor along the line, and Home and End to its ends.
func (c *Console) Left() {
	c.cursor = max(0, c.cursor-1)
}

func (c *Console) Right() {
	c.cursor = min(len(c.line), c.cursor+1)
}

func (c *Console) Home() {
	c.cursor = 0
}

func (c *Console) End() {
	c.cursor = len(c.line)
}

// Older puts the line entered before the one shown in place of it, and Newer the one after,
// ending at the line that was being typed.
func (c *Console) Older() {
	if c.back == len(c.history) {
		return
	}

	if c.back == 0 {
		c.draft = append(c.draft[:0], c.line...)
	}

	c.back++
	c.show([]rune(c.history[len(c.history)-c.back]))
}

func (c *Console) Newer() {
	if c.back == 0 {
		return
	}

	c.back--
	if c.back == 0 {
		c.show(c.draft)
		return
	}

	c.show([]rune(c.history[len(c.history)-c.back]))
}

// Enter takes the line being typed, logs it, and returns it for whoever runs it, which
// then gives the answer to Answer. A line of only spaces is not logged or kept, and an
// entry equal to the one before is logged but is kept once.
func (c *Console) Enter() string {
	line := string(c.line)
	c.line, c.cursor, c.back, c.scrolled = c.line[:0], 0, 0, 0

	if strings.TrimSpace(line) == "" {
		return ""
	}

	if n := len(c.history); n == 0 || c.history[n-1] != line {
		c.history = append(c.history, line)
		if len(c.history) > consoleHistory {
			c.history = c.history[len(c.history)-consoleHistory:]
		}
	}

	c.appendLog("> " + line)
	return line
}

// Answer logs the answer to the line last entered, a line of the log for each of its own.
func (c *Console) Answer(reply string) {
	if reply == "" {
		return
	}

	for _, line := range strings.Split(reply, "\n") {
		c.appendLog(line)
	}
}

// Log returns up to n lines of the log that are in view: the last ones, or the ones
// before them where the log has been scrolled back from its end. The slice is the
// console's.
func (c *Console) Log(n int) []string {
	end := len(c.log) - c.scrolled
	return c.log[max(0, end-n):end]
}

// Scroll moves the view of the log back by n lines, or forward for a negative n, without
// leaving the log. A line entered returns it to the end.
func (c *Console) Scroll(n int) {
	c.scrolled = max(0, min(len(c.log)-1, c.scrolled+n))
}

func (c *Console) appendLog(line string) {
	c.log = append(c.log, line)
	if len(c.log) > consoleLog {
		c.log = c.log[len(c.log)-consoleLog:]
	}
}

// edited makes the line being shown the line being typed: an older line that is changed is
// a new one, and not a change to the history.
func (c *Console) edited() {
	c.back = 0
}

func (c *Console) show(line []rune) {
	c.line = append(c.line[:0], line...)
	c.cursor = len(c.line)
}
