package tui

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/gitcommit"
	"github.com/alexript/tasking/internal/storage"
)

func TestSettingsGitAutoCommitProjectSaveAndReset(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	if !settings.GitAutoCommit.IsChecked() {
		t.Fatal("Git auto-commit default is disabled")
	}
	settings.Scope.SetCurrentOption(1)
	settings.GitAutoCommit.SetChecked(false)
	settings.GitAuthorName.SetText("Project Author")
	settings.GitAuthorEmail.SetText("author@example.test")
	settings.GitCommitterName.SetText("Project Committer")
	settings.GitCommitterEmail.SetText("committer@example.test")
	settings.GitTemplates.SetText("create: 'project create {{.ID}}'\n", true)
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	gitSettings, err := loaded.GitAutoCommit()
	if err != nil {
		t.Fatal(err)
	}
	if gitSettings.Enabled || gitSettings.Author.Name != "Project Author" || gitSettings.Committer.Email != "committer@example.test" || gitSettings.Templates["create"] != "project create {{.ID}}" {
		t.Fatalf("saved Git settings = %#v", gitSettings)
	}
	if loaded.Source(config.GitAutoCommitEnabledKey) != "project" || !strings.Contains(settings.Sources.GetText(true), "git.auto_commit.enabled") {
		t.Fatalf("Git settings sources = %q", settings.Sources.GetText(true))
	}
	projectValues := readProjectSettings(t, filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.ConfigFileName))
	if _, exists := projectValues["theme"]; exists {
		t.Fatalf("unrelated inherited setting was saved: %#v", projectValues)
	}
	settings.ResetKey.SetCurrentOption(3)
	if err := settings.Reset(); err != nil {
		t.Fatal(err)
	}
	loaded, err = config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	gitSettings, _ = loaded.GitAutoCommit()
	if !gitSettings.Enabled || loaded.Source(config.GitAutoCommitEnabledKey) != "default" {
		t.Fatalf("Git reset settings = %#v, source = %q", gitSettings, loaded.Source(config.GitAutoCommitEnabledKey))
	}
	settings.Close()
}

func TestSettingsGitAutoCommitApplySessionDoesNotSave(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	settings.GitAutoCommit.SetChecked(false)
	settings.GitAuthorName.SetText("Session Author")
	if err := settings.ApplySession(); err != nil {
		t.Fatal(err)
	}
	gitSettings, err := app.Config.GitAutoCommit()
	if err != nil {
		t.Fatal(err)
	}
	if gitSettings.Enabled || gitSettings.Author.Name != "Session Author" || app.Config.Source(config.GitAutoCommitEnabledKey) != "session" {
		t.Fatalf("session Git settings = %#v", gitSettings)
	}
	projectValues := readProjectSettings(t, filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.ConfigFileName))
	if _, exists := projectValues["git"]; exists {
		t.Fatalf("session Git settings were persisted: %#v", projectValues)
	}
	settings.Close()
}

func TestSettingsRejectsInvalidGitTemplates(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	settings.GitTemplates.SetText("create: 42\n", true)
	if err := settings.Save(); err == nil {
		t.Fatal("non-string Git template was accepted")
	}
	settings.GitTemplates.SetText("[invalid", true)
	if err := settings.Save(); err == nil {
		t.Fatal("invalid Git template YAML was accepted")
	}
	settings.Close()
}

func TestDiagnosticsShowsGitEffectiveValuesAndSources(t *testing.T) {
	app, _ := newTestApp(t)
	request := domain.CommitRequest{Message: "pending message", Changes: []domain.CommitChange{{Path: ".tasking/file.md", Content: []byte("content")}}}
	entry, err := gitcommit.NewJournal(app.Service.Root()).RecordFailure(storage.ChangeSet{Operation: "create"}, request, errors.New("pending failure"))
	if err != nil {
		t.Fatal(err)
	}
	screen := app.ShowDiagnostics()
	text := screen.Configuration.GetText(true)
	for _, expected := range []string{"git.auto_commit.enabled", "true", "default", "git.auto_commit.author.name", "git.auto_commit.templates", entry.OperationID, "pending", "create"} {
		if !strings.Contains(text, expected) {
			t.Fatalf("Git diagnostics does not contain %q:\n%s", expected, text)
		}
	}
	screen.Close()
}

func TestSettingsGitTemplatePreview(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	settings.GitTemplates.SetText("create: 'editor {{.Operation}} {{.ID}}'\n", true)
	if err := settings.Preview(); err != nil {
		t.Fatal(err)
	}
	text := settings.GitTemplatePreview.GetText(true)
	for _, expected := range []string{"Operation: create", "Source: editor", "editor create TSK-"} {
		if !strings.Contains(text, expected) {
			t.Fatalf("editor preview does not contain %q:\n%s", expected, text)
		}
	}
	settings.GitTemplateOperation.SetCurrentOption(1)
	if err := settings.Preview(); err != nil {
		t.Fatal(err)
	}
	text = settings.GitTemplatePreview.GetText(true)
	if !strings.Contains(text, "Source: default") || !strings.Contains(text, "tasking: update task") {
		t.Fatalf("default preview = %q", text)
	}
	settings.GitTemplateOperation.SetCurrentOption(0)
	settings.GitTemplates.SetText("create: '{{.Unknown}}'\n", true)
	if err := settings.Preview(); err == nil {
		t.Fatal("invalid template preview was accepted")
	}
	settings.Close()
}
