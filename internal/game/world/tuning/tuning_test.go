package tuning

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type inner struct {
	DustDensity float32
	Cap         int
	hidden      float32
	Name        string
}

type sample struct {
	Motes     inner
	WindMax   float64
	HTTPPort  int32
	Big       int64
	Unrelated []float32
}

func newSample() *sample {
	return &sample{Motes: inner{DustDensity: 2.2, Cap: 8192}, WindMax: 320, HTTPPort: 80, Big: 1}
}

func TestPathsAreSnakeCaseInTheOrderOfTheFields(t *testing.T) {
	assert.Equal(t, []string{"motes.dust_density", "motes.cap", "wind_max", "http_port", "big"}, Paths(newSample()))
	assert.Equal(t, Paths(newSample()), Paths(*newSample()), "a struct as well as a pointer")
}

func TestGetAndSetByPath(t *testing.T) {
	s := newSample()

	value, err := Get(s, "motes.dust_density")
	require.NoError(t, err)
	assert.InDelta(t, 2.2, value, 1e-6)

	require.NoError(t, Set(s, "motes.dust_density", 3.5))
	assert.Equal(t, float32(3.5), s.Motes.DustDensity)
	require.NoError(t, Set(s, "motes.cap", 100))
	assert.Equal(t, 100, s.Motes.Cap)
	require.NoError(t, Set(s, "http_port", 8080))
	assert.Equal(t, int32(8080), s.HTTPPort)

	value, err = Get(s, "motes.cap")
	require.NoError(t, err)
	assert.Equal(t, float64(100), value)
}

func TestAPathThatIsNotANumberIsAnError(t *testing.T) {
	s := newSample()

	for _, path := range []string{"", "motes", "motes.hidden", "motes.name", "unrelated", "motes.dust", "nope.dust_density"} {
		_, err := Get(s, path)
		assert.ErrorIs(t, err, ErrUnknownPath, path)
		assert.ErrorIs(t, Set(s, path, 1), ErrUnknownPath, path)
	}

	_, err := Get(*s, "wind_max")
	assert.Error(t, err, "a struct that is not a pointer cannot be set, and so is not asked")
}

func TestSetRefusesWhatTheFieldCannotHold(t *testing.T) {
	s := newSample()
	before := *newSample()

	nan, inf := zero()/zero(), 1/zero()
	for name, attempt := range map[string]struct {
		path  string
		value float64
	}{
		"not a number":         {"wind_max", nan},
		"infinite":             {"wind_max", inf},
		"a part of a whole":    {"motes.cap", 1.5},
		"a float too large":    {"motes.dust_density", 1e300},
		"an int32 too large":   {"http_port", 1 << 40},
		"an int64 too large":   {"big", 1e30},
		"an int64 too small":   {"big", -1e30},
		"an int64 at its edge": {"big", 1 << 63},
	} {
		assert.Error(t, Set(s, attempt.path, attempt.value), name)
	}

	assert.Equal(t, before, *s, "nothing was changed")
	assert.Zero(t, s.Motes.hidden)
	assert.NoError(t, Set(s, "big", -(1<<63)), "the smallest int64")
}

func zero() float64 { return 0 }

func TestOverlaySetsWhatTheObjectNamesAndNothingElse(t *testing.T) {
	s := newSample()

	require.NoError(t, Overlay(s, []byte(`{"motes": {"dust_density": 4, "cap": 12}, "wind_max": 1e2}`)))
	assert.Equal(t, float32(4), s.Motes.DustDensity)
	assert.Equal(t, 12, s.Motes.Cap)
	assert.Equal(t, float64(100), s.WindMax)
	assert.Equal(t, int32(80), s.HTTPPort, "what is not named is as it was")

	require.NoError(t, Overlay(s, []byte(`{}`)))
	require.NoError(t, Overlay(s, []byte(`{"motes": {}}`)))
}

func TestOverlayChangesNothingWhenAnythingInItIsWrong(t *testing.T) {
	for name, text := range map[string]string{
		"an unknown name":        `{"wind_max": 5, "wind_mxa": 6}`,
		"an unknown nested":      `{"wind_max": 5, "motes": {"dust": 6}}`,
		"a string":               `{"wind_max": "5"}`,
		"a bool":                 `{"wind_max": true}`,
		"null":                   `{"wind_max": null}`,
		"an array":               `{"wind_max": [5]}`,
		"an object for a number": `{"wind_max": {"a": 1}}`,
		"a number for a group":   `{"motes": 5}`,
		"not whole":              `{"wind_max": 5, "motes": {"cap": 1.5}}`,
		"out of range":           `{"http_port": 1e12}`,
		"a name with no number":  `{"unrelated": 1}`,
		"text":                   `not json`,
		"an array at the top":    `[1]`,
		"two objects":            `{} {}`,
		"empty":                  ``,
	} {
		s := newSample()
		assert.Error(t, Overlay(s, []byte(text)), name)
		assert.Equal(t, *newSample(), *s, name)
	}

	err := Overlay(newSample(), []byte(`{"wind_mxa": 6}`))
	assert.True(t, errors.Is(err, ErrUnknownPath))
	assert.ErrorContains(t, err, "wind_mxa")

	err = Overlay(newSample(), []byte(`{"motes": {"dust": 6}}`))
	assert.ErrorContains(t, err, "motes.dust")

	assert.Error(t, Overlay(*newSample(), []byte(`{}`)), "a struct that is not a pointer")
}

func TestClosestAnswersATypoWithWhatWasMeant(t *testing.T) {
	s := newSample()

	assert.Equal(t, []string{"wind_max"}, Closest(s, "wind_mxa", 1))
	assert.Equal(t, []string{"motes.cap", "motes.dust_density"}, Closest(s, "motes.", 2), "what has the text in it comes first, the nearer of them first")
	assert.Equal(t, []string{"wind_max"}, Closest(s, "wind", 1), "what has the text in it comes before what is nearer")
	assert.Len(t, Closest(s, "x", 100), 5, "no more than there are")
	assert.Empty(t, Closest(s, "x", 0))
}

func TestSnakeCase(t *testing.T) {
	for name, want := range map[string]string{
		"DustDensity": "dust_density",
		"WindMax":     "wind_max",
		"HTTPPort":    "http_port",
		"Cap":         "cap",
		"X":           "x",
		"Wake2Drag":   "wake2_drag",
		"A":           "a",
		"ThinAir":     "thin_air",
	} {
		assert.Equal(t, want, snake(name), name)
	}
}

func TestFormatIsAsManyDigitsAsTheTypeNeeds(t *testing.T) {
	s := newSample()
	s.WindMax = 0.1

	for path, want := range map[string]string{
		"motes.dust_density": "2.2",
		"motes.cap":          "8192",
		"wind_max":           "0.1",
		"http_port":          "80",
		"big":                "1",
	} {
		text, err := Format(s, path)
		require.NoError(t, err, path)
		assert.Equal(t, want, text, path)
	}

	_, err := Format(s, "nope")
	assert.ErrorIs(t, err, ErrUnknownPath)
}
