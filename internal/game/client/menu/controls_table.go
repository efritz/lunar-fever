package menu

// Control is a line of the list of controls: what the player presses, and what it does.
type Control struct {
	// Keys is what is pressed, as the list shows it, and Does what that does.
	Keys, Does string

	// Debug is a control of the debug overlay, which the list sets apart from the rest.
	Debug bool

	// Doc is the input of the row in the Playing table of docs/reference/controls.md that
	// says the same, word for word. A test holds the table and the document to each other.
	Doc string

	// Reads names the glfw keys the systems of the game read for it. A test holds them to
	// what the controls systems read, so that a key that is added to the game and not to this
	// table fails it.
	Reads []string
}

// controlsTable is the one list of what the player presses, which the Controls panel of the
// pause and main menus draws and docs/reference/controls.md is checked against. A key that
// is added to the game, or changed, is added or changed here and in that document.
var controlsTable = []Control{
	{Keys: "W A S D", Does: "Walk, facing the mouse", Doc: "`w` `a` `s` `d`", Reads: []string{"KeyW", "KeyA", "KeyS", "KeyD"}},
	{Keys: "Shift", Does: "Hold to walk faster", Doc: "left shift", Reads: []string{"KeyLeftShift"}},
	{Keys: "W S, A D", Does: "In the rover: throttle, steering", Doc: "`w` `s`, `a` `d`", Reads: []string{"KeyW", "KeyS", "KeyA", "KeyD"}},
	{Keys: "Arrows, Wheel", Does: "Pan the camera, zoom", Doc: "arrow keys, mouse wheel", Reads: []string{"KeyLeft", "KeyRight", "KeyUp", "KeyDown"}},
	{Keys: "Space", Does: "Camera to the player", Doc: "space", Reads: []string{"KeySpace"}},
	{Keys: "Hold E", Does: "Choose what to do; let go to do it", Doc: "`e`", Reads: []string{"KeyE"}},
	{Keys: "Q", Does: "Set down the last item", Doc: "`q`", Reads: []string{"KeyQ"}},
	{Keys: "Hold 1-4", Does: "Choose what to do with what is in that place of the inventory; let go to do it", Doc: "`1` to `4`", Reads: []string{"Key1", "Key2", "Key3", "Key4"}},
	{Keys: "H", Does: "Put on a suit, seal or open its helmet", Doc: "`h`", Reads: []string{"KeyH"}},
	{Keys: "F", Does: "Launch a spore, if infected", Doc: "`f`", Reads: []string{"KeyF"}},
	{Keys: "Hold Tab", Does: "Show the objective", Doc: "tab", Reads: []string{"KeyTab"}},
	{Keys: "Esc", Does: "Pause", Doc: "escape", Reads: []string{"KeyEscape"}},

	{Keys: "B", Does: "Hurt the player (cheats)", Debug: true, Doc: "`b`", Reads: []string{"KeyB"}},
	{Keys: "V", Does: "Release poison at the mouse (cheats)", Debug: true, Doc: "`v`", Reads: []string{"KeyV"}},
	{Keys: "Left click", Does: "Send the npcs to the point (cheats)", Debug: true, Doc: "left click"},
	{Keys: "X", Does: "Breach what is under the mouse (breach)", Debug: true, Doc: "`x`", Reads: []string{"KeyX"}},
	{Keys: "P", Does: "Hide or show the debug overlay", Debug: true, Doc: "`p`", Reads: []string{"KeyP"}},
	{Keys: "Backtick", Does: "Open the debug console, and close it", Debug: true, Doc: "backtick", Reads: []string{"KeyGraveAccent"}},
}
