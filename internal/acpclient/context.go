package acpclient

import (
	"fmt"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	acp "github.com/coder/acp-go-sdk"
)

func EntityContext(entityService *service.Service, id domain.ID, fullProject bool) (string, error) {
	entities := entityService.Entities()
	entity := entities[id]
	if entity == nil {
		return "", domain.ErrEntityNotFound
	}
	var ancestors []*domain.Entity
	visited := map[domain.ID]bool{}
	for current := entity; current != nil && !visited[current.ID]; current = entities[current.ParentID] {
		visited[current.ID] = true
		ancestors = append([]*domain.Entity{current}, ancestors...)
	}
	var context strings.Builder
	context.WriteString("Entity context\n\nAncestors and selected entity:\n")
	for _, item := range ancestors {
		writeContextEntity(&context, item, entities)
	}
	context.WriteString("\nDirect children:\n")
	for _, child := range domain.ActiveChildren(entities, id) {
		writeContextEntity(&context, child, entities)
	}
	context.WriteString("\nDependencies:\n")
	for _, dependencyID := range entity.DependsOn {
		if dependency := entities[dependencyID]; dependency != nil {
			writeContextEntity(&context, dependency, entities)
		} else {
			fmt.Fprintf(&context, "- %s (missing)\n", dependencyID)
		}
	}
	if fullProject {
		ids := make([]domain.ID, 0, len(entities))
		for entityID := range entities {
			ids = append(ids, entityID)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		context.WriteString("\nFull project:\n")
		for _, entityID := range ids {
			writeContextEntity(&context, entities[entityID], entities)
		}
	}
	return context.String(), nil
}

func TaskingMCPServers(executable, root string) []acp.McpServer {
	return []acp.McpServer{{Stdio: &acp.McpServerStdio{
		Name: "tasking", Command: executable, Args: []string{"--root", root, "mcp"}, Env: []acp.EnvVariable{},
	}}}
}

func writeContextEntity(context *strings.Builder, entity *domain.Entity, entities map[domain.ID]*domain.Entity) {
	fmt.Fprintf(context, "- %s [%s] %s (priority %d, state %s)\n  %s\n",
		entity.ID, entity.Kind, entity.Title, entity.Priority, domain.EntityState(entities, entity.ID), entity.Description)
}
