package main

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
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/tui"
)

var version = "dev"

const storageSchemaVersion = storage.SchemaVersion

var errInvalidStorage error = l10n.Message("error.invalid_storage")

func main() {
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
	root, command, cli, err := parseFlags(args)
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
		return fmt.Errorf("%w; %s", err, l10n.Tr("error.run_init_project"))
	}
	loadOptions := config.LoadOptions{ProjectRoot: projectRoot, CLI: cli}
	effectiveConfig, err := config.Load(loadOptions)
	if err != nil {
		return err
	}

	switch command {
	case "tui":
		entityService, err := service.Open(projectRoot)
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
		entityService, err := service.Open(projectRoot)
		if err != nil {
			return fmt.Errorf("%w; %s", err, l10n.Tr("error.run_init"))
		}
		return mcpserver.NewWithConfig(entityService, version, effectiveConfig).Run(context.Background())
	case "doctor":
		return runDoctor(projectRoot, stdout)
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
  doctor    %s
  version   %s

%s
  --root string                    %s
  --locale string                  %s
  --theme string                   %s
  --nerdfont string                %s
  --scrollbars[=bool]              %s
  --search-group string            %s
  --search-sort string             %s
  --search-limit int               %s
  --default-priority-epic int      %s
  --default-priority-story int     %s
  --default-priority-task int      %s
  --default-priority-subtask int   %s
  --default-priority-bug int       %s
  -h, --help                       %s
`,
		l10n.Tr("cli.usage"), l10n.Tr("cli.commands"),
		l10n.Tr("cli.command_tui"), l10n.Tr("cli.command_init"), l10n.Tr("cli.command_mcp"),
		l10n.Tr("cli.command_doctor"), l10n.Tr("cli.command_version"), l10n.Tr("cli.options"),
		l10n.Tr("cli.flag_root"), l10n.Tr("cli.flag_locale"), l10n.Tr("cli.flag_theme"),
		l10n.Tr("cli.flag_nerdfont"), l10n.Tr("cli.flag_scrollbars"), l10n.Tr("cli.flag_search_group"),
		l10n.Tr("cli.flag_search_sort"), l10n.Tr("cli.flag_search_limit"),
		l10n.Tr("cli.flag_default_priority", l10n.Tr("kind.epic")),
		l10n.Tr("cli.flag_default_priority", l10n.Tr("kind.story")),
		l10n.Tr("cli.flag_default_priority", l10n.Tr("kind.task")),
		l10n.Tr("cli.flag_default_priority", l10n.Tr("kind.subtask")),
		l10n.Tr("cli.flag_default_priority", l10n.Tr("kind.bug")), l10n.Tr("cli.flag_help"))
	return err
}

func parseFlags(args []string) (string, string, map[string]any, error) {
	flags := flag.NewFlagSet("tasking", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("root", "", l10n.Tr("cli.flag_root"))
	locale := flags.String("locale", "", l10n.Tr("cli.flag_locale"))
	theme := flags.String("theme", "", l10n.Tr("cli.flag_theme"))
	nerdfont := flags.String("nerdfont", "", "Nerd Font mode: auto, never, or always")
	scrollbars := flags.Bool("scrollbars", false, "show scrollbars")
	searchGroup := flags.String("search-group", "", "search grouping")
	searchSort := flags.String("search-sort", "", "search sorting")
	searchLimit := flags.Int("search-limit", 0, "maximum search results")
	defaultPriority := map[string]*int{}
	for _, kind := range []string{"epic", "story", "task", "subtask", "bug"} {
		defaultPriority[kind] = flags.Int("default-priority-"+kind, 0, "default "+kind+" priority")
	}
	parseErr := flags.Parse(args)
	if parseErr != nil && !errors.Is(parseErr, flag.ErrHelp) {
		return "", "", nil, parseErr
	}
	command := "tui"
	if parseErr == nil && flags.NArg() > 0 {
		command = flags.Arg(0)
		parseErr = flags.Parse(flags.Args()[1:])
		if parseErr != nil && !errors.Is(parseErr, flag.ErrHelp) {
			return "", "", nil, parseErr
		}
	}
	if parseErr == nil && !knownCommand(command) {
		return "", "", nil, errors.New(l10n.Tr("error.unknown_command", command))
	}
	if parseErr == nil && flags.NArg() > 0 {
		return "", "", nil, errors.New(l10n.Tr("error.command_arguments", command))
	}
	cli := map[string]any{}
	flags.Visit(func(visited *flag.Flag) {
		switch visited.Name {
		case "locale":
			cli["locale"] = *locale
		case "theme":
			cli["theme"] = *theme
		case "nerdfont":
			cli["nerdfont"] = *nerdfont
		case "scrollbars":
			cli["scrollbars"] = *scrollbars
		case "search-group":
			setNestedCLIValue(cli, "search", "group", *searchGroup)
		case "search-sort":
			setNestedCLIValue(cli, "search", "sort", *searchSort)
		case "search-limit":
			setNestedCLIValue(cli, "search", "limit", *searchLimit)
		default:
			for kind, value := range defaultPriority {
				if visited.Name == "default-priority-"+kind {
					setNestedCLIValue(cli, "default_priority", kind, *value)
				}
			}
		}
	})
	return *root, command, cli, parseErr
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
	case "tui", "init", "mcp", "doctor", "version":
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

func resolveRoot(explicit string) (string, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return storage.ResolveRoot(explicit, workingDirectory)
}

type doctorReport struct {
	Root     string          `json:"root"`
	Valid    bool            `json:"valid"`
	Entities int             `json:"entities"`
	Issues   []storage.Issue `json:"issues"`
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
		if project.Issues != nil {
			report.Issues = project.Issues
		}
	} else {
		report.Issues = append(report.Issues, storage.Issue{Code: "not_initialized", Message: err.Error()})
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
