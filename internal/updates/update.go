// Package updates asks the release server whether there is a binary other than the one
// running, and exchanges the running one for it. It imports nothing of the game.
package updates

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// version names what this binary was built as, and is set at link time: the release, such as
// v0.1.2, by the release build (scripts/release-build.sh), and "dev (<commit>)" by
// scripts/run.sh. A build by a bare go command is told nothing and keeps this.
var version = "dev"

// releaseTime is when the release this binary is of was cut, in seconds since the Unix epoch
// as decimal text, and is set at link time by scripts/release-build.sh from the same value
// the manifest of the release holds as "released". It is what makes a release newer or older
// than another: a version is a label and does not sort. A build that was not released holds
// none.
var releaseTime = ""

type Updater struct {
	baseURL        string
	binaryBasename string
	updateChecksum string

	// The versions name the two binaries for the player and decide nothing: whether there is
	// an update is a matter of the checksums alone. The update's is empty when it is not known.
	currentVersion string
	updateVersion  string
}

// NoKeyNotice is what a build that holds no public key says of its check: nothing it finds on
// the server is verified by a signature.
const NoKeyNotice = "this build holds no public key: the update is not verified by a signature"

// NewUpdater asks the release server which binary is current for this platform. An updater
// that found none reports no update. A build with no public key says so to notify, once for
// each check, before the request is made: the game is drawing meanwhile, so the message is
// handed to the caller and not printed.
func NewUpdater(notify func(string)) (*Updater, error) {
	// The check below waits on the network, which gives a game that an update on Windows
	// started the time it takes the game that started it to exit and let go of its binary.
	defer removeOldBinary()

	keys, err := trustedKeys()
	if err != nil {
		return nil, err
	}
	if len(keys) == 0 {
		notify(NoKeyNotice)
	}

	current, err := parseReleaseTime(releaseTime)
	if err != nil {
		return nil, fmt.Errorf("this build's release time: %w", err)
	}
	if len(keys) > 0 && current == 0 {
		return nil, errors.New("this build holds public keys but no release time, so it cannot tell an old release from a new one")
	}

	return newUpdater(releaseURL, keys, current)
}

// parseReleaseTime reads a release time, and returns 0 for none.
func parseReleaseTime(text string) (int64, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, nil
	}

	seconds, err := strconv.ParseInt(text, 10, 64)
	if err != nil || seconds <= 0 {
		return 0, fmt.Errorf("%q is not a positive number of seconds", text)
	}

	return seconds, nil
}

// removeOldBinary removes the binary that an update left beside the running one. Only
// Windows leaves one, where the binary of a running game cannot be removed, so the game it
// restarts into removes it. A binary that cannot be found or removed is left where it is:
// it is in nobody's way, and the next update writes over it.
func removeOldBinary() {
	targetPath, err := os.Executable()
	if err != nil {
		return
	}

	removeOldBinaryOf(targetPath)
}

// removeOldBinaryOf removes the binary an update left beside targetPath, if there is one.
func removeOldBinaryOf(targetPath string) {
	_ = os.Remove(oldBinaryPath(targetPath))
}

// oldBinaryPath returns where the binary that was at targetPath is kept while an update
// puts another there: beside it, as .<name>.old.
func oldBinaryPath(targetPath string) string {
	return filepath.Join(filepath.Dir(targetPath), fmt.Sprintf(".%s.old", filepath.Base(targetPath)))
}

// newUpdater reads the manifest of the release at baseURL. With keys the manifest must be
// signed by one of them, and the checksum of the binary is the one the signed manifest
// holds: the .sum256 file comes from the same server as the binary, so it guards against a
// download cut short and no more. Without keys, which only a build that was not released
// has, nothing is verified and the .sum256 file is what is compared.
//
// current is the release time of the running binary. With keys the signed manifest must
// hold a release time ("released") as well, and one older than current is refused: a
// signature does not expire, so an earlier release put back by whoever holds the server is
// otherwise a valid manifest. One equal to current is the release the game is running, and
// offers nothing. Without keys the times are not compared.
func newUpdater(baseURL string, keys []ed25519.PublicKey, current int64) (*Updater, error) {
	content, err := readFileFromServer(baseURL, ManifestName, checkTimeout)
	if err != nil {
		return nil, err
	}

	if len(keys) > 0 {
		signature, err := readFileFromServer(baseURL, SignatureName, checkTimeout)
		if err != nil {
			return nil, fmt.Errorf("the manifest is not signed: %w", err)
		}

		if err := Verify(keys, content, signature); err != nil {
			return nil, fmt.Errorf("refusing the manifest: %w", err)
		}
	}

	manifest := struct {
		Files    []string
		Version  string
		Released int64
		Sums     map[string]string
	}{}
	if err := json.Unmarshal(content, &manifest); err != nil {
		return nil, fmt.Errorf("malformed manifest: %w", err)
	}

	if len(keys) > 0 {
		if manifest.Released <= 0 {
			return nil, errors.New("refusing the manifest: it holds no release time, so it is from before releases were dated and cannot be told from an old one")
		}
		if manifest.Released < current {
			return nil, fmt.Errorf(
				"refusing the manifest: it is of a release from %s, older than the one this game is running (%s)",
				time.Unix(manifest.Released, 0).UTC().Format(time.RFC3339),
				time.Unix(current, 0).UTC().Format(time.RFC3339),
			)
		}
		if manifest.Released == current {
			// The release this game is, and nothing newer.
			return &Updater{baseURL: baseURL, currentVersion: version}, nil
		}
	}

	expectedPrefix := fmt.Sprintf("lunar-fever-%s-%s", runtime.GOOS, runtime.GOARCH)

	var matches []string
	for _, file := range manifest.Files {
		if strings.HasPrefix(file, expectedPrefix) {
			matches = append(matches, file)
		}
	}

	// A release is a binary and its checksum, whose name is the binary's with a suffix and so
	// sorts after it.
	if len(matches) != 2 {
		return &Updater{baseURL: baseURL, currentVersion: version}, nil
	}

	sort.Strings(matches)

	var checksum string
	if len(keys) > 0 {
		checksum = strings.TrimSpace(manifest.Sums[matches[0]])
		if checksum == "" {
			return nil, fmt.Errorf("the signed manifest holds no checksum of %s", matches[0])
		}
	} else {
		raw, err := readFileFromServer(baseURL, matches[1], checkTimeout)
		if err != nil {
			return nil, err
		}
		checksum = strings.TrimSpace(string(raw))
	}

	return &Updater{
		baseURL:        baseURL,
		binaryBasename: matches[0],
		updateChecksum: checksum,
		currentVersion: version,
		updateVersion:  manifest.Version,
	}, nil
}

// Versions returns the version of the running binary and of the published one. The first
// begins with dev for a build that was not released, and the second is empty for a release
// published before the manifest named its version.
func (u *Updater) Versions() (current, update string) {
	return u.currentVersion, u.updateVersion
}

func (u *Updater) HasUpdate() (bool, error) {
	if u.updateChecksum == "" {
		return false, nil
	}

	// Not os.Args[0], which is what was typed: on Windows that may lack the extension, and
	// anywhere it may be a name found on the path.
	binaryPath, err := os.Executable()
	if err != nil {
		return false, err
	}

	binaryChecksum, err := checksumFromPath(binaryPath)
	if err != nil {
		return false, err
	}

	return binaryChecksum != u.updateChecksum, nil
}

// Update downloads the update, puts it in place of the running binary, and restarts into it.
func (u *Updater) Update() error {
	contents, err := u.Download()
	if err != nil {
		return err
	}

	return u.Install(contents)
}

// Download fetches the update and verifies it against the checksum it was offered. It waits
// on the network, for as long as five minutes, so a game calls it off its own thread and
// then calls Install on it.
func (u *Updater) Download() ([]byte, error) {
	return u.getBinary()
}

// Install puts contents, which Download returned, in place of the running binary and
// restarts into it, which does not return when it works.
func (u *Updater) Install(contents []byte) error {
	targetPath, err := os.Executable()
	if err != nil {
		return err
	}

	if err := replaceBinary(targetPath, contents, os.Rename); err != nil {
		return err
	}

	return restart(targetPath)
}

// replaceBinary puts contents at targetPath. The binary that was there is kept beside it,
// as .<name>.old, until the new one is in place, and is then removed. If the new binary
// cannot be put in place, the old one is put back, so that a failed update leaves a game
// to run. rename is os.Rename, which a test replaces with one that fails.
func replaceBinary(targetPath string, contents []byte, rename func(oldPath, newPath string) error) error {
	updateDir := filepath.Dir(targetPath)
	filename := filepath.Base(targetPath)
	newPath := filepath.Join(updateDir, fmt.Sprintf(".%s.new", filename))
	oldPath := oldBinaryPath(targetPath)

	fmt.Printf("writing new binary %s\n", newPath)
	// The file is closed before it is renamed below, which Windows requires.
	if err := os.WriteFile(newPath, contents, 0755); err != nil {
		return err
	}

	// remove rename target of next rename
	fmt.Printf("removing %s\n", oldPath)
	_ = os.Remove(oldPath)

	// Back up current binary
	fmt.Printf("renaming %s -> %s\n", targetPath, oldPath)
	if err := rename(targetPath, oldPath); err != nil {
		return err
	}

	fmt.Printf("renaming %s -> %s\n", newPath, targetPath)
	if err := rename(newPath, targetPath); err != nil {
		// Nothing is at the path of the game now. The binary that was is put back before
		// the error is returned, and the player is told where it is if it cannot be.
		fmt.Printf("renaming %s -> %s\n", oldPath, targetPath)
		if rollbackErr := rename(oldPath, targetPath); rollbackErr != nil {
			return fmt.Errorf(
				"put the new binary in place: %w; the previous binary could not be put back and is at %s: %w",
				err, oldPath, rollbackErr,
			)
		}

		return fmt.Errorf("put the new binary in place, so the previous one was put back: %w", err)
	}

	// The old binary is the one running. Windows refuses to remove it, and the game this
	// one restarts into does (removeOldBinary). Anywhere else the file goes now and the
	// process keeps what it has loaded of it.
	fmt.Printf("removing %s\n", oldPath)
	_ = os.Remove(oldPath)

	return nil
}

func (u *Updater) getBinary() ([]byte, error) {
	contents, err := readFileFromServer(u.baseURL, u.binaryBasename, downloadTimeout)
	if err != nil {
		return nil, err
	}

	s, err := checksumFromReader(bytes.NewReader(contents))
	if err != nil {
		return nil, err
	}
	if s != u.updateChecksum {
		return nil, fmt.Errorf("mismatched binary checksum")
	}

	return contents, nil
}

// The server redirects plain http and the bare domain here, and a binary that is about to be
// run is not fetched over plain http.
const releaseURL = "https://www.lunarfever.com/assets/"

// The check runs before the main menu is shown, so a server that does not answer must not hold
// the game up. The binary is large and is fetched only when asked for.
const (
	checkTimeout    = 5 * time.Second
	downloadTimeout = 5 * time.Minute
)

// refuseDowngrade is the redirect policy of every request the updater makes: a request made
// over https is not followed to a server that is not, since a binary that is about to be run,
// and the checksum it is verified by, are not fetched in the clear. A server that is reached
// without https to begin with (a test's) may redirect as it likes.
func refuseDowngrade(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}

	if via[0].URL.Scheme == "https" && req.URL.Scheme != "https" {
		return fmt.Errorf("refusing to follow a redirect from %s to %s", via[0].URL.Redacted(), req.URL.Redacted())
	}

	return nil
}

func readFileFromServer(baseURL, filename string, timeout time.Duration) ([]byte, error) {
	client := http.Client{Timeout: timeout, CheckRedirect: refuseDowngrade}

	resp, err := client.Get(baseURL + filename)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// An error page is not the file, and must not be read as a manifest or a checksum.
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: %s", filename, resp.Status)
	}

	return io.ReadAll(resp.Body)
}

func checksumFromPath(path string) (string, error) {
	r, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer r.Close()

	return checksumFromReader(r)
}

func checksumFromReader(r io.Reader) (string, error) {
	sum := sha256.New()
	if _, err := io.Copy(sum, r); err != nil {
		return "", err
	}

	return hex.EncodeToString(sum.Sum(nil)), nil
}
