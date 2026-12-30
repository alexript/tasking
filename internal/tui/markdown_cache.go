package tui

import (
	"container/list"
	"fmt"
	"sync"

	"github.com/alecthomas/chroma/v2"
	chromaStyles "github.com/alecthomas/chroma/v2/styles"
	"github.com/alexript/tasking/internal/theme"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/ansi"
	"github.com/muesli/termenv"
	"github.com/rivo/tview"
)

const (
	markdownCacheCapacity   = 128
	glamourRendererCapacity = 16
)

// markdownKey identifies one rendered Markdown fragment: the rendered output
// is a pure function of the source content, the wrap width and the theme
// colors, so a content-based key invalidates itself whenever an entity
// changes, a panel resizes or the theme switches.
type markdownKey struct {
	signature string
	width     int
	content   string
}

type glamourRendererKey struct {
	signature string
	width     int
}

// markdownCache memoizes rendered Markdown and reuses one glamour renderer
// per (theme, width) pair instead of rebuilding the goldmark parser and the
// ANSI style configuration on every call.
type markdownCache struct {
	mu        sync.Mutex
	entries   map[markdownKey]*list.Element
	order     *list.List
	renderers map[glamourRendererKey]*glamour.TermRenderer
}

func newMarkdownCache() *markdownCache {
	return &markdownCache{
		entries:   map[markdownKey]*list.Element{},
		order:     list.New(),
		renderers: map[glamourRendererKey]*glamour.TermRenderer{},
	}
}

var markdown = newMarkdownCache()

// themeSignature summarizes every theme color the TUI derives its rendered
// text from. It keys both the Markdown cache and the tree cache, so any
// theme change invalidates both at once.
func themeSignature(colors theme.Theme) string {
	light := byte('d')
	if backgroundIsLight(colors.Styles.PrimitiveBackgroundColor) {
		light = 'l'
	}
	return fmt.Sprintf("%d|%d|%d|%d|%d|%d|%d|%d|%d|%c",
		colors.Styles.PrimaryTextColor.Hex(),
		colors.Styles.SecondaryTextColor.Hex(),
		colors.Styles.GraphicsColor.Hex(),
		colors.Accent.Hex(),
		colors.Muted.Hex(),
		colors.Highlight.Hex(),
		colors.Error.Hex(),
		colors.Styles.PrimitiveBackgroundColor.Hex(),
		colors.Styles.ContrastBackgroundColor.Hex(),
		light)
}

func renderMarkdown(content string, width int, colors theme.Theme) string {
	if content == "" {
		return ""
	}
	if width <= 0 {
		width = 80
	}
	key := markdownKey{signature: themeSignature(colors), width: width, content: content}
	if rendered, ok := markdown.get(key); ok {
		return rendered
	}
	rendered := renderMarkdownUncached(content, width, colors)
	markdown.put(key, rendered)
	return rendered
}

// renderMarkdownUncached renders without consulting the output cache; it
// still reuses the pooled glamour renderer. It is the cache-miss path and the
// fallback for tests and benchmarks of the raw renderer.
func renderMarkdownUncached(content string, width int, colors theme.Theme) string {
	if width <= 0 {
		width = 80
	}
	signature := themeSignature(colors)
	styles, chromaStyle := markdownStyles(colors)
	renderer, ok := markdown.borrowRenderer(signature, width, styles, chromaStyle)
	if !ok {
		return tview.Escape(content)
	}
	markdown.mu.Lock()
	rendered, err := renderer.Render(content)
	markdown.mu.Unlock()
	if err != nil {
		return tview.Escape(content)
	}
	return closeUnderlineTags(tview.TranslateANSI(normalizeANSIAttributes(rendered)))
}

func markdownStyles(colors theme.Theme) (ansi.StyleConfig, *chroma.Style) {
	registerMarkdownChromaFormatter()
	name, entries := markdownChromaPalette(colors)
	chromaStyle := chroma.MustNewStyle(name, entries)
	bold, italic, underline := true, true, true
	styles := ansi.StyleConfig{
		Document:       ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: markdownColor(colors.Styles.PrimaryTextColor)}},
		Heading:        ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: markdownColor(colors.Accent), Bold: &bold}},
		Text:           ansi.StylePrimitive{Color: markdownColor(colors.Styles.PrimaryTextColor)},
		Emph:           ansi.StylePrimitive{Color: markdownColor(colors.Styles.SecondaryTextColor), Italic: &italic},
		Strong:         ansi.StylePrimitive{Color: markdownColor(colors.Highlight), Bold: &bold},
		Strikethrough:  ansi.StylePrimitive{Color: markdownColor(colors.Muted)},
		HorizontalRule: ansi.StylePrimitive{Color: markdownColor(colors.Muted)},
		BlockQuote:     ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: markdownColor(colors.Muted), Italic: &italic}},
		Link:           ansi.StylePrimitive{Color: markdownColor(colors.Accent), Underline: &underline},
		LinkText:       ansi.StylePrimitive{Color: markdownColor(colors.Highlight), Bold: &bold},
		Code: ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{
			Color: markdownColor(colors.Highlight), BackgroundColor: markdownColor(colors.Styles.ContrastBackgroundColor),
		}},
		CodeBlock: ansi.StyleCodeBlock{StyleBlock: ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{
			Color: markdownColor(colors.Styles.PrimaryTextColor), BackgroundColor: markdownColor(colors.Styles.ContrastBackgroundColor),
		}}, Theme: chromaStyle.Name},
	}
	return styles, chromaStyle
}

// markdownEntry pairs the cache key with its rendered output so LRU eviction
// can find the map slot of the evicted element.
type markdownEntry struct {
	key      markdownKey
	rendered string
}

func (c *markdownCache) get(key markdownKey) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	element, exists := c.entries[key]
	if !exists {
		return "", false
	}
	c.order.MoveToFront(element)
	return element.Value.(markdownEntry).rendered, true
}

func (c *markdownCache) put(key markdownKey, rendered string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if element, exists := c.entries[key]; exists {
		c.order.MoveToFront(element)
		element.Value = markdownEntry{key: key, rendered: rendered}
		return
	}
	element := c.order.PushFront(markdownEntry{key: key, rendered: rendered})
	c.entries[key] = element
	for c.order.Len() > markdownCacheCapacity {
		oldest := c.order.Back()
		if oldest == nil {
			break
		}
		entry := oldest.Value.(markdownEntry)
		delete(c.entries, entry.key)
		c.order.Remove(oldest)
	}
}

// borrowRenderer returns the pooled renderer for the (theme, width) pair,
// creating it on first use. The second result reports whether a renderer is
// available; failed creations are not pooled, so callers fall back to plain
// escaped text exactly like before.
func (c *markdownCache) borrowRenderer(signature string, width int, styles ansi.StyleConfig, chromaStyle *chroma.Style) (*glamour.TermRenderer, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// c.mu is the global markdown cache mutex also held around Render, so
	// registering into chroma's global registry here never races styles.Get.
	if _, exists := chromaStyles.Registry[chromaStyle.Name]; !exists {
		chromaStyles.Register(chromaStyle)
	}
	key := glamourRendererKey{signature: signature, width: width}
	if renderer, exists := c.renderers[key]; exists {
		return renderer, true
	}
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(styles), glamour.WithWordWrap(width), glamour.WithColorProfile(termenv.TrueColor),
		glamour.WithTableWrap(true), glamour.WithChromaFormatter(markdownChromaFormatterName),
	)
	if err != nil {
		return nil, false
	}
	c.renderers[key] = renderer
	for len(c.renderers) > glamourRendererCapacity {
		for stale := range c.renderers {
			if stale != key {
				delete(c.renderers, stale)
				break
			}
		}
	}
	return renderer, true
}
