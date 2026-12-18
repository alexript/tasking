package service

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/testutil"
)

func TestDocumentOperationsProduceCanonicalCommits(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Unix(1, 0) }
	epic, _ := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	document, err := service.CreateDocument(t.Context(), DocumentCreateInput{EntityID: epic.ID, Title: "Notes", Content: "Initial"})
	if err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 1, "document.create")
	request := fake.Requests()[1]
	if len(request.Changes) != 1 || !strings.Contains(request.Message, string(document.ID)) || !strings.Contains(request.Message, string(epic.ID)) {
		t.Fatalf("document create request = %#v", request)
	}
	title := "Updated notes"
	if _, err := service.UpdateDocument(t.Context(), document.ID, DocumentUpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 2, "document.update")
	if _, err := service.UpdateDocument(t.Context(), document.ID, DocumentUpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 3)
	if err := service.DeleteDocument(t.Context(), document.ID); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 3, "document.delete")
	if err := service.DeleteDocument(t.Context(), document.ID); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 4)
	_, _ = service.GetDocument(document.ID)
	_ = service.ListDocuments(epic.ID)
	assertCommitCount(t, fake, 4)
}

func TestProjectConfigCommitKeysResetAndDisable(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveConfiguration(t.Context(), config.ScopeProject, map[string]any{
		"theme": "dark", "search": map[string]any{"limit": 20},
	}); err != nil {
		t.Fatal(err)
	}
	request := fake.Requests()[0]
	if request.Operation != "config" || strings.Contains(request.Message, "dark") || strings.Contains(request.Message, "20") ||
		!strings.Contains(request.Message, "theme") || !strings.Contains(request.Message, "search.limit") {
		t.Fatalf("config request = %#v", request)
	}
	if _, err := service.SaveConfiguration(t.Context(), config.ScopeProject, map[string]any{"theme": "dark"}); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 1)
	if _, err := service.SaveConfiguration(t.Context(), config.ScopeUser, map[string]any{"theme": "light"}); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 1)

	loaded, err := config.Load(config.LoadOptions{ProjectRoot: service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.ApplyConfig(loaded); err != nil {
		t.Fatal(err)
	}
	if err := service.ResetConfiguration(t.Context(), "search.limit"); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 1, "config")
	if !strings.Contains(fake.Requests()[1].Message, "search.limit") {
		t.Fatalf("reset message = %q", fake.Requests()[1].Message)
	}

	if _, err := service.SaveConfiguration(t.Context(), config.ScopeProject, map[string]any{
		"git": map[string]any{"auto_commit": map[string]any{"enabled": false}},
	}); err != nil {
		t.Fatal(err)
	}
	assertCommitOperation(t, fake, 2, "config")
	loaded, err = config.Load(config.LoadOptions{ProjectRoot: service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.ApplyConfig(loaded); err != nil {
		t.Fatal(err)
	}
	before := len(fake.Requests())
	if _, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "No Git"}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveConfiguration(t.Context(), config.ScopeProject, map[string]any{"theme": "light"}); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, before)
}

func TestConfigTemplateChangeAppliesToNextCommit(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveConfiguration(t.Context(), config.ScopeProject, map[string]any{
		"git": map[string]any{"auto_commit": map[string]any{"templates": map[string]any{"create": "custom {{.Operation}} {{.ID}}"}}},
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.ApplyConfig(loaded); err != nil {
		t.Fatal(err)
	}
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Custom"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(fake.Requests()[1].Message, "custom create "+string(epic.ID)) {
		t.Fatalf("new template message = %q", fake.Requests()[1].Message)
	}
}
