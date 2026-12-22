package menu

import (
	"errors"
	"github.com/efritz/lunar-fever/internal/game/client/playstats"
	"testing"
	"time"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/go-gl/glfw/v3.3/glfw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeOffer is an update whose download waits for the test, and whose download and install
// give the errors a test sets.
type fakeOffer struct {
	release     chan struct{}
	downloadErr error
	installErr  error
	installed   []byte
}

func (o *fakeOffer) Versions() (string, string) { return "v1", "v2" }

func (o *fakeOffer) Download() ([]byte, error) {
	<-o.release
	return []byte("binary"), o.downloadErr
}

func (o *fakeOffer) Install(contents []byte) error {
	o.installed = contents
	return o.installErr
}

// mainMenuWith returns a main menu offering the update, with the entry of the update (the
// last) selected, and the context it is in.
func mainMenuWith(offer *fakeOffer) (*Menu, *updateInstall, *window.Context) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}

	menu := (&Screens{engineCtx: engineCtx, update: offer, playStats: playstats.NewSession(nil)}).mainMenu(nil)
	tap(menu, engineCtx, glfw.KeyUp)

	return menu, menu.delegate.(*mainDelegate).install, engineCtx
}

// awaitUpdateStatus updates the menu until the update says something other than from.
func awaitUpdateStatus(t *testing.T, menu *Menu, install *updateInstall, from string) {
	t.Helper()

	require.Eventually(t, func() bool {
		menu.Update(16, true)
		return install.status != from
	}, 5*time.Second, time.Millisecond)
}

// A download that fails is said in the menu, and does not stop the game.
func TestUpdateThatFailsToDownloadIsSaidInTheMenu(t *testing.T) {
	offer := &fakeOffer{release: make(chan struct{}), downloadErr: errors.New("connection reset")}
	menu, install, engineCtx := mainMenuWith(offer)

	require.NotPanics(t, func() {
		tap(menu, engineCtx, glfw.KeyEnter)
		assert.Equal(t, "Downloading update...", install.status)

		// The download is not on the game's thread: the menu goes on updating meanwhile.
		menu.Update(16, true)
		assert.Equal(t, "Downloading update...", install.status)

		close(offer.release)
		awaitUpdateStatus(t, menu, install, "Downloading update...")
	})

	assert.Equal(t, "Update failed: connection reset", install.status)
	assert.NoError(t, engineCtx.Err())
	assert.Nil(t, offer.installed)
}

func TestUpdateThatFailsToInstallIsSaidInTheMenu(t *testing.T) {
	offer := &fakeOffer{release: make(chan struct{}), installErr: errors.New("put the new binary in place")}
	close(offer.release)
	menu, install, engineCtx := mainMenuWith(offer)

	require.NotPanics(t, func() {
		tap(menu, engineCtx, glfw.KeyEnter)
		awaitUpdateStatus(t, menu, install, "Downloading update...")
	})

	assert.Equal(t, "Update failed: put the new binary in place", install.status)
	assert.Equal(t, []byte("binary"), offer.installed)
	assert.NoError(t, engineCtx.Err())
}

// A second choice of the entry while the download is under way does not start another.
func TestUpdateIsDownloadedOnce(t *testing.T) {
	downloads := 0
	offer := &countingOffer{fakeOffer: fakeOffer{release: make(chan struct{})}, downloads: &downloads}
	menu, install, engineCtx := mainMenuWith(&offer.fakeOffer)
	install.offer = offer

	tap(menu, engineCtx, glfw.KeyEnter)
	tap(menu, engineCtx, glfw.KeyEnter)
	close(offer.release)
	awaitUpdateStatus(t, menu, install, "Downloading update...")

	assert.Equal(t, 1, downloads)
}

type countingOffer struct {
	fakeOffer
	downloads *int
}

func (o *countingOffer) Download() ([]byte, error) {
	*o.downloads++
	return o.fakeOffer.Download()
}
