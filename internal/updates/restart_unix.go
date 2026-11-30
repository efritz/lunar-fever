//go:build !windows

package updates

import (
	"os"
	"syscall"
)

// restart replaces this process with the binary at path, given the same arguments.
func restart(path string) error {
	return syscall.Exec(path, append([]string{path}, os.Args[1:]...), os.Environ())
}
