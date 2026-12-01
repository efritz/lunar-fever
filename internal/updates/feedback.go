package updates

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
)

// feedbackURL is where the release server takes what a player has to say (cmd/server).
const feedbackURL = "https://www.lunarfever.com/feedback"

// SendFeedback sends the release server something the player wrote. With it go the version
// of the running binary and the platform it was built for, and nothing else: nothing of the
// machine, the player, or the game being played. It gives up after as long as the update
// check does.
func SendFeedback(text string) error {
	return sendFeedback(feedbackURL, text)
}

func sendFeedback(url, text string) error {
	body, err := json.Marshal(map[string]string{
		"text":    text,
		"version": version,
		"os":      runtime.GOOS,
		"arch":    runtime.GOARCH,
	})
	if err != nil {
		return err
	}

	client := http.Client{Timeout: checkTimeout}

	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Anything but the answer that it was kept is an error, so that the player is never
	// told that something was sent which was not.
	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("the server answered %s", resp.Status)
	}

	return nil
}
