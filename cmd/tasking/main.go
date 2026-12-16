package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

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
	flags := flag.NewFlagSet("tasking", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("root", "", "project root")
	if err := flags.Parse(args); err != nil {
		return err
	}

	command := "tui"
	if flags.NArg() > 0 {
		command = flags.Arg(0)
	}
	if command == "version" {
		_, err := fmt.Fprintf(stdout, "tasking %s (storage schema %d)\n", version, storageSchemaVersion)
		return err
	}
	projectRoot, err := resolveRoot(*root)
	if err != nil {
		return fmt.Errorf("%w; run 'tasking init' in a project directory", err)
	}

	switch command {
	case "tui":
		entityService, err := service.Open(projectRoot)
		if err != nil {
			return fmt.Errorf("%w; run 'tasking init'", err)
		}
		return tui.New(entityService).Run()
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
		entityService, err := service.Open(projectRoot)
		if err != nil {
			return err
		}
		return mcpserver.New(entityService, version).Run(context.Background())
	case "doctor":
		return runDoctor(projectRoot, stdout)
	default:
		return fmt.Errorf("unknown command %q", command)
	}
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
