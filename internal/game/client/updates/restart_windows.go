package updates

import (
	"os"
	"os/exec"
)

// restart starts the binary at path with the same arguments and ends this process. Windows
// cannot replace a running process with another, so the new game is a process of its own.
func restart(path string) error {
	cmd := exec.Command(path, os.Args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	if err := cmd.Start(); err != nil {
		return err
	}

	os.Exit(0)
	return nil
}
