package gitcommit

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/alexript/tasking/internal/domain"
	internalstorage "github.com/alexript/tasking/internal/storage"
	"github.com/go-git/go-billy/v5"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/format/index"
	"github.com/go-git/go-git/v5/plumbing/object"
)

var ErrIndexUpdate = errors.New("git index update failed")

type indexBaseEntry struct {
	Hash   plumbing.Hash
	Mode   filemode.FileMode
	Exists bool
}

func captureIndexBase(repository *gogit.Repository, changes []domain.CommitChange) (map[string]indexBaseEntry, error) {
	base := make(map[string]indexBaseEntry, len(changes))
	head, err := repository.Head()
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return base, nil
	}
	if err != nil {
		return nil, err
	}
	commit, err := repository.CommitObject(head.Hash())
	if err != nil {
		return nil, err
	}
	tree, err := commit.Tree()
	if err != nil {
		return nil, err
	}
	return indexBaseFromTree(tree, changes)
}

func indexBaseFromTree(tree *object.Tree, changes []domain.CommitChange) (map[string]indexBaseEntry, error) {
	base := make(map[string]indexBaseEntry, len(changes))
	for _, change := range changes {
		entry, err := tree.FindEntry(change.Path)
		if errors.Is(err, object.ErrEntryNotFound) || errors.Is(err, object.ErrDirectoryNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		base[change.Path] = indexBaseEntry{Hash: entry.Hash, Mode: entry.Mode, Exists: true}
	}
	return base, nil
}

const indexSyncAttempts = 4

func (c *WorktreeCommitter) synchronizeCommittedIndex(commitHash string, changes []domain.CommitChange, base map[string]indexBaseEntry) error {
	var lastErr error
	for attempt := 0; attempt < indexSyncAttempts; attempt++ {
		err := c.synchronizeCommittedIndexAttempt(commitHash, changes, base)
		if err == nil {
			return nil
		}
		if !errors.Is(err, internalstorage.ErrVersionConflict) {
			return err
		}
		lastErr = err
	}
	return fmt.Errorf("%w: %w", ErrIndexUpdate, lastErr)
}

// synchronizeCommittedIndexAttempt rebuilds the index from the current on-disk
// index instead of an earlier in-memory snapshot, so entries committed by other
// processes between snapshots are never dropped, and compare-and-swap write
// rejects the attempt when another writer slips in between read and write.
func (c *WorktreeCommitter) synchronizeCommittedIndexAttempt(commitHash string, changes []domain.CommitChange, base map[string]indexBaseEntry) error {
	state, err := c.loadIndexSyncState(commitHash)
	if err != nil {
		return err
	}
	updated, err := c.applyCommittedIndexChanges(state, changes, base)
	if err != nil {
		return err
	}
	if !updated {
		return nil
	}
	return writeCommittedIndex(state.path, state.index, state.version)
}

// indexSyncState carries everything an index synchronization attempt loads
// before touching the index.
type indexSyncState struct {
	path    string
	index   *index.Index
	version internalstorage.Version
	tree    *object.Tree
}

// loadIndexSyncState resolves the on-disk index path, its compare-and-swap
// version, the loaded index, and the committed tree to synchronize against.
func (c *WorktreeCommitter) loadIndexSyncState(commitHash string) (*indexSyncState, error) {
	indexPath, err := c.gitIndexPath()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	if err := validateGitIndexForUpdate(indexPath); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	idx, err := c.worktree.Repository.Storer.Index()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	version, err := internalstorage.FileVersion(indexPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	commit, err := c.worktree.Repository.CommitObject(plumbing.NewHash(commitHash))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	tree, err := commit.Tree()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	return &indexSyncState{path: indexPath, index: idx, version: version, tree: tree}, nil
}

// applyCommittedIndexChanges updates the in-memory index entries for the
// committed changes whose worktree files still match the committed content;
// it reports whether the index changed.
func (c *WorktreeCommitter) applyCommittedIndexChanges(state *indexSyncState, changes []domain.CommitChange, base map[string]indexBaseEntry) (bool, error) {
	updated := false
	for _, change := range changes {
		if !cleanIndexEntry(state.index, change.Path, base[change.Path]) {
			continue
		}
		matches, err := c.worktreeMatchesChange(change)
		if err != nil {
			return false, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
		}
		if !matches {
			continue
		}
		if change.Remove {
			if _, err := state.index.Remove(change.Path); err == nil {
				updated = true
			}
			continue
		}
		entry, err := state.tree.FindEntry(change.Path)
		if err != nil {
			return false, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
		}
		if err := updateIndexEntry(state.index, change.Path, entry, c.worktree.Root); err != nil {
			return false, err
		}
		updated = true
	}
	return updated, nil
}

// updateIndexEntry points the index entry at the committed blob and refreshes
// its stat data from the worktree file, adding the entry when missing.
func updateIndexEntry(idx *index.Index, path string, treeEntry *object.TreeEntry, root string) error {
	fullPath := filepath.Join(root, filepath.FromSlash(path))
	info, err := os.Lstat(fullPath)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	indexEntry, err := idx.Entry(path)
	if errors.Is(err, index.ErrEntryNotFound) {
		indexEntry = idx.Add(path)
	} else if err != nil {
		return fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	indexEntry.Hash = treeEntry.Hash
	indexEntry.Mode = treeEntry.Mode
	indexEntry.ModifiedAt = info.ModTime()
	indexEntry.Dev = 0
	indexEntry.Inode = 0
	indexEntry.UID = 0
	indexEntry.GID = 0
	fillIndexEntrySystemInfo(indexEntry, info.Sys())
	if indexEntry.CreatedAt.IsZero() {
		indexEntry.CreatedAt = info.ModTime()
	}
	indexEntry.Size = uint32(info.Size())
	indexEntry.Stage = 0
	return nil
}

// writeCommittedIndex sorts the index entries, drops cached extensions, and
// writes the index back with a compare-and-swap against the loaded version.
func writeCommittedIndex(path string, idx *index.Index, version internalstorage.Version) error {
	sort.Slice(idx.Entries, func(i, j int) bool {
		if idx.Entries[i].Name != idx.Entries[j].Name {
			return idx.Entries[i].Name < idx.Entries[j].Name
		}
		return idx.Entries[i].Stage < idx.Entries[j].Stage
	})
	idx.Cache = nil
	idx.EndOfIndexEntry = nil
	var data bytes.Buffer
	if err := index.NewEncoder(&data).Encode(idx); err != nil {
		return fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	if _, err := internalstorage.WriteFileAtomic(path, data.Bytes(), &version); err != nil {
		return fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	return nil
}

func (c *WorktreeCommitter) requestedIndexSynchronized(commitHash string, changes []domain.CommitChange) (bool, error) {
	commit, err := c.worktree.Repository.CommitObject(plumbing.NewHash(commitHash))
	if err != nil {
		return false, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	tree, err := commit.Tree()
	if err != nil {
		return false, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	idx, err := c.worktree.Repository.Storer.Index()
	if err != nil {
		return false, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	for _, change := range changes {
		base := indexBaseEntry{}
		entry, err := tree.FindEntry(change.Path)
		if err == nil {
			base = indexBaseEntry{Hash: entry.Hash, Mode: entry.Mode, Exists: true}
		} else if !errors.Is(err, object.ErrEntryNotFound) && !errors.Is(err, object.ErrDirectoryNotFound) {
			return false, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
		}
		if !change.Remove && !base.Exists {
			return false, nil
		}
		if !cleanIndexEntry(idx, change.Path, base) {
			return false, nil
		}
		matches, err := c.worktreeMatchesChange(change)
		if err != nil {
			return false, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
		}
		if !matches {
			return false, nil
		}
	}
	return true, nil
}

func cleanIndexEntry(idx *index.Index, path string, base indexBaseEntry) bool {
	entries := make([]*index.Entry, 0, 1)
	for _, entry := range idx.Entries {
		if entry.Name == path {
			entries = append(entries, entry)
		}
	}
	if !base.Exists {
		return len(entries) == 0
	}
	if len(entries) != 1 {
		return false
	}
	entry := entries[0]
	return entry.Stage == 0 && !entry.SkipWorktree && !entry.IntentToAdd && entry.Hash == base.Hash && entry.Mode == base.Mode
}

func (c *WorktreeCommitter) worktreeMatchesChange(change domain.CommitChange) (bool, error) {
	path := filepath.Join(c.worktree.Root, filepath.FromSlash(change.Path))
	if change.Remove {
		_, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return true, nil
		}
		return false, err
	}
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return bytes.Equal(content, change.Content), nil
}

func (c *WorktreeCommitter) gitIndexPath() (string, error) {
	storage, ok := c.worktree.Repository.Storer.(interface{ Filesystem() billy.Filesystem })
	if !ok {
		return "", errors.New("repository does not expose a filesystem index")
	}
	return filepath.Join(storage.Filesystem().Root(), "index"), nil
}

func acquireGitIndexLock(indexPath string) (func() error, error) {
	lockPath := indexPath + ".lock"
	file, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, fmt.Errorf("lock Git index: %w", err)
	}
	released := false
	return func() error {
		if released {
			return nil
		}
		released = true
		return errors.Join(file.Close(), os.Remove(lockPath))
	}, nil
}

func validateGitIndexForUpdate(indexPath string) error {
	raw, err := os.ReadFile(indexPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return validateLosslessIndexUpdate(raw)
}

func validateLosslessIndexUpdate(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	if len(data) < 32 || string(data[:4]) != "DIRC" {
		return errors.New("unsupported malformed Git index")
	}
	version := binary.BigEndian.Uint32(data[4:8])
	if version != 2 && version != 3 {
		return fmt.Errorf("unsupported Git index version %d", version)
	}
	limit := len(data) - 20
	offset := 12
	entries := int(binary.BigEndian.Uint32(data[8:12]))
	for range entries {
		if offset+62 > limit {
			return errors.New("unsupported malformed Git index entry")
		}
		flags := binary.BigEndian.Uint16(data[offset+60 : offset+62])
		if flags&0x8000 != 0 {
			return errors.New("unsupported Git index assume-valid flag")
		}
		if flags&0x4000 != 0 {
			return errors.New("unsupported Git index extended flags")
		}
		nameLength := int(flags & 0x0fff)
		if nameLength == 0x0fff {
			nameStart := offset + 62
			terminator := bytes.IndexByte(data[nameStart:limit], 0)
			if terminator < 0 {
				return errors.New("unsupported unterminated Git index entry")
			}
			nameLength = terminator
		}
		entryLength := (62 + nameLength + 8) &^ 7
		if entryLength < 0 || offset+entryLength > limit {
			return errors.New("unsupported malformed Git index entry length")
		}
		offset += entryLength
	}
	for offset < limit {
		if offset+8 > limit {
			return errors.New("unsupported malformed Git index extension")
		}
		signature := string(data[offset : offset+4])
		size := int(binary.BigEndian.Uint32(data[offset+4 : offset+8]))
		if signature != "TREE" && signature != "EOIE" {
			return fmt.Errorf("unsupported Git index extension %s", signature)
		}
		if size < 0 || offset+8+size > limit {
			return errors.New("unsupported malformed Git index extension length")
		}
		offset += 8 + size
	}
	if offset != limit {
		return errors.New("unsupported malformed Git index size")
	}
	return nil
}
