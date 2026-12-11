// Command soundgen writes the placeholder sounds in assets/sounds.
//
// Every sound is synthesized from sine waves and seeded noise, so the files are ours to
// use, are the same on every run, and carry no license. They are a stand-in for real
// recordings and are meant to be replaced one by one: the game asks for a sound by name.
//
// The files are not committed. scripts/generate.sh runs this, as do check.sh and CI, and
// docs/reference/conventions.md says why. By hand, from the root of the repository:
//
//	go -C dev/soundgen run . ../../assets/sounds
package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
)

// sampleRate is that of every file: mono, 16-bit, so the engine can place a sound itself.
const sampleRate = 44100

type sound struct {
	name     string
	describe string
	render   func(n *noise) []float64
}

var sounds = []sound{
	{"breach", "a wall giving way: a low boom over a burst of noise, then air going out", breach},
	{"explosion", "a charge going off: a heavier boom with a crack at the front", explosion},
	{"fuse_tick", "a charge counting down: one short high tick", fuseTick},
	{"hurt", "a scientist hit: a short dull thud with a falling grunt", hurt},
	{"death", "a scientist falling: a slow fall in pitch, fading out", death},
	{"thud", "two bodies meeting: a very short low knock", thud},
	{"hiss", "air through a hole, 1.5 seconds that join up with themselves to be looped", hiss},
	{"siren", "a raised alarm: a high tone and a lower one by turns, 1 second that joins up with itself to be looped", siren},
	{"door_open", "a door sliding open: a short rising whoosh of noise under a low motor note", doorOpen},
	{"door_shut", "a door shutting: a short falling whoosh ending in a low clunk", doorShut},
	{"door_refused", "a door that will not open: two short flat buzzes", doorRefused},
	{"suit_rustle", "a suit put on, taken off, or its helmet opened: a short scuff of cloth", suitRustle},
	{"suit_seal", "a helmet shut: a click, then a short hiss of air filling the suit", suitSeal},
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: soundgen <output directory>")
		os.Exit(2)
	}

	if err := os.MkdirAll(os.Args[1], 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for i, s := range sounds {
		samples := s.render(newNoise(uint64(i + 1)))
		path := filepath.Join(os.Args[1], s.name+".wav")
		if err := writeWAV(path, normalize(samples, 0.8)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Printf("%-10s %5.2fs  %s\n", s.name, float64(len(samples))/sampleRate, s.describe)
	}
}

func breach(n *noise) []float64 {
	out := make([]float64, seconds(1.6))
	boom := sweep(out, 90, 35, 8)
	burst := n.lowpass(n.white(len(out)), 1800)
	air := n.lowpass(n.white(len(out)), 900)
	for i := range out {
		t := at(i)
		out[i] = 0.9*boom[i]*decay(t, 5) + 0.6*burst[i]*decay(t, 7) + 0.3*air[i]*swell(t, 0.15, 1.6)
	}
	return out
}

func explosion(n *noise) []float64 {
	out := make([]float64, seconds(2.0))
	boom := sweep(out, 70, 28, 5)
	rumble := n.lowpass(n.white(len(out)), 500)
	crack := n.white(len(out))
	for i := range out {
		t := at(i)
		out[i] = 1.0*boom[i]*decay(t, 3.5) + 0.8*rumble[i]*decay(t, 3) + 0.7*crack[i]*decay(t, 40)
	}
	return out
}

func fuseTick(n *noise) []float64 {
	out := make([]float64, seconds(0.09))
	tone := sweep(out, 2200, 1900, 0)
	click := n.white(len(out))
	for i := range out {
		t := at(i)
		out[i] = 0.8*tone[i]*decay(t, 55) + 0.3*click[i]*decay(t, 200)
	}
	return out
}

func hurt(n *noise) []float64 {
	out := make([]float64, seconds(0.35))
	grunt := sweep(out, 210, 120, 2)
	thud := sweep(out, 80, 50, 0)
	body := n.lowpass(n.white(len(out)), 700)
	for i := range out {
		t := at(i)
		out[i] = 0.6*grunt[i]*decay(t, 9) + 0.8*thud[i]*decay(t, 20) + 0.3*body[i]*decay(t, 25)
	}
	return out
}

func death(n *noise) []float64 {
	out := make([]float64, seconds(1.2))
	fall := sweep(out, 320, 55, 0.4)
	breath := n.lowpass(n.white(len(out)), 600)
	for i := range out {
		t := at(i)
		out[i] = 0.8*fall[i]*decay(t, 2.5) + 0.2*breath[i]*decay(t, 4)
	}
	return out
}

func thud(n *noise) []float64 {
	out := make([]float64, seconds(0.12))
	knock := sweep(out, 120, 60, 0)
	scuff := n.lowpass(n.white(len(out)), 1200)
	for i := range out {
		t := at(i)
		out[i] = 0.9*knock[i]*decay(t, 35) + 0.4*scuff[i]*decay(t, 60)
	}
	return out
}

func doorOpen(n *noise) []float64 {
	out := make([]float64, seconds(0.4))
	motor := sweep(out, 90, 150, 0)
	air := n.lowpass(n.white(len(out)), 2500)
	for i := range out {
		t := at(i)
		out[i] = 0.5*motor[i]*swell(t, 0.08, 0.4) + 0.5*air[i]*swell(t, 0.1, 0.4)
	}
	return out
}

func doorShut(n *noise) []float64 {
	out := make([]float64, seconds(0.4))
	motor := sweep(out, 150, 90, 0)
	air := n.lowpass(n.white(len(out)), 2500)
	clunk := sweep(out, 110, 55, 0)
	for i := range out {
		t := at(i)
		out[i] = 0.4*motor[i]*swell(t, 0.02, 0.25) + 0.4*air[i]*swell(t, 0.03, 0.25) + 0.9*clunk[i]*decay(math.Max(0, t-0.24), 30)*step(t, 0.24)
	}
	return out
}

func doorRefused(*noise) []float64 {
	out := make([]float64, seconds(0.32))
	for i := range out {
		t := at(i)
		buzz := math.Sin(2*math.Pi*140*t) + 0.5*math.Sin(2*math.Pi*280*t)
		out[i] = buzz * (decay(math.Mod(t, 0.16), 14) * 0.9)
	}
	return out
}

func suitRustle(n *noise) []float64 {
	out := make([]float64, seconds(0.3))
	cloth := n.lowpass(n.white(len(out)), 4000)
	for i := range out {
		t := at(i)
		// Two strokes of the cloth, the second softer
		out[i] = 0.6*cloth[i]*swell(t, 0.04, 0.16) + 0.4*cloth[i]*swell(math.Max(0, t-0.15), 0.04, 0.15)*step(t, 0.15)
	}
	return out
}

func suitSeal(n *noise) []float64 {
	out := make([]float64, seconds(0.5))
	click := sweep(out, 900, 500, 8)
	air := n.lowpass(n.white(len(out)), 5000)
	for i := range out {
		t := at(i)
		out[i] = 0.8*click[i]*decay(t, 90) + 0.35*air[i]*swell(math.Max(0, t-0.06), 0.1, 0.44)*step(t, 0.06)
	}
	return out
}

// step is 1 from a time on, and 0 before it.
func step(t, from float64) float64 {
	if t < from {
		return 0
	}
	return 1
}

// hiss is noise whose end is cross-faded into its start, so that playing it again from the
// start has no click.
func hiss(n *noise) []float64 {
	const fade = 0.15
	body := n.lowpass(n.white(seconds(1.5+fade)), 3500)
	body = n.lowpass(body, 6000) // a second, brighter pass gives it an edge
	out := make([]float64, seconds(1.5))
	f := seconds(fade)
	for i := range out {
		out[i] = body[i]
		if i < f {
			mix := float64(i) / float64(f)
			out[i] = body[i]*math.Sqrt(mix) + body[len(out)+i]*math.Sqrt(1-mix)
		}
	}
	return out
}

// at is the time of a sample, in seconds.
func at(i int) float64 { return float64(i) / sampleRate }

func seconds(s float64) int { return int(s * sampleRate) }

// decay is an envelope that is 1 at the start and falls by a factor of e every 1/rate
// seconds, with a few milliseconds of rise so that it does not click.
func decay(t, rate float64) float64 {
	return math.Min(1, t/0.002) * math.Exp(-rate*t)
}

// swell rises and falls over a sound: up for the first part, and down to nothing.
func swell(t, rise, total float64) float64 {
	if t < rise {
		return t / rise
	}
	return math.Max(0, 1-(t-rise)/(total-rise))
}

// sweep is a sine that glides from one frequency to another over the length of the slice.
// A positive curve glides quickly at first, as a struck thing does, and zero is straight.
func sweep(out []float64, from, to, curve float64) []float64 {
	res := make([]float64, len(out))
	phase := 0.0
	for i := range res {
		x := float64(i) / float64(len(out))
		if curve > 0 {
			x = (1 - math.Exp(-curve*x)) / (1 - math.Exp(-curve))
		}

		phase += 2 * math.Pi * (from + (to-from)*x) / sampleRate
		res[i] = math.Sin(phase)
	}
	return res
}

// noise makes the same white noise on every run.
type noise struct{ rng *rand.Rand }

func newNoise(seed uint64) *noise { return &noise{rand.New(rand.NewPCG(seed, seed))} }

func (n *noise) white(length int) []float64 {
	out := make([]float64, length)
	for i := range out {
		out[i] = n.rng.Float64()*2 - 1
	}
	return out
}

// lowpass is a one-pole filter with its cutoff in Hz, scaled up to make up for what it takes
// from white noise.
func (n *noise) lowpass(in []float64, cutoff float64) []float64 {
	alpha := 1 - math.Exp(-2*math.Pi*cutoff/sampleRate)
	gain := 1 / math.Sqrt(alpha) // a one-pole filter takes about this much from white noise
	out := make([]float64, len(in))
	prev := 0.0
	for i, x := range in {
		prev += alpha * (x - prev)
		out[i] = prev * math.Min(gain, 6)
	}
	return out
}

func normalize(samples []float64, peak float64) []float64 {
	max := 0.0
	for _, s := range samples {
		max = math.Max(max, math.Abs(s))
	}

	out := make([]float64, len(samples))
	for i, s := range samples {
		out[i] = s / max * peak
	}
	return out
}

// writeWAV writes mono 16-bit PCM.
func writeWAV(path string, samples []float64) error {
	dataLen := uint32(len(samples) * 2)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	header := []any{
		[]byte("RIFF"), 36 + dataLen, []byte("WAVE"),
		[]byte("fmt "), uint32(16), uint16(1), uint16(1), uint32(sampleRate), uint32(sampleRate * 2), uint16(2), uint16(16),
		[]byte("data"), dataLen,
	}
	for _, field := range header {
		if err := binary.Write(file, binary.LittleEndian, field); err != nil {
			return err
		}
	}

	pcm := make([]int16, len(samples))
	for i, s := range samples {
		pcm[i] = int16(math.Round(math.Max(-1, math.Min(1, s)) * math.MaxInt16))
	}
	return binary.Write(file, binary.LittleEndian, pcm)
}

// siren is two tones by turns, half a second each: 880 Hz and then 660, each with a little of its
// third overtone to make it hard. Each tone is a whole number of cycles over its half second and
// starts from nothing, so one runs into the next, and the end of the sound into its start when it
// is looped, without a click.
func siren(*noise) []float64 {
	out := make([]float64, seconds(1))
	half := len(out) / 2
	for i := range out {
		frequency, t := 880.0, at(i)
		if i >= half {
			frequency, t = 660, at(i-half)
		}
		out[i] = math.Sin(2*math.Pi*frequency*t) + 0.3*math.Sin(2*math.Pi*3*frequency*t)
	}
	return out
}
