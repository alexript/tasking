package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureStore(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"en-US": "# comment\n\naction.ready: 'ready work'\nerror.run_init: 'run ''tasking init'''\n",
		"ru-RU": "# comment\n\naction.ready: 'готовая работа'\nerror.run_init: 'выполните ''tasking init'''\n",
	}
	for name, content := range files {
		path := filepath.Join(dir, name, "messages.yml")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	return dir
}

func execute(t *testing.T, store string, arguments ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(append([]string{"--dir", store}, arguments...), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func readLocale(t *testing.T, store, locale string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(store, locale, "messages.yml"))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(data)
}

func TestAddToAllLocales(t *testing.T) {
	store := fixtureStore(t)
	code, stdout, stderr := execute(t, store, "add", "action.blocked", "blocked work")
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	for _, locale := range []string{"en-US", "ru-RU"} {
		if !strings.Contains(stdout, locale+": added action.blocked") {
			t.Fatalf("output missing %s line: %s", locale, stdout)
		}
	}
	expected := "# comment\n\naction.ready: 'ready work'\nerror.run_init: 'run ''tasking init'''\naction.blocked: 'blocked work'\n"
	if got := readLocale(t, store, "en-US"); got != expected {
		t.Fatalf("en-US content: %q", got)
	}
}

func TestAddToSingleLocale(t *testing.T) {
	store := fixtureStore(t)
	code, stdout, stderr := execute(t, store, "--locale", "ru-RU", "add", "action.blocked", "заблокировано")
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "ru-RU: added action.blocked") || strings.Contains(stdout, "en-US") {
		t.Fatalf("unexpected output: %s", stdout)
	}
}

func TestAddExistingKeyToSingleLocaleFails(t *testing.T) {
	store := fixtureStore(t)
	code, _, stderr := execute(t, store, "--locale", "en-US", "add", "action.ready", "again")
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(stderr, "already exists") {
		t.Fatalf("stderr: %s", stderr)
	}
}

func TestAddToAllLocalesSkipsExisting(t *testing.T) {
	store := fixtureStore(t)
	code, _, stderr := execute(t, store, "--locale", "en-US", "add", "action.blocked", "blocked work")
	if code != 0 {
		t.Fatalf("initial add exit %d, stderr: %s", code, stderr)
	}
	before := readLocale(t, store, "en-US")
	code, stdout, stderr := execute(t, store, "add", "action.blocked", "blocked work")
	if code != 0 || stderr != "" {
		t.Fatalf("add all exit %d, stderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "en-US: skipped action.blocked") || !strings.Contains(stdout, "ru-RU: added action.blocked") {
		t.Fatalf("output: %s", stdout)
	}
	if after := readLocale(t, store, "en-US"); after != before {
		t.Fatalf("existing locale changed:\nbefore %q\nafter %q", before, after)
	}
	if got := readLocale(t, store, "ru-RU"); !strings.Contains(got, "action.blocked: 'blocked work'\n") {
		t.Fatalf("ru-RU content: %q", got)
	}

	code, stdout, stderr = execute(t, store, "add", "action.blocked", "blocked work")
	if code != 0 || stderr != "" {
		t.Fatalf("repeated add exit %d, stderr: %s", code, stderr)
	}
	if strings.Count(stdout, ": skipped action.blocked") != 2 || strings.Contains(stdout, ": added") {
		t.Fatalf("repeated output: %s", stdout)
	}
}

func TestUpdateExpandsNewlineAndKeepsOrder(t *testing.T) {
	store := fixtureStore(t)
	code, stdout, stderr := execute(t, store, "update", "error.run_init", "run 'tasking init' now\nsecond line")
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	expected := "# comment\n\naction.ready: 'готовая работа'\nerror.run_init: \"run 'tasking init' now\\nsecond line\"\n"
	if got := readLocale(t, store, "ru-RU"); got != expected {
		t.Fatalf("ru-RU content: %q", got)
	}
	if !strings.Contains(stdout, "ru-RU: updated error.run_init") {
		t.Fatalf("output: %s", stdout)
	}
}

func TestUpdateUnchanged(t *testing.T) {
	store := fixtureStore(t)
	code, stdout, stderr := execute(t, store, "update", "action.ready", "ready work")
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "(unchanged)") {
		t.Fatalf("output: %s", stdout)
	}
}

func TestUpdateMissingKeyFails(t *testing.T) {
	store := fixtureStore(t)
	code, _, stderr := execute(t, store, "update", "action.absent", "value")
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(stderr, "does not exist") {
		t.Fatalf("stderr: %s", stderr)
	}
}

func TestDeleteAndRename(t *testing.T) {
	store := fixtureStore(t)
	code, _, stderr := execute(t, store, "delete", "error.run_init")
	if code != 0 {
		t.Fatalf("delete exit %d, stderr: %s", code, stderr)
	}
	code, _, stderr = execute(t, store, "rename", "action.ready", "action.ready_work")
	if code != 0 {
		t.Fatalf("rename exit %d, stderr: %s", code, stderr)
	}
	expected := "# comment\n\naction.ready_work: 'ready work'\n"
	if got := readLocale(t, store, "en-US"); got != expected {
		t.Fatalf("en-US content: %q", got)
	}
}

func TestGet(t *testing.T) {
	store := fixtureStore(t)
	code, stdout, stderr := execute(t, store, "get", "error.run_init")
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "en-US: run 'tasking init'\n") {
		t.Fatalf("output: %q", stdout)
	}
	if !strings.Contains(stdout, "ru-RU: выполните 'tasking init'\n") {
		t.Fatalf("output: %q", stdout)
	}
	code, _, _ = execute(t, store, "get", "absent.key")
	if code != 1 {
		t.Fatalf("expected exit 1 for missing key, got %d", code)
	}
}

func TestList(t *testing.T) {
	store := fixtureStore(t)
	code, stdout, stderr := execute(t, store, "list")
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	expected := "action.ready\nerror.run_init\n"
	if stdout != expected {
		t.Fatalf("output %q, expected %q", stdout, expected)
	}
	code, stdout, _ = execute(t, store, "--locale", "ru-RU", "list")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if stdout != expected {
		t.Fatalf("output %q, expected %q", stdout, expected)
	}
}

func TestMissing(t *testing.T) {
	store := fixtureStore(t)
	code, _, stderr := execute(t, store, "add", "action.blocked", "blocked work", "--locale", "en-US")
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	code, stdout, _ := execute(t, store, "missing")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(stdout, "ru-RU: missing action.blocked") {
		t.Fatalf("output: %q", stdout)
	}
}

func TestValidate(t *testing.T) {
	store := fixtureStore(t)
	code, stdout, stderr := execute(t, store, "validate")
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "OK: 2 locales, 2 keys each") {
		t.Fatalf("output: %q", stdout)
	}
}

func TestValidateReportsIssues(t *testing.T) {
	store := fixtureStore(t)
	path := filepath.Join(store, "en-US", "messages.yml")
	if err := os.WriteFile(path, []byte("good: 'value'\nempty: ''\ndup: 'one'\ndup: 'two'\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	code, stdout, _ := execute(t, store, "validate")
	if code != 1 {
		t.Fatalf("expected exit 1, got %d", code)
	}
	if !strings.Contains(stdout, "en-US:2: empty: empty value") {
		t.Fatalf("output: %q", stdout)
	}
	if !strings.Contains(stdout, "duplicate key") {
		t.Fatalf("output: %q", stdout)
	}
	if !strings.Contains(stdout, "ru-RU: missing keys: dup, empty, good") {
		t.Fatalf("output: %q", stdout)
	}
}

func TestUsageErrors(t *testing.T) {
	store := fixtureStore(t)
	cases := [][]string{
		{},
		{"add", "only-key"},
		{"unknown-command"},
		{"list", "extra"},
		{"update"},
	}
	for _, arguments := range cases {
		var stdout, stderr bytes.Buffer
		code := run(append([]string{"--dir", store}, arguments...), &stdout, &stderr)
		if code != 2 {
			t.Fatalf("expected exit 2 for %v, got %d", arguments, code)
		}
		if !strings.Contains(stderr.String(), "usage: localetl") {
			t.Fatalf("expected usage text for %v, got %q", arguments, stderr.String())
		}
	}
}

func TestUnknownLocale(t *testing.T) {
	store := fixtureStore(t)
	code, _, stderr := execute(t, store, "--locale", "xx-XX", "get", "action.ready")
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(stderr, "unknown locale") {
		t.Fatalf("stderr: %s", stderr)
	}
}

func TestParseArgumentsFlagForms(t *testing.T) {
	dir, locale, positional, err := parseArguments([]string{"add", "--locale=ru-RU", "key", "value", "--dir", "/tmp"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if dir != "/tmp" || locale != "ru-RU" {
		t.Fatalf("dir %q locale %q", dir, locale)
	}
	if strings.Join(positional, " ") != "add key value" {
		t.Fatalf("positional: %v", positional)
	}
	if _, _, _, err := parseArguments([]string{"--locale"}); err == nil {
		t.Fatal("expected error for flag without value")
	}
}

func TestResolveDirFromFlag(t *testing.T) {
	store := fixtureStore(t)
	resolved, err := resolveDir(store)
	if err != nil {
		t.Fatalf("resolveDir: %v", err)
	}
	if resolved != store {
		t.Fatalf("resolved %q", resolved)
	}
	if _, err := resolveDir(filepath.Join(store, "en-US", "messages.yml")); err == nil {
		t.Fatal("expected error for non-directory path")
	}
}

func TestResolveDirAutodetect(t *testing.T) {
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	project := filepath.Join(workspace, "project", "internal", "l10n", "locales")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	nested := filepath.Join(workspace, "project", "cmd", "tool")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	t.Chdir(nested)
	resolved, err := resolveDir("")
	if err != nil {
		t.Fatalf("resolveDir: %v", err)
	}
	if resolved != project {
		t.Fatalf("resolved %q, expected %q", resolved, project)
	}
	outside := filepath.Join(workspace, "elsewhere")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	t.Chdir(outside)
	if _, err := resolveDir(""); err == nil {
		t.Fatal("expected autodetect failure outside project")
	}
}

func TestValidateRealRepositoryLocales(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"validate"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stdout: %s, stderr: %s", code, stdout.String(), stderr.String())
	}
	output := stdout.String()
	if !strings.HasPrefix(output, "OK: 9 locales, ") || !strings.HasSuffix(output, " keys each\n") {
		t.Fatalf("output: %q", output)
	}
}
