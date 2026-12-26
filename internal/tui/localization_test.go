package tui

import (
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"gopkg.in/yaml.v3"
)

func TestMainScreenRendersEveryLocale(t *testing.T) {
	t.Cleanup(func() { _ = l10n.SetLocale(l10n.DefaultLocale) })
	for _, language := range l10n.Languages() {
		t.Run(language.Code, func(t *testing.T) {
			t.Setenv("LC_ALL", language.Code)
			app, _ := newTestApp(t)
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(120, 40)
			app.Layout().SetRect(0, 0, 120, 40)
			app.Layout().Draw(screen)
			screen.Show()
			content := strings.ReplaceAll(simulationText(screen, 120, 40), " ", "")
			for _, wanted := range []string{strings.TrimSpace(l10n.Tr("tui.entities")), strings.TrimSpace(l10n.Tr("tui.details")), strings.TrimSpace(l10n.Tr("tui.dependencies")), l10n.Tr("kind.task"), l10n.Tr("state.ready"), l10n.Tr("mode.main")} {
				wanted = strings.ReplaceAll(wanted, " ", "")
				if !strings.Contains(content, wanted) {
					t.Fatalf("%s screen does not contain %q:\n%s", language.Code, wanted, content)
				}
			}
			if strings.Contains(content, "mode.main") {
				t.Fatalf("untranslated mode on %s screen:\n%s", language.Code, content)
			}
		})
	}
}

func TestLocaleAppliesImmediatelyAndPersistsThroughExistingScopes(t *testing.T) {
	t.Setenv("LC_ALL", "en-US")
	t.Cleanup(func() { _ = l10n.SetLocale(l10n.DefaultLocale) })
	app, task := newTestApp(t)
	settings := app.ShowSettings()
	settings.Locale.SetCurrentOption(1)
	if err := settings.ApplySession(); err != nil {
		t.Fatal(err)
	}
	if app.Config.String("locale") != "ru-RU" || l10n.Locale() != "ru-RU" || app.Config.Source("locale") != "session" {
		t.Fatalf("applied locale = %q, active = %q, source = %q", app.Config.String("locale"), l10n.Locale(), app.Config.Source("locale"))
	}
	if settings.Locale.GetLabel() != "Язык: " || settings.saveButton.GetLabel() != "Сохранить" || app.Tree.GetTitle() != " Сущности " {
		t.Fatalf("localized settings = %q, save = %q, tree = %q", settings.Locale.GetLabel(), settings.saveButton.GetLabel(), app.Tree.GetTitle())
	}
	app.Select(task.ID)
	if details := app.Details.GetText(true); !strings.Contains(details, "Тип:") || !strings.Contains(details, "задача") {
		t.Fatalf("localized details = %q", details)
	}

	settings.Scope.SetCurrentOption(0)
	settings.Locale.SetCurrentOption(2)
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	if l10n.Locale() != "fr-FR" || app.Tree.GetTitle() != " Entités " {
		t.Fatalf("French locale = %q, tree = %q", l10n.Locale(), app.Tree.GetTitle())
	}
	userPath := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "tasking", storage.ConfigFileName)
	values := readLocaleConfig(t, userPath)
	if values["locale"] != "fr-FR" {
		t.Fatalf("user configuration = %#v", values)
	}

	settings.Scope.SetCurrentOption(1)
	settings.Locale.SetCurrentOption(3)
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	projectPath := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.ConfigFileName)
	values = readLocaleConfig(t, projectPath)
	if values["locale"] != "de-DE" || l10n.Locale() != "de-DE" {
		t.Fatalf("project configuration = %#v, active = %q", values, l10n.Locale())
	}
	settings.ResetKey.SetCurrentOption(settings.ResetKey.GetOptionCount() - 1)
	if err := settings.Reset(); err != nil {
		t.Fatal(err)
	}
	if l10n.Locale() != "fr-FR" || app.Config.Source("locale") != "user" {
		t.Fatalf("reset locale = %q, source = %q", l10n.Locale(), app.Config.Source("locale"))
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil || loaded.String("locale") != "fr-FR" {
		t.Fatalf("persisted locale = %#v, %v", loaded.Values, err)
	}
}

func readLocaleConfig(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]any{}
	if err := yaml.Unmarshal(data, &values); err != nil {
		t.Fatal(err)
	}
	return values
}
