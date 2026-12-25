package localetl

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/storage"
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

// Save serializes the document and writes it atomically through the shared
// storage helper: unchanged content is skipped, the batch carries no version
// conflict, and the file keeps its permissions (0o644 for new files).
func (s Store) Save(locale string, document *Document) (bool, error) {
	path := s.Path(locale)
	written, err := storage.WriteFileAtomic(path, []byte(document.Serialize()), nil)
	if err != nil {
		return false, fmt.Errorf("save %s: %w", path, err)
	}
	return written, nil
}
