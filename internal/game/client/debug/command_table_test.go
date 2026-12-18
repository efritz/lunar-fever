package debug

import (
	"strings"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/clienttest"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/crew"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// commandsOver returns what a command runs on in the door map: the player stands in the
// bottom left tile, beside a door, and the mouse is at a point.
func commandsOver(t *testing.T, x, y float32) *commandContext {
	t.Helper()

	ctx, _ := clienttest.DoorGameContext(t)
	return &commandContext{World: ctx.World, Overlay: &ctx.Debug, Mouse: math.Vector{X: x, Y: y}}
}

func TestAnUnknownCommandIsNoCommandOfTheTable(t *testing.T) {
	c := commandsOver(t, 0, 0)

	_, ok := runCommand(c, "nope")
	assert.False(t, ok, "it is the displays' to say what is not known")

	_, ok = runCommand(c, "")
	assert.False(t, ok)

	assert.Equal(t, `no display or set is called "nope": list names them`, execute(c.Overlay, "nope"))
}

func TestACommandThatChangesTheGameNeedsTheCheats(t *testing.T) {
	c := commandsOver(t, 0, 0)

	changed := 0
	table := command{Name: "poke", Changes: true, Run: func(*commandContext, []string) string { changed++; return "poked" }}
	tableWithPoke := append(commandTable(), table)

	reply, ok := runIn(tableWithPoke, c, "poke")
	require.True(t, ok)
	assert.Equal(t, "poke changes the game, which needs the cheats display: on cheats", reply)
	assert.Zero(t, changed)

	c.Overlay.Show(client.DebugCheats)
	reply, ok = runIn(tableWithPoke, c, "  POKE ")
	require.True(t, ok)
	assert.Equal(t, "poked", reply)
	assert.Equal(t, 1, changed)

	// A command that only asks answers either way
	c.Overlay.Hide(client.DebugCheats)
	reply, ok = runIn(tableWithPoke, c, "what")
	require.True(t, ok)
	assert.NotEmpty(t, reply)
}

func TestHelpListsEveryCommandOfTheTable(t *testing.T) {
	c := commandsOver(t, 0, 0)

	help, ok := runCommand(c, "help")
	require.True(t, ok)

	for _, entry := range commandTable() {
		assert.Contains(t, help, entry.Usage+" ", entry.Name)
		assert.Contains(t, help, entry.Help, entry.Name)
	}

	for _, line := range []string{"on <name>...", "get [path]...", "set <path> <n>"} {
		assert.Contains(t, help, line)
	}

	again, _ := runCommand(c, "?")
	assert.Equal(t, help, again)
	assert.True(t, strings.HasSuffix(help, consoleNote))
}

func TestEveryCommandOfTheTableIsNamedAndSaysWhatItDoes(t *testing.T) {
	seen := map[string]bool{}
	for _, entry := range commandTable() {
		assert.NotEmpty(t, entry.Name)
		assert.NotEmpty(t, entry.Help, entry.Name)
		assert.NotNil(t, entry.Run, entry.Name)
		assert.True(t, strings.HasPrefix(entry.Usage, entry.Name), entry.Name)
		assert.False(t, seen[entry.Name], "%s is in the table twice", entry.Name)
		seen[entry.Name] = true
	}
}

func TestWhatAnswersWhatIsAtTheMouse(t *testing.T) {
	c := commandsOver(t, 0, 0)
	ctx := c.World

	// The player stands in the bottom left room, with a charge, and the door is beside them
	player, ok := ctx.Controlled()
	require.True(t, ok)
	_, ok = world.CreateCarriedObject(ctx, world.ObjectCharge, player)
	require.True(t, ok)
	world.CreateObject(ctx, world.ObjectCanister, math.Vector{X: 40, Y: 40})
	other := npc.Create(ctx, npc.Spawn{Position: math.Vector{X: 200, Y: 40}, Infected: true})
	_, ok = world.CreateCarriedObject(ctx, world.ObjectCanister, other)
	require.True(t, ok)

	for _, tc := range []struct {
		name  string
		point math.Vector
		want  []string
	}{
		{"the player", math.Vector{X: 96, Y: 96}, []string{"the body you hold, alive, infected, carrying charge", "room 1"}},
		{"an infected scientist", math.Vector{X: 200, Y: 40}, []string{"scientist: alive, infected, strangeness 0, carrying badge, canister", "room 2"}},
		{"an object", math.Vector{X: 42, Y: 38}, []string{"object: canister", "room 1: 4 tiles, pressure 1.00"}},
		{"a door", math.Vector{X: 128, Y: 96}, []string{"door: unlocked, at row 1 column 1"}},
		{"nothing", math.Vector{X: 10, Y: 100}, []string{"nothing near the mouse", "room 1"}},
		{"outside", math.Vector{X: 600, Y: 600}, []string{"nothing near the mouse", "outside: no air"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply, ok := runCommand(&commandContext{World: ctx, Overlay: c.Overlay, Mouse: tc.point}, "what")
			require.True(t, ok)
			for _, want := range tc.want {
				assert.Contains(t, reply, want)
			}
		})
	}
}

func TestWhatSaysTheNameOfAScientist(t *testing.T) {
	c := commandsOver(t, 0, 0)
	ctx := c.World

	player, ok := ctx.Controlled()
	require.True(t, ok)
	world.GiveIdentity(ctx, player, crew.Identity{First: "Ines", Surname: "Varga"}, world.TitlePatientZero)
	assert.Contains(t, describeScientist(ctx, player), "scientist: Patient Zero Ines Varga, the body you hold")

	other := npc.Create(ctx, npc.Spawn{Position: math.Vector{X: 200, Y: 40}, Identity: &crew.Identity{First: "Mateo", Surname: "Okafor"}})
	assert.Contains(t, describeScientist(ctx, other), "scientist: Mateo Okafor, alive")
}

func TestWhatSaysAFallenScientistAndALockedDoorAndAnArmedCharge(t *testing.T) {
	c := commandsOver(t, 0, 0)
	ctx := c.World

	fallen := npc.Create(ctx, npc.Spawn{Position: math.Vector{X: 40, Y: 40}})
	health, ok := ctx.HealthComponentManager.GetComponent(fallen)
	require.True(t, ok)
	health.Health = 0
	assert.Contains(t, describeScientist(ctx, fallen), "fallen")

	assert.Equal(t, "object: charge, armed, 500 ms of fuse", describeObject(&world.ObjectComponent{Kind: world.ObjectCharge, Armed: true, FuseMs: 500}))
	assert.Equal(t, "door: locked, at row 1 column 1", describeDoor(&world.DoorComponent{Locked: true, Edge: clienttest.DoorMapDoor}))
}
