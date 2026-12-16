package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

var version = "dev"

const storageSchemaVersion = 1

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "tasking:", err)
		os.Exit(1)
	}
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

	switch command {
	case "tui":
		return fmt.Errorf("TUI is not implemented for root %q", *root)
	case "init":
		return fmt.Errorf("init is not implemented for root %q", *root)
	case "mcp":
		return fmt.Errorf("MCP is not implemented for root %q", *root)
	case "doctor":
		return fmt.Errorf("doctor is not implemented for root %q", *root)
	case "version":
		_, err := fmt.Fprintf(stdout, "tasking %s (storage schema %d)\n", version, storageSchemaVersion)
		return err
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}
