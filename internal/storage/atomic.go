package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

var ErrVersionConflict = errors.New("file version conflict")

const renameAttempts = 6

type Version struct {
	Digest string `json:"digest"`
	Exists bool   `json:"exists"`
}

func FileVersion(path string) (Version, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return Version{}, nil
	}
	if err != nil {
		return Version{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return Version{}, fmt.Errorf("hash %s: %w", path, err)
	}
	return Version{Digest: hex.EncodeToString(hash.Sum(nil)), Exists: true}, nil
}

func ReadResourceFile(path string) (Version, []byte, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Version{}, nil, nil
	}
	if err != nil {
		return Version{}, nil, fmt.Errorf("read %s: %w", path, err)
	}
	return VersionOfData(content), content, nil
}

func VersionOfData(data []byte) Version {
	hash := sha256.Sum256(data)
	return Version{Digest: hex.EncodeToString(hash[:]), Exists: true}
}

type ResourceConflict struct {
	Path     string
	Expected Version
	External Version
	Content  []byte
}

func (e *ResourceConflict) Error() string {
	return fmt.Sprintf("file version conflict: %s (expected %s, external %s)", e.Path, versionDigest(e.Expected), versionDigest(e.External))
}

func (e *ResourceConflict) Unwrap() error { return ErrVersionConflict }

func versionDigest(version Version) string {
	if !version.Exists {
		return "missing"
	}
	return version.Digest
}

func newResourceConflict(path string, expected Version) *ResourceConflict {
	conflict := &ResourceConflict{Path: path, Expected: expected}
	if external, content, err := ReadResourceFile(path); err == nil && external.Exists {
		conflict.External = external
		conflict.Content = content
	}
	return conflict
}

func WriteFileAtomic(path string, data []byte, expected *Version) (bool, error) {
	written, _, _, err := writeFileAtomic(path, data, expected)
	return written, err
}

func writeFileAtomic(path string, data []byte, expected *Version) (bool, bool, os.FileMode, error) {
	current, existing, err := ReadResourceFile(path)
	if err != nil {
		return false, current.Exists, 0, err
	}
	if expected != nil && current != *expected {
		return false, current.Exists, 0, newResourceConflict(path, *expected)
	}
	if current.Exists && bytes.Equal(existing, data) {
		return false, true, 0, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, current.Exists, 0, fmt.Errorf("create parent directory: %w", err)
	}

	mode := os.FileMode(0o644)
	if current.Exists {
		info, err := os.Stat(path)
		if err != nil {
			return false, current.Exists, 0, err
		}
		mode = info.Mode().Perm()
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".tasking-*.tmp")
	if err != nil {
		return false, current.Exists, 0, fmt.Errorf("create temporary file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(mode); err != nil {
		temporary.Close()
		return false, current.Exists, 0, err
	}
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return false, current.Exists, 0, fmt.Errorf("write temporary file: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return false, current.Exists, 0, fmt.Errorf("sync temporary file: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return false, current.Exists, 0, fmt.Errorf("close temporary file: %w", err)
	}
	if err := renameWithRetry(temporaryPath, path, runtime.GOOS == "windows", os.Rename, time.Sleep); err != nil {
		return false, current.Exists, 0, fmt.Errorf("replace %s: %w", path, err)
	}
	if runtime.GOOS != "windows" {
		if directory, err := os.Open(filepath.Dir(path)); err == nil {
			err = directory.Sync()
			closeErr := directory.Close()
			if err != nil {
				return false, current.Exists, 0, fmt.Errorf("sync parent directory: %w", err)
			}
			if closeErr != nil {
				return false, current.Exists, 0, closeErr
			}
		}
	}
	return true, current.Exists, mode, nil
}

func renameWithRetry(source, target string, windows bool, rename func(string, string) error, sleep func(time.Duration)) error {
	delay := 10 * time.Millisecond
	var err error
	for attempt := 0; attempt < renameAttempts; attempt++ {
		err = rename(source, target)
		if err == nil || !windows || !os.IsPermission(err) {
			return err
		}
		if attempt+1 < renameAttempts {
			sleep(delay)
			delay *= 2
		}
	}
	return err
}

func WriteEntityAtomic(projectRoot string, entity *domain.Entity, expected *Version) (bool, error) {
	_, written, err := WriteEntityResourceAtomic(projectRoot, entity, expected)
	return written, err
}

func WriteEntityResourceAtomic(projectRoot string, entity *domain.Entity, expected *Version) (ResourceChange, bool, error) {
	data, err := MarshalEntity(entity)
	if err != nil {
		return ResourceChange{}, false, err
	}
	return WriteResourceAtomic(projectRoot, EntityPath(projectRoot, entity.ID), data, expected)
}

func WriteResourceAtomic(projectRoot, path string, data []byte, expected *Version) (ResourceChange, bool, error) {
	relative, err := filepath.Rel(projectRoot, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return ResourceChange{}, false, fmt.Errorf("resource path %s is outside project %s", path, projectRoot)
	}
	written, existed, fileMode, err := writeFileAtomic(path, data, expected)
	if err != nil || !written {
		return ResourceChange{}, written, err
	}
	mode := domain.CommitFileModeRegular
	if fileMode.Perm()&0o100 != 0 {
		mode = domain.CommitFileModeExecutable
	}
	kind := ChangeModified
	if !existed {
		kind = ChangeAdded
	}
	return ResourceChange{
		Path: filepath.ToSlash(relative), Kind: kind, Content: append([]byte(nil), data...), Mode: mode,
	}, true, nil
}

func RemovedResourceChange(projectRoot, path string) (ResourceChange, error) {
	relative, err := filepath.Rel(projectRoot, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return ResourceChange{}, fmt.Errorf("resource path %s is outside project %s", path, projectRoot)
	}
	return ResourceChange{Path: filepath.ToSlash(relative), Kind: ChangeRemoved, Mode: domain.CommitFileModeRegular}, nil
}
