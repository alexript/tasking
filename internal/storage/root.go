package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrRootNotFound = errors.New("project root not found")

var vcsMarkers = []string{".git", ".hg", ".svn"}
var projectMarkers = []string{
	"go.mod",
	"Cargo.toml",
	"package.json",
	"pyproject.toml",
	"pom.xml",
	"build.gradle",
	"build.gradle.kts",
	"composer.json",
	"Gemfile",
	"mix.exs",
	"CMakeLists.txt",
}

func ResolveRoot(explicit, start string) (string, error) {
	if explicit != "" {
		return cleanDirectory(explicit)
	}
	return DiscoverRoot(start)
}

func DiscoverRoot(start string) (string, error) {
	current, err := cleanDirectory(start)
	if err != nil {
		return "", err
	}

	var taskingRoot, vcsRoot, manifestRoot string
	for {
		if taskingRoot == "" && exists(filepath.Join(current, ProjectDirName)) {
			taskingRoot = current
		}
		if vcsRoot == "" && hasAnyMarker(current, vcsMarkers) {
			vcsRoot = current
		}
		if manifestRoot == "" && hasAnyMarker(current, projectMarkers) {
			manifestRoot = current
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	for _, root := range []string{taskingRoot, vcsRoot, manifestRoot} {
		if root != "" {
			return root, nil
		}
	}
	return "", fmt.Errorf("%w from %s", ErrRootNotFound, start)
}

func cleanDirectory(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve path %q: %w", path, err)
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return "", fmt.Errorf("inspect path %q: %w", path, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("path %q is not a directory", path)
	}
	return filepath.Clean(absolute), nil
}

func hasAnyMarker(directory string, markers []string) bool {
	for _, marker := range markers {
		if exists(filepath.Join(directory, marker)) {
			return true
		}
	}
	return false
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
