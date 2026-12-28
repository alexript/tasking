package tui

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type ResourceEditorScreen struct {
	app      *App
	path     string
	kind     ux.ResourceKind
	creating bool
	dirty    bool
	version  storage.Version
	saved    string

	Layout *tview.Flex
	Editor *scrollableTextArea
	Footer *tview.TextView
	Issues *tview.List

	issuesShown   bool
	currentIssues []ux.ResourceIssue
	conflict      *storage.ResourceConflict
	diffPanes     *tview.Flex
	preview       *tview.TextView
	confirmPanes  *tview.Flex
	confirmText   string
}

func uxSessionInProgress() bool {
	uxSessionState.Lock()
	defer uxSessionState.Unlock()
	return uxSessionState.active
}

func (a *App) ShowResourceEditor(name string) (*ResourceEditorScreen, error) {
	snapshot, err := a.Service.ReadUXResource(name)
	if err != nil {
		return nil, err
	}
	if !snapshot.Version.Exists {
		return nil, fmt.Errorf("UX resource %q does not exist", name)
	}
	return a.openResourceEditor(snapshot, false), nil
}

func (a *App) ShowResourceCreate(kind ux.ResourceKind) (*ResourceEditorScreen, error) {
	switch kind {
	case ux.ResourcePersona, ux.ResourceScenario, ux.ResourceSkill:
	default:
		return nil, fmt.Errorf("unsupported UX resource kind %q", kind)
	}
	id, err := ux.NewResourceID(string(kind))
	if err != nil {
		return nil, err
	}
	snapshot, err := a.newResourceSnapshot(kind, id)
	if err != nil {
		return nil, err
	}
	return a.openResourceEditor(snapshot, true), nil
}

func (a *App) newResourceSnapshot(kind ux.ResourceKind, id string) (service.UXResourceSnapshot, error) {
	switch kind {
	case ux.ResourcePersona:
		content, err := ux.PersonaTemplate(id, l10n.Tr("tui.resource_default_name"))
		if err != nil {
			return service.UXResourceSnapshot{}, err
		}
		return service.UXResourceSnapshot{Path: ".tasking/ux/personas/" + id + ".yaml", Content: content}, nil
	case ux.ResourceScenario:
		content, err := ux.ScenarioTemplate(id, l10n.Tr("tui.resource_default_title"))
		if err != nil {
			return service.UXResourceSnapshot{}, err
		}
		return service.UXResourceSnapshot{Path: ".tasking/ux/scenarios/" + id + ".yaml", Content: content}, nil
	default:
		content := "# " + id + "\n\n"
		return service.UXResourceSnapshot{Path: ".agents/skills/ux-researcher/" + id + ".md", Content: []byte(content)}, nil
	}
}

func (a *App) openResourceEditor(snapshot service.UXResourceSnapshot, creating bool) *ResourceEditorScreen {
	kind, _ := ux.ResourceKindForPath(snapshot.Path)
	screen := &ResourceEditorScreen{
		app: a, path: snapshot.Path, kind: kind, creating: creating, version: snapshot.Version,
		Editor: newScrollableTextArea(a), Footer: tview.NewTextView(),
	}
	screen.Editor.SetText(string(snapshot.Content), false)
	screen.saved = string(snapshot.Content)
	if creating {
		screen.saved = ""
		screen.dirty = true
	}
	screen.Editor.SetChangedFunc(func() {
		dirty := screen.text() != screen.saved
		if dirty != screen.dirty {
			screen.dirty = dirty
			screen.updateTitle()
		}
	})
	screen.Editor.SetWrap(true)
	screen.Issues = tview.NewList()
	screen.Issues.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.resource_issues_title")))
	screen.Issues.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		screen.jumpToIssue(index)
	})
	screen.Issues.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.app.Application.SetFocus(screen.Editor)
			return nil
		}
		return event
	})
	screen.Footer.SetText(l10n.Tr("tui.resource_hint")).
		SetDynamicColors(true).SetTextAlign(tview.AlignCenter)
	screen.Layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(screen.Editor, 0, 1, true).
		AddItem(screen.Footer, 1, 0, false)
	screen.Layout.SetBorder(true)
	screen.Layout.SetInputCapture(screen.inputCapture)
	a.activeResource = screen
	a.Pages.AddAndSwitchToPage("resource", screen.Layout, true)
	a.Application.SetFocus(screen.Editor)
	screen.updateTitle()
	return screen
}

func (s *ResourceEditorScreen) inputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyCtrlS:
		if s.dirty {
			s.showSaveConfirm()
			return nil
		}
		s.save()
		return nil
	case tcell.KeyCtrlP:
		s.showPreview()
		return nil
	case tcell.KeyEsc:
		s.requestClose()
		return nil
	case tcell.KeyCtrlD:
		s.duplicate()
		return nil
	case tcell.KeyCtrlX:
		s.requestArchive()
		return nil
	}
	return event
}

func (s *ResourceEditorScreen) updateTitle() {
	title := l10n.Tr("tui.resource", s.displayName())
	if s.dirty {
		title += l10n.Tr("tui.resource_unsaved")
	}
	s.Layout.SetTitle(s.app.symbolTitle(iconForAction(ActionDocuments), title))
}

func (s *ResourceEditorScreen) displayName() string {
	if s.creating {
		return l10n.Tr("tui.resource_new", s.path)
	}
	return s.path
}

func (s *ResourceEditorScreen) content() []byte {
	return []byte(s.text())
}

func (s *ResourceEditorScreen) text() string {
	return s.Editor.GetText()
}

func (s *ResourceEditorScreen) save() {
	issues, validateErr := ux.ValidateResourceIssues(s.path, s.content())
	if validateErr != nil {
		s.app.setError(validateErr)
		return
	}
	if s.kind == ux.ResourceSkill && !strings.HasPrefix(s.path, ux.ArchiveRoot+"/") {
		structure, err := s.app.Service.SkillWriteIssues(s.path, s.content())
		if err != nil {
			s.app.setError(err)
			return
		}
		issues = appendIssues(issues, structure)
	}
	warnings := filterWarningIssues(issues)
	if len(warnings) < len(issues) {
		s.showIssues(issues)
		return
	}
	s.hideIssues()
	ctx := context.Background()
	var err error
	if s.creating || !s.version.Exists {
		err = s.app.Service.CreateUXResource(ctx, s.path, s.content())
	} else {
		version := s.version
		err = s.app.Service.WriteUXResources(ctx, []service.UXResourceInput{
			{Path: s.path, Content: s.content(), ExpectedVersion: &version},
		})
	}
	if err != nil {
		var conflict *storage.ResourceConflict
		if errors.As(err, &conflict) {
			s.showConflict(conflict)
			return
		}
		s.app.setError(err)
		return
	}
	s.markSaved(l10n.Tr("tui.resource_saved"))
	if len(warnings) > 0 {
		s.showWarnings(warnings)
	}
	if s.kind == ux.ResourceSkill && !strings.HasPrefix(s.path, ux.ArchiveRoot+"/") && len(warnings) == 0 {
		s.smokeCheckSkill()
	}
}

func appendIssues(issues, extra []ux.ResourceIssue) []ux.ResourceIssue {
	seen := make(map[ux.ResourceIssue]struct{}, len(issues)+len(extra))
	for _, issue := range issues {
		seen[issue] = struct{}{}
	}
	for _, issue := range extra {
		if _, duplicate := seen[issue]; duplicate {
			continue
		}
		seen[issue] = struct{}{}
		issues = append(issues, issue)
	}
	return issues
}

// smokeCheckSkill loads the saved skill through the project skill loader
// contract; a failure after the save is surfaced as an error. It runs only
// for clean saves: warned states are already surfaced by the issues panel.
func (s *ResourceEditorScreen) smokeCheckSkill() {
	skill, err := s.app.Service.LoadSkill(s.path)
	if err != nil {
		s.app.setError(err)
		return
	}
	label := strings.TrimSpace(skill.Name)
	if label == "" {
		label = path.Base(path.Dir(s.path))
	}
	s.app.Status.SetText(l10n.Tr("tui.resource_skill_loaded", label))
}

func filterWarningIssues(issues []ux.ResourceIssue) []ux.ResourceIssue {
	var warnings []ux.ResourceIssue
	for _, issue := range issues {
		if !issue.Blocking() {
			warnings = append(warnings, issue)
		}
	}
	return warnings
}

func (s *ResourceEditorScreen) markSaved(message string) {
	if snapshot, err := s.app.Service.ReadUXResource(s.path); err == nil {
		s.version = snapshot.Version
	}
	s.saved = s.text()
	s.creating = false
	s.dirty = false
	s.hideIssues()
	s.updateTitle()
	s.app.Status.SetText(message)
}

func (s *ResourceEditorScreen) showIssues(issues []ux.ResourceIssue) {
	s.presentIssues(issues, l10n.Tr("tui.resource_issues_rejected"), true)
}

func (s *ResourceEditorScreen) showWarnings(issues []ux.ResourceIssue) {
	s.presentIssues(issues, l10n.Tr("tui.resource_saved_warnings"), false)
}

func (s *ResourceEditorScreen) presentIssues(issues []ux.ResourceIssue, status string, focus bool) {
	s.currentIssues = issues
	s.Issues.Clear()
	for _, issue := range issues {
		label := issue.String()
		if issue.Line > 0 {
			label += l10n.Tr("tui.resource_issue_line", issue.Line)
		}
		s.Issues.AddItem(tview.Escape(label), "", 0, nil)
	}
	if !s.issuesShown {
		s.Layout.RemoveItem(s.Footer)
		s.Layout.AddItem(s.Issues, 4, 0, false)
		s.Layout.AddItem(s.Footer, 1, 0, false)
		s.issuesShown = true
	}
	s.app.Status.SetText(status)
	if focus {
		s.app.Application.SetFocus(s.Issues)
	}
}

func (s *ResourceEditorScreen) hideIssues() {
	if !s.issuesShown {
		return
	}
	s.issuesShown = false
	s.currentIssues = nil
	s.Layout.RemoveItem(s.Issues)
}

func (s *ResourceEditorScreen) jumpToIssue(index int) {
	s.app.Application.SetFocus(s.Editor)
	if index < 0 || index >= len(s.currentIssues) {
		return
	}
	issue := s.currentIssues[index]
	if issue.Line <= 0 {
		return
	}
	start := runeOffsetOfLine(s.text(), issue.Line)
	length := runesOnLine(s.text(), issue.Line)
	if length == 0 {
		length = 1
	}
	s.Editor.Select(start, start+length)
}

func (s *ResourceEditorScreen) showConflict(conflict *storage.ResourceConflict) {
	s.conflict = conflict
	external := string(conflict.Content)
	local := diffLines(strings.SplitAfter(s.text(), "\n"), strings.SplitAfter(external, "\n"))
	localView, externalView := tview.NewTextView(), tview.NewTextView()
	localView.SetDynamicColors(true).SetWrap(true).SetText(tview.Escape(local))
	externalView.SetDynamicColors(true).SetWrap(true).SetText(tview.Escape(external))
	localTitle := tview.NewTextView().SetText(l10n.Tr("tui.resource_conflict_local")).SetTextAlign(tview.AlignCenter)
	externalTitle := tview.NewTextView().SetText(l10n.Tr("tui.resource_conflict_external")).SetTextAlign(tview.AlignCenter)
	footer := tview.NewTextView().SetText(l10n.Tr("tui.resource_conflict_hint")).SetTextAlign(tview.AlignCenter)
	panes := tview.NewFlex().
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(localTitle, 1, 0, false).AddItem(localView, 0, 1, false), 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(externalTitle, 1, 0, false).AddItem(externalView, 0, 1, false), 0, 1, false)
	s.diffPanes = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.resource_conflict")).SetTextAlign(tview.AlignCenter), 1, 0, false).
		AddItem(panes, 0, 1, false).
		AddItem(footer, 1, 0, false)
	s.diffPanes.SetBorder(true)
	s.diffPanes.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlR:
			s.reloadExternal()
			return nil
		case tcell.KeyCtrlO:
			s.overwriteExternal()
			return nil
		case tcell.KeyEsc:
			s.closeConflict()
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("resource-conflict", s.diffPanes, true)
	s.app.Application.SetFocus(s.diffPanes)
}

func (s *ResourceEditorScreen) closeConflict() {
	s.conflict = nil
	s.app.Pages.RemovePage("resource-conflict")
	s.app.Pages.SwitchToPage("resource")
	s.app.Application.SetFocus(s.Editor)
}

func (s *ResourceEditorScreen) reloadExternal() {
	snapshot, err := s.app.Service.ReadUXResource(s.path)
	if err != nil {
		s.app.setError(err)
		return
	}
	s.Editor.SetText(string(snapshot.Content), false)
	s.saved = string(snapshot.Content)
	s.version = snapshot.Version
	s.dirty = false
	s.creating = false
	s.closeConflict()
	s.updateTitle()
	s.app.Status.SetText(l10n.Tr("tui.resource_reloaded"))
}

func (s *ResourceEditorScreen) overwriteExternal() {
	if err := s.app.Service.ForceWriteUXResources(context.Background(), []service.UXResourceInput{
		{Path: s.path, Content: s.content()},
	}); err != nil {
		s.app.setError(err)
		return
	}
	s.closeConflict()
	s.markSaved(l10n.Tr("tui.resource_overwritten"))
}

func (s *ResourceEditorScreen) showPreview() {
	view := tview.NewTextView().SetWrap(true).SetDynamicColors(true)
	view.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.resource_preview")))
	panel := &detailsPanel{TextView: view}
	panel.onResize = func() {
		view.SetText(renderMarkdown(s.text(), textViewWidth(view), s.app.ColorTheme))
	}
	panel.SetText(renderMarkdown(s.text(), textViewWidth(view), s.app.ColorTheme))
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyCtrlP {
			s.closePreview()
			return nil
		}
		return event
	})
	s.preview = view
	s.app.Pages.AddAndSwitchToPage("resource-preview", panel, true)
	s.app.Application.SetFocus(view)
}

func (s *ResourceEditorScreen) closePreview() {
	s.preview = nil
	s.app.Pages.RemovePage("resource-preview")
	s.app.Pages.SwitchToPage("resource")
	s.app.Application.SetFocus(s.Editor)
}

func (s *ResourceEditorScreen) showSaveConfirm() {
	header := l10n.Tr("tui.resource_save_confirm")
	headerLines := 1
	for _, warning := range uxReferenceWarnings(s.app, s.path, s.content()) {
		header += "\n· " + warning.String()
		headerLines++
	}
	savedView, currentView := tview.NewTextView(), tview.NewTextView()
	savedView.SetDynamicColors(true).SetWrap(true).SetText(tview.Escape(s.saved))
	diff := diffLines(strings.SplitAfter(s.saved, "\n"), strings.SplitAfter(s.text(), "\n"))
	currentView.SetDynamicColors(true).SetWrap(true).SetText(tview.Escape(diff))
	savedTitle := tview.NewTextView().SetText(l10n.Tr("tui.resource_saved_version")).SetTextAlign(tview.AlignCenter)
	currentTitle := tview.NewTextView().SetText(l10n.Tr("tui.resource_current_version")).SetTextAlign(tview.AlignCenter)
	footer := tview.NewTextView().SetText(l10n.Tr("tui.resource_save_hint")).SetTextAlign(tview.AlignCenter)
	panes := tview.NewFlex().
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(savedTitle, 1, 0, false).AddItem(savedView, 0, 1, false), 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(currentTitle, 1, 0, false).AddItem(currentView, 0, 1, false), 0, 1, false)
	s.confirmPanes = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewTextView().SetText(header).SetTextAlign(tview.AlignCenter), headerLines, 0, false).
		AddItem(panes, 0, 1, false).
		AddItem(footer, 1, 0, false)
	s.confirmPanes.SetBorder(true)
	s.confirmPanes.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlS, tcell.KeyEnter:
			s.hideSaveConfirm()
			s.save()
			return nil
		case tcell.KeyEsc:
			s.hideSaveConfirm()
			s.revertChanges()
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("resource-save", s.confirmPanes, true)
	s.app.Application.SetFocus(s.confirmPanes)
}

func (s *ResourceEditorScreen) hideSaveConfirm() {
	s.confirmPanes = nil
	s.app.Pages.RemovePage("resource-save")
	s.app.Pages.SwitchToPage("resource")
	s.app.Application.SetFocus(s.Editor)
}

func (s *ResourceEditorScreen) revertChanges() {
	s.Editor.SetText(s.saved, false)
	s.dirty = false
	s.hideIssues()
	s.updateTitle()
	s.app.Status.SetText(l10n.Tr("tui.resource_reverted"))
}

func (s *ResourceEditorScreen) requestClose() {
	if !s.dirty {
		s.Close()
		return
	}
	modal := tview.NewModal().SetText(l10n.Tr("tui.resource_unsaved_confirm")).
		AddButtons([]string{l10n.Tr("tui.close_without_saving"), l10n.Tr("tui.cancel")})
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		s.finishClose(buttonIndex == 0)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			s.finishClose(false)
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("resource-confirm", modal, true)
	s.app.Application.SetFocus(modal)
}

func (s *ResourceEditorScreen) finishClose(confirmed bool) {
	s.app.Pages.RemovePage("resource-confirm")
	if confirmed {
		s.Close()
		return
	}
	s.app.Application.SetFocus(s.Editor)
}

func (s *ResourceEditorScreen) Close() {
	s.app.activeResource = nil
	s.conflict = nil
	s.preview = nil
	s.confirmPanes = nil
	s.app.Pages.RemovePage("resource-conflict")
	s.app.Pages.RemovePage("resource-preview")
	s.app.Pages.RemovePage("resource-save")
	s.app.Pages.RemovePage("resource")
	if browser := s.app.activeUXResources; browser != nil {
		browser.Refresh()
		s.app.Pages.SwitchToPage("ux-resources")
		s.app.Application.SetFocus(browser.Filter)
		return
	}
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}

func (s *ResourceEditorScreen) duplicate() {
	if s.dirty || s.creating {
		s.app.Status.SetText(l10n.Tr("tui.resource_saved_required"))
		return
	}
	snapshot, err := s.app.Service.DuplicateUXResource(context.Background(), s.path)
	if err != nil {
		s.app.setError(err)
		return
	}
	s.Close()
	s.app.openResourceEditor(snapshot, false)
	s.app.Status.SetText(l10n.Tr("tui.resource_duplicated", snapshot.Path))
}

func (s *ResourceEditorScreen) requestArchive() {
	if s.dirty || s.creating {
		s.app.Status.SetText(l10n.Tr("tui.resource_saved_required"))
		return
	}
	message := l10n.Tr("tui.resource_archive_confirm", s.path)
	if uxSessionInProgress() && (s.kind == ux.ResourcePersona || s.kind == ux.ResourceScenario) {
		message = l10n.Tr("tui.resource_archive_session", s.path)
	}
	for _, warning := range uxArchiveWarnings(s.app, s.path) {
		message += "\n· " + warning.String()
	}
	s.confirmText = message
	modal := tview.NewModal().SetText(message).
		AddButtons([]string{l10n.Tr("tui.resource_archive"), l10n.Tr("tui.cancel")})
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		s.finishArchive(buttonIndex == 0)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			s.finishArchive(false)
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("resource-confirm", modal, true)
	s.app.Application.SetFocus(modal)
}

func (s *ResourceEditorScreen) finishArchive(confirmed bool) {
	s.app.Pages.RemovePage("resource-confirm")
	s.confirmText = ""
	if !confirmed {
		s.app.Application.SetFocus(s.Editor)
		return
	}
	if err := s.app.Service.ArchiveUXResource(context.Background(), s.path); err != nil {
		s.app.setError(err)
		s.app.Application.SetFocus(s.Editor)
		return
	}
	s.Close()
	s.app.Status.SetText(l10n.Tr("tui.resource_archived", s.path))
}

func runeOffsetOfLine(text string, line int) int {
	if line <= 1 {
		return 0
	}
	offset := 0
	lines := strings.SplitAfter(text, "\n")
	for index := 0; index < line-1 && index < len(lines); index++ {
		offset += utf8.RuneCountInString(lines[index])
	}
	return offset
}

func runesOnLine(text string, line int) int {
	lines := strings.SplitAfter(text, "\n")
	if line <= 0 || line > len(lines) {
		return 0
	}
	return utf8.RuneCountInString(strings.TrimSuffix(lines[line-1], "\n"))
}

func diffLines(local, external []string) string {
	if len(local)*len(external) > 4000000 {
		return diffFallback(local, external)
	}
	matrix := make([][]int, len(local)+1)
	for index := range matrix {
		matrix[index] = make([]int, len(external)+1)
	}
	for i := len(local) - 1; i >= 0; i-- {
		for j := len(external) - 1; j >= 0; j-- {
			if local[i] == external[j] {
				matrix[i][j] = matrix[i+1][j+1] + 1
				continue
			}
			if matrix[i+1][j] >= matrix[i][j+1] {
				matrix[i][j] = matrix[i+1][j]
			} else {
				matrix[i][j] = matrix[i][j+1]
			}
		}
	}
	var output strings.Builder
	i, j := 0, 0
	for i < len(local) && j < len(external) {
		switch {
		case local[i] == external[j]:
			output.WriteString("  " + local[i])
			i++
			j++
		case matrix[i+1][j] >= matrix[i][j+1]:
			output.WriteString("- " + local[i])
			i++
		default:
			output.WriteString("+ " + external[j])
			j++
		}
	}
	for ; i < len(local); i++ {
		output.WriteString("- " + local[i])
	}
	for ; j < len(external); j++ {
		output.WriteString("+ " + external[j])
	}
	return output.String()
}

func diffFallback(local, external []string) string {
	var output strings.Builder
	output.WriteString(fmt.Sprintf("local lines: %d\n", len(local)))
	output.WriteString(fmt.Sprintf("external lines: %d\n", len(external)))
	return output.String()
}
