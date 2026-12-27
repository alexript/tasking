package cli

import (
	"fmt"
	"io"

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
