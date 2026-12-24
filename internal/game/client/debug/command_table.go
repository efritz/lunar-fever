package debug

import (
	"fmt"
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// commandContext is what a command of the table works on: the world it asks or changes, the
// overlay, and the point of the world under the mouse, which is how a command names a thing
// (the scientist, object, door, or room nearest it), as the overlay's breach does.
type commandContext struct {
	World   *world.World
	Overlay *client.DebugOverlay
	Mouse   math.Vector

	// Stats is the game's play stats, and nil where the game has none.
	Stats PlayStats
}

// command is one entry of the table of commands. A feature that has a state to set up adds
// the entry that sets it, and its line of help is the entry's: help lists the table.
type command struct {
	// Name is the first word of the line, and Usage the line as it is written, with what it
	// takes. Help is the line help prints for it.
	Name, Usage, Help string

	// Changes is true for a command that changes the game, which needs the cheats display. A
	// command that only asks has it false, and answers always.
	Changes bool

	// Run answers a line of the command, given the words after its name.
	Run func(c *commandContext, args []string) string
}

// commandTable returns the commands, in the order help lists them. It is a function so that
// help, which is one of them, can list the table it is in.
func commandTable() []command {
	return []command{
		{Name: "what", Usage: "what", Help: "what is at the mouse: the scientist, object, door, locker, terminal, alarm, or room", Run: runWhat},
		{Name: "infect", Usage: "infect", Help: "infect the scientist at the mouse", Changes: true, Run: runInfect},
		{Name: "suspect", Usage: "suspect <points>", Help: "set the suspicion of the scientist at the mouse, from 0 to 1000: it watches the body you hold from 800", Changes: true, Run: runSuspect},
		{Name: "strange", Usage: "strange <points>", Help: "set the strangeness of the infected scientist at the mouse, from 0 to 1000: a host left alone is strange from 600", Changes: true, Run: runStrange},
		{Name: "control", Usage: "control", Help: "take control of the infected scientist at the mouse, wherever it is", Changes: true, Run: runControl},
		{Name: "routine", Usage: "routine", Help: "where the routine of the scientist at the mouse is: its role, the step it is at and the next, and whether it is held off", Run: runRoutine},
		{Name: "errand", Usage: "errand <row> <col> [ms]", Help: "send the scientist at the mouse on an errand to a tile, to stand there for ms (2000 if not given); a routine waits it out and goes on at the step it was at", Changes: true, Run: runErrand},
		{Name: "send", Usage: "send", Help: "send every npc, infected or not, to the mouse, as a click sends the infected ones", Changes: true, Run: runSend},
		{Name: "alarm", Usage: "alarm [reset]", Help: "say which alarms are raised; with reset, put every alarm back (needs cheats)", Run: runAlarm},
		{Name: "answer", Usage: "answer", Help: "send the scientist at the mouse to answer the nearest raised alarm, as the nearest npc is sent when one is raised", Changes: true, Run: runAnswer},
		{Name: "clock", Usage: "clock [ms]", Help: "say the world's clock, in game milliseconds; with a number, set it (needs cheats)", Run: runClock},
		{Name: "give", Usage: "give <kind>", Help: "put an object of a kind in the inventory of the body you hold", Changes: true, Run: runGive},
		{Name: "stock", Usage: "stock <kind> [slot]", Help: "put an object of a kind in a slot of the receiving locker or rack at the mouse", Changes: true, Run: runStock},
		{Name: "suit", Usage: "suit [put|seal|open|off]", Help: "put on, seal, open, or take off the suit the body you hold carries, or say its state", Changes: true, Run: runSuit},
		{Name: "load", Usage: "load <kind>", Help: "put a new crate in the cargo of the rover at the mouse", Changes: true, Run: runLoad},
		{Name: "unload", Usage: "unload", Help: "set the crate loaded last down beside the rover at the mouse", Changes: true, Run: runUnload},
		{Name: "empty", Usage: "empty", Help: "take all the air from the room at the mouse", Changes: true, Run: runEmpty},
		{Name: "fill", Usage: "fill", Help: "fill the room at the mouse with air", Changes: true, Run: runFill},
		{Name: "npc", Usage: "npc [infected] [role]", Help: "put an npc at the mouse, infected, and of a role (handler) that keeps its routine from its first step", Changes: true, Run: runNpc},
		{Name: "bay", Usage: "bay [open|close]", Help: "open or shut the rover door at the mouse as its switch does, and say its state", Changes: true, Run: runBay},
		{Name: "smash", Usage: "smash", Help: "wreck the robot at the mouse, as the rover does", Changes: true, Run: runSmash},
		{Name: "stats", Usage: "stats [flush]", Help: "say whether play stats are on, the session, and the batches sent, dropped, and queued; with flush, send what is held now", Run: runStats},
		{Name: "help", Usage: "help", Help: "this", Run: runHelp},
	}
}

// runCommand runs a line that begins with the name of a command of the table, and returns what
// to answer it with. The flag is false for a line that does not, which is the displays' to run.
// A command that changes the game is refused, and says so, unless the cheats display is up.
func runCommand(c *commandContext, line string) (string, bool) {
	return runIn(commandTable(), c, line)
}

// runIn is runCommand over a given table.
func runIn(table []command, c *commandContext, line string) (string, bool) {
	fields := strings.Fields(strings.ToLower(line))
	if len(fields) == 0 {
		return "", false
	}

	if fields[0] == "?" {
		fields[0] = "help"
	}

	for _, entry := range table {
		if entry.Name != fields[0] {
			continue
		}

		if entry.Changes && !c.Overlay.Shows(client.DebugCheats) {
			return fmt.Sprintf("%s changes the game, which needs the cheats display: on cheats", entry.Name), true
		}

		return entry.Run(c, fields[1:]), true
	}

	return "", false
}

// runHelp answers with every line of the console: the displays, the numbers, and the table.
func runHelp(*commandContext, []string) string {
	return consoleHelp + "\n" + tableHelp() + "\n" + consoleNote
}

// tableHelp is the line of help of each command of the table.
func tableHelp() string {
	var lines []string
	for _, entry := range commandTable() {
		help := entry.Help
		if entry.Changes {
			help += " (needs cheats)"
		}

		lines = append(lines, fmt.Sprintf("%-17s %s", entry.Usage, help))
	}

	return strings.Join(lines, "\n")
}
