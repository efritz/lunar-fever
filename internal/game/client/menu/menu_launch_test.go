package menu

import (
	"errors"
	"github.com/efritz/lunar-fever/internal/game/client/playstats"
	"testing"
	"time"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/updates"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// launchScreens returns screens whose check for an update waits on release, then answers
// with what the test gave. The check is the only thing that waits: nothing reaches the
// network.
func launchScreens(release chan struct{}, offer updateOffer, err error, notes ...string) (*Screens, *window.Context) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}

	screens := &Screens{engineCtx: engineCtx, playStats: playstats.NewSession(nil)}
	screens.check = func(notify func(string)) (updateOffer, error) {
		for _, note := range notes {
			notify(note)
		}

		<-release
		return offer, err
	}

	return screens, engineCtx
}

// entryLabels is what the entries of a menu say, in order.
func entryLabels(menu *Menu) []string {
	var labels []string
	for _, entry := range menu.entries {
		labels = append(labels, entry.text)
	}

	return labels
}

// awaitEntries updates the menu until it has the given number of entries.
func awaitEntries(t *testing.T, menu *Menu, count int) {
	t.Helper()

	require.Eventually(t, func() bool {
		menu.Update(16, true)
		return len(menu.entries) == count
	}, 5*time.Second, time.Millisecond)
}

// The menu is up, and can be used, while the check is still waiting for the server.
func TestLaunchMenuIsUpBeforeTheUpdateCheckHasAnswered(t *testing.T) {
	release := make(chan struct{})
	defer close(release)

	screens, engineCtx := launchScreens(release, &fakeOffer{}, nil)
	screens.StartUpdateCheck()

	menu := screens.mainMenu(nil)
	menu.Update(16, true)
	menu.Update(16, true)
	assert.Equal(t, []string{"Play", "Tile editor", "Controls", "Share play stats: off", "Exit"}, entryLabels(menu))
	assert.Empty(t, screens.Notices(), "a check that has not answered has said nothing")

	// It is not blocked: the keys work meanwhile, and choosing Exit quits.
	tap(menu, engineCtx, glfw.KeyUp)
	assert.Equal(t, 4, menu.selected)
	tap(menu, engineCtx, glfw.KeyEnter)
}

// The entry of the update is last, under Exit, and is chosen like any other.
func TestUpdateEntryAppearsLastOnceTheCheckFindsOne(t *testing.T) {
	release := make(chan struct{})
	offer := &fakeOffer{release: make(chan struct{})}
	screens, engineCtx := launchScreens(release, offer, nil)
	screens.StartUpdateCheck()

	menu := screens.mainMenu(nil)
	menu.Update(16, true)
	require.Equal(t, []string{"Play", "Tile editor", "Controls", "Share play stats: off", "Exit"}, entryLabels(menu))

	close(release)
	awaitEntries(t, menu, 6)
	assert.Equal(t, []string{"Play", "Tile editor", "Controls", "Share play stats: off", "Exit", "Download update (v1 -> v2)"}, entryLabels(menu))
	assert.Zero(t, menu.selected, "the selection stays where it was")
	assert.Empty(t, screens.Notices())

	// A main menu made after the answer has it from the start, and never twice.
	later := screens.mainMenu(nil)
	later.Update(16, true)
	later.Update(16, true)
	assert.Equal(t, entryLabels(menu), entryLabels(later))

	// It can be chosen by the keys or the mouse.
	close(offer.release)
	x, y := rowPoint(5)
	moveMouse(later, engineCtx, x, y)
	click(later, engineCtx)
	assert.Equal(t, "Downloading update...", later.delegate.(*mainDelegate).install.status)
}

func TestNoUpdateLeavesTheMenuAsItIs(t *testing.T) {
	release := make(chan struct{})
	screens, _ := launchScreens(release, nil, nil)
	screens.StartUpdateCheck()

	menu := screens.mainMenu(nil)
	close(release)

	require.Eventually(t, func() bool {
		menu.Update(16, true)
		return screens.checked == nil
	}, 5*time.Second, time.Millisecond, "the answer is taken")

	assert.Equal(t, []string{"Play", "Tile editor", "Controls", "Share play stats: off", "Exit"}, entryLabels(menu))
	assert.Empty(t, screens.Notices())
}

// A check that fails says so in the menu, where an error is shown, and offers nothing.
func TestFailedCheckIsSaidInTheNotices(t *testing.T) {
	release := make(chan struct{})
	screens, _ := launchScreens(release, nil, errors.New("fetching manifest.json: 503 Service Unavailable"))
	screens.StartUpdateCheck()

	menu := screens.mainMenu(nil)
	close(release)

	require.Eventually(t, func() bool {
		menu.Update(16, true)
		return len(screens.Notices()) > 0
	}, 5*time.Second, time.Millisecond)

	assert.Equal(t, []Notice{{Text: "update check: fetching manifest.json: 503 Service Unavailable", Error: true}}, screens.Notices())
	assert.Equal(t, []string{"Play", "Tile editor", "Controls", "Share play stats: off", "Exit"}, entryLabels(menu))
}

// What a build says of its check is a note, shown as soon as it is said and not when the
// check is over.
func TestNoteOfTheCheckIsShownBeforeItAnswers(t *testing.T) {
	release := make(chan struct{})
	defer close(release)

	screens, _ := launchScreens(release, nil, nil, updates.NoKeyNotice)
	screens.StartUpdateCheck()

	require.Eventually(t, func() bool { return len(screens.Notices()) == 1 }, 5*time.Second, time.Millisecond)
	assert.Equal(t, []Notice{{Text: updates.NoKeyNotice}}, screens.Notices())
}

func TestUpdateCheckIsStartedOnce(t *testing.T) {
	release := make(chan struct{})
	defer close(release)

	asked := make(chan struct{}, 2)
	screens, _ := launchScreens(release, nil, nil)
	screens.check = func(func(string)) (updateOffer, error) {
		asked <- struct{}{}
		<-release
		return nil, nil
	}

	screens.StartUpdateCheck()
	screens.StartUpdateCheck()

	<-asked
	select {
	case <-asked:
		t.Fatal("the release server was asked twice")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestNoticesSayEachThingOnce(t *testing.T) {
	screens := &Screens{}
	screens.Report(errors.New("one"))
	screens.Report(errors.New("one"))
	screens.Note("two")

	assert.Equal(t, []Notice{{Text: "one", Error: true}, {Text: "two"}}, screens.Notices())
}
