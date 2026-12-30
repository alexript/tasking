package theme

import (
	"fmt"
	"sort"
	"strings"

	catppuccin "github.com/catppuccin/go"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const DefaultName = "default"

var defaultStyles = func() tview.Theme {
	styles := tview.Styles
	styles.ContrastSecondaryTextColor = tcell.ColorSilver
	styles.TertiaryTextColor = tcell.ColorGray
	return styles
}()

type Theme struct {
	Name               string
	Label              string
	Source             string
	Styles             tview.Theme
	Accent             tcell.Color
	Muted              tcell.Color
	Highlight          tcell.Color
	Error              tcell.Color
	ButtonBackground   tcell.Color
	ButtonText         tcell.Color
	ButtonDisabledText tcell.Color
}

func (t Theme) KindColor(kind string) tcell.Color {
	switch kind {
	case "epic":
		return t.Accent
	case "story":
		return t.Styles.GraphicsColor
	case "task":
		return t.Styles.PrimaryTextColor
	case "subtask":
		return t.Styles.SecondaryTextColor
	case "bug":
		return t.Error
	default:
		return t.Styles.PrimaryTextColor
	}
}

func (t Theme) StateColor(state string) tcell.Color {
	switch state {
	case "open":
		return t.Styles.SecondaryTextColor
	case "ready":
		return t.Accent
	case "blocked":
		return t.Highlight
	case "done":
		return t.Muted
	case "deleted":
		return t.Error
	default:
		return t.Styles.PrimaryTextColor
	}
}

func (t Theme) DisplayName() string {
	if t.Label != "" {
		return t.Label
	}
	return t.Name
}

type Registry struct {
	themes       []Theme
	byName       map[string]int
	builtInCount int
}

func Default() Theme {
	defaultTheme := Theme{
		Name: DefaultName, Label: "Tasking Default", Styles: defaultStyles,
		Accent: tcell.ColorAqua, Muted: tcell.ColorGray, Highlight: tcell.ColorYellow, Error: tcell.ColorRed,
	}
	defaultTheme.ButtonBackground = defaultTheme.Styles.PrimitiveBackgroundColor
	defaultTheme.ButtonText = defaultTheme.Highlight
	defaultTheme.ButtonDisabledText = defaultTheme.Muted
	return defaultTheme
}

func Builtins() *Registry {
	registry := &Registry{byName: make(map[string]int)}
	registry.add(Default())
	dark := Default()
	dark.Name = "dark"
	dark.Label = "Dark"
	dark.Styles.PrimitiveBackgroundColor = tcell.ColorBlack
	dark.Styles.ContrastBackgroundColor = tcell.ColorBlack
	dark.Styles.MoreContrastBackgroundColor = tcell.GetColor("#606060")
	dark.Styles.BorderColor = tcell.ColorBlue
	dark.Styles.TitleColor = tcell.ColorAqua
	dark.Styles.PrimaryTextColor = tcell.ColorWhite
	dark.Styles.SecondaryTextColor = tcell.ColorGray
	dark.Accent = tcell.ColorYellow
	dark.ButtonBackground = dark.Styles.MoreContrastBackgroundColor
	dark.ButtonText = dark.Highlight
	dark.ButtonDisabledText = dark.Styles.PrimaryTextColor
	registry.add(dark)
	light := Default()
	light.Name = "light"
	light.Label = "Light"
	light.Styles.PrimitiveBackgroundColor = tcell.ColorWhite
	light.Styles.ContrastBackgroundColor = tcell.ColorWhite
	light.Styles.MoreContrastBackgroundColor = tcell.ColorLightGray
	light.Styles.BorderColor = tcell.ColorBlue
	light.Styles.TitleColor = tcell.ColorDarkBlue
	light.Styles.PrimaryTextColor = tcell.ColorBlack
	light.Styles.GraphicsColor = tcell.ColorTeal
	light.Styles.SecondaryTextColor = tcell.ColorDimGray
	light.Styles.TertiaryTextColor = tcell.ColorGreen
	light.Styles.ContrastSecondaryTextColor = tcell.ColorDimGray
	light.Styles.InverseTextColor = tcell.ColorWhite
	light.Accent = tcell.ColorPurple
	light.Highlight = tcell.ColorTeal
	light.Muted = tcell.ColorDimGray
	light.Error = tcell.ColorDarkRed
	light.ButtonBackground = tcell.GetColor("#f0f0f0")
	light.ButtonText = light.Styles.PrimaryTextColor
	light.ButtonDisabledText = light.Muted
	registry.add(light)
	for _, flavor := range []catppuccin.Flavor{catppuccin.Latte, catppuccin.Frappe, catppuccin.Macchiato, catppuccin.Mocha} {
		registry.add(catppuccinTheme(flavor))
	}
	registry.builtInCount = len(registry.themes)
	return registry
}

func (r *Registry) List() []Theme {
	return append([]Theme(nil), r.themes...)
}

func (r *Registry) Get(name string) (Theme, bool) {
	index, ok := r.byName[name]
	if !ok {
		return Theme{}, false
	}
	return r.themes[index], true
}

func (r *Registry) add(theme Theme) {
	r.byName[theme.Name] = len(r.themes)
	r.themes = append(r.themes, theme)
}

func (r *Registry) addCustom(theme Theme) error {
	if index, exists := r.byName[theme.Name]; exists {
		if index < r.builtInCount {
			return fmt.Errorf("custom theme %q conflicts with a built-in theme", theme.Name)
		}
		r.themes[index] = theme
		return nil
	}
	r.add(theme)
	return nil
}

func (r *Registry) sortCustom() {
	custom := r.themes[r.builtInCount:]
	sort.SliceStable(custom, func(i, j int) bool {
		return strings.ToLower(custom[i].DisplayName()) < strings.ToLower(custom[j].DisplayName())
	})
	r.byName = make(map[string]int, len(r.themes))
	for index, theme := range r.themes {
		r.byName[theme.Name] = index
	}
}

func catppuccinTheme(flavor catppuccin.Flavor) Theme {
	name := flavor.Name()
	result := Theme{
		Name: "catppuccin-" + name, Label: "Catppuccin " + strings.ToUpper(name[:1]) + name[1:],
		Styles: tview.Theme{
			PrimitiveBackgroundColor:    catppuccinColor(flavor.Base()),
			ContrastBackgroundColor:     catppuccinColor(flavor.Surface0()),
			MoreContrastBackgroundColor: catppuccinColor(flavor.Surface1()),
			BorderColor:                 catppuccinColor(flavor.Overlay2()),
			TitleColor:                  catppuccinColor(flavor.Mauve()),
			GraphicsColor:               catppuccinColor(flavor.Sky()),
			PrimaryTextColor:            catppuccinColor(flavor.Text()),
			SecondaryTextColor:          catppuccinColor(flavor.Yellow()),
			TertiaryTextColor:           catppuccinColor(flavor.Overlay2()),
			InverseTextColor:            catppuccinColor(flavor.Base()),
			ContrastSecondaryTextColor:  catppuccinColor(flavor.Subtext1()),
		},
		Accent: catppuccinColor(flavor.Sky()), Muted: catppuccinColor(flavor.Subtext0()),
		Highlight: catppuccinColor(flavor.Yellow()), Error: catppuccinColor(flavor.Red()),
	}
	if flavor == catppuccin.Latte {
		result.Accent = catppuccinColor(flavor.Mauve())
		result.Highlight = tcell.GetColor("#b00020")
		result.Muted = catppuccinColor(flavor.Subtext1())
		result.Styles.TertiaryTextColor = catppuccinColor(flavor.Subtext1())
		result.Styles.MoreContrastBackgroundColor = catppuccinColor(flavor.Mantle())
		result.Styles.GraphicsColor = catppuccinColor(flavor.Mauve())
		result.Styles.SecondaryTextColor = catppuccinColor(flavor.Text())
		result.Styles.ContrastSecondaryTextColor = catppuccinColor(flavor.Text())
	}
	result.ButtonBackground = result.Styles.PrimitiveBackgroundColor
	result.ButtonText = result.Highlight
	result.ButtonDisabledText = result.Muted
	return result
}

func catppuccinColor(color catppuccin.Color) tcell.Color {
	return tcell.GetColor(color.Hex)
}

func ColorTag(color tcell.Color) string {
	value := color.Hex()
	if value < 0 {
		return "-"
	}
	return fmt.Sprintf("#%06x", value)
}
