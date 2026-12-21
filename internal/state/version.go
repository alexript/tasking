package state

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

var ErrStateConflict = errors.New("user state version conflict")

// StateVersion identifies the on-disk content of one user state file.
type StateVersion struct {
	Digest string `json:"digest"`
	Exists bool   `json:"exists"`
}

// StateFileVersion hashes the file content; a missing file yields the zero
// version so callers can use it as an expected value for creation.
func StateFileVersion(path string) (StateVersion, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return StateVersion{}, nil
	}
	if err != nil {
		return StateVersion{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return StateVersion{}, fmt.Errorf("hash %s: %w", path, err)
	}
	return StateVersion{Digest: hex.EncodeToString(hash.Sum(nil)), Exists: true}, nil
}
