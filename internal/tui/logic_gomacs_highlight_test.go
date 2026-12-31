package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alexript/tasking/internal/gomacs"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
)

func TestLogicGomacsChromaHighlightUsesThemeColors(t *testing.T) {
	app, _ := newTestApp(t)
	colors := theme.Default()
	colors.Accent = tcell.GetColor("#110203")
	colors.Muted = tcell.GetColor("#040506")
	colors.Highlight = tcell.GetColor("#070809")
	colors.Error = tcell.GetColor("#ee0000")
	colors.Styles.SecondaryTextColor = tcell.GetColor("#0a0b0c")
	colors.Styles.GraphicsColor = tcell.GetColor("#0d0e0f")
	colors.Styles.PrimaryTextColor = tcell.GetColor("#101112")
	app.ColorTheme = colors

	if got := lispTokenColor(chroma.Error, colors); got != colors.Error {
		t.Fatalf("lispTokenColor(chroma.Error) = %v, want %v", got, colors.Error)
	}

	content := "(defn demo [id] \"ok\" 42) // cond \"missing\"\n" +
		"/* block\nline comment */\n" +
		"(defn plain [] name)\n"
	projectDir := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeTUILogicFile(t, projectDir, "rules.lisp", content)

	sources := app.ShowLogicSources()
	editor := sources.OpenEditorAt(projectIndexOf(t, sources, "rules.lisp"))
	buf := editor.GomacsBridge().Buffer()

	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	ts := gomacs.NewTCellScreen(sim, 3, 2, 100, 20)
	prevScreen := gomacs.CurrentScreen()
	gomacs.SetScreen(ts)
	t.Cleanup(func() { gomacs.SetScreen(prevScreen) })

	lines := strings.Split(content, "\n")
	draw := func() {
		ts.Clear(0, 0)
		for i, row := range buf.Rows {
			if row.Render != "" {
				row.Print(0, i, 0, 0, 100, row.Render, buf)
			}
		}
	}
	assertHex := func(lineIdx int, fragment string, runeOff int, want tcell.Color) {
		t.Helper()
		byteIdx := strings.Index(lines[lineIdx], fragment)
		if byteIdx < 0 {
			t.Fatalf("fragment %q missing on line %d", fragment, lineIdx)
		}
		runeIdx := len([]rune(lines[lineIdx][:byteIdx])) + runeOff
		primary, _, style, _ := sim.GetContent(3+runeIdx, 2+lineIdx)
		fg, _, _ := style.Decompose()
		if fg.Hex() != want.Hex() || fg.Hex() < 0 {
			t.Fatalf("cell line %d rune %d (%q) fg = %v (hex %x), want %v (hex %x)", lineIdx, runeIdx, primary, fg, fg.Hex(), want, want.Hex())
		}
	}

	draw()
	assertHex(0, "defn", 0, colors.Accent)
	assertHex(0, "[", 0, colors.Styles.GraphicsColor)
	assertHex(0, "]", 0, colors.Styles.GraphicsColor)
	assertHex(0, "\"ok\"", 1, colors.Highlight)
	assertHex(0, "42", 0, colors.Styles.SecondaryTextColor)
	assertHex(0, "id", 0, colors.Styles.PrimaryTextColor)
	commentStart := strings.Index(lines[0], "//")
	commentRunes := len([]rune(lines[0][:commentStart]))
	_, _, commentStyle, _ := sim.GetContent(3+commentRunes, 2)
	commentFg, _, _ := commentStyle.Decompose()
	if commentFg.Hex() != colors.Muted.Hex() {
		t.Fatalf("comment fg = %v, want %v", commentFg, colors.Muted)
	}
	// Second line of multiline block comment keeps Muted color through gomacs render.
	assertHex(2, "line comment", 0, colors.Muted)

	// Theme changes apply on next highlight without rebinding the colorizer.
	colors.Accent = tcell.GetColor("#221100")
	app.ColorTheme = colors
	buf.Highlight()
	draw()
	assertHex(0, "defn", 0, colors.Accent)

	// Error token mapped through lispTokenColor renders with theme Error color.
	buf.SetSyntaxColorizer("lisp", func(string) ([]chroma.Token, error) {
		return []chroma.Token{
			{Type: chroma.Error, Value: lines[0]},
		}, nil
	}, func(tt chroma.TokenType) tcell.Color {
		return lispTokenColor(tt, app.ColorTheme)
	})
	draw()
	_, _, errStyle, _ := sim.GetContent(3, 2)
	errFg, _, _ := errStyle.Decompose()
	if errFg.Hex() != colors.Error.Hex() {
		t.Fatalf("Error token fg through gomacs render = %v, want %v", errFg, colors.Error)
	}
}
