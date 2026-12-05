// Package screenshot plays the real game by script and saves what it draws as images, so that
// something other than a person can see the game. A script is a list of steps, each a time
// and what to do then: press a key, type, move the mouse, breach a wall, show a part of the
// debug overlay, and take a screenshot.
//
// The game is the real one, in a window that is not shown, with no sound and no network. The
// program that runs it is cmd/screenshot, and docs/explanation/client.md says how it is used.
package screenshot
