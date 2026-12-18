package l10n

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func restoreLocale(t *testing.T) {
	t.Helper()
	locale := Locale()
	t.Cleanup(func() { _ = SetLocale(locale) })
}

func TestSystemLocalePriorityAndFallback(t *testing.T) {
	restoreLocale(t)
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "ru_RU.UTF-8")
	if got := SystemLocale(); got != "ru-RU" {
		t.Fatalf("SystemLocale(LANG) = %q", got)
	}
	t.Setenv("LC_MESSAGES", "en_GB.UTF-8")
	if got := SystemLocale(); got != DefaultLocale {
		t.Fatalf("SystemLocale(LC_MESSAGES) = %q", got)
	}
	t.Setenv("LC_ALL", "fr-CA")
	if got := SystemLocale(); got != "fr-FR" {
		t.Fatalf("SystemLocale(LC_ALL) = %q", got)
	}
	for _, value := range []string{"unknown", "C.UTF-8", "POSIX"} {
		t.Setenv("LC_ALL", value)
		if got := SystemLocale(); got != DefaultLocale {
			t.Fatalf("SystemLocale(%q) = %q", value, got)
		}
	}
}

func TestSetLocaleNormalizesAndTranslates(t *testing.T) {
	restoreLocale(t)
	tests := []struct {
		input    string
		locale   string
		settings string
	}{
		{"en_GB.UTF-8", "en-US", " Settings "},
		{"ru_RU.UTF-8", "ru-RU", " Настройки "},
		{"fr-CA", "fr-FR", " Paramètres "},
		{"de-AT", "de-DE", " Einstellungen "},
		{"it", "it-IT", " Impostazioni "},
		{"es-MX", "es-ES", " Configuración "},
		{"ja-JP", "ja-JP", " 設定 "},
		{"zh-Hant-HK", "zh-TW", " 設定 "},
		{"ko", "ko-KR", " 설정 "},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			if err := SetLocale(test.input); err != nil {
				t.Fatal(err)
			}
			if Locale() != test.locale || Tr("tui.settings") != test.settings {
				t.Fatalf("locale = %q, settings = %q", Locale(), Tr("tui.settings"))
			}
		})
	}
	before := Locale()
	err := SetLocale("unsupported")
	if err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("SetLocale(unsupported) error = %v", err)
	}
	if Locale() != before {
		t.Fatalf("failed SetLocale changed locale to %q", Locale())
	}
}

func readCatalog(t *testing.T, locale string) map[string]string {
	t.Helper()
	data, err := localeFS.ReadFile("locales/" + locale + "/messages.yml")
	if err != nil {
		t.Fatal(err)
	}
	var messages map[string]string
	if err := yaml.Unmarshal(data, &messages); err != nil {
		t.Fatalf("parse %s catalog: %v", locale, err)
	}
	return messages
}

var formatDirective = regexp.MustCompile(`%[sqdv%]`)

func TestCatalogsHaveMatchingKeysAndFormats(t *testing.T) {
	english := readCatalog(t, DefaultLocale)
	for _, language := range Languages() {
		catalog := readCatalog(t, language.Code)
		if !reflect.DeepEqual(formatDirective.FindAllString(catalog["tui.permission"], -1), []string{"%s", "%s", "%s"}) {
			t.Errorf("%s permission placeholders = %q", language.Code, catalog["tui.permission"])
		}
		for key, value := range english {
			translated, ok := catalog[key]
			if !ok || strings.TrimSpace(translated) == "" {
				t.Errorf("%s translation is missing %q", language.Name, key)
				continue
			}
			want := formatDirective.FindAllString(value, -1)
			got := formatDirective.FindAllString(translated, -1)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s %s placeholders = %v, want %v", language.Code, key, got, want)
			}
		}
		for key := range catalog {
			if _, ok := english[key]; !ok {
				t.Errorf("English translation is missing %q from %s", key, language.Name)
			}
		}
	}
	if len(Languages()) != 9 {
		t.Fatalf("language count = %d", len(Languages()))
	}
}

func TestTranslationFallbackAndLiteralPercent(t *testing.T) {
	restoreLocale(t)
	if err := SetLocale("ru-RU"); err != nil {
		t.Fatal(err)
	}
	catalogs["ru-RU"]["test.percent"] = "100%%"
	delete(catalogs["ru-RU"], "tui.settings")
	t.Cleanup(func() {
		delete(catalogs["ru-RU"], "test.percent")
		catalogs["ru-RU"]["tui.settings"] = " Настройки "
	})
	if got := Tr("tui.settings"); got != " Settings " {
		t.Fatalf("fallback = %q", got)
	}
	if got := Tr("test.percent"); got != "100%" {
		t.Fatalf("literal percent = %q", got)
	}
	if got := Tr("missing.key"); got != "missing.key" {
		t.Fatalf("missing key = %q", got)
	}
}
