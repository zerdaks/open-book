package write

import (
	"os"
	"path"
)

// Save writes the files that changed into the vault at dir, and returns how
// many it wrote. It cannot change a file outside the vault.
func Save(dir string, files []File) (int, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return 0, err //nolint:wrapcheck // the error names the folder
	}
	defer func() { _ = root.Close() }()

	written := 0

	for _, f := range files {
		if old, err := root.ReadFile(f.Path); err == nil && string(old) == f.Contents {
			continue
		}

		if err := root.MkdirAll(path.Dir(f.Path), 0o755); err != nil {
			return written, err //nolint:wrapcheck // the error names the folder
		}

		if err := root.WriteFile(f.Path, []byte(f.Contents), 0o644); err != nil {
			return written, err //nolint:wrapcheck // the error names the file
		}

		written++
	}

	return written, nil
}

// Remove removes notes, by their paths within the vault at dir. It cannot
// remove a file outside the vault.
func Remove(dir string, paths []string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err //nolint:wrapcheck // the error names the folder
	}
	defer func() { _ = root.Close() }()

	for _, p := range paths {
		if err := root.Remove(p); err != nil {
			return err //nolint:wrapcheck // the error names the file
		}
	}

	return nil
}
