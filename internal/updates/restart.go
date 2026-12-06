package updates

import (
	"os"
	"os/exec"
)

// restart starts the binary at path with the same arguments and ends this process. The new
// game is a process of its own on every platform: Windows cannot replace a running process
// with another, and macOS cannot either once the process has a window, since a process that
// has been given to the window server by AppKit hangs if it is replaced by exec (a beach ball
// and no window), so exec is not used.
func restart(path string) error {
	if err := startNext(path); err != nil {
		return err
	}

	os.Exit(0)
	return nil
}

// startNext starts the binary at path, with the arguments and the terminal of this game, and
// does not wait for it.
func startNext(path string) error {
	cmd := exec.Command(path, os.Args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	return cmd.Start()
}
