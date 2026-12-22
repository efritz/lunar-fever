package menu

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/engine/window/view"
	"github.com/efritz/lunar-fever/internal/updates"
)

// checkResult is what the check for an update answered: the offer, which is nil when there is
// no update, or why there is none.
type checkResult struct {
	offer updateOffer
	err   error
}

// StartUpdateCheck asks the release server, off the game's thread, whether there is a binary
// newer than the one running, and returns at once. The main menu offers the update at the
// bottom of its entries when the answer comes and there is one, and says in its notices why
// there is none when the check failed. It is started once, where the program starts, and not
// each time the main menu is made: it waits on the network. It is called from the game's
// thread, and a check that never returns holds nothing: the game does not wait for it, not
// even to quit.
func (s *Screens) StartUpdateCheck() {
	if s.checked != nil {
		return
	}

	// The channel holds the answer until an update takes it, so the goroutine never waits
	// for a menu.
	checked := make(chan checkResult, 1)
	s.checked = checked

	check := s.check
	go func() {
		offer, err := check(s.Note)
		checked <- checkResult{offer, err}
	}()
}

// takeCheck takes the answer of the check if it has come, and does nothing while it has not.
// It is called on the game's thread.
func (s *Screens) takeCheck() {
	select {
	case result := <-s.checked:
		s.checked = nil

		if result.err != nil {
			s.Report(fmt.Errorf("update check: %w", result.err))
		} else if result.offer != nil {
			s.update = result.offer
		}

	default:
	}
}

// checkRelease asks the release server for an update, and returns it only if the binary that
// is published differs from the one running. notify is told what a build says of its check.
func checkRelease(notify func(string)) (updateOffer, error) {
	updater, err := updates.NewUpdater(notify)
	if err != nil {
		return nil, err
	}

	hasUpdate, err := updater.HasUpdate()
	if err != nil || !hasUpdate {
		return nil, err
	}

	return updater, nil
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
	main := &mainDelegate{screens: s}

	menu := NewMenu(s.engineCtx, transition, main)
	menu.SetTitle("LUNAR FEVER", "Infect every scientist before the base is lost.")
	menu.SetNotices(s.Notices)
	menu.AddEntry("Play", s.load(s.Gameplay))
	menu.AddEntry("Tile editor", s.load(s.Editor))
	menu.AddEntry("Controls", func() { s.engineCtx.ViewManager.Add(s.ControlsMenu()) })
	menu.AddChangingEntry(s.playStatsLabel, s.choosePlayStats)
	menu.AddEntry("Exit", s.engineCtx.Quit)

	main.menu = menu
	main.offerUpdate()

	return menu
}

// mainDelegate is what is particular to the main menu: the update. The menu is up before
// the check for one has answered, and the entry that offers it is added at the bottom, under
// Exit, when it has and there is one.
type mainDelegate struct {
	screens *Screens
	menu    *Menu

	// install is the update the menu offers, and nil until it does.
	install *updateInstall
}

// offerUpdate adds the entry of the update if there is one and it is not there yet.
func (d *mainDelegate) offerUpdate() {
	if d.install != nil || d.screens.update == nil {
		return
	}

	d.install = &updateInstall{Context: d.screens.engineCtx, offer: d.screens.update}
	d.menu.AddEntry(updateLabel(d.screens.update.Versions()), d.install.start)
}

func (d *mainDelegate) Init() {}

func (d *mainDelegate) Exit() {}

func (d *mainDelegate) Update(elapsedMs int64, hasFocus bool) {
	d.screens.takeCheck()
	d.offerUpdate()

	if d.install != nil {
		d.install.Update(elapsedMs, hasFocus)
	}
}

func (d *mainDelegate) Render(elapsedMs int64) {
	if d.install != nil {
		d.install.Render(elapsedMs)
	}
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
	// Beside the entry of the update, the last of the menu, which has no room under it above
	// the notices
	x := float32(menuLeft - 16 + entryWidth + 24)
	u.SpriteBatch.DrawText(
		u.Font, x, entriesTop+entryStep*5, Fit(u.Font, u.status, 0.3, constants.DisplayWidth-x-32),
		rendering.WithTextScale(0.3), rendering.WithTextColor(NoteColor(1)),
	)
	u.SpriteBatch.End()
}
