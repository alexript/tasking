package localetl

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
)

type Store struct {
	Dir string
}

func (s Store) Locales() ([]string, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, fmt.Errorf("read locale directory %s: %w", s.Dir, err)
	}
	var locales []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(s.Dir, entry.Name(), "messages.yml")); err != nil {
			continue
		}
		locales = append(locales, entry.Name())
	}
	sort.Strings(locales)
	if len(locales) == 0 {
		return nil, fmt.Errorf("no locales found in %s", s.Dir)
	}
	return locales, nil
}

func (s Store) Resolve(locale string) error {
	locales, err := s.Locales()
	if err != nil {
		return err
	}
	if !slices.Contains(locales, locale) {
		return fmt.Errorf("unknown locale %q, available: %s", locale, strings.Join(locales, ", "))
	}
	return nil
}

func (s Store) Path(locale string) string {
	return filepath.Join(s.Dir, locale, "messages.yml")
}

func (s Store) Load(locale string) (*Document, error) {
	data, err := os.ReadFile(s.Path(locale))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", s.Path(locale), err)
	}
	document := Parse(data)
	return document, nil
}

func (s Store) Save(locale string, document *Document) (bool, error) {
	path := s.Path(locale)
	data := []byte(document.Serialize())
	current, err := os.ReadFile(path)
	if err == nil && string(current) == string(data) {
		return false, nil
	}
	if err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".messages-*.tmp")
	if err != nil {
		return false, fmt.Errorf("create temporary file for %s: %w", path, err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0o644); err != nil {
		temporary.Close()
		return false, fmt.Errorf("chmod temporary file for %s: %w", path, err)
	}
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return false, fmt.Errorf("write temporary file for %s: %w", path, err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return false, fmt.Errorf("sync temporary file for %s: %w", path, err)
	}
	if err := temporary.Close(); err != nil {
		return false, fmt.Errorf("close temporary file for %s: %w", path, err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return false, fmt.Errorf("replace %s: %w", path, err)
	}
	if runtime.GOOS != "windows" {
		if directory, err := os.Open(filepath.Dir(path)); err == nil {
			err = directory.Sync()
			closeErr := directory.Close()
			if err != nil {
				return false, fmt.Errorf("sync %s: %w", filepath.Dir(path), err)
			}
			if closeErr != nil {
				return false, closeErr
			}
		}
	}
	return true, nil
}
