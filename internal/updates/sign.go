package updates

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// publicKeys is the comma separated list of the base64 ed25519 public keys that a release
// may be signed by, and is set at link time by scripts/release-build.sh. A build that was
// not released holds none, and does not verify what it downloads (see trustedKeys).
var publicKeys = ""

// SignatureName is the file that holds the signature of manifest.json. It does not begin
// with the name of a platform's files, so it is not read as one of them.
const SignatureName = "manifest.json.sig"

// ManifestName is the file that lists a release, which the signature is of.
const ManifestName = "manifest.json"

// trustedKeys returns the keys that a manifest must be signed by one of, and none for a
// build that holds no key. Such a build is a development build: scripts/release-build.sh
// refuses to build without keys, so a released binary always holds some. A key that cannot
// be read is an error and not a build that trusts nothing, so that a mistyped key is not
// read as no verification.
func trustedKeys() ([]ed25519.PublicKey, error) {
	return ParsePublicKeys(publicKeys)
}

// ParsePublicKeys reads a comma separated list of base64 public keys. An empty list is no
// keys.
func ParsePublicKeys(list string) ([]ed25519.PublicKey, error) {
	var keys []ed25519.PublicKey
	for _, entry := range strings.Split(list, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		raw, err := base64.StdEncoding.DecodeString(entry)
		if err != nil {
			return nil, fmt.Errorf("public key %q: %w", entry, err)
		}
		if len(raw) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("public key %q: want %d bytes, have %d", entry, ed25519.PublicKeySize, len(raw))
		}

		keys = append(keys, ed25519.PublicKey(raw))
	}

	return keys, nil
}

// Verify returns nil when signature, the base64 text that Sign made, is a signature of
// message by one of keys.
func Verify(keys []ed25519.PublicKey, message, signature []byte) error {
	if len(keys) == 0 {
		return errors.New("no public key to verify by")
	}

	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(signature)))
	if err != nil {
		return fmt.Errorf("malformed signature: %w", err)
	}
	if len(raw) != ed25519.SignatureSize {
		return fmt.Errorf("malformed signature: want %d bytes, have %d", ed25519.SignatureSize, len(raw))
	}

	for _, key := range keys {
		if ed25519.Verify(key, message, raw) {
			return nil
		}
	}

	return errors.New("the signature is not by a key this game trusts")
}

// GenerateKey makes a key pair, both halves as base64 text: the private one is the 32 byte
// seed, and the public one the 32 byte key.
func GenerateKey() (private, public string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}

	return base64.StdEncoding.EncodeToString(priv.Seed()), base64.StdEncoding.EncodeToString(pub), nil
}

// Sign returns the base64 signature of message by the private key GenerateKey made.
func Sign(private string, message []byte) (string, error) {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(private))
	if err != nil {
		return "", fmt.Errorf("private key: %w", err)
	}
	if len(seed) != ed25519.SeedSize {
		return "", fmt.Errorf("private key: want %d bytes, have %d", ed25519.SeedSize, len(seed))
	}

	return base64.StdEncoding.EncodeToString(ed25519.Sign(ed25519.NewKeyFromSeed(seed), message)), nil
}
