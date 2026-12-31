package tui

import (
	"regexp"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const markdownFixture = `# Heading

Plain Unicode: привет 世界 🚀 with **strong**, *emphasis*, ~~removed~~, and ` + "`inline code`" + `.

- first item
  - nested item
- second item

> A quoted paragraph

[Tasking](https://example.com)

| Name | Value |
| ---- | ----- |
| Go   | works |

` + "```go\n" + `package main

func main() {
	println("hello")
}
` + "```\n"

var markdownTags = regexp.MustCompile(`\[[^\]\n]*\]`)

func stripMarkdownTags(text string) string {
	return markdownTags.ReplaceAllString(text, "")
}

func TestRenderMarkdownFeaturesAndTheme(t *testing.T) {
	colors := theme.Default()
	colors.Accent = tcell.GetColor("#123456")
	rendered := renderMarkdown(markdownFixture, 64, colors)
	plain := stripMarkdownTags(rendered)
	for _, wanted := range []string{"Heading", "привет 世界 🚀", "strong", "emphasis", "inline code", "nested item", "quoted paragraph", "https://example.com", "Name", "package main", "println"} {
		if !strings.Contains(plain, wanted) {
			t.Errorf("rendered Markdown does not contain %q:\n%s", wanted, plain)
		}
	}
	for _, unwanted := range []string{"# Heading", "**strong**", "```go", "~~removed~~"} {
		if strings.Contains(plain, unwanted) {
			t.Errorf("raw markup %q remains in %q", unwanted, plain)
		}
	}
	if !strings.Contains(rendered, "#123456") {
		t.Fatalf("custom accent was not used: %q", rendered)
	}
	if !strings.Contains(rendered, ":b]") {
		t.Fatalf("bold ANSI style was not translated: %q", rendered)
	}
}

func TestRenderMarkdownWrapsToPanelWidth(t *testing.T) {
	content := strings.Repeat("several readable words ", 30)
	rendered := renderMarkdown(content, 32, theme.Default())
	plain := stripMarkdownTags(rendered)
	if !strings.Contains(plain, "several readable words") {
		t.Fatalf("plain text = %q", plain)
	}
	for _, line := range strings.Split(strings.TrimSpace(plain), "\n") {
		if width := tview.TaggedStringWidth(line); width > 32 {
			t.Fatalf("line width = %d, want <= 32: %q", width, line)
		}
	}
	if got := renderMarkdown("plain text", 0, theme.Default()); !strings.Contains(stripMarkdownTags(got), "plain text") {
		t.Fatalf("default-width rendering = %q", got)
	}
	if !backgroundIsLight(tcell.ColorWhite) || backgroundIsLight(tcell.ColorBlack) {
		t.Fatal("background luminance classification failed")
	}
}

func TestMarkdownDetailsSimulationAndWidth(t *testing.T) {
	app, task := newTestApp(t)
	description := markdownFixture + "\n" + strings.Repeat("A long paragraph for panel wrapping. ", 12)
	if err := app.Service.Update(t.Context(), task.ID, service.UpdateInput{Description: &description}); err != nil {
		t.Fatal(err)
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(100, 90)
	app.Layout().SetRect(0, 0, 100, 90)
	app.Layout().Draw(screen)
	app.Select(task.ID)
	app.Layout().Draw(screen)
	screen.Show()
	content := simulationText(screen, 100, 90)
	compact := strings.ReplaceAll(content, " ", "")
	for _, wanted := range []string{"Heading", "nested item", "quoted paragraph", "package main", "println", "世界"} {
		wanted = strings.ReplaceAll(wanted, " ", "")
		if !strings.Contains(compact, wanted) {
			t.Fatalf("details screen does not contain %q:\n%s", wanted, content)
		}
	}
	if strings.Contains(content, "```go") || strings.Contains(content, "**strong**") {
		t.Fatalf("raw Markdown remains on details screen:\n%s", content)
	}
	colors := map[tcell.Color]bool{}
	for y := 0; y < 90; y++ {
		for x := 0; x < 100; x++ {
			_, _, style, _ := screen.GetContent(x, y)
			foreground, _, _ := style.Decompose()
			colors[foreground] = true
		}
	}
	if len(colors) < 3 {
		t.Fatalf("syntax and theme colors were not rendered: %#v", colors)
	}

	narrow := renderMarkdown(description, 35, app.ColorTheme)
	wide := renderMarkdown(description, 100, app.ColorTheme)
	if strings.Count(narrow, "\n") <= strings.Count(wide, "\n") {
		t.Fatalf("narrow output lines = %d, wide = %d", strings.Count(narrow, "\n"), strings.Count(wide, "\n"))
	}
	app.Details.ScrollTo(3, 0)
	app.Layout().Draw(screen)
}

func TestMarkdownDetailsResizeRerendersAndPreservesScroll(t *testing.T) {
	app, task := newTestApp(t)
	description := strings.Repeat("A readable paragraph that wraps at the Details panel width. ", 20)
	if err := app.Service.Update(t.Context(), task.ID, service.UpdateInput{Description: &description}); err != nil {
		t.Fatal(err)
	}
	app.selectNode(task.ID)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(120, 40)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(screen)
	wide := app.Details.GetText(false)
	app.Details.ScrollTo(3, 0)

	screen.SetSize(80, 24)
	app.Layout().SetRect(0, 0, 80, 24)
	app.Layout().Draw(screen)
	narrow := app.Details.GetText(false)
	if narrow == wide || strings.Count(narrow, "\n") <= strings.Count(wide, "\n") {
		t.Fatalf("Markdown was not reflowed on resize: wide lines = %d, narrow lines = %d", strings.Count(wide, "\n"), strings.Count(narrow, "\n"))
	}
	row, column := app.Details.GetScrollOffset()
	if row != 3 || column != 0 {
		t.Fatalf("scroll after resize = %d,%d, want 3,0", row, column)
	}

	app.updateSession(func(s *state.Session) { s.DependencyProportion = 2 })
	app.detailPanels.ResizeItem(app.Dependencies, 0, 2)
	app.Layout().Draw(screen)
	if reflowed := app.Details.GetText(false); reflowed == narrow {
		t.Fatal("Markdown was not reflowed after changing the panel proportion")
	}
	row, column = app.Details.GetScrollOffset()
	if row != 3 || column != 0 {
		t.Fatalf("scroll after proportion change = %d,%d, want 3,0", row, column)
	}
}
