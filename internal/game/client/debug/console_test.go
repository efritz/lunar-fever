package debug

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func typeLine(c *Console, text string) {
	for _, char := range text {
		c.Type(char)
	}
}

func TestConsoleEditing(t *testing.T) {
	c := NewConsole()
	typeLine(c, "on presure")
	for range 3 {
		c.Left()
	}
	c.Type('s')

	line, cursor := c.Line()
	assert.Equal(t, "on pressure", line)
	assert.Equal(t, 8, cursor)

	c.Backspace()
	c.Delete()
	line, cursor = c.Line()
	assert.Equal(t, "on presre", line)
	assert.Equal(t, 7, cursor)

	c.Home()
	c.Backspace()
	c.Delete()
	line, cursor = c.Line()
	assert.Equal(t, "n presre", line)
	assert.Zero(t, cursor)

	c.End()
	c.Right()
	_, cursor = c.Line()
	assert.Equal(t, len("n presre"), cursor)

	// A character the font cannot draw is not taken
	c.Type('\n')
	c.Type('é')
	line, _ = c.Line()
	assert.Equal(t, "n presre", line)
}

func TestConsoleEnter(t *testing.T) {
	c := NewConsole()
	typeLine(c, "list")
	assert.Equal(t, "list", c.Enter())
	c.Answer("displays\n  [ ] collision")

	line, cursor := c.Line()
	assert.Empty(t, line)
	assert.Zero(t, cursor)
	assert.Equal(t, []string{"> list", "displays", "  [ ] collision"}, c.Log(10))
	assert.Equal(t, []string{"displays", "  [ ] collision"}, c.Log(2))

	// A blank line is not run and not logged
	typeLine(c, "   ")
	assert.Empty(t, c.Enter())
	assert.Len(t, c.Log(10), 3)
}

func TestConsoleHistory(t *testing.T) {
	c := NewConsole()
	for _, line := range []string{"on pressure", "off pressure", "off pressure", "list"} {
		typeLine(c, line)
		c.Enter()
	}

	typeLine(c, "dra")
	c.Older()
	line, cursor := c.Line()
	assert.Equal(t, "list", line)
	assert.Equal(t, 4, cursor)

	c.Older()
	c.Older()
	line, _ = c.Line()
	assert.Equal(t, "on pressure", line, "a line entered twice in a row is kept once")

	c.Older()
	line, _ = c.Line()
	assert.Equal(t, "on pressure", line, "there is nothing before the first")

	c.Newer()
	c.Newer()
	c.Newer()
	line, _ = c.Line()
	assert.Equal(t, "dra", line, "the line that was being typed comes back")

	// An old line that is changed is a new line, and the history is as it was
	c.Older()
	c.Backspace()
	assert.Equal(t, "lis", string(c.line))
	c.Older()
	line, _ = c.Line()
	assert.Equal(t, "list", line)
	assert.Equal(t, []string{"on pressure", "off pressure", "list"}, c.history)
}

func TestConsoleScroll(t *testing.T) {
	c := NewConsole()
	for i := range 10 {
		c.Answer(fmt.Sprint("line ", i))
	}

	assert.Equal(t, []string{"line 8", "line 9"}, c.Log(2))

	c.Scroll(3)
	assert.Equal(t, []string{"line 5", "line 6"}, c.Log(2))

	c.Scroll(100)
	assert.Equal(t, []string{"line 0"}, c.Log(2))

	c.Scroll(-100)
	assert.Equal(t, []string{"line 8", "line 9"}, c.Log(2))

	c.Scroll(5)
	typeLine(c, "x")
	c.Enter()
	assert.Equal(t, "> x", c.Log(1)[0], "a line entered returns the view to the end")
}

func TestConsoleIsBounded(t *testing.T) {
	c := NewConsole()
	for range consoleLog + 50 {
		c.Answer("a")
	}
	assert.Len(t, c.log, consoleLog)

	for i := range consoleHistory + 5 {
		typeLine(c, fmt.Sprint("line ", i))
		c.Enter()
	}
	assert.Len(t, c.history, consoleHistory)
}
