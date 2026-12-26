package storage

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestEntityResourceAtomicReturnsExactCanonicalChange(t *testing.T) {
	root := t.TempDir()
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", time.Unix(1, 0))
	if err != nil {
		t.Fatal(err)
	}
	entity.Description = "Canonical\r\ntext"
	change, written, err := WriteEntityResourceAtomic(root, entity, &Version{})
	if err != nil || !written {
		t.Fatalf("first write = %#v, %v, %v", change, written, err)
	}
	canonical, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	if change.Kind != ChangeAdded || change.Path != ".tasking/entities/"+string(entity.ID)+".md" || !bytes.Equal(change.Content, canonical) || change.Mode != domain.CommitFileModeRegular {
		t.Fatalf("added change = %#v", change)
	}
	onDisk, err := os.ReadFile(EntityPath(root, entity.ID))
	if err != nil || !bytes.Equal(onDisk, change.Content) {
		t.Fatalf("disk content matches change = %v", err)
	}

	version, err := FileVersion(EntityPath(root, entity.ID))
	if err != nil {
		t.Fatal(err)
	}
	entity.Title = "Updated"
	modified, written, err := WriteEntityResourceAtomic(root, entity, &version)
	if err != nil || !written || modified.Kind != ChangeModified {
		t.Fatalf("modified write = %#v, %v, %v", modified, written, err)
	}
	noop, written, err := WriteEntityResourceAtomic(root, entity, nil)
	if err != nil || written || !reflect.DeepEqual(noop, ResourceChange{}) {
		t.Fatalf("no-op write = %#v, %v, %v", noop, written, err)
	}
}

func TestDocumentResourceAtomicAndChangeSetOrdering(t *testing.T) {
	root := t.TempDir()
	document, err := domain.NewDocument("Document", "TSK-01JEXAMPLE0000000000000", time.Unix(1, 0))
	if err != nil {
		t.Fatal(err)
	}
	documentChange, written, err := WriteDocumentResourceAtomic(root, document, &Version{})
	if err != nil || !written {
		t.Fatalf("document write = %#v, %v, %v", documentChange, written, err)
	}
	entityChange := ResourceChange{Path: ".tasking/entities/B.md", Kind: ChangeModified, Content: []byte("b")}
	removed, err := RemovedResourceChange(root, filepath.Join(root, ProjectDirName, EntitiesDirName, "A.md"))
	if err != nil {
		t.Fatal(err)
	}
	changes := ChangeSet{Operation: "batch", Entities: []domain.ID{"TSK-B"}, Documents: []domain.DocumentID{document.ID}}
	for _, change := range []ResourceChange{entityChange, removed, documentChange} {
		if err := changes.Add(change); err != nil {
			t.Fatal(err)
		}
	}
	if err := changes.Add(entityChange); err == nil {
		t.Fatal("duplicate change path was accepted")
	}
	commitChanges := changes.CommitChanges()
	paths := []string{commitChanges[0].Path, commitChanges[1].Path, commitChanges[2].Path}
	want := []string{".tasking/documents/" + string(document.ID) + ".md", ".tasking/entities/A.md", ".tasking/entities/B.md"}
	if !reflect.DeepEqual(paths, want) || !commitChanges[1].Remove {
		t.Fatalf("commit changes = %#v", commitChanges)
	}
	clone := changes.Clone()
	clone.Changes[0].Content[0] = 'X'
	if changes.Changes[0].Content[0] == 'X' {
		t.Fatal("ChangeSet clone shares canonical content")
	}
}

func TestResourceAtomicRejectsOutsideProjectBeforeWriting(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.md")
	if _, _, err := WriteResourceAtomic(root, outside, []byte("secret"), nil); err == nil {
		t.Fatal("outside resource was accepted")
	}
	if _, err := os.Stat(outside); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("outside resource was written: %v", err)
	}
	if _, err := RemovedResourceChange(root, outside); err == nil {
		t.Fatal("outside removal was accepted")
	}
}
