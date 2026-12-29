package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/theme"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/navidys/tvxwidgets"
	"github.com/rivo/tview"
)

type App struct {
	Service                  *service.Service
	Config                   *config.Config
	configOptions            config.LoadOptions
	Themes                   *theme.Registry
	ColorTheme               theme.Theme
	Application              *tview.Application
	Header                   *tview.TextView
	Tree                     *TreeView
	Details                  *tview.TextView
	Dependencies             *tview.TextView
	Status                   *StatusView
	Spinner                  *tvxwidgets.Spinner
	Actions                  *ActionRegistry
	Pages                    *appPages
	Session                  state.Session
	Index                    *query.Index
	activeForm               *EntityForm
	activeGroupForm          *GroupForm
	activeEpicGroupForm      *EpicGroupForm
	activeDependencies       *DependencyEditor
	activeSearch             *SearchScreen
	activeSettings           *SettingsScreen
	activeTrash              *TrashView
	activeGroupTrash         *DeletedGroupsView
	activeDiagnostics        *DiagnosticsScreen
	activeDocuments          *DocumentsScreen
	activeResource           *ResourceEditorScreen
	activePersonaForm        *PersonaForm
	activeScenarioForm       *ScenarioForm
	activeFixtureForm        *FixtureForm
	activeCriteriaForm       *CriteriaForm
	activeUXResources        *UXResourcesScreen
	activeUXRelations        *UXRelationsScreen
	activeUXReport           *UXReportScreen
	activeUXReplay           *UXReplayScreen
	activeUXCompare          *UXCompareScreen
	activeUXBaseline         *UXBaselineScreen
	activeUXBaselineSave     *UXBaselineSaveScreen
	activeReady              *ReadyScreen
	activeLogicSources       *LogicSourcesScreen
	activeLogicDiagnostics   *LogicDiagnosticsScreen
	activeLogicReference     *LogicReferenceScreen
	activeLogicDiff          *logicDiffScreen
	activeLogicFile          *detailsPanel
	activeLogicEditor        *LogicEditorScreen
	activeDocument           *detailsPanel
	activeDocumentID         domain.DocumentID
	activeRegressions        *RegressionPlansScreen
	activeRegression         *detailsPanel
	activeRegressionPlanForm *RegressionPlanForm
	activeRegressionCaseForm *RegressionCaseForm
	activeRegressionRun      *RegressionRunScreen
	activeRegressionHistory  *RegressionRunHistoryScreen
	activeAgent              *AgentScreen
	agentSelection           *tview.List
	queueUpdate              func(func())
	running                  atomic.Bool
	permissionMu             sync.Mutex
	agentFactory             func(acpclient.AgentConfig, domain.ID) agentStart
	uxSessionDriverFactory   ux.SessionDriverFactory
	defaultBindings          map[ActionID][]KeyBinding
	layout                   *tview.Flex
	body                     *tview.Flex
	detailPanels             *tview.Flex
	detailsPanel             *detailsPanel
	rootLayout               *tview.Flex
	nodes                    map[domain.ID]*tview.TreeNode
	epicGroups               *treeGroups
	selected                 domain.ID
	mode                     string
	spinnerOps               int
	spinnerDone              chan struct{}
	sessionMu                sync.Mutex
	logicRestoreOnce         sync.Once
	colorsChecked            sync.Once
	sessionTimer             *time.Timer
	sessionDirty             bool
	saveSessionState         func(string, state.Session) error
	loadConfig               func(config.LoadOptions) (*config.Config, error)
	saveConfig               func(config.Scope, string, map[string]any) (string, error)
	watcherDisabled          bool
	researchRoot             string
	uxEntityIDs              map[string]domain.ID
	uxDisabled               map[string]bool
}

type detailsPanel struct {
	*tview.TextView
	lastWidth  int
	onResize   func()
	scrollbars func() bool
}

func (p *detailsPanel) Draw(screen tcell.Screen) {
	width := textViewWidth(p.TextView)
	if width != p.lastWidth {
		row, column := p.GetScrollOffset()
		p.lastWidth = width
		if p.onResize != nil {
			p.onResize()
		}
		p.ScrollTo(row, column)
	}
	p.TextView.Draw(screen)
	if p.scrollbars != nil {
		offset, _ := p.GetScrollOffset()
		_, _, width, _ := p.GetInnerRect()
		total := len(tview.WordWrap(p.GetText(false), width))
		drawVerticalPanelScrollbar(screen, p, offset, total, p.scrollbars())
	}
}

type appDependencies struct {
	config           *config.Config
	themes           *theme.Registry
	session          state.Session
	configErr        error
	themeErr         error
	sessionErr       error
	loadConfig       func(config.LoadOptions) (*config.Config, error)
	saveConfig       func(config.Scope, string, map[string]any) (string, error)
	saveSessionState func(string, state.Session) error
	watcherDisabled  bool
	researchRoot     string
	uxEntityIDs      map[string]domain.ID
	locale           string
}

func New(service *service.Service) *App {
	return NewWithOptions(service, config.LoadOptions{})
}

func NewWithOptions(service *service.Service, options config.LoadOptions) *App {
	options.ProjectRoot = service.Root()
	loadedConfig, configErr := config.Load(options)
	if configErr != nil {
		loadedConfig = config.Default()
	}
	themeRegistry, themeErr := theme.Load()
	if themeErr != nil {
		themeRegistry = theme.Builtins()
	}
	session, sessionErr := state.Load(service.Root())
	if sessionErr != nil {
		session = state.DefaultSession()
	}
	return newAppWithDependencies(service, options, appDependencies{
		config: loadedConfig, themes: themeRegistry, session: session,
		configErr: configErr, themeErr: themeErr, sessionErr: sessionErr,
		loadConfig: config.Load,
		saveConfig: func(scope config.Scope, _ string, patch map[string]any) (string, error) {
			return service.SaveConfiguration(context.Background(), scope, patch)
		},
		saveSessionState: state.Save,
	})
}

func newAppWithDependencies(service *service.Service, options config.LoadOptions, dependencies appDependencies) *App {
	loadedConfig := dependencies.config
	themeRegistry := dependencies.themes
	session := dependencies.session
	configErr := dependencies.configErr
	themeErr := dependencies.themeErr
	sessionErr := dependencies.sessionErr
	if err := loadedConfig.ApplyLocale(); err != nil && configErr == nil {
		configErr = err
	}
	if dependencies.locale != "" {
		_ = l10n.SetLocale(dependencies.locale)
	}
	selectedTheme, themeErr := resolveAppTheme(themeRegistry, loadedConfig, themeErr)
	tview.Styles = selectedTheme.Styles
	app := newAppBase(service, options, dependencies, loadedConfig, themeRegistry, selectedTheme, session)
	app.configurePanels()
	app.buildLayout(session)
	app.registerActions()
	if err := app.applyConfiguredKeys(); err != nil {
		app.setError(err)
	}
	app.ApplyPreferences()
	if sessionErr != nil {
		app.setError(sessionErr)
	}
	if configErr != nil {
		app.setError(configErr)
	}
	if themeErr != nil {
		app.setError(themeErr)
	}
	if noColorEnvironment() {
		app.setWarning(l10n.Tr("tui.colors_disabled_no_color", loadedConfig.String("theme")))
	}
	return app
}

func resolveAppTheme(themes *theme.Registry, loadedConfig *config.Config, themeErr error) (theme.Theme, error) {
	selectedTheme, themeExists := themes.Get(loadedConfig.String("theme"))
	if !themeExists {
		if themeErr == nil {
			themeErr = fmt.Errorf("%s", l10n.Tr("error.unknown_theme", loadedConfig.String("theme")))
		}
		selectedTheme = theme.Default()
	}
	return selectedTheme, themeErr
}

func noColorEnvironment() bool {
	return os.Getenv("NO_COLOR") != ""
}

func (a *App) checkScreenColors(screen tcell.Screen) {
	a.colorsChecked.Do(func() {
		if screen == nil || screen.Colors() > 0 {
			return
		}
		reason := "tui.colors_disabled_terminal"
		if noColorEnvironment() {
			reason = "tui.colors_disabled_no_color"
		}
		a.setWarning(l10n.Tr(reason, a.Config.String("theme")))
	})
}

func newAppBase(service *service.Service, options config.LoadOptions, dependencies appDependencies, loadedConfig *config.Config, themeRegistry *theme.Registry, selectedTheme theme.Theme, session state.Session) *App {
	app := &App{
		Service:          service,
		Config:           loadedConfig,
		configOptions:    options,
		Themes:           themeRegistry,
		ColorTheme:       selectedTheme,
		Session:          session,
		Index:            query.NewIndex(service.Entities()),
		selected:         domain.ID(session.Selected),
		Application:      tview.NewApplication(),
		Header:           tview.NewTextView(),
		Tree:             NewTreeView(),
		Details:          tview.NewTextView(),
		Dependencies:     tview.NewTextView(),
		Status:           NewStatusView(),
		Spinner:          tvxwidgets.NewSpinner(),
		Actions:          NewActionRegistry(),
		saveSessionState: dependencies.saveSessionState,
		loadConfig:       dependencies.loadConfig,
		saveConfig:       dependencies.saveConfig,
		watcherDisabled:  dependencies.watcherDisabled,
		researchRoot:     dependencies.researchRoot,
		uxEntityIDs:      dependencies.uxEntityIDs,
		uxDisabled:       map[string]bool{},
		nodes:            map[domain.ID]*tview.TreeNode{},
		epicGroups:       newTreeGroups(),
	}
	app.queueUpdate = func(update func()) {
		if !app.running.Load() {
			update()
			return
		}
		app.Application.QueueUpdateDraw(update)
	}
	app.Application.EnableMouse(true)
	app.Application.SetMouseCapture(func(event *tcell.EventMouse, action tview.MouseAction) (*tcell.EventMouse, tview.MouseAction) {
		return event, normalizeSingleClick(action)
	})
	app.agentFactory = app.startAgentSession
	app.uxSessionDriverFactory = app.startUXReplayDriver
	return app
}

func (a *App) configurePanels() {
	a.Header.SetText("tasking · " + a.Service.Root()).SetTextColor(tcell.ColorAqua)
	a.Tree.SetBorder(true).SetTitle(a.symbolTitle(kindIcons[domain.KindEpic], l10n.Tr("tui.entities")))
	a.Tree.SetTopLevel(1)
	a.Details.SetDynamicColors(true).SetWrap(true).SetBorder(true).SetTitle(a.symbolTitle(kindIcons[domain.KindStory], l10n.Tr("tui.details")))
	a.Dependencies.SetDynamicColors(true).SetWrap(true).SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionDependencies), l10n.Tr("tui.dependencies")))
	a.Status.SetTextColor(tcell.ColorYellow)
	a.detailsPanel = &detailsPanel{TextView: a.Details}
	a.detailsPanel.onResize = func() {
		if a.selected != "" {
			a.Select(a.selected)
		}
	}
}

func (a *App) buildLayout(session state.Session) {
	right := tview.NewFlex().
		AddItem(a.detailsPanel, 0, 2, false).
		AddItem(a.Dependencies, 0, session.DependencyProportion, false)
	a.detailPanels = right
	body := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(a.Tree, 0, session.TreeProportion, true).
		AddItem(right, 0, session.DetailProportion, false)
	a.body = body
	a.layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(body, 0, 1, true)
	a.Tree.SetChangedFunc(func(node *tview.TreeNode) {
		a.selectTreeNode(node)
	})
	a.Tree.SetSelectedFunc(func(node *tview.TreeNode) {
		a.selectTreeNode(node)
		a.toggleSelectedBranch(node)
	})
}

func (a *App) registerActions() {
	a.registerDefaultActions()
	a.registerFormActions()
	a.registerGroupActions()
	a.registerDependencyAction()
	a.registerLifecycleActions()
	a.registerSearchAction()
	a.registerSettingsAction()
	a.registerAgentAction()
	a.registerDiagnosticsAction()
	a.registerDocumentsAction()
	a.registerLogicAction()
	a.registerRegressionsAction()
	a.registerUXResourcesAction()
	a.registerReadyAction()
	a.registerHelpAction()
	a.defaultBindings = a.Actions.Bindings()
	a.Status.SetHints(a.hints())
	a.Application.SetInputCapture(a.handleKey)
	a.Pages = newAppPages(a)
	a.Pages.AddPage("main", a.layout, true, true)
	a.Status.SetHintsProvider(a.hints)
	footer := tview.NewFlex().
		AddItem(a.Status, 0, 1, false).
		AddItem(a.Spinner, 2, 0, false)
	a.rootLayout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(a.Header, 1, 0, false).
		AddItem(a.Pages, 0, 1, true).
		AddItem(footer, 1, 0, false)
	a.Application.SetRoot(a.rootLayout, true)
}

func (a *App) Run() error {
	a.running.Store(true)
	defer a.running.Store(false)
	if !a.watcherDisabled {
		watcher, err := a.runWatcher()
		if err != nil {
			return err
		}
		defer watcher.Close()
	}
	defer a.flushSession()
	defer func() {
		if a.activeAgent != nil {
			a.activeAgent.shutdown()
		}
	}()
	a.Application.SetBeforeDrawFunc(func(screen tcell.Screen) bool {
		a.checkScreenColors(screen)
		return false
	})
	return a.Application.Run()
}

func (a *App) Layout() *tview.Flex {
	return a.rootLayout
}

func (a *App) Refresh() {
	a.refresh(true)
}

func (a *App) refresh(rebuildIndex bool) {
	if rebuildIndex && a.Index != nil {
		a.Index.Rebuild(a.Service.Entities())
	}
	a.nodes = map[domain.ID]*tview.TreeNode{}
	a.epicGroups = a.loadTreeGroups()
	a.Tree.ClearColumns()
	root := tview.NewTreeNode("tasking").SetExpanded(true)
	a.Tree.SetRoot(root).SetCurrentNode(root)
	byGroup := map[state.GroupID][]*service.Node{}
	var ungrouped []*service.Node
	for _, node := range a.Service.Tree("") {
		if groupID, ok := a.epicGroups.groupOf(node.Entity.ID); ok {
			byGroup[groupID] = append(byGroup[groupID], node)
			a.epicGroups.epics[groupID] = append(a.epicGroups.epics[groupID], node.Entity.ID)
			continue
		}
		ungrouped = append(ungrouped, node)
		a.epicGroups.ungrouped = append(a.epicGroups.ungrouped, node.Entity.ID)
	}
	for _, groupID := range a.epicGroups.order {
		root.AddChild(a.groupNode(groupID, byGroup[groupID]))
	}
	section := a.ungroupedNode(ungrouped)
	a.epicGroups.section = section
	root.AddChild(section)
	if a.selected != "" {
		if node := a.nodes[a.selected]; node != nil {
			a.Tree.SetCurrentNode(node)
			a.Select(a.selected)
			return
		}
	}
	if first := firstEntityNode(root); first != nil {
		a.Tree.SetCurrentNode(first)
		if id, ok := first.GetReference().(domain.ID); ok {
			a.Select(id)
			return
		}
	}
	a.selected = ""
	a.sessionMu.Lock()
	a.Session.Selected = ""
	a.sessionMu.Unlock()
	a.Details.SetText(l10n.Tr("tui.no_entities"))
	a.Dependencies.SetText("")
}

// firstEntityNode finds the first entity node in tree order so the initial
// selection lands on an entity even when group nodes come first.
func firstEntityNode(node *tview.TreeNode) *tview.TreeNode {
	if node == nil {
		return nil
	}
	if _, ok := node.GetReference().(domain.ID); ok {
		return node
	}
	for _, child := range node.GetChildren() {
		if found := firstEntityNode(child); found != nil {
			return found
		}
	}
	return nil
}

func (a *App) Select(id domain.ID) {
	a.selected = id
	entity, err := a.Service.Get(id)
	if err != nil {
		return
	}
	entities := a.Service.Entities()
	state := domain.EntityState(entities, id)
	var details strings.Builder
	fmt.Fprintf(&details, "[::b]%s[::-]\n\n%s %s\n%s %s\n%s %d\n%s %s",
		semanticText(entity.Title, a.ColorTheme.Accent),
		semanticText(l10n.Tr("tui.id"), a.ColorTheme.Muted), entity.ID,
		semanticText(l10n.Tr("tui.kind"), a.ColorTheme.Muted), semanticText(kindLabel(entity.Kind), a.ColorTheme.KindColor(string(entity.Kind))),
		semanticText(l10n.Tr("tui.priority"), a.ColorTheme.Muted), entity.Priority,
		semanticText(l10n.Tr("tui.state"), a.ColorTheme.Muted), semanticText(stateLabel(state), a.ColorTheme.StateColor(string(state))))
	if entity.CompletedAt != nil {
		fmt.Fprintf(&details, "\n%s %s", semanticText(l10n.Tr("tui.completed_at"), a.ColorTheme.Muted), entity.CompletedAt.UTC().Format(time.RFC3339))
	}
	if entity.ReopenedAt != nil {
		fmt.Fprintf(&details, "\n%s %s", semanticText(l10n.Tr("tui.reopened_at"), a.ColorTheme.Muted), entity.ReopenedAt.UTC().Format(time.RFC3339))
	}
	if documentCount := a.Service.CountDocuments(entity.ID); documentCount > 0 {
		fmt.Fprintf(&details, "\n%s %d", semanticText(l10n.Tr("tui.documents_count"), a.ColorTheme.Muted), documentCount)
	}
	details.WriteString("\n\n")
	details.WriteString(renderMarkdown(entity.Description, textViewWidth(a.Details), a.ColorTheme))
	if entity.Result != "" {
		details.WriteString("\n\n")
		details.WriteString(semanticText(strings.TrimSpace(l10n.Tr("tui.result")), a.ColorTheme.Muted))
		details.WriteByte('\n')
		details.WriteString(renderMarkdown(entity.Result, textViewWidth(a.Details), a.ColorTheme))
	}
	a.Details.SetText(details.String())
	var dependencies strings.Builder
	dependencies.WriteString("[::b]" + semanticText(l10n.Tr("tui.depends_on"), a.ColorTheme.Highlight) + "[::-]\n")
	for _, dependencyID := range entity.DependsOn {
		dependency := entities[dependencyID]
		if dependency == nil {
			fmt.Fprintf(&dependencies, "- %s\n", semanticText(string(dependencyID)+" ("+l10n.Tr("tui.missing")+")", a.ColorTheme.Error))
		} else {
			dependencyState := domain.EntityState(entities, dependencyID)
			fmt.Fprintf(&dependencies, "- %s %s %s\n", dependencyID,
				semanticText(dependency.Title, a.ColorTheme.KindColor(string(dependency.Kind))),
				semanticText("["+stateLabel(dependencyState)+"]", a.ColorTheme.StateColor(string(dependencyState))))
		}
	}
	dependencies.WriteString("\n[::b]" + semanticText(l10n.Tr("tui.blocks"), a.ColorTheme.Highlight) + "[::-]\n")
	for _, blockedID := range domain.Blocks(entities, id) {
		blocked := entities[blockedID]
		fmt.Fprintf(&dependencies, "- %s %s\n", blockedID, semanticText(blocked.Title, a.ColorTheme.KindColor(string(blocked.Kind))))
	}
	a.Dependencies.SetText(dependencies.String())
	a.rememberSelection()
}

func (a *App) treeTextStyle() tcell.Style {
	return tcell.StyleDefault.Foreground(a.ColorTheme.Styles.PrimaryTextColor).Background(a.ColorTheme.Styles.PrimitiveBackgroundColor)
}

func (a *App) treeSelectedStyle() tcell.Style {
	return tcell.StyleDefault.Foreground(a.ColorTheme.Styles.PrimaryTextColor).Background(a.ColorTheme.Styles.MoreContrastBackgroundColor)
}

func treeKindMarker(kind domain.Kind) string {
	switch kind {
	case domain.KindEpic:
		return "EPI"
	case domain.KindStory:
		return "STO"
	case domain.KindTask:
		return "TSK"
	case domain.KindSubtask:
		return "SUB"
	case domain.KindBug:
		return "BUG"
	default:
		return "UNK"
	}
}

func treeStateMarker(state domain.State) string {
	switch state {
	case domain.StateOpen:
		return "OPN"
	case domain.StateReady:
		return "RDY"
	case domain.StateBlocked:
		return "BLK"
	case domain.StateDone:
		return "DON"
	case domain.StateDeleted:
		return "DEL"
	default:
		return "UNK"
	}
}

func (a *App) treeNode(node *service.Node) *tview.TreeNode {
	kind := semanticText(treeKindMarker(node.Entity.Kind), a.ColorTheme.KindColor(string(node.Entity.Kind)))
	state := semanticText(treeStateMarker(node.State), a.ColorTheme.StateColor(string(node.State)))
	priority := semanticText(fmt.Sprintf("p%d", node.Entity.Priority), a.ColorTheme.Muted)
	label := semanticText(node.Entity.Title, a.ColorTheme.Styles.PrimaryTextColor)
	treeNode := tview.NewTreeNode(label).SetReference(node.Entity.ID).SetExpanded(a.isExpanded(node.Entity.ID))
	treeNode.SetTextStyle(a.treeTextStyle()).
		SetSelectedTextStyle(a.treeSelectedStyle())
	a.Tree.SetColumns(treeNode,
		fmt.Sprintf("%s %s", kind, state),
		kind,
		kind,
		priority,
	)
	a.nodes[node.Entity.ID] = treeNode
	for _, child := range node.Children {
		treeNode.AddChild(a.treeNode(child))
	}
	return treeNode
}
