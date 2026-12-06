package updates

import (
	"crypto/ed25519"
	"encoding/json"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// keyPair makes a key pair, and returns the private key as text and the public one parsed.
func keyPair(t *testing.T) (private string, public ed25519.PublicKey, publicText string) {
	t.Helper()

	private, publicText, err := GenerateKey()
	require.NoError(t, err)

	keys, err := ParsePublicKeys(publicText)
	require.NoError(t, err)
	require.Len(t, keys, 1)

	return private, keys[0], publicText
}

func TestSignAndVerify(t *testing.T) {
	private, public, _ := keyPair(t)

	signature, err := Sign(private, []byte("a manifest"))
	require.NoError(t, err)

	assert.NoError(t, Verify([]ed25519.PublicKey{public}, []byte("a manifest"), []byte(signature+"\n")))
	assert.Error(t, Verify([]ed25519.PublicKey{public}, []byte("another manifest"), []byte(signature)))
	assert.Error(t, Verify([]ed25519.PublicKey{public}, []byte("a manifest"), []byte("not base64!")))
	assert.Error(t, Verify([]ed25519.PublicKey{public}, []byte("a manifest"), []byte("AAAA")))
	assert.Error(t, Verify(nil, []byte("a manifest"), []byte(signature)), "no key verifies nothing")
}

func TestVerifyAcceptsAnyKeyOfTheList(t *testing.T) {
	oldPrivate, oldPublic, _ := keyPair(t)
	_, newPublic, _ := keyPair(t)

	signature, err := Sign(oldPrivate, []byte("m"))
	require.NoError(t, err)

	assert.NoError(t, Verify([]ed25519.PublicKey{newPublic, oldPublic}, []byte("m"), []byte(signature)))
	assert.Error(t, Verify([]ed25519.PublicKey{newPublic}, []byte("m"), []byte(signature)))
}

func TestParsePublicKeys(t *testing.T) {
	_, _, one := keyPair(t)
	_, _, two := keyPair(t)

	keys, err := ParsePublicKeys(" " + one + " , " + two + ",")
	require.NoError(t, err)
	assert.Len(t, keys, 2)

	keys, err = ParsePublicKeys("")
	require.NoError(t, err)
	assert.Empty(t, keys)

	_, err = ParsePublicKeys("not base64!")
	assert.Error(t, err)

	_, err = ParsePublicKeys("AAAA")
	assert.Error(t, err)
}

func TestSignRefusesAMalformedKey(t *testing.T) {
	_, err := Sign("AAAA", []byte("m"))
	assert.Error(t, err)
}

func TestABuildWithAMistypedKeyDoesNotVerifyNothing(t *testing.T) {
	old := publicKeys
	t.Cleanup(func() { publicKeys = old })

	publicKeys = "mistyped"
	_, err := trustedKeys()
	assert.Error(t, err)

	publicKeys = ""
	keys, err := trustedKeys()
	require.NoError(t, err)
	assert.Empty(t, keys)
}

// signedRelease serves a release of this platform whose manifest is signed by private.
func signedRelease(t *testing.T, private, binaryContent string) (baseURL, binary string, manifest []byte) {
	t.Helper()

	return signedReleaseAt(t, private, binaryContent, runningRelease+100)
}

// runningRelease is the release time of the game in these tests.
const runningRelease = 1_700_000_000

// signedReleaseAt is signedRelease for a release cut at released.
func signedReleaseAt(t *testing.T, private, binaryContent string, released int64) (baseURL, binary string, manifest []byte) {
	t.Helper()

	binary = "lunar-fever-" + runtime.GOOS + "-" + runtime.GOARCH + "_20260101_000000"

	manifest, err := json.Marshal(map[string]any{
		"version":  "v0.1.2",
		"released": released,
		"files":    []string{binary, binary + ".sum256"},
		"sums":     map[string]string{binary: helloChecksum, binary + ".sum256": "unused"},
	})
	require.NoError(t, err)

	signature, err := Sign(private, manifest)
	require.NoError(t, err)

	baseURL = releaseServer(t, map[string]string{
		ManifestName:  string(manifest),
		SignatureName: signature,
		binary:        binaryContent,
	})

	return baseURL, binary, manifest
}

func TestNewUpdaterTakesASignedManifest(t *testing.T) {
	private, public, _ := keyPair(t)
	baseURL, binary, _ := signedRelease(t, private, "hello world")

	updater, err := newUpdater(baseURL, []ed25519.PublicKey{public}, runningRelease)
	require.NoError(t, err)
	assert.Equal(t, binary, updater.binaryBasename)
	assert.Equal(t, helloChecksum, updater.updateChecksum, "the checksum is the signed one: no .sum256 is fetched")

	contents, err := updater.getBinary()
	require.NoError(t, err)
	assert.Equal(t, "hello world", string(contents))
}

// A manifest whose signature does not verify is refused, however well formed it is.
func TestNewUpdaterRefusesABadSignature(t *testing.T) {
	private, public, _ := keyPair(t)
	otherPrivate, _, _ := keyPair(t)

	binary := "lunar-fever-" + runtime.GOOS + "-" + runtime.GOARCH + "_20260101_000000"
	manifest := `{"version": "v9", "released": 1700000100, "files": ["` + binary + `", "` + binary + `.sum256"], "sums": {"` + binary + `": "` + helloChecksum + `"}}`

	signedByAnother, err := Sign(otherPrivate, []byte(manifest))
	require.NoError(t, err)
	signedByTheOwner, err := Sign(private, []byte("a different manifest"))
	require.NoError(t, err)

	for name, signature := range map[string]string{
		"a key that is not trusted":      signedByAnother,
		"a signature of another message": signedByTheOwner,
		"garbage":                        "garbage",
		"empty":                          "",
	} {
		t.Run(name, func(t *testing.T) {
			baseURL := releaseServer(t, map[string]string{
				ManifestName:  manifest,
				SignatureName: signature,
				binary:        "hello world",
			})

			updater, err := newUpdater(baseURL, []ed25519.PublicKey{public}, runningRelease)
			assert.Nil(t, updater)
			assert.ErrorContains(t, err, "refusing the manifest")
		})
	}
}

// A manifest changed after it was signed is refused: someone who took the server over
// cannot point the update at a binary of theirs.
func TestNewUpdaterRefusesATamperedManifest(t *testing.T) {
	private, public, _ := keyPair(t)
	_, binary, manifest := signedRelease(t, private, "hello world")

	signature, err := Sign(private, manifest)
	require.NoError(t, err)

	baseURL := releaseServer(t, map[string]string{
		ManifestName:  string(manifest) + " ",
		SignatureName: signature,
		binary:        "malware",
	})

	_, err = newUpdater(baseURL, []ed25519.PublicKey{public}, runningRelease)
	assert.ErrorContains(t, err, "refusing the manifest")
}

func TestNewUpdaterRefusesAManifestWithNoSignature(t *testing.T) {
	_, public, _ := keyPair(t)

	baseURL := releaseServer(t, map[string]string{ManifestName: `{"files": []}`})

	_, err := newUpdater(baseURL, []ed25519.PublicKey{public}, runningRelease)
	assert.ErrorContains(t, err, "not signed")
}

// A signed manifest from a release that carried no checksums leaves the binary with nothing
// to be verified by, and the .sum256 of the server is not a substitute.
func TestNewUpdaterRefusesASignedManifestWithoutChecksums(t *testing.T) {
	private, public, _ := keyPair(t)

	binary := "lunar-fever-" + runtime.GOOS + "-" + runtime.GOARCH + "_1"
	manifest := `{"released": 1700000100, "files": ["` + binary + `", "` + binary + `.sum256"]}`
	signature, err := Sign(private, []byte(manifest))
	require.NoError(t, err)

	baseURL := releaseServer(t, map[string]string{
		ManifestName:       manifest,
		SignatureName:      signature,
		binary + ".sum256": helloChecksum,
	})

	_, err = newUpdater(baseURL, []ed25519.PublicKey{public}, runningRelease)
	assert.ErrorContains(t, err, "no checksum")
}

// A signed release older than the one the game runs is an earlier release put back, and is
// refused where its signature is good.
func TestNewUpdaterRefusesAnOlderSignedManifest(t *testing.T) {
	private, public, _ := keyPair(t)
	baseURL, _, _ := signedReleaseAt(t, private, "hello world", runningRelease-1)

	updater, err := newUpdater(baseURL, []ed25519.PublicKey{public}, runningRelease)
	assert.Nil(t, updater)
	assert.ErrorContains(t, err, "refusing the manifest")
	assert.ErrorContains(t, err, "older")
}

func TestNewUpdaterTakesANewerSignedManifest(t *testing.T) {
	private, public, _ := keyPair(t)
	baseURL, binary, _ := signedReleaseAt(t, private, "hello world", runningRelease+1)

	updater, err := newUpdater(baseURL, []ed25519.PublicKey{public}, runningRelease)
	require.NoError(t, err)
	assert.Equal(t, binary, updater.binaryBasename)
	assert.Equal(t, helloChecksum, updater.updateChecksum)
}

// The release the game runs is up to date, whatever the checksum says.
func TestNewUpdaterOffersNothingForTheRunningRelease(t *testing.T) {
	private, public, _ := keyPair(t)
	baseURL, _, _ := signedReleaseAt(t, private, "hello world", runningRelease)

	updater, err := newUpdater(baseURL, []ed25519.PublicKey{public}, runningRelease)
	require.NoError(t, err)

	hasUpdate, err := updater.HasUpdate()
	require.NoError(t, err)
	assert.False(t, hasUpdate)
}

// The release time is covered by the signature: changing it to look newer fails the check.
func TestNewUpdaterRefusesATamperedReleaseTime(t *testing.T) {
	private, public, _ := keyPair(t)
	_, binary, manifest := signedReleaseAt(t, private, "hello world", runningRelease-1000)

	signature, err := Sign(private, manifest)
	require.NoError(t, err)

	tampered := strings.Replace(string(manifest), strconv.Itoa(runningRelease-1000), strconv.Itoa(runningRelease+1000), 1)
	require.NotEqual(t, string(manifest), tampered)

	baseURL := releaseServer(t, map[string]string{
		ManifestName:  tampered,
		SignatureName: signature,
		binary:        "hello world",
	})

	_, err = newUpdater(baseURL, []ed25519.PublicKey{public}, runningRelease)
	assert.ErrorContains(t, err, "refusing the manifest")
}

// A signed manifest from before releases were dated is refused by a game that holds keys.
func TestNewUpdaterRefusesASignedManifestWithoutAReleaseTime(t *testing.T) {
	private, public, _ := keyPair(t)

	binary := "lunar-fever-" + runtime.GOOS + "-" + runtime.GOARCH + "_1"
	manifest := `{"version": "v0.1.1", "files": ["` + binary + `", "` + binary + `.sum256"], "sums": {"` + binary + `": "` + helloChecksum + `"}}`
	signature, err := Sign(private, []byte(manifest))
	require.NoError(t, err)

	baseURL := releaseServer(t, map[string]string{ManifestName: manifest, SignatureName: signature})

	_, err = newUpdater(baseURL, []ed25519.PublicKey{public}, runningRelease)
	assert.ErrorContains(t, err, "no release time")
}

func TestParseReleaseTime(t *testing.T) {
	seconds, err := parseReleaseTime("")
	require.NoError(t, err)
	assert.Zero(t, seconds)

	seconds, err = parseReleaseTime(" 1700000000\n")
	require.NoError(t, err)
	assert.EqualValues(t, 1700000000, seconds)

	for _, bad := range []string{"soon", "-5", "0", "1.5"} {
		_, err = parseReleaseTime(bad)
		assert.Error(t, err, bad)
	}
}
