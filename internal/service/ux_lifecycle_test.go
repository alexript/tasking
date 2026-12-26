package service

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
	"github.com/alexript/tasking/internal/ux"
)

func seedUXResource(t *testing.T, service *Service, path, content string) {
	t.Helper()
	if err := service.WriteUXResources(t.Context(), []UXResourceInput{{Path: path, Content: []byte(content)}}); err != nil {
		t.Fatal(err)
	}
}

func TestListUXResourcesDeterministicOrder(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, service, ".tasking/ux/personas/newcomer.yaml", "id: newcomer\nversion: 1\nname: Newcomer\n")
	seedUXResource(t, service, ".tasking/ux/scenarios/explore.yaml", "id: explore\nversion: 1\ngoal: Explore\nfixture:\n  version: 1\n  entities:\n    - id: epic\n      kind: epic\n      title: Epic\nsuccess_criteria:\n  - id: c1\n    description: Works\n    expected: Works\nmax_steps: 10\n")
	seedUXResource(t, service, ".agents/skills/ux-researcher/SKILL.md", "# Skill\n")

	summaries := service.ListUXResources(false)
	if len(summaries) != 3 {
		t.Fatalf("summaries = %#v", summaries)
	}
	if summaries[0].Kind != ux.ResourcePersona || summaries[0].ID != "newcomer" || summaries[0].Path != ".tasking/ux/personas/newcomer.yaml" {
		t.Fatalf("first summary = %#v", summaries[0])
	}
	if summaries[1].Kind != ux.ResourceScenario || summaries[1].ID != "explore" {
		t.Fatalf("scenario summary = %#v", summaries[1])
	}
	if summaries[2].Kind != ux.ResourceSkill || summaries[2].Path != ".agents/skills/ux-researcher/SKILL.md" {
		t.Fatalf("last summary = %#v", summaries[2])
	}
}

func TestCreateUXResourceRejectsExistingFile(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	path := ".tasking/ux/personas/created.yaml"
	if err := service.CreateUXResource(t.Context(), path, []byte("id: created\nversion: 1\nname: Created\n")); err != nil {
		t.Fatal(err)
	}
	if err := service.CreateUXResource(t.Context(), path, []byte("id: created\nversion: 1\nname: Other\n")); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("second create error = %v", err)
	}
	assertCommitCount(t, fake, 1)
}

func TestDuplicateUXResourcePersona(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	original := ".tasking/ux/personas/newcomer.yaml"
	seedUXResource(t, service, original, "id: newcomer\nversion: 1\nname: Newcomer\ngoals:\n  - Learn\n")

	snapshot, err := service.DuplicateUXResource(t.Context(), original)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Path != ".tasking/ux/personas/newcomer-copy.yaml" {
		t.Fatalf("duplicate path = %q", snapshot.Path)
	}
	if !snapshot.Version.Exists {
		t.Fatalf("duplicate version = %#v", snapshot.Version)
	}
	personas, err := ux.LoadPersonas(service.Root())
	if err != nil {
		t.Fatal(err)
	}
	if len(personas) != 2 {
		t.Fatalf("personas = %#v", personas)
	}
	second := personas[1]
	if second.ID != "newcomer-copy" || second.Version != 1 || second.Name != "Newcomer (copy)" {
		t.Fatalf("duplicate persona = %#v", second)
	}

	if _, err := service.DuplicateUXResource(t.Context(), original); err != nil {
		t.Fatal(err)
	}
	personas, err = ux.LoadPersonas(service.Root())
	if err != nil {
		t.Fatal(err)
	}
	if personas[2].ID != "newcomer-copy-2" {
		t.Fatalf("second duplicate id = %q", personas[2].ID)
	}
	if _, err := service.DuplicateUXResource(t.Context(), ".tasking/ux/personas/missing.yaml"); err == nil {
		t.Fatal("missing resource duplicate was accepted")
	}
}

func TestDuplicateUXResourceSkillFile(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, service, ".agents/skills/ux-researcher/SKILL.md", "# Skill\n")
	snapshot, err := service.DuplicateUXResource(t.Context(), ".agents/skills/ux-researcher/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Path != ".agents/skills/ux-researcher/SKILL-copy.md" {
		t.Fatalf("skill duplicate path = %q", snapshot.Path)
	}
	if string(snapshot.Content) != "# Skill\n" {
		t.Fatalf("skill duplicate content = %q", snapshot.Content)
	}
}

func TestDuplicateUXResourceRejectsInvalidYAML(t *testing.T) {
	base := newTestService(t)
	service, err := OpenWithCommitter(base.Root(), &testutil.FakeCommitter{}, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, service, ".tasking/ux/personas/broken.yaml", "id: broken\nversion: 3\nname: Broken\n")
	if _, err := service.DuplicateUXResource(t.Context(), ".tasking/ux/personas/broken.yaml"); err == nil {
		t.Fatal("invalid persona duplicate was accepted")
	}
}

func TestArchiveAndRestoreUXResource(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	original := ".tasking/ux/personas/newcomer.yaml"
	content := "id: newcomer\nversion: 1\nname: Newcomer\n"
	seedUXResource(t, service, original, content)

	if err := service.ArchiveUXResource(t.Context(), original); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(service.Root(), filepath.FromSlash(original))); !os.IsNotExist(err) {
		t.Fatalf("original still exists after archive: %v", err)
	}
	archived := filepath.Join(service.Root(), storage.ProjectDirName, storage.UXDirName, "archive", storage.PersonasDirName, "newcomer.yaml")
	data, err := os.ReadFile(archived)
	if err != nil || string(data) != content {
		t.Fatalf("archived content = %q, %v", data, err)
	}
	assertCommitOperation(t, fake, 1, "ux.archive")
	request := fake.Requests()[1]
	if len(request.Changes) != 2 {
		t.Fatalf("archive changes = %#v", request.Changes)
	}

	if err := service.ArchiveUXResource(t.Context(), ".tasking/ux/baselines/main.json"); err == nil {
		t.Fatal("baseline archive was accepted")
	}

	restored, err := service.RestoreUXResource(t.Context(), ".tasking/ux/archive/personas/newcomer.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if restored != original {
		t.Fatalf("restored path = %q", restored)
	}
	data, err = os.ReadFile(filepath.Join(service.Root(), filepath.FromSlash(original)))
	if err != nil || string(data) != content {
		t.Fatalf("restored content = %q, %v", data, err)
	}
	if _, err := os.Stat(archived); !os.IsNotExist(err) {
		t.Fatalf("archived copy still exists after restore: %v", err)
	}
	assertCommitOperation(t, fake, 2, "ux.restore")

	if _, err := service.RestoreUXResource(t.Context(), ".tasking/ux/archive/personas/newcomer.yaml"); err == nil {
		t.Fatal("missing archived restore was accepted")
	}
	seedUXResource(t, service, original, content)
	if err := service.ArchiveUXResource(t.Context(), original); err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, service, original, content)
	if _, err := service.RestoreUXResource(t.Context(), ".tasking/ux/archive/personas/newcomer.yaml"); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("restore over existing file error = %v", err)
	}
}

func TestRestoreUXResourceSkillFile(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	original := ".agents/skills/ux-researcher/references/guide.md"
	seedUXResource(t, service, original, "# Guide\n")
	if err := service.ArchiveUXResource(t.Context(), original); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(service.Root(), storage.ProjectDirName, storage.UXDirName, "archive", "skills", "ux-researcher", "references", "guide.md")); err != nil {
		t.Fatalf("archived skill file missing: %v", err)
	}
	restored, err := service.RestoreUXResource(t.Context(), ".tasking/ux/archive/skills/ux-researcher/references/guide.md")
	if err != nil || restored != original {
		t.Fatalf("restored = %q, %v", restored, err)
	}
	if _, err := os.Stat(filepath.Join(service.Root(), storage.ProjectDirName, storage.UXDirName, "archive", "skills", "ux-researcher", "references")); !os.IsNotExist(err) {
		t.Log("empty archived directories remain after restore")
	}
}

func TestArchiveUXResourceRejectsArchivedPath(t *testing.T) {
	base := newTestService(t)
	service, err := OpenWithCommitter(base.Root(), &testutil.FakeCommitter{}, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if err := service.ArchiveUXResource(t.Context(), ".tasking/ux/archive/personas/whatever.yaml"); err == nil {
		t.Fatal("archived path was accepted for archiving")
	}
}

func TestUXResourceSummariesIncludeArchived(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	seedUXResource(t, service, ".tasking/ux/personas/newcomer.yaml", "id: newcomer\nversion: 1\nname: Newcomer\n")
	if err := service.ArchiveUXResource(t.Context(), ".tasking/ux/personas/newcomer.yaml"); err != nil {
		t.Fatal(err)
	}
	active := service.ListUXResources(false)
	if len(active) != 0 {
		t.Fatalf("active summaries = %#v", active)
	}
	all := service.ListUXResources(true)
	if len(all) != 1 || !all[0].Archived || all[0].Path != ".tasking/ux/archive/personas/newcomer.yaml" {
		t.Fatalf("all summaries = %#v", all)
	}
	if all[0].Kind != ux.ResourcePersona || all[0].ID != "newcomer" {
		t.Fatalf("archived summary = %#v", all[0])
	}
	if !strings.HasSuffix(all[0].Path, "newcomer.yaml") {
		t.Fatalf("unexpected archived path %q", all[0].Path)
	}
}
