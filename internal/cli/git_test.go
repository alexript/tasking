package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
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
