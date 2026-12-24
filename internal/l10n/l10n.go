package l10n

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

const DefaultLocale = "en-US"

type Language struct {
	Code string
	Name string
}

//go:embed locales/*/messages.yml
var localeFS embed.FS

var languages = []Language{
	{Code: DefaultLocale, Name: "English"},
	{Code: "ru-RU", Name: "Русский"},
	{Code: "fr-FR", Name: "Français"},
	{Code: "de-DE", Name: "Deutsch"},
	{Code: "it-IT", Name: "Italiano"},
	{Code: "es-ES", Name: "Español"},
	{Code: "ja-JP", Name: "日本語"},
	{Code: "zh-TW", Name: "繁體中文"},
	{Code: "ko-KR", Name: "한국어"},
}

var catalogs = loadCatalogs()

var current = struct {
	sync.RWMutex
	locale string
}{locale: DefaultLocale}

func loadCatalogs() map[string]map[string]string {
	paths, err := fs.Glob(localeFS, "locales/*/messages.yml")
	if err != nil {
		panic(err)
	}
	result := make(map[string]map[string]string, len(paths))
	for _, path := range paths {
		data, err := localeFS.ReadFile(path)
		if err != nil {
			panic(err)
		}
		messages := map[string]string{}
		if err := yaml.Unmarshal(data, &messages); err != nil {
			panic(fmt.Sprintf("decode %s: %v", path, err))
		}
		parts := strings.Split(path, "/")
		result[parts[1]] = messages
	}
	return result
}

func Languages() []Language {
	return append([]Language(nil), languages...)
}

func Locale() string {
	current.RLock()
	defer current.RUnlock()
	return current.locale
}

func SetLocale(name string) error {
	normalized, ok := Normalize(name)
	if !ok {
		return fmt.Errorf(Tr("error.unsupported_locale"), name)
	}
	current.Lock()
	current.locale = normalized
	current.Unlock()
	return nil
}

func SystemLocale() string {
	for _, variable := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		value := strings.TrimSpace(os.Getenv(variable))
		if value == "" {
			continue
		}
		if locale, ok := Normalize(value); ok {
			return locale
		}
	}
	return DefaultLocale
}

func Normalize(value string) (string, bool) {
	value = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "_", "-"))
	if index := strings.IndexAny(value, ".@:"); index >= 0 {
		value = value[:index]
	}
	if value == "c" || value == "posix" {
		return DefaultLocale, true
	}
	for _, language := range languages {
		code := strings.ToLower(language.Code)
		languageCode := strings.SplitN(code, "-", 2)[0]
		if language.Code == "zh-TW" {
			if value == "zh" || value == "zh-tw" || value == "zh-hk" || value == "zh-mo" || strings.HasPrefix(value, "zh-hant") {
				return language.Code, true
			}
			continue
		}
		if value == languageCode || strings.HasPrefix(value, languageCode+"-") {
			return language.Code, true
		}
	}
	return "", false
}

// Has reports whether the key resolves for the current locale or the
// default one, mirroring the fallback of Tr.
func Has(key string) bool {
	locale := Locale()
	if _, ok := catalogs[locale][key]; ok {
		return true
	}
	_, ok := catalogs[DefaultLocale][key]
	return ok
}

// HasIn reports whether the key is present in the given locale catalog.
func HasIn(locale, key string) bool {
	messages, ok := catalogs[locale]
	if !ok {
		return false
	}
	_, ok = messages[key]
	return ok
}

func Tr(key string, args ...any) string {
	locale := Locale()
	message, ok := catalogs[locale][key]
	if !ok {
		message, ok = catalogs[DefaultLocale][key]
	}
	if !ok {
		return key
	}
	if len(args) == 0 {
		return strings.ReplaceAll(message, "%%", "%")
	}
	return fmt.Sprintf(message, args...)
}

type Message string

func (m Message) Error() string {
	return Tr(string(m))
}
