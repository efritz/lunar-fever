package menu

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/updates"
)

// CheckForUpdate asks the release server whether there is a binary newer than the one
// running, and has the main menu offer it when there is. It is asked once, where the program
// starts, and not each time the main menu is made: it waits on the network.
func (s *Screens) CheckForUpdate() error {
	updater, err := updates.NewUpdater()
	if err != nil {
		return err
	}

	hasUpdate, err := updater.HasUpdate()
	if err != nil {
		return err
	}

	if hasUpdate {
		s.update = updater
	}

	return nil
}

// updateLabel returns the text of the entry that offers an update from the current version
// to the update's. Without the update's there is no difference to show, and the current one
// is left out when it names the update as well: a release that was built again differs
// without a new name.
// The arrow is spelled in ASCII, which is all the font's atlas holds.
func updateLabel(current, update string) string {
	switch {
	case update == "":
		return "Download update"
	case current == update:
		return fmt.Sprintf("Download update (%s)", update)
	default:
		return fmt.Sprintf("Download update (%s -> %s)", current, update)
	}
}

// updateOffer is a newer binary that the main menu offers, which is what an *updates.Updater
// is for the menu, and what a test replaces.
type updateOffer interface {
	Versions() (current, update string)
	Download() ([]byte, error)
	Install(contents []byte) error
}

// MainMenu returns the menu the game starts in.
func (s *Screens) MainMenu() view.View {
	return s.transition(func(transition *view.Transition) view.View {
		return s.mainMenu(transition)
	})
}

func (s *Screens) mainMenu(transition *view.Transition) *Menu {
	var delegate MenuDelegate
	var install *updateInstall
	if s.update != nil {
		install = &updateInstall{Context: s.engineCtx, offer: s.update}
		delegate = install
	}

	menu := NewMenu(s.engineCtx, transition, delegate)
	if install != nil {
		menu.AddEntry(updateLabel(s.update.Versions()), install.start)
	}
	menu.AddEntry("Play", s.load(s.Gameplay))
	menu.AddEntry("Tile editor", s.load(s.Editor))
	menu.AddEntry("Exit", s.engineCtx.Quit)

	return menu
}

// updateInstall takes the update that the main menu offers, and says in the menu how that is
// going. The download waits on the network, so it is made on a goroutine and the menu goes on
// being drawn; the binary is put in place on the game's thread, where it restarts the game.
// What goes wrong is said in the menu, and the game is left to play.
type updateInstall struct {
	*window.Context
	offer updateOffer

	// result is where the goroutine that downloads leaves how that went, and nil while
	// nothing is being downloaded. It holds one, so the goroutine never waits for a menu
	// that was left meanwhile.
	result chan downloadResult

	// status is what the menu last had to say of the update, and empty before it was chosen.
	status string
}

// downloadResult is what a download returned.
type downloadResult struct {
	contents []byte
	err      error
}

// start begins the download, unless one is under way.
func (u *updateInstall) start() {
	if u.result != nil {
		return
	}

	result := make(chan downloadResult, 1)
	u.result, u.status = result, "Downloading update..."

	go func() {
		contents, err := u.offer.Download()
		result <- downloadResult{contents, err}
	}()
}

func (u *updateInstall) Init() {}

func (u *updateInstall) Exit() {}

// Update puts in place what the download finished with, if it has.
func (u *updateInstall) Update(elapsedMs int64, hasFocus bool) {
	select {
	case downloaded := <-u.result:
		u.result = nil

		if downloaded.err != nil {
			u.status = "Update failed: " + downloaded.err.Error()
			return
		}

		u.status = "Installing update..."
		if err := u.offer.Install(downloaded.contents); err != nil {
			u.status = "Update failed: " + err.Error()
		}

	default:
	}
}

func (u *updateInstall) Render(elapsedMs int64) {
	if u.status == "" {
		return
	}

	u.SpriteBatch.Begin()
	u.SpriteBatch.DrawText(
		u.Font, 128, 128+32*5, u.status,
		rendering.WithTextScale(0.25), rendering.WithTextColor(rendering.Color{1, 1, 1, 0.5}),
	)
	u.SpriteBatch.End()
}
