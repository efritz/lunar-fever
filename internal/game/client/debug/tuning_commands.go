package debug

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/tuning"
)

// closestPaths is how many paths a path that is no number is answered with.
const closestPaths = 3

// tuningCommand runs a line that reads or changes the numbers that tune the world, and returns
// what to answer it with. The flag is false for a line that is not one, which is the displays'
// to run. A number is changed in place, so the world runs on it from the next update.
//
//	get             every number and what it is
//	get <path>...   those numbers
//	set <path> <n>  change one
func tuningCommand(numbers *world.Tuning, line string) (string, bool) {
	fields := strings.Fields(strings.ToLower(line))
	if len(fields) == 0 {
		return "", false
	}

	switch fields[0] {
	case "get":
		return getNumbers(numbers, fields[1:]), true
	case "set":
		return setNumber(numbers, fields[1:]), true
	}

	return "", false
}

// getNumbers answers each of the given paths with its number, one to a line, or every number
// when it is given none. A path that is none is answered with the nearest ones, and the lines
// of the others are still given.
func getNumbers(numbers *world.Tuning, paths []string) string {
	if len(paths) == 0 {
		paths = tuning.Paths(numbers)
	}

	lines := make([]string, 0, len(paths))
	for _, path := range paths {
		lines = append(lines, describe(numbers, path))
	}

	return strings.Join(lines, "\n")
}

// setNumber changes the number at a path and answers with what it is now, or says why it
// cannot.
func setNumber(numbers *world.Tuning, args []string) string {
	if len(args) != 2 {
		return "set what? set <path> <number>: get lists the paths"
	}

	path := args[0]
	value, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return fmt.Sprintf("%q is not a number", args[1])
	}

	if err := tuning.Set(numbers, path, value); err != nil {
		return unknownOr(numbers, path, err)
	}

	return describe(numbers, path)
}

// describe returns the line for a path: the path and its number, or why it has none.
func describe(numbers *world.Tuning, path string) string {
	text, err := tuning.Format(numbers, path)
	if err != nil {
		return unknownOr(numbers, path, err)
	}

	return fmt.Sprintf("%s = %s", path, text)
}

// unknownOr says what an error of the tuning is, and for a path that is none, which paths it
// may have been.
func unknownOr(numbers *world.Tuning, path string, err error) string {
	if !errors.Is(err, tuning.ErrUnknownPath) {
		return err.Error()
	}

	return fmt.Sprintf("no number is called %q: nearest are %s", path, strings.Join(tuning.Closest(numbers, path, closestPaths), ", "))
}
