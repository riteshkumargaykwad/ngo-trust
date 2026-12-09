package storage

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Local stores files on disk under one base directory.
type Local struct{ base string }

// NewLocal creates the base directory if needed.
func NewLocal(baseDir string) (*Local, error) {
	abs, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &Local{base: abs}, nil
}

// safePath turns a key like "covers/abc.png" into a path that is guaranteed to stay inside
// the base directory (no "..", no absolute paths, no backslashes).
func (l *Local) safePath(key string) (string, error) {
	if key == "" || strings.ContainsAny(key, "\\\x00") || path.IsAbs(key) {
		return "", ErrNotFound
	}
	clean := path.Clean(key)
	if clean != key || clean == "." || strings.HasPrefix(clean, "..") || strings.Contains(clean, "/../") {
		return "", ErrNotFound
	}
	full := filepath.Join(l.base, filepath.FromSlash(clean))
	rel, err := filepath.Rel(l.base, full)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", ErrNotFound
	}
	return full, nil
}

// Save writes the file atomically (temp file, then rename).
func (l *Local) Save(_ context.Context, in SaveInput) (Stored, error) {
	key := path.Join(in.Folder, in.FileName)
	full, err := l.safePath(key)
	if err != nil {
		return Stored{}, fmt.Errorf("invalid storage key %q", key)
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		return Stored{}, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(full), ".upload-*")
	if err != nil {
		return Stored{}, err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(in.Data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return Stored{}, err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return Stored{}, err
	}
	if err := os.Rename(tmpName, full); err != nil {
		_ = os.Remove(tmpName)
		return Stored{}, err
	}
	return Stored{Key: key}, nil
}

// Open returns a reader for the stored file.
func (l *Local) Open(_ context.Context, key string) (Opened, error) {
	full, err := l.safePath(key)
	if err != nil {
		return Opened{}, err
	}
	f, err := os.Open(full)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Opened{}, ErrNotFound
		}
		return Opened{}, err
	}
	return Opened{Reader: f}, nil
}

// Delete removes the file. A missing file is not an error.
func (l *Local) Delete(_ context.Context, key string) error {
	full, err := l.safePath(key)
	if err != nil {
		return nil
	}
	if err := os.Remove(full); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
