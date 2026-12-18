package mcpserver_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPStorageCompatibilityProtocolAndRestart(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	current, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	result := "New storage field"
	var epic *domain.Entity
	for _, title := range []string{"First", "Second"} {
		created, err := current.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: title, Result: &result})
		if err != nil {
			t.Fatal(err)
		}
		if epic == nil {
			epic = created
		}
	}
	legacy, err := service.OpenWithStorageCapabilities(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	session := connectTestServerWithServiceVersion(t, legacy, config.Default(), "legacy-test")
	title := "Rejected by legacy process"
	response := callRawTool(t, session, "tasking_update", map[string]any{"id": epic.ID, "title": title})
	assertToolError(t, response, "storage_incompatible", "")
	var structured mcpserver.ErrorOutput
	if err := json.Unmarshal([]byte(response.Content[0].(*mcp.TextContent).Text), &structured); err != nil {
		t.Fatal(err)
	}
	if structured.StorageSchema != storage.SchemaVersion || structured.SupportedSchema != storage.SchemaVersion || structured.ServerVersion != "legacy-test" ||
		len(structured.RequiredCapabilities) != 1 || structured.RequiredCapabilities[0] != storage.CapabilityEntityResult ||
		len(structured.SupportedCapabilities) != 0 || !strings.Contains(structured.Action, "Restart or update") || len(structured.Violations) != 1 {
		t.Fatalf("compatibility error = %#v", structured)
	}
	if strings.Contains(structured.Message, ".tasking/entities") || strings.Contains(structured.Message, root) {
		t.Fatalf("compatibility error duplicates paths: %q", structured.Message)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(response.Content[0].(*mcp.TextContent).Text), &raw); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"storage_schema", "supported_schema", "required_capabilities", "supported_capabilities", "server_version", "action"} {
		if _, exists := raw[key]; !exists {
			t.Fatalf("compatibility JSON misses %q: %s", key, response.Content[0].(*mcp.TextContent).Text)
		}
	}
	if string(raw["supported_capabilities"]) != "[]" {
		t.Fatalf("empty supported capabilities = %s", raw["supported_capabilities"])
	}
	var validation mcpserver.ValidateOutput
	callTestTool(t, session, "tasking_validate", map[string]any{}, &validation)
	if validation.Valid || validation.Compatibility == nil || len(validation.Issues) != 0 || validation.Compatibility.ServerVersion != "legacy-test" {
		t.Fatalf("legacy validation = %#v", validation)
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}

	restarted := connectTestServer(t, root)
	defer restarted.Close()
	var updated mcpserver.MutationOutput
	callTestTool(t, restarted, "tasking_update", map[string]any{"id": epic.ID, "title": title}, &updated)
	if updated.Entity.Title != title {
		t.Fatalf("restarted update = %#v", updated.Entity)
	}
	validation = mcpserver.ValidateOutput{}
	callTestTool(t, restarted, "tasking_validate", map[string]any{}, &validation)
	if !validation.Valid || validation.Compatibility != nil {
		t.Fatalf("restarted validation = %#v", validation)
	}
}
