package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	gogit "github.com/go-git/go-git/v5"
)

func TestGitAutoCommitCLIFlags(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "user"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(root, "system"))
	_, command, values, err := parseFlags([]string{
		"--git-auto-commit=false",
		"--git-author-name", "CLI Author",
		"--git-author-email", "author@example.test",
		"--git-committer-name", "CLI Committer",
		"--git-committer-email", "committer@example.test",
		"--git-template", "create=cli create {{.ID}}",
		"--git-template", "update=cli update {{.ID}}",
		"version",
	})
	if err != nil {
		t.Fatal(err)
	}
	if command != "version" {
		t.Fatalf("command = %q", command)
	}
	loaded, err := config.Load(config.LoadOptions{CLI: values})
	if err != nil {
		t.Fatal(err)
	}
	settings, err := loaded.GitAutoCommit()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Enabled || settings.Author.Name != "CLI Author" || settings.Author.Email != "author@example.test" ||
		settings.Committer.Name != "CLI Committer" || settings.Committer.Email != "committer@example.test" ||
		settings.Templates["create"] != "cli create {{.ID}}" || settings.Templates["update"] != "cli update {{.ID}}" {
		t.Fatalf("CLI Git settings = %#v", settings)
	}
	for _, key := range []string{
		config.GitAutoCommitEnabledKey,
		"git.auto_commit.author.name",
		"git.auto_commit.committer.email",
		"git.auto_commit.templates.create",
	} {
		if loaded.Source(key) != "cli" {
			t.Fatalf("source %s = %q", key, loaded.Source(key))
		}
	}
}

func TestGitTemplateCLIFlagValidationAndUsage(t *testing.T) {
	if _, _, _, err := parseFlags([]string{"--git-template", "missing-separator", "version"}); err == nil {
		t.Fatal("invalid git template flag was accepted")
	}
	var output bytes.Buffer
	if err := writeUsage(&output); err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"--git-auto-commit", "--git-author-name", "--git-committer-email", "--git-template"} {
		if !strings.Contains(output.String(), flag) {
			t.Fatalf("usage does not contain %s:\n%s", flag, output.String())
		}
	}
}

func TestOpenServiceCreatesRealCommitForNestedProject(t *testing.T) {
	isolateCLIConfig(t)
	root := filepath.Join(t.TempDir(), "repo")
	project := filepath.Join(root, "nested", "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	repository, err := gogit.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	gitConfig, err := repository.Config()
	if err != nil {
		t.Fatal(err)
	}
	gitConfig.User.Name = "Tasking Test"
	gitConfig.User.Email = "tasking@example.test"
	if err := repository.SetConfig(gitConfig); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.Initialize(project); err != nil {
		t.Fatal(err)
	}
	entityService, err := openService(project, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Nested epic"})
	if err != nil {
		t.Fatal(err)
	}
	head, err := repository.Head()
	if err != nil {
		t.Fatal(err)
	}
	commit, err := repository.CommitObject(head.Hash())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(commit.Message, "tasking: create epic "+string(epic.ID)+" Nested epic") {
		t.Fatalf("commit message = %q", commit.Message)
	}
	tree, err := commit.Tree()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tree.File("nested/project/.tasking/entities/" + string(epic.ID) + ".md"); err != nil {
		t.Fatalf("nested resource is missing from commit: %v", err)
	}
	command := exec.Command("git", "status", "--porcelain", "--", "nested/project/.tasking/entities/"+string(epic.ID)+".md")
	command.Dir = root
	if output, err := command.CombinedOutput(); err != nil || len(output) != 0 {
		t.Fatalf("committed entity status = %q, %v", output, err)
	}
}

func isolateCLIConfig(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, ".state"))
}

func TestOpenServiceCreatesRealCommitForNestedUXBaseline(t *testing.T) {
	isolateCLIConfig(t)
	root := filepath.Join(t.TempDir(), "repo")
	project := filepath.Join(root, "nested", "project")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	repository, err := gogit.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	gitConfig, err := repository.Config()
	if err != nil {
		t.Fatal(err)
	}
	gitConfig.User.Name = "Tasking Test"
	gitConfig.User.Email = "tasking@example.test"
	if err := repository.SetConfig(gitConfig); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.Initialize(project); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	report := ux.Report{
		ID: "RPT-NESTED-BASELINE", ReportVersion: ux.CurrentReportVersion, PersonaID: "newcomer", ScenarioID: "scenario",
		ScenarioVersion: ux.CurrentScenarioVersion, FixtureVersion: ux.CurrentFixtureVersion, RulesVersion: ux.CurrentRulesVersion,
		StartedAt: now, FinishedAt: now, Summary: "Summary", EndReason: "finished",
		InitialSnapshot: &ux.UXSnapshot{Page: "main", Width: 80, Height: 24, Text: "initial"},
		Steps:           []ux.Step{}, Findings: []ux.Finding{}, Evidence: []ux.Evidence{{ID: "action-log", Kind: "steps"}},
		Events: []ux.ServiceEvent{}, Criteria: []ux.CriterionResult{},
	}
	if _, err := ux.NewStore(project).Save(report); err != nil {
		t.Fatal(err)
	}
	entityService, err := openService(project, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entityService.SaveUXBaseline(t.Context(), "main", report.ID, true); err != nil {
		t.Fatal(err)
	}
	head, err := repository.Head()
	if err != nil {
		t.Fatal(err)
	}
	commit, err := repository.CommitObject(head.Hash())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(commit.Message, "Operation: ux.save_baseline") {
		t.Fatalf("baseline commit message = %q", commit.Message)
	}
	tree, err := commit.Tree()
	if err != nil {
		t.Fatal(err)
	}
	prefix := "nested/project/.tasking/ux/baselines/main"
	jsonFile, err := tree.File(prefix + ".json")
	if err != nil {
		t.Fatalf("baseline JSON is missing from commit: %v", err)
	}
	content, err := jsonFile.Contents()
	if err != nil || !strings.Contains(content, `"initial_snapshot"`) {
		t.Fatalf("committed baseline snapshots = %q, %v", content, err)
	}
	if _, err := tree.File(prefix + ".md"); err != nil {
		t.Fatalf("baseline Markdown is missing from commit: %v", err)
	}
	if _, err := tree.File("nested/project/.tasking/config.yaml"); err == nil {
		t.Fatal("unrelated project config entered the baseline commit")
	}
	if _, err := entityService.SaveUXBaseline(t.Context(), "main", report.ID, true); err != nil {
		t.Fatal(err)
	}
	unchangedHead, err := repository.Head()
	if err != nil || unchangedHead.Hash() != head.Hash() {
		t.Fatalf("unchanged baseline moved HEAD: %v, %v", unchangedHead, err)
	}
}
