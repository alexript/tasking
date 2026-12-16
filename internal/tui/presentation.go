package tui

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionHelp ActionID = "help.open"

type Theme struct {
	Background tcell.Color
	Border     tcell.Color
	Title      tcell.Color
	Primary    tcell.Color
	Secondary  tcell.Color
	Accent     tcell.Color
}

var themes = map[string]Theme{
	"default": {Background: tcell.ColorDefault, Border: tcell.ColorDefault, Title: tcell.ColorWhite, Primary: tcell.ColorWhite, Secondary: tcell.ColorGray, Accent: tcell.ColorAqua},
	"dark":    {Background: tcell.ColorBlack, Border: tcell.ColorBlue, Title: tcell.ColorAqua, Primary: tcell.ColorWhite, Secondary: tcell.ColorGray, Accent: tcell.ColorYellow},
	"light":   {Background: tcell.ColorWhite, Border: tcell.ColorBlue, Title: tcell.ColorDarkBlue, Primary: tcell.ColorBlack, Secondary: tcell.ColorDarkGray, Accent: tcell.ColorPurple},
}

func (a *App) ApplyPreferences() {
	theme := themes[a.Config.String("theme")]
	if theme.Background == tcell.ColorDefault && a.Config.String("theme") != "default" {
		theme = themes["default"]
	}
	tview.Styles.PrimitiveBackgroundColor = theme.Background
	tview.Styles.BorderColor = theme.Border
	tview.Styles.TitleColor = theme.Title
	tview.Styles.PrimaryTextColor = theme.Primary
	tview.Styles.SecondaryTextColor = theme.Secondary
	a.Header.SetTextColor(theme.Accent)
	a.Status.SetTextColor(theme.Accent)
	a.Refresh()
}

func (a *App) symbol(kind domain.Kind) string {
	if !a.nerdFontEnabled() {
		return map[domain.Kind]string{
			domain.KindEpic: "E", domain.KindStory: "S", domain.KindTask: "T", domain.KindSubtask: "U", domain.KindBug: "B",
		}[kind]
	}
	return map[domain.Kind]string{
		domain.KindEpic: "󰙅", domain.KindStory: "󰈔", domain.KindTask: "󰄬", domain.KindSubtask: "󰘬", domain.KindBug: "󰃤",
	}[kind]
}

func (a *App) nerdFontEnabled() bool {
	switch a.Config.String("nerdfont") {
	case "always":
		return true
	case "never":
		return false
	default:
		return os.Getenv("NERDFONT") == "1"
	}
}

func (a *App) registerHelpAction() {
	if err := a.Actions.Register(Action{
		ID: ActionHelp, Label: "help", Keys: []KeyBinding{runeBinding('?')}, Run: func() { a.ShowHelp() },
	}); err != nil {
		panic(err)
	}
}

func (a *App) ShowHelp() *tview.TextView {
	help := tview.NewTextView().SetDynamicColors(true).SetWrap(true)
	help.SetBorder(true)
	help.SetTitle(" Help and active key bindings ")
	var text strings.Builder
	text.WriteString("Tasking keyboard controls\n\n")
	text.WriteString("Arrows: navigate the tree and lists\nTab/Backtab: move between form fields\nEnter: select or activate\nEsc: close the current screen\n\n")
	text.WriteString("Actions:\n")
	ids := make([]string, 0, len(a.Actions.actions))
	for id := range a.Actions.actions {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, id := range ids {
		action := a.Actions.actions[ActionID(id)]
		fmt.Fprintf(&text, "%-28s %s\n", id, action.Label)
	}
	text.WriteString("\nCurrent bindings:\n")
	text.WriteString(a.Actions.Hints())
	help.SetText(text.String())
	help.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape || event.Rune() == '?' {
			a.Pages.RemovePage("help")
			a.Pages.SwitchToPage("main")
			a.Application.SetFocus(a.Tree)
			return nil
		}
		return event
	})
	a.Pages.AddAndSwitchToPage("help", help, true)
	a.Application.SetFocus(help)
	return help
}
