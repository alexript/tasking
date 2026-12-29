package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
)

func TestRenderMarkdownCacheMatchesUncached(t *testing.T) {
	colors := theme.Default()
	cached := renderMarkdown(markdownFixture, 64, colors)
	uncached := renderMarkdownUncached(markdownFixture, 64, colors)
	if cached != uncached {
		t.Fatal("cached Markdown output differs from the uncached render")
	}
	again := renderMarkdown(markdownFixture, 64, colors)
	if again != cached {
		t.Fatal("repeated cached render returned a different string")
	}
}

func TestRenderMarkdownCacheKeysByWidthAndTheme(t *testing.T) {
	colors := theme.Default()
	if renderMarkdown("plain text", 0, colors) == "" {
		t.Fatal("zero width render returned nothing")
	}
	wide := renderMarkdown(strings.Repeat("readable words ", 40), 80, colors)
	narrow := renderMarkdown(strings.Repeat("readable words ", 40), 30, colors)
	if strings.Count(narrow, "\n") <= strings.Count(wide, "\n") {
		t.Fatal("cache did not distinguish panel widths")
	}
	tinted := colors
	tinted.Accent = tcell.NewRGBColor(250, 10, 10)
	withAccent := renderMarkdown("Visit [tasking](https://example.com) now.", 64, tinted)
	plain := renderMarkdown("Visit [tasking](https://example.com) now.", 64, colors)
	if withAccent == plain {
		t.Fatal("cache did not distinguish theme colors")
	}
	if !strings.Contains(withAccent, theme.ColorTag(tinted.Accent)) {
		t.Fatalf("tinted accent missing from %q", withAccent)
	}
}

func TestMarkdownCacheCapacityAndEviction(t *testing.T) {
	colors := theme.Default()
	for index := 0; index < markdownCacheCapacity+10; index++ {
		renderMarkdown(fmt.Sprintf("content %d", index), 64, colors)
	}
	if len(markdown.entries) > markdownCacheCapacity {
		t.Fatalf("cache size = %d, want <= %d", len(markdown.entries), markdownCacheCapacity)
	}
	evicted := renderMarkdown("content 0", 64, colors)
	if evicted == "" {
		t.Fatal("evicted entry did not render again")
	}
	if len(markdown.entries) > markdownCacheCapacity {
		t.Fatalf("cache size after re-render = %d", len(markdown.entries))
	}
}

func TestGlamourRendererPoolBound(t *testing.T) {
	colors := theme.Default()
	for _, width := range []int{40, 50, 60, 64, 70, 80} {
		renderMarkdown("pool probe", width, colors)
	}
	if len(markdown.renderers) == 0 {
		t.Fatal("no renderer was pooled")
	}
	if len(markdown.renderers) > glamourRendererCapacity {
		t.Fatalf("renderer pool size = %d, want <= %d", len(markdown.renderers), glamourRendererCapacity)
	}
}

func TestThemeSignatureTracksColorsAndLightness(t *testing.T) {
	base := themeSignature(theme.Default())
	if base != themeSignature(theme.Default()) {
		t.Fatal("signature is not stable for the same theme")
	}
	tinted := theme.Default()
	tinted.Accent = tcell.NewRGBColor(1, 2, 3)
	if themeSignature(tinted) == base {
		t.Fatal("signature ignored the accent color")
	}
	light := theme.Default()
	light.Styles.PrimitiveBackgroundColor = tcell.ColorWhite
	if themeSignature(light) == base {
		t.Fatal("signature ignored the background lightness")
	}
}
