// Package mount provides K3s-compatible mount operations.

package mount

import (
	"os"
	"os/exec"
)

// Mount mounts a filesystem at a specified mount point.
func Mount(source string, target string, fstype string, options []string) error {
	args := []string{"-t", fstype}
	args = append(args, options...)
	args = append(args, source, target)

	cmd := exec.Command("mount", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Unmount unmounts a filesystem from a specified mount point.
func Unmount(target string) error {
	cmd := exec.Command("umount", target)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}