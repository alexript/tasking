package service

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/testutil"
	"github.com/alexript/tasking/internal/ux"
)

func TestWriteUXResourcesRequiresExplicitBinary(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	svc, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	binary := []byte{0x00, 0x01, 0x02, 0xff}
	path := ".agents/skills/ux-researcher/blob.bin"
	if err := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: path, Content: binary}}); err == nil {
		t.Fatal("binary content was written without an explicit binary flag")
	} else if !strings.Contains(err.Error(), "marked as binary") {
		t.Fatalf("error = %v", err)
	}
	if err := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: path, Content: binary, Binary: true}}); err != nil {
		t.Fatalf("declared binary write: %v", err)
	}
	snapshot, err := svc.ReadUXResource(path)
	if err != nil {
		t.Fatalf("ReadUXResource: %v", err)
	}
	if string(snapshot.Content) != string(binary) {
		t.Fatalf("content = %v", snapshot.Content)
	}
	if err := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: ".agents/skills/ux-researcher/notes.md", Content: []byte("# notes\n")}}); err != nil {
		t.Fatalf("text write: %v", err)
	}
}

func TestReadUXResourceRejectsSymlinkEscape(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires privileges on windows")
	}
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	svc, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, svc, ".agents/skills/ux-researcher/SKILL.md", "# Skill\n")
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(svc.Root(), ".agents", "skills", "ux-researcher", "leaked.md")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReadUXResource(".agents/skills/ux-researcher/leaked.md"); err == nil {
		t.Fatal("symlinked resource was read outside the project")
	}
	dirLink := filepath.Join(svc.Root(), ".agents", "skills", "ux-researcher", "reference")
	if err := os.Symlink(filepath.Dir(outside), dirLink); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReadUXResource(".agents/skills/ux-researcher/reference/outside.md"); err == nil {
		t.Fatal("symlinked directory was followed outside the project")
	}
}

func TestListUXResourcesSkipsSymlinksAndReportsTypes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires privileges on windows")
	}
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	svc, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, svc, ".agents/skills/ux-researcher/SKILL.md", "# Skill\n")
	seedUXResource(t, svc, ".agents/skills/ux-researcher/notes.md", "# notes\n")
	binary := []byte{0x00, 0x01}
	seedBinary := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: ".agents/skills/ux-researcher/blob.bin", Content: binary, Binary: true}})
	if seedBinary != nil {
		t.Fatalf("seed binary: %v", seedBinary)
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(svc.Root(), ".agents", "skills", "ux-researcher", "leaked.md")); err != nil {
		t.Fatal(err)
	}
	summaries := svc.ListUXResources(false)
	types := map[string]ux.FileType{}
	for _, summary := range summaries {
		types[summary.Path] = summary.Type
	}
	if len(summaries) != 3 {
		t.Fatalf("summaries = %#v", summaries)
	}
	if types[".agents/skills/ux-researcher/leaked.md"] != "" {
		t.Fatalf("symlink was listed: %#v", summaries)
	}
	if types[".agents/skills/ux-researcher/SKILL.md"] != ux.FileTypeText || types[".agents/skills/ux-researcher/blob.bin"] != ux.FileTypeBinary {
		t.Fatalf("types = %#v", types)
	}
}
