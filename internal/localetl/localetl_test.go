package localetl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func realStore(t *testing.T) Store {
	t.Helper()
	return Store{Dir: filepath.Join("..", "l10n", "locales")}
}

func writeStore(t *testing.T, files map[string]string) Store {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name, "messages.yml")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	return Store{Dir: dir}
}

func TestParseSerializeRoundTripRealLocales(t *testing.T) {
	store := realStore(t)
	locales, err := store.Locales()
	if err != nil {
		t.Fatalf("Locales: %v", err)
	}
	if len(locales) != 9 {
		t.Fatalf("expected 9 locales, got %d", len(locales))
	}
	for _, locale := range locales {
		data, err := os.ReadFile(store.Path(locale))
		if err != nil {
			t.Fatalf("read %s: %v", locale, err)
		}
		document := Parse(data)
		if restored := document.Serialize(); string(data) != restored {
			t.Fatalf("%s: round trip mismatch", locale)
		}
	}
}

func TestValidateRealLocales(t *testing.T) {
	report, err := Validate(realStore(t))
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if len(report.Issues) != 0 {
		t.Fatalf("unexpected issues: %v", report.Issues)
	}
	if len(report.Missing) != 0 {
		t.Fatalf("unexpected missing keys: %v", report.Missing)
	}
}

func TestParseKindsAndValues(t *testing.T) {
	document := Parse([]byte("# comment\n" +
		"plain: 'value'\n" +
		"quoted: 'it''s here'\n" +
		"multi: \"line one\\nline two\"\n" +
		"indented:   'spaced'\n" +
		"\n" +
		"broken: 'value\n" +
		"unquoted: value\n"))
	if got, _ := document.Get("plain"); got != "value" {
		t.Fatalf("plain value: %q", got)
	}
	if got, _ := document.Get("quoted"); got != "it's here" {
		t.Fatalf("quoted value: %q", got)
	}
	if got, _ := document.Get("multi"); got != "line one\nline two" {
		t.Fatalf("multi value: %q", got)
	}
	if got, _ := document.Get("indented"); got != "spaced" {
		t.Fatalf("indented value: %q", got)
	}
	if document.lines[0].kind != lineComment {
		t.Fatalf("expected comment line, got %d", document.lines[0].kind)
	}
	if document.lines[5].kind != lineBlank {
		t.Fatalf("expected blank line, got %d", document.lines[5].kind)
	}
	if document.lines[6].kind != lineInvalid {
		t.Fatalf("expected invalid line, got %d", document.lines[6].kind)
	}
	if document.lines[7].kind != lineInvalid {
		t.Fatalf("expected invalid line, got %d", document.lines[7].kind)
	}
	if _, ok := document.Get("broken"); ok {
		t.Fatal("invalid entry must not resolve")
	}
}

func TestParsePreservesBlankAndCommentLines(t *testing.T) {
	source := "# header\n\nkey: 'value'\n\n# footer\n"
	document := Parse([]byte(source))
	if restored := document.Serialize(); restored != source {
		t.Fatalf("round trip mismatch: %q", restored)
	}
}

func TestParseCRLF(t *testing.T) {
	document := Parse([]byte("key: 'value'\r\nother: \"two\\nlines\"\r\n"))
	if restored := document.Serialize(); restored != "key: 'value'\r\nother: \"two\\nlines\"\r\n" {
		t.Fatalf("round trip mismatch: %q", restored)
	}
	if got, _ := document.Get("other"); got != "two\nlines" {
		t.Fatalf("value: %q", got)
	}
	if issues := ValidateDocument("en-US", document); len(issues) != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
}

func TestQuoteRoundTrip(t *testing.T) {
	values := []string{
		"plain",
		"it's here",
		"trailing spaces   ",
		" leading spaces",
		"line one\nline two",
		"tab\there",
		"quote \" inside",
		"backslash \\ path",
		"percent %s %q",
		"юникод текст",
		"control\x01char",
		"'''",
	}
	for _, value := range values {
		for _, literal := range []string{quoteSingle(value), quoteDouble(value)} {
			decoded, err := unquote(literal)
			if err != nil {
				t.Fatalf("unquote %q: %v", literal, err)
			}
			if decoded != value {
				t.Fatalf("round trip %q through %q produced %q", value, literal, decoded)
			}
		}
	}
	if quote("no newline") != "'no newline'" {
		t.Fatal("expected single quoted scalar")
	}
	if quote("with\nnewline") != "\"with\\nnewline\"" {
		t.Fatal("expected double quoted scalar")
	}
}

func TestUnquoteRejectsBrokenLiterals(t *testing.T) {
	broken := []string{"value", "'unclosed", "\"unclosed", "'it's here'", `"bad \q escape"`, `"\x"`, `"\u12"`}
	for _, literal := range broken {
		if _, err := unquote(literal); err == nil {
			t.Fatalf("expected error for %q", literal)
		}
	}
}

func TestAddAppendsAfterLastEntry(t *testing.T) {
	document := Parse([]byte("first: 'one'\n\nlast: 'two'\n"))
	if err := document.Add("new.key", "it's new"); err != nil {
		t.Fatalf("Add: %v", err)
	}
	expected := "first: 'one'\n\nlast: 'two'\nnew.key: 'it''s new'\n"
	if got := document.Serialize(); got != expected {
		t.Fatalf("serialized %q, expected %q", got, expected)
	}
	if err := document.Add("first", "again"); err == nil {
		t.Fatal("expected duplicate key error")
	}
	if err := document.Add("empty", ""); err == nil {
		t.Fatal("expected empty value error")
	}
	if err := document.Add("bad key", "value"); err == nil {
		t.Fatal("expected invalid key error")
	}
}

func TestUpdatePreservesSurroundingLines(t *testing.T) {
	source := "before: 'x'\ntarget: 'old value'\nafter: \"multi\\nline\"\n"
	document := Parse([]byte(source))
	changed, err := document.Update("target", "new value")
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !changed {
		t.Fatal("expected change")
	}
	expected := "before: 'x'\ntarget: 'new value'\nafter: \"multi\\nline\"\n"
	if got := document.Serialize(); got != expected {
		t.Fatalf("serialized %q, expected %q", got, expected)
	}
	changed, err = document.Update("target", "new value")
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if changed {
		t.Fatal("expected no change for identical value")
	}
	if _, err := document.Update("absent", "value"); err == nil {
		t.Fatal("expected missing key error")
	}
}

func TestUpdateMultiLineValueStaysDoubleQuoted(t *testing.T) {
	document := Parse([]byte("message: \"old\\nline\"\n"))
	changed, err := document.Update("message", "first\nsecond")
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !changed {
		t.Fatal("expected change")
	}
	expected := "message: \"first\\nsecond\"\n"
	if got := document.Serialize(); got != expected {
		t.Fatalf("serialized %q, expected %q", got, expected)
	}
}

func TestDeleteAndRename(t *testing.T) {
	document := Parse([]byte("keep: 'one'\nremove: 'two'\n\nrename_me: 'three'\n"))
	if _, err := document.Delete("remove"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := document.Rename("rename_me", "renamed"); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	expected := "keep: 'one'\n\nrenamed: 'three'\n"
	if got := document.Serialize(); got != expected {
		t.Fatalf("serialized %q, expected %q", got, expected)
	}
	if _, err := document.Rename("keep", "renamed"); err == nil {
		t.Fatal("expected collision error")
	}
	if _, err := document.Rename("absent", "other"); err == nil {
		t.Fatal("expected missing key error")
	}
	if _, err := document.Delete("absent"); err == nil {
		t.Fatal("expected missing key error")
	}
}

func TestValidateDocumentIssues(t *testing.T) {
	document := Parse([]byte("good: 'value'\nempty: ''\ndup: 'one'\ndup: 'two'\nplain: unquoted\n"))
	issues := ValidateDocument("en-US", document)
	var messages []string
	for _, issue := range issues {
		messages = append(messages, issue.String())
	}
	joined := strings.Join(messages, "\n")
	if !strings.Contains(joined, "en-US:2: empty: empty value") {
		t.Fatalf("missing empty value issue in:\n%s", joined)
	}
	if !strings.Contains(joined, "duplicate key") {
		t.Fatalf("missing duplicate issue in:\n%s", joined)
	}
	if !strings.Contains(joined, "unrecognized line") {
		t.Fatalf("missing invalid line issue in:\n%s", joined)
	}
}

func TestValidateYAMLDecodeErrors(t *testing.T) {
	document := Parse([]byte("first: 'value'\nfirst: 'again'\n"))
	if issues := validateYAML("en-US", []byte(document.Serialize())); len(issues) == 0 {
		t.Fatal("expected yaml decode issue for duplicate key")
	}
	if issues := validateYAML("en-US", []byte("first: 'value'\n")); len(issues) != 0 {
		t.Fatalf("unexpected yaml issues: %v", issues)
	}
}

func TestValidateMissingKeysAcrossLocales(t *testing.T) {
	store := writeStore(t, map[string]string{
		"en-US": "shared: 'one'\nen_only: 'two'\n",
		"ru-RU": "shared: 'один'\nru_only: 'два'\n",
	})
	report, err := Validate(store)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if keys := report.Missing["ru-RU"]; len(keys) != 1 || keys[0] != "en_only" {
		t.Fatalf("ru-RU missing: %v", report.Missing["ru-RU"])
	}
	if keys := report.Missing["en-US"]; len(keys) != 1 || keys[0] != "ru_only" {
		t.Fatalf("en-US missing: %v", report.Missing["en-US"])
	}
}

func TestStoreSaveIsAtomicAndSkipsUnchanged(t *testing.T) {
	store := writeStore(t, map[string]string{"en-US": "key: 'value'\n"})
	document, err := store.Load("en-US")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := document.Add("other", "second"); err != nil {
		t.Fatalf("Add: %v", err)
	}
	changed, err := store.Save("en-US", document)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !changed {
		t.Fatal("expected first save to change the file")
	}
	data, err := os.ReadFile(store.Path("en-US"))
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(data) != "key: 'value'\nother: 'second'\n" {
		t.Fatalf("saved content: %q", data)
	}
	changed, err = store.Save("en-US", document)
	if err != nil {
		t.Fatalf("second Save: %v", err)
	}
	if changed {
		t.Fatal("expected second save to skip writing")
	}
	entries, err := os.ReadDir(filepath.Dir(store.Path("en-US")))
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp") {
			t.Fatalf("temporary file left behind: %s", entry.Name())
		}
	}
}

func TestStoreLocalesRejectsUnknownAndRequiresFiles(t *testing.T) {
	store := writeStore(t, map[string]string{"en-US": "key: 'value'\n"})
	if err := store.Resolve("en-US"); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if err := store.Resolve("xx-XX"); err == nil {
		t.Fatal("expected unknown locale error")
	}
	empty := Store{Dir: t.TempDir()}
	if _, err := empty.Locales(); err == nil {
		t.Fatal("expected error for directory without locales")
	}
	missingFile := t.TempDir()
	if err := os.MkdirAll(filepath.Join(missingFile, "en-US"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if _, err := (Store{Dir: missingFile}).Locales(); err == nil {
		t.Fatal("expected error when no locale has messages.yml")
	}
}
