package mcpserver_test

import (
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func linkRelatedFixture(t *testing.T) (similarFixture, *mcp.ClientSession) {
	t.Helper()
	fixture := similarProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	return fixture, session
}

func TestLinkRelatedTool(t *testing.T) {
	fixture, session := linkRelatedFixture(t)
	defer session.Close()

	var linked mcpserver.LinkRelatedOutput
	callTestTool(t, session, "tasking_link_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.mirror),
	}, &linked)
	if !linked.Created {
		t.Fatalf("link output = %#v", linked)
	}
	holder, counterpart := string(fixture.source), string(fixture.mirror)
	if holder > counterpart {
		holder, counterpart = counterpart, holder
	}
	if linked.Pair.Holder != domain.ID(holder) || linked.Pair.Other != domain.ID(counterpart) {
		t.Fatalf("pair = %#v", linked.Pair)
	}
	if linked.Source.ID != fixture.source || linked.Other.ID != fixture.mirror {
		t.Fatalf("sides = %#v / %#v", linked.Source, linked.Other)
	}
	if len(linked.Source.Blocks) != 0 || len(linked.Other.Blocks) != 0 {
		t.Fatalf("dependencies changed: %#v %#v", linked.Source, linked.Other)
	}

	var related mcpserver.RelatedOutput
	callTestTool(t, session, "tasking_related", map[string]any{"id": string(fixture.mirror)}, &related)
	if len(related.Relations) != 1 || related.Relations[0].Entity.ID != fixture.source {
		t.Fatalf("relation stored on both sides: %#v", related)
	}

	versionBefore := linked.Source.Version
	callTestTool(t, session, "tasking_link_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.mirror),
	}, &linked)
	if linked.Created || linked.Source.Version.Digest != versionBefore.Digest {
		t.Fatalf("repeated link changed data: created=%v version=%#v", linked.Created, linked.Source.Version)
	}

	callTestTool(t, session, "tasking_link_related", map[string]any{
		"id": string(fixture.mirror), "related_id": string(fixture.source),
	}, &linked)
	if linked.Created {
		t.Fatalf("reverse link created a duplicate: %#v", linked)
	}
}

func TestLinkRelatedToolErrors(t *testing.T) {
	fixture, session := linkRelatedFixture(t)
	defer session.Close()

	raw := callRawTool(t, session, "tasking_link_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.source),
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.source))

	raw = callRawTool(t, session, "tasking_link_related", map[string]any{
		"id": string(fixture.epic), "related_id": string(fixture.source),
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.epic))

	raw = callRawTool(t, session, "tasking_link_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.story),
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.source))

	raw = callRawTool(t, session, "tasking_link_related", map[string]any{
		"id": "TSK-unknown", "related_id": string(fixture.mirror),
	})
	assertToolError(t, raw, "not_found", "TSK-unknown")

	var linked mcpserver.LinkRelatedOutput
	callTestTool(t, session, "tasking_link_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.host),
	}, &linked)
	stale := linked.Source.Version
	stale.Digest = "0000000000000000000000000000000000000000000000000000000000000000"
	raw = callRawTool(t, session, "tasking_link_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.bug),
		"expected_version": map[string]any{"digest": stale.Digest, "exists": stale.Exists},
	})
	assertToolError(t, raw, "version_conflict", string(fixture.source))

	after, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	sourceRelated, err := after.Related(fixture.source)
	if err != nil {
		t.Fatal(err)
	}
	hostRelated, err := after.Related(fixture.host)
	if err != nil {
		t.Fatal(err)
	}
	if len(sourceRelated) != 2 || (sourceRelated[0] != fixture.bug && sourceRelated[1] != fixture.bug) || len(hostRelated) != 1 || hostRelated[0] != fixture.source {
		t.Fatalf("relations after conflict = %v / %v", sourceRelated, hostRelated)
	}
}
