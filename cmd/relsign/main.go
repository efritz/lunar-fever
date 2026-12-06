// Command relsign makes and uses the keys that sign a release (internal/updates).
//
//	relsign generate                 prints a new private key and its public key
//	relsign sign <manifest>          writes <manifest>.sig, signed by $RELEASE_SIGNING_KEY
//	relsign verify <manifest>        checks <manifest>.sig against $RELEASE_PUBLIC_KEYS
//
// Keys are base64 text. It exits 0 when it did what was asked, 1 when what it was asked to
// verify did not verify, and 2 when it could not run.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/efritz/lunar-fever/internal/updates"
)

const (
	signingKeyEnvVar = "RELEASE_SIGNING_KEY"
	publicKeysEnvVar = "RELEASE_PUBLIC_KEYS"
)

// errUnverified is a signature that is not valid, as distinct from a failure to run.
var errUnverified = errors.New("the signature does not verify")

func main() {
	err := run(os.Args[1:], os.Getenv)
	switch {
	case err == nil:
	case errors.Is(err, errUnverified):
		fmt.Fprintln(os.Stderr, "relsign:", err)
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, "relsign:", err)
		os.Exit(2)
	}
}

func run(args []string, getenv func(string) string) error {
	switch {
	case len(args) == 1 && args[0] == "generate":
		return generate()
	case len(args) == 2 && args[0] == "sign":
		return sign(args[1], getenv(signingKeyEnvVar))
	case len(args) == 2 && args[0] == "verify":
		return verify(args[1], getenv(publicKeysEnvVar))
	default:
		return errors.New("usage: relsign generate | sign <manifest> | verify <manifest>")
	}
}

func generate() error {
	private, public, err := updates.GenerateKey()
	if err != nil {
		return err
	}

	fmt.Printf("%s (GitHub secret): %s\n", signingKeyEnvVar, private)
	fmt.Printf("%s (GitHub variable): %s\n", publicKeysEnvVar, public)

	return nil
}

func sign(path, privateKey string) error {
	if privateKey == "" {
		return fmt.Errorf("%s is not set", signingKeyEnvVar)
	}

	manifest, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	signature, err := updates.Sign(privateKey, manifest)
	if err != nil {
		return err
	}

	return os.WriteFile(path+".sig", []byte(signature+"\n"), 0o644)
}

func verify(path, publicKeys string) error {
	keys, err := updates.ParsePublicKeys(publicKeys)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return fmt.Errorf("%s is not set", publicKeysEnvVar)
	}

	manifest, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	signature, err := os.ReadFile(path + ".sig")
	if err != nil {
		return err
	}

	if err := updates.Verify(keys, manifest, signature); err != nil {
		return fmt.Errorf("%w: %v", errUnverified, err)
	}

	return nil
}
