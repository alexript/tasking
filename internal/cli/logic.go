package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/alexript/tasking/internal/service"
)

// runLogicList prints the business-logic sources of every layer together
// with the top-level definitions of each file and the origin of every
// definition name: the last occurrence in load order wins, so a personal or
// project definition overrides the built-in one. The output is
// locale-independent and deterministic so scripts and tests can rely on it;
// load issues of unreadable layer directories are listed at the end.
func runLogicList(entityService *service.Service, stdout io.Writer) error {
	report := entityService.LogicSources()
	origins := entityService.LogicDefinitions()
	winnerOf := make(map[string]service.LogicDefinitionOrigin)
	for _, origin := range origins {
		if origin.Winner {
			winnerOf[origin.Name] = origin
		}
	}
	for _, group := range report.Groups {
		fmt.Fprintf(stdout, "layer: %s\n", group.Layer)
		if len(group.Files) == 0 {
			fmt.Fprintln(stdout, "  (no sources)")
			continue
		}
		for _, file := range group.Files {
			fmt.Fprintf(stdout, "  file: %s\n", file.Name)
			for _, origin := range origins {
				if origin.Layer != group.Layer || origin.File != file.Name {
					continue
				}
				if origin.Winner {
					fmt.Fprintf(stdout, "    %s %s (line %d)\n", origin.Kind, origin.Name, origin.Line)
					continue
				}
				won := winnerOf[origin.Name]
				fmt.Fprintf(stdout, "    %s %s (line %d) [overridden by %s/%s:%d]\n",
					origin.Kind, origin.Name, origin.Line, won.Layer, won.File, won.Line)
			}
		}
	}
	for _, issue := range report.Issues {
		fmt.Fprintf(stdout, "issue: %s\n", issue)
	}
	return nil
}

// runLogicShow prints a source file by name, or the file containing the
// active definition after layer overrides. Same-named files are shown in
// deterministic layer order; a definition resolves only to its winning origin.
func runLogicShow(entityService *service.Service, target string, stdout io.Writer) error {
	if strings.HasSuffix(target, ".lisp") {
		found := false
		for _, group := range entityService.LogicSources().Groups {
			for _, file := range group.Files {
				if file.Name != target {
					continue
				}
				found = true
				writeLogicSource(stdout, file, nil)
			}
		}
		if !found {
			return fmt.Errorf("logic: no source file named %q", target)
		}
		return nil
	}
	for _, origin := range entityService.LogicDefinitions() {
		if origin.Name != target || !origin.Winner {
			continue
		}
		file, err := entityService.ReadLogicSource(origin.Layer, origin.File)
		if err != nil {
			return err
		}
		writeLogicSource(stdout, file, &origin)
		return nil
	}
	return fmt.Errorf("logic: no source file or active definition named %q", target)
}

func runLogicReload(entityService *service.Service, stdout io.Writer) error {
	report := entityService.ReloadLogic()
	files, definitions := 0, 0
	for _, layer := range report.Layers {
		files += len(layer.Files)
		definitions += len(layer.Definitions)
	}
	if _, err := fmt.Fprintf(stdout, "logic reloaded: %d files, %d definitions, %d errors\n", files, definitions, len(report.Diagnostics)); err != nil {
		return err
	}
	for _, diagnostic := range report.Diagnostics {
		location := diagnostic.Layer
		if diagnostic.File != "" {
			location += " " + diagnostic.File
		}
		if diagnostic.Position != "" {
			location += ":" + diagnostic.Position
		}
		if _, err := fmt.Fprintf(stdout, "%s %s %s: %s\n", diagnostic.Severity, diagnostic.Category, location, diagnostic.Message); err != nil {
			return err
		}
	}
	if len(report.Diagnostics) != 0 {
		return fmt.Errorf("logic: reload reported %d errors", len(report.Diagnostics))
	}
	return nil
}

func runLogicValidate(entityService *service.Service, stdout io.Writer) error {
	diagnostics := entityService.ValidateLogic()
	if len(diagnostics) == 0 {
		_, err := fmt.Fprintln(stdout, "logic valid")
		return err
	}
	var details strings.Builder
	for _, diagnostic := range diagnostics {
		location := diagnostic.Layer
		if diagnostic.File != "" {
			location += " " + diagnostic.File
		}
		if diagnostic.Position != "" {
			location += ":" + diagnostic.Position
		}
		fmt.Fprintf(&details, "%s %s %s: %s\n", diagnostic.Severity, diagnostic.Category, location, diagnostic.Message)
	}
	return fmt.Errorf("logic: validation failed: %d errors\n%s", len(diagnostics), details.String())
}

func writeLogicSource(stdout io.Writer, file service.LogicSourceFile, definition *service.LogicDefinitionOrigin) {
	fmt.Fprintf(stdout, "layer: %s\nfile: %s\n", file.Layer, file.Name)
	if definition != nil {
		fmt.Fprintf(stdout, "definition: %s %s (line %d)\n", definition.Kind, definition.Name, definition.Line)
	}
	fmt.Fprintln(stdout)
	io.WriteString(stdout, file.Content)
	if !strings.HasSuffix(file.Content, "\n") {
		fmt.Fprintln(stdout)
	}
}
