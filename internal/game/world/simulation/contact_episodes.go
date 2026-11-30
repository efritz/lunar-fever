package simulation

import "github.com/efritz/lunar-fever/internal/common/math"

// ContactEpisode is a contiguous run of frames in which the collider touches an
// obstacle or another body.
type ContactEpisode struct {
	FromMs, ToMs int64
	Center       math.Vector
}

func (t Track) ContactEpisodes() []ContactEpisode {
	var episodes []ContactEpisode
	var current *ContactEpisode

	for _, frame := range t.Frames {
		if len(frame.Touching) == 0 && len(frame.TouchingBodies) == 0 {
			// Merge episodes separated by brief gaps so one scrape is one closeup
			if current != nil && frame.TimeMs-current.ToMs > 250 {
				episodes = append(episodes, *current)
				current = nil
			}
			continue
		}

		if current == nil {
			current = &ContactEpisode{FromMs: frame.TimeMs, Center: frame.Position}
		}
		current.ToMs = frame.TimeMs
	}
	if current != nil {
		episodes = append(episodes, *current)
	}

	return episodes
}
