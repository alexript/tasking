package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/tui"
)

var version = "dev"

const storageSchemaVersion = storage.SchemaVersion

var errInvalidStorage = errors.New("storage validation failed")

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
	root, command, cli, err := parseFlags(args)
	if errors.Is(err, flag.ErrHelp) {
		return writeUsage(stdout)
	}
	if err != nil {
		return err
	}
	if command == "version" {
		_, err := fmt.Fprintf(stdout, "tasking %s (storage schema %d)\n", version, storageSchemaVersion)
		return err
	}
	projectRoot, err := resolveRoot(root)
	if err != nil {
		return fmt.Errorf("%w; run 'tasking init' in a project directory", err)
	}
	loadOptions := config.LoadOptions{ProjectRoot: projectRoot, CLI: cli}

	switch command {
	case "tui":
		entityService, err := service.Open(projectRoot)
		if err != nil {
			return fmt.Errorf("%w; run 'tasking init'", err)
		}
		return tui.NewWithOptions(entityService, loadOptions).Run()
	case "init":
		created, err := storage.Initialize(projectRoot)
		if err != nil {
			return err
		}
		if created {
			_, err = fmt.Fprintf(stdout, "Initialized tasking storage at %s\n", projectRoot)
		} else {
			_, err = fmt.Fprintf(stdout, "Tasking storage already initialized at %s\n", projectRoot)
		}
		return err
	case "mcp":
		effectiveConfig, err := config.Load(loadOptions)
		if err != nil {
			return err
		}
		entityService, err := service.Open(projectRoot)
		if err != nil {
			return fmt.Errorf("%w; run 'tasking init'", err)
		}
		return mcpserver.NewWithConfig(entityService, version, effectiveConfig).Run(context.Background())
	case "doctor":
		if _, err := config.Load(loadOptions); err != nil {
			return err
		}
		return runDoctor(projectRoot, stdout)
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}

func writeUsage(output io.Writer) error {
	_, err := fmt.Fprint(output, `Usage: tasking [options] [command]

Commands:
  tui       Open the terminal interface (default)
  init      Initialize .tasking storage
  mcp       Run the MCP server over stdin/stdout
  doctor    Validate project storage
  version   Print version and storage schema

Options:
  --root string                    Project root
  --theme string                   Color theme
  --nerdfont string                Nerd Font mode: auto, never, or always
  --scrollbars[=bool]              Show scrollbars
  --search-group string            Search grouping
  --search-sort string             Search sorting
  --search-limit int               Maximum search results
  --default-priority-epic int      Default epic priority
  --default-priority-story int     Default story priority
  --default-priority-task int      Default task priority
  --default-priority-subtask int   Default subtask priority
  --default-priority-bug int       Default bug priority
  -h, --help                       Show this help
`)
	return err
}

func parseFlags(args []string) (string, string, map[string]any, error) {
	flags := flag.NewFlagSet("tasking", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("root", "", "project root")
	theme := flags.String("theme", "", "color theme")
	nerdfont := flags.String("nerdfont", "", "Nerd Font mode: auto, never, or always")
	scrollbars := flags.Bool("scrollbars", false, "show scrollbars")
	searchGroup := flags.String("search-group", "", "search grouping")
	searchSort := flags.String("search-sort", "", "search sorting")
	searchLimit := flags.Int("search-limit", 0, "maximum search results")
	defaultPriority := map[string]*int{}
	for _, kind := range []string{"epic", "story", "task", "subtask", "bug"} {
		defaultPriority[kind] = flags.Int("default-priority-"+kind, 0, "default "+kind+" priority")
	}
	if err := flags.Parse(args); err != nil {
		return "", "", nil, err
	}
	command := "tui"
	if flags.NArg() > 0 {
		command = flags.Arg(0)
		if err := flags.Parse(flags.Args()[1:]); err != nil {
			return "", "", nil, err
		}
	}
	if !knownCommand(command) {
		return "", "", nil, fmt.Errorf("unknown command %q", command)
	}
	if flags.NArg() > 0 {
		return "", "", nil, fmt.Errorf("command %q does not accept positional arguments", command)
	}
	cli := map[string]any{}
	flags.Visit(func(visited *flag.Flag) {
		switch visited.Name {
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
	return *root, command, cli, nil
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
