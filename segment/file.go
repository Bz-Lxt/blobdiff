package segment

import (
	"os"
	"path/filepath"
)

// Write stores body as a file named name inside dir. The directory is created
// on demand so callers can write chunks before the tree exists.
func Write(dir, name string, body []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(dir, name+".tmp")
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, name))
}

// Read loads the file named name from dir.
func Read(dir, name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(dir, name))
}

// Remove deletes the file named name from dir. A missing file is not an error
// so the caller can treat removal as idempotent.
func Remove(dir, name string) error {
	err := os.Remove(filepath.Join(dir, name))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// Exists reports whether a file named name is present in dir.
func Exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// Size returns the byte size of the file named name in dir, or zero when the
// file is absent.
func Size(dir, name string) (int64, error) {
	fi, err := os.Stat(filepath.Join(dir, name))
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}
