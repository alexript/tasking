package localetl

import (
	"fmt"
	"os"
	"sort"

	"gopkg.in/yaml.v3"
)

type Issue struct {
	Locale  string
	Line    int
	Key     string
	Problem string
}

func (i Issue) String() string {
	key := i.Key
	if key == "" {
		key = "<no key>"
	}
	if i.Line > 0 {
		return fmt.Sprintf("%s:%d: %s: %s", i.Locale, i.Line, key, i.Problem)
	}
	return fmt.Sprintf("%s: %s: %s", i.Locale, key, i.Problem)
}

func ValidateDocument(locale string, document *Document) []Issue {
	var issues []Issue
	seen := map[string]int{}
	for index, line := range document.lines {
		number := index + 1
		switch line.kind {
		case lineInvalid:
			issues = append(issues, Issue{Locale: locale, Line: number, Problem: "unrecognized line " + describeRaw(line.raw)})
		case lineEntry:
			if previous, ok := seen[line.key]; ok {
				issues = append(issues, Issue{Locale: locale, Line: number, Key: line.key,
					Problem: fmt.Sprintf("duplicate key, first seen on line %d", previous)})
				continue
			}
			seen[line.key] = number
			if line.value == "" {
				issues = append(issues, Issue{Locale: locale, Line: number, Key: line.key, Problem: "empty value"})
			}
		}
	}
	return issues
}

func describeRaw(raw string) string {
	return fmt.Sprintf("%q", raw)
}

func validateYAML(locale string, data []byte) []Issue {
	messages := map[string]string{}
	if err := yaml.Unmarshal(data, &messages); err != nil {
		return []Issue{{Locale: locale, Problem: "yaml decode: " + err.Error()}}
	}
	return nil
}

type Report struct {
	Issues  []Issue
	Missing map[string][]string
}

func Validate(store Store) (Report, error) {
	locales, err := store.Locales()
	if err != nil {
		return Report{}, err
	}
	report := Report{Missing: map[string][]string{}}
	documents := make(map[string]*Document, len(locales))
	keyLocales := map[string][]string{}
	for _, locale := range locales {
		data, readErr := os.ReadFile(store.Path(locale))
		if readErr != nil {
			report.Issues = append(report.Issues, Issue{Locale: locale, Problem: readErr.Error()})
			continue
		}
		document := Parse(data)
		documents[locale] = document
		report.Issues = append(report.Issues, ValidateDocument(locale, document)...)
		report.Issues = append(report.Issues, validateYAML(locale, data)...)
		for _, key := range document.Keys() {
			keyLocales[key] = append(keyLocales[key], locale)
		}
	}
	var union []string
	for key := range keyLocales {
		union = append(union, key)
	}
	sort.Strings(union)
	for _, key := range union {
		present := map[string]bool{}
		for _, locale := range keyLocales[key] {
			present[locale] = true
		}
		for _, locale := range locales {
			if !present[locale] {
				report.Missing[locale] = append(report.Missing[locale], key)
			}
		}
	}
	return report, nil
}
