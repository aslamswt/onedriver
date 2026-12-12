// Package pins manages the offline folders of a running mount. It talks to the
// filesystem through extended attributes and has no GUI dependencies.
package pins

import (
	"errors"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/jstaf/onedriver/fs"
)

// Folder is a file or folder that is kept available offline.
type Folder struct {
	Path   string // full path inside the mount
	Name   string // path relative to the mount, for display
	Status string // how much of it has been downloaded
}

// ErrNotRunning means there is no mount at the path that supports pinning.
var ErrNotRunning = errors.New("turn the drive on first")

func getxattr(path string, attr string) (string, error) {
	for {
		size, err := syscall.Getxattr(path, attr, nil)
		if err != nil {
			return "", err
		}
		if size == 0 {
			return "", nil
		}
		buf := make([]byte, size)
		n, err := syscall.Getxattr(path, attr, buf)
		if err == syscall.ERANGE {
			continue // it grew between the two calls
		}
		if err != nil {
			return "", err
		}
		return string(buf[:n]), nil
	}
}

// List returns the offline folders of the drive mounted at mount.
func List(mount string) ([]Folder, error) {
	names, err := getxattr(mount, fs.XattrPins)
	if err != nil {
		return nil, ErrNotRunning
	}
	folders := make([]Folder, 0)
	for _, name := range strings.Split(names, "\n") {
		if name == "" {
			continue
		}
		folder := Folder{Path: filepath.Join(mount, name), Name: strings.TrimPrefix(name, "/")}
		if folder.Name == "" {
			folder.Name = "Entire drive"
		}
		status, err := getxattr(folder.Path, fs.XattrStatus)
		if err != nil {
			status = "status unavailable"
		}
		folder.Status = strings.TrimPrefix(status, "pinned, ")
		folders = append(folders, folder)
	}
	return folders, nil
}

// Contains reports whether path is the mount or something inside it.
func Contains(mount string, path string) bool {
	rel, err := filepath.Rel(mount, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, "../")
}

// Add keeps a folder available offline.
func Add(path string) error {
	return syscall.Setxattr(path, fs.XattrPinned, []byte("1"), 0)
}

// Remove stops keeping a folder available offline.
func Remove(path string) error {
	return syscall.Setxattr(path, fs.XattrPinned, []byte("0"), 0)
}
