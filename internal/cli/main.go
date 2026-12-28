package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/gitcommit"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/tui"
)

var version = "dev"

const storageSchemaVersion = storage.SchemaVersion

var errInvalidStorage error = l10n.Message("error.invalid_storage")

func Main() {
	os.Exit(execute(os.Args[1:], os.Stdout, os.Stderr))
}

func execute(args []string, stdout, stderr io.Writer) int {
	if err := run(args, stdout); err != nil {
		fmt.Fprintln(stderr, "tasking:", err)
		return 1
	}
	return 0
}

func run(args []string, stdout io.Writer) error {
	_ = l10n.SetLocale(commandLineLocale(args))
	root, command, commandArgument, cli, err := parseFlags(args)
	if errors.Is(err, flag.ErrHelp) {
		if localeErr := loadCommandLocale(root, cli); localeErr != nil {
			return localeErr
		}
		return writeUsage(stdout)
	}
	if err != nil {
		return err
	}
	if command == "version" {
		if err := loadCommandLocale(root, cli); err != nil {
			return err
		}
		_, err := fmt.Fprintf(stdout, l10n.Tr("cli.version")+"\n", version, storageSchemaVersion)
		return err
	}
	projectRoot, err := resolveRoot(root)
	if err != nil {
		if command != "init" {
			return fmt.Errorf("%w; %s", err, l10n.Tr("error.run_init_project"))
		}
		// init bootstraps a project: an explicit --root may not exist yet and
		// a missing project falls back to the working directory instead of
		// advising to run init again.
		if root != "" {
			projectRoot = root
		} else if projectRoot, err = os.Getwd(); err != nil {
			return err
		}
	}
	loadOptions := config.LoadOptions{ProjectRoot: projectRoot, CLI: cli}
	effectiveConfig, err := config.Load(loadOptions)
	if err != nil {
		return err
	}

	switch command {
	case "tui":
		entityService, err := openService(projectRoot, effectiveConfig)
		if err != nil {
			return fmt.Errorf("%w; %s", err, l10n.Tr("error.run_init"))
		}
		return tui.NewWithOptions(entityService, loadOptions).Run()
	case "init":
		created, err := storage.Initialize(projectRoot)
		if err != nil {
			return err
		}
		if created {
			_, err = fmt.Fprintf(stdout, l10n.Tr("cli.initialized")+"\n", projectRoot)
		} else {
			_, err = fmt.Fprintf(stdout, l10n.Tr("cli.already_initialized")+"\n", projectRoot)
		}
		return err
	case "mcp":
		entityService, err := openService(projectRoot, effectiveConfig)
		if err != nil {
			return fmt.Errorf("%w; %s", err, l10n.Tr("error.run_init"))
		}
		return mcpserver.NewWithConfig(entityService, version, effectiveConfig).Run(context.Background())
	case "doctor":
		return runDoctor(projectRoot, stdout)
	case "logic list":
		entityService, err := openService(projectRoot, effectiveConfig)
		if err != nil {
			return fmt.Errorf("%w; %s", err, l10n.Tr("error.run_init"))
		}
		return runLogicList(entityService, stdout)
	case "logic show":
		entityService, err := openService(projectRoot, effectiveConfig)
		if err != nil {
			return fmt.Errorf("%w; %s", err, l10n.Tr("error.run_init"))
		}
		return runLogicShow(entityService, commandArgument, stdout)
	case "logic validate":
		entityService, err := openService(projectRoot, effectiveConfig)
		if err != nil {
			return fmt.Errorf("%w; %s", err, l10n.Tr("error.run_init"))
		}
		return runLogicValidate(entityService, stdout)
	case "logic reload":
		entityService, err := openService(projectRoot, effectiveConfig)
		if err != nil {
			return fmt.Errorf("%w; %s", err, l10n.Tr("error.run_init"))
		}
		return runLogicReload(entityService, stdout)
	case "logic":
		return writeUsage(stdout)
	default:
		return errors.New(l10n.Tr("error.unknown_command", command))
	}
}

func writeUsage(output io.Writer) error {
	_, err := fmt.Fprintf(output, `%s

%s
  tui       %s
  init      %s
  mcp       %s
  logic     %s
  doctor    %s
  version   %s

%s
  --root string                    %s
  --locale string                  %s
  --theme string                   %s
  --nerdfont string                %s
  --scrollbars[=bool]              %s
  --git-auto-commit[=bool]         %s
  --git-author-name string         %s
  --git-author-email string        %s
  --git-committer-name string      %s
  --git-committer-email string     %s
  --git-template operation=text    %s
  --search-group string            %s
  --search-sort string             %s
  --search-limit int               %s
  --work-selection-mode string     %s
  --project-lock-wait int          %s
  --default-priority-epic int      %s
  --default-priority-story int     %s
  --default-priority-task int      %s
  --default-priority-subtask int   %s
  --default-priority-bug int       %s
  -h, --help                       %s
`,
		l10n.Tr("cli.usage"), l10n.Tr("cli.commands"),
		l10n.Tr("cli.command_tui"), l10n.Tr("cli.command_init"), l10n.Tr("cli.command_mcp"),
		l10n.Tr("cli.command_logic"), l10n.Tr("cli.command_doctor"), l10n.Tr("cli.command_version"), l10n.Tr("cli.options"),
		l10n.Tr("cli.flag_root"), l10n.Tr("cli.flag_locale"), l10n.Tr("cli.flag_theme"),
		l10n.Tr("cli.flag_nerdfont"), l10n.Tr("cli.flag_scrollbars"), l10n.Tr("cli.flag_git_auto_commit"),
		l10n.Tr("cli.flag_git_author_name"), l10n.Tr("cli.flag_git_author_email"),
		l10n.Tr("cli.flag_git_committer_name"), l10n.Tr("cli.flag_git_committer_email"), l10n.Tr("cli.flag_git_template"),
		l10n.Tr("cli.flag_search_group"),
		l10n.Tr("cli.flag_search_sort"), l10n.Tr("cli.flag_search_limit"), l10n.Tr("cli.flag_work_selection_mode"),
		l10n.Tr("cli.flag_project_lock_wait"),
		l10n.Tr("cli.flag_default_priority", l10n.Tr("kind.epic")),
		l10n.Tr("cli.flag_default_priority", l10n.Tr("kind.story")),
		l10n.Tr("cli.flag_default_priority", l10n.Tr("kind.task")),
		l10n.Tr("cli.flag_default_priority", l10n.Tr("kind.subtask")),
		l10n.Tr("cli.flag_default_priority", l10n.Tr("kind.bug")), l10n.Tr("cli.flag_help"))
	return err
}

// cliFlags holds every command-line flag pointer so the parse steps can stay
// separate.
type cliFlags struct {
	root              *string
	locale            *string
	theme             *string
	nerdfont          *string
	scrollbars        *bool
	gitAutoCommit     *bool
	gitAuthorName     *string
	gitAuthorEmail    *string
	gitCommitterName  *string
	gitCommitterEmail *string
	gitTemplates      gitTemplateFlags
	searchGroup       *string
	searchSort        *string
	searchLimit       *int
	workSelectionMode *string
	projectLockWait   *int
	defaultPriority   map[string]*int
}

func parseFlags(args []string) (string, string, string, map[string]any, error) {
	flags, defs := newCLIFlags()
	command, commandArgument, parseErr := parseCLICommand(flags, args)
	if parseErr != nil && !errors.Is(parseErr, flag.ErrHelp) {
		return "", "", "", nil, parseErr
	}
	return *defs.root, command, commandArgument, cliConfigOverrides(flags, defs), parseErr
}

// newCLIFlags registers the tasking command-line flags.
func newCLIFlags() (*flag.FlagSet, *cliFlags) {
	flags := flag.NewFlagSet("tasking", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	defs := &cliFlags{gitTemplates: gitTemplateFlags{values: map[string]string{}}, defaultPriority: map[string]*int{}}
	defs.root = flags.String("root", "", l10n.Tr("cli.flag_root"))
	defs.locale = flags.String("locale", "", l10n.Tr("cli.flag_locale"))
	defs.theme = flags.String("theme", "", l10n.Tr("cli.flag_theme"))
	defs.nerdfont = flags.String("nerdfont", "", "Nerd Font mode: auto, never, or always")
	defs.scrollbars = flags.Bool("scrollbars", false, "show scrollbars")
	defs.gitAutoCommit = flags.Bool("git-auto-commit", true, "automatic Git commits")
	defs.gitAuthorName = flags.String("git-author-name", "", "Git author name override")
	defs.gitAuthorEmail = flags.String("git-author-email", "", "Git author email override")
	defs.gitCommitterName = flags.String("git-committer-name", "", "Git committer name override")
	defs.gitCommitterEmail = flags.String("git-committer-email", "", "Git committer email override")
	flags.Var(&defs.gitTemplates, "git-template", "Git commit message template override")
	defs.searchGroup = flags.String("search-group", "", "search grouping")
	defs.searchSort = flags.String("search-sort", "", "search sorting")
	defs.searchLimit = flags.Int("search-limit", 0, "maximum search results")
	defs.workSelectionMode = flags.String("work-selection-mode", "", "work selection mode")
	defs.projectLockWait = flags.Int("project-lock-wait", 0, "project lock wait in seconds; 0 waits indefinitely")
	for _, kind := range []string{"epic", "story", "task", "subtask", "bug"} {
		defs.defaultPriority[kind] = flags.Int("default-priority-"+kind, 0, "default "+kind+" priority")
	}
	return flags, defs
}

// parseCLICommand parses the arguments and resolves the command: the first
// positional argument selects the command and the rest is parsed as its
// flags. It defaults to the TUI and reports unknown commands and leftover
// arguments.
func parseCLICommand(flags *flag.FlagSet, args []string) (string, string, error) {
	parseErr := flags.Parse(args)
	if parseErr != nil && !errors.Is(parseErr, flag.ErrHelp) {
		return "", "", parseErr
	}
	command := "tui"
	commandArgument := ""
	if parseErr == nil && flags.NArg() > 0 {
		command = flags.Arg(0)
		parseErr = flags.Parse(flags.Args()[1:])
		if parseErr != nil && !errors.Is(parseErr, flag.ErrHelp) {
			return "", "", parseErr
		}
	}
	if parseErr == nil && command == "logic" && flags.NArg() > 0 {
		// Fold the logic subcommand into the command name so the generic
		// command checks and the dispatcher treat it like any other command.
		command = "logic " + flags.Arg(0)
		if !knownCommand(command) {
			return "", "", errors.New(l10n.Tr("error.unknown_command", command))
		}
		parseErr = flags.Parse(flags.Args()[1:])
		if parseErr != nil && !errors.Is(parseErr, flag.ErrHelp) {
			return "", "", parseErr
		}
	}
	if parseErr == nil && !knownCommand(command) {
		return "", "", errors.New(l10n.Tr("error.unknown_command", command))
	}
	if parseErr == nil && command == "logic show" {
		if flags.NArg() != 1 {
			return "", "", errors.New(l10n.Tr("error.logic_show_usage"))
		}
		commandArgument = flags.Arg(0)
	} else if parseErr == nil && flags.NArg() > 0 {
		return "", "", errors.New(l10n.Tr("error.command_arguments", command))
	}
	return command, commandArgument, parseErr
}

// cliConfigOverrides builds the configuration override map from the flags
// the user actually set.
func cliConfigOverrides(flags *flag.FlagSet, defs *cliFlags) map[string]any {
	cli := map[string]any{}
	flags.Visit(func(visited *flag.Flag) {
		switch visited.Name {
		case "locale":
			cli["locale"] = *defs.locale
		case "theme":
			cli["theme"] = *defs.theme
		case "nerdfont":
			cli["nerdfont"] = *defs.nerdfont
		case "scrollbars":
			cli["scrollbars"] = *defs.scrollbars
		case "git-auto-commit":
			setCLIPath(cli, *defs.gitAutoCommit, "git", "auto_commit", "enabled")
		case "git-author-name":
			setCLIPath(cli, *defs.gitAuthorName, "git", "auto_commit", "author", "name")
		case "git-author-email":
			setCLIPath(cli, *defs.gitAuthorEmail, "git", "auto_commit", "author", "email")
		case "git-committer-name":
			setCLIPath(cli, *defs.gitCommitterName, "git", "auto_commit", "committer", "name")
		case "git-committer-email":
			setCLIPath(cli, *defs.gitCommitterEmail, "git", "auto_commit", "committer", "email")
		case "git-template":
			templates := map[string]any{}
			for operation, template := range defs.gitTemplates.values {
				templates[operation] = template
			}
			setCLIPath(cli, templates, "git", "auto_commit", "templates")
		case "search-group":
			setNestedCLIValue(cli, "search", "group", *defs.searchGroup)
		case "search-sort":
			setNestedCLIValue(cli, "search", "sort", *defs.searchSort)
		case "search-limit":
			setNestedCLIValue(cli, "search", "limit", *defs.searchLimit)
		case "work-selection-mode":
			setNestedCLIValue(cli, "work", "selection_mode", *defs.workSelectionMode)
		case "project-lock-wait":
			setCLIPath(cli, *defs.projectLockWait, "lock", "project_wait_seconds")
		default:
			for kind, value := range defs.defaultPriority {
				if visited.Name == "default-priority-"+kind {
					setNestedCLIValue(cli, "default_priority", kind, *value)
				}
			}
		}
	})
	return cli
}

func loadCommandLocale(root string, cli map[string]any) error {
	projectRoot, err := resolveRoot(root)
	if err != nil {
		if value, ok := cli["locale"].(string); ok {
			return l10n.SetLocale(value)
		}
		return l10n.SetLocale(l10n.SystemLocale())
	}
	_, err = config.Load(config.LoadOptions{ProjectRoot: projectRoot, CLI: cli})
	return err
}

func commandLineLocale(arguments []string) string {
	locale := ""
	for index, argument := range arguments {
		for _, name := range []string{"-locale", "--locale"} {
			if argument == name && index+1 < len(arguments) {
				locale = arguments[index+1]
			}
			if strings.HasPrefix(argument, name+"=") {
				locale = strings.TrimPrefix(argument, name+"=")
			}
		}
	}
	if locale == "" {
		return l10n.SystemLocale()
	}
	return locale
}

func knownCommand(command string) bool {
	switch command {
	case "tui", "init", "mcp", "logic", "logic list", "logic show", "logic validate", "logic reload", "doctor", "version":
		return true
	default:
		return false
	}
}

func setNestedCLIValue(cli map[string]any, section, key string, value any) {
	patch, _ := cli[section].(map[string]any)
	if patch == nil {
		patch = map[string]any{}
		cli[section] = patch
	}
	patch[key] = value
}

func setCLIPath(cli map[string]any, value any, parts ...string) {
	current := cli
	for _, part := range parts[:len(parts)-1] {
		child, _ := current[part].(map[string]any)
		if child == nil {
			child = map[string]any{}
			current[part] = child
		}
		current = child
	}
	current[parts[len(parts)-1]] = value
}

type gitTemplateFlags struct {
	values map[string]string
}

func (f *gitTemplateFlags) String() string { return "" }

func (f *gitTemplateFlags) Set(value string) error {
	operation, template, ok := strings.Cut(value, "=")
	operation = strings.TrimSpace(operation)
	if !ok || operation == "" || strings.TrimSpace(template) == "" {
		return errors.New("git template must use operation=non-empty-template")
	}
	f.values[operation] = template
	return nil
}

func resolveRoot(explicit string) (string, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return storage.ResolveRoot(explicit, workingDirectory)
}

type doctorReport struct {
	Root              string                      `json:"root"`
	Valid             bool                        `json:"valid"`
	Entities          int                         `json:"entities"`
	Issues            []storage.Issue             `json:"issues"`
	Compatibility     *storage.CompatibilityError `json:"compatibility,omitempty"`
	PendingGitCommits []gitcommit.JournalEntry    `json:"pending_git_commits,omitempty"`
}

func runDoctor(root string, stdout io.Writer) error {
	project, err := storage.LoadProject(root)
	if err != nil && !errors.Is(err, storage.ErrNotInitialized) {
		return err
	}
	report := doctorReport{Root: root, Issues: []storage.Issue{}}
	if project != nil {
		report.Valid = project.Valid()
		report.Entities = len(project.Entities)
		report.Compatibility = project.Compatibility
		if project.Issues != nil {
			report.Issues = project.Issues
		}
	} else {
		report.Issues = append(report.Issues, storage.Issue{Code: "not_initialized", Message: err.Error()})
	}
	if pending, journalErr := gitcommit.NewJournal(root).Pending(); journalErr == nil && len(pending) > 0 {
		report.PendingGitCommits = pending
	}
	encoder := json.NewEncoder(stdout)
	if err := encoder.Encode(report); err != nil {
		return err
	}
	if !report.Valid {
		return errInvalidStorage
	}
	return nil
}
