package level

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/crew"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func populated(level Level, opts ...world.Option) *world.World {
	ctx := world.New(level.TileMap, navmesh.Construct(level.TileMap), opts...)
	Populate(ctx, level)

	return ctx
}

// namesOf returns the full names of the scientists in the order they were made.
func namesOf(ctx *world.World) []string {
	var names []string
	for _, e := range ctx.ScientistCollection.Entities() {
		name, ok := world.FullName(ctx, e)
		if ok {
			names = append(names, name)
		}
	}

	return names
}

// TestTheDefaultCrewAtSeedOneIsFixed is the golden list of the crew of the default level at the
// default seed. It changes only with a change of the pool (crew.FirstNames and crew.Surnames) or of
// the draw, and says that the draw is the same on every machine.
func TestTheDefaultCrewAtSeedOneIsFixed(t *testing.T) {
	ctx := populated(Default())

	assert.Equal(t, goldenDefaultCrew, namesOf(ctx))
}

var goldenDefaultCrew = []string{
	"Oluwaseun Fontaine",
	"Idris Ferreira",
	"Jun Duarte",
	"Yuki Haddad",
	"Leila Nakamura",
	"Camila Varga",
	"Zainab Silva",
	"Mei Tanaka",
	"Teodor Osei",
	"Mirela Obuya",
	"Teodor Bianchi",
	"Kwame Yilmaz",
	"Nikolai Bianchi",
	"Elif Varga",
	"Odalys Duarte",
	"Yuki Sato",
	"Delphine Obuya",
	"Livia Takahashi",
	"Zainab Okafor",
	"Imani Kovac",
	"Livia Mensah",
	"Mirela Okafor",
	"Joaquin Adeyemi",
	"Idris Amari",
	"Tomasz Silva",
	"Thandiwe Amari",
	"Thandiwe Tanaka",
	"Amara Banerjee",
	"Ines Mensah",
	"Henrik Brandt",
	"Sofia Park",
	"Ingrid Delacroix",
	"Delphine Marchetti",
	"Lena Aalto",
	"Leila Rahman",
}

func TestTwoLevelsOfOneSeedHaveOneCrew(t *testing.T) {
	a, b := populated(Default(), world.WithSeed(42)), populated(Default(), world.WithSeed(42))
	assert.Equal(t, namesOf(a), namesOf(b))
	assert.NotEqual(t, namesOf(a), namesOf(populated(Default(), world.WithSeed(43))))
}

func TestEveryScientistOfTheDefaultLevelHasANameAndNobodyRepeats(t *testing.T) {
	level := Default()
	ctx := populated(level)

	names := namesOf(ctx)
	assert.Len(t, names, len(level.Npcs)+1, "the player and each npc")
	assert.Len(t, uniq(names), len(names))
}

func uniq(names []string) map[string]bool {
	set := map[string]bool{}
	for _, name := range names {
		set[name] = true
	}

	return set
}

func TestASpawnThatNamesItsPersonKeepsThemAndRenamesNoOther(t *testing.T) {
	level := Default()
	plain := namesOf(populated(level))

	level.Npcs = append([]npc.Spawn(nil), level.Npcs...)
	named := crew.Identity{First: "Rosa", Surname: "Quill"}
	level.Npcs[1].Identity = &named
	ctx := populated(level)

	names := namesOf(ctx)
	require.Equal(t, len(plain), len(names))

	for i := range names {
		if i == 2 {
			assert.Equal(t, "Rosa Quill", names[i])
		} else {
			assert.Equal(t, plain[i], names[i], "place %d", i)
		}
	}
}

func TestOnlyTheFirstBodyOfThePlayerHasTheTitleAndItsNameIsTheFirstOfTheCrew(t *testing.T) {
	ctx := populated(Default())

	players := ctx.PlayerCollection.Entities()
	require.Len(t, players, 1)

	component, ok := ctx.IdentityComponentManager.GetComponent(players[0])
	require.True(t, ok)
	assert.Equal(t, world.TitlePatientZero, component.Title)
	assert.Equal(t, crew.Draw(ctx.Seed(), 1)[0], component.Identity)

	titled := 0
	for _, e := range ctx.ScientistCollection.Entities() {
		if c, ok := ctx.IdentityComponentManager.GetComponent(e); ok && c.Title != "" {
			titled++
		}
	}
	assert.Equal(t, 1, titled)
}

func TestTheTitleStaysWithTheBodyWhoeverHoldsIt(t *testing.T) {
	ctx := populated(Default())
	first := ctx.PlayerCollection.Entities()[0]

	var other entity.Entity
	for _, e := range ctx.ScientistCollection.Entities() {
		if e != first {
			other = e
			break
		}
	}
	require.True(t, world.Infect(ctx, other))
	require.True(t, world.Possess(ctx, first, other), "the player takes another body")

	component, ok := ctx.IdentityComponentManager.GetComponent(first)
	require.True(t, ok)
	assert.Equal(t, world.TitlePatientZero, component.Title)

	component, ok = ctx.IdentityComponentManager.GetComponent(other)
	require.True(t, ok)
	assert.Empty(t, component.Title)
}

func TestRobotsHaveNoName(t *testing.T) {
	level := Default()
	level.Robots = level.Robots[:0]
	level.Robots = append(level.Robots, level.Player)
	ctx := populated(level)

	for _, robot := range ctx.RobotCollection.Entities() {
		_, ok := world.FullName(ctx, robot)
		assert.False(t, ok)
	}
}
