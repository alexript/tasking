package mcpserver_test

import (
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
)

func TestUnlinkRelatedTool(t *testing.T) {
	fixture, session := linkRelatedFixture(t)
	defer session.Close()

	var linked mcpserver.LinkRelatedOutput
	callTestTool(t, session, "tasking_link_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.mirror),
	}, &linked)
	if !linked.Created {
		t.Fatalf("link output = %#v", linked)
	}

	var unlinked mcpserver.UnlinkRelatedOutput
	callTestTool(t, session, "tasking_unlink_related", map[string]any{
		"id": string(fixture.mirror), "related_id": string(fixture.source),
	}, &unlinked)
	if !unlinked.Removed {
		t.Fatalf("unlink output = %#v", unlinked)
	}
	holder, counterpart := string(fixture.source), string(fixture.mirror)
	if holder > counterpart {
		holder, counterpart = counterpart, holder
	}
	if unlinked.Pair.Holder != domain.ID(holder) || unlinked.Pair.Other != domain.ID(counterpart) {
		t.Fatalf("pair = %#v", unlinked.Pair)
	}
	if unlinked.Source.ID != fixture.mirror {
		t.Fatalf("source = %#v", unlinked.Source)
	}
	if len(unlinked.Relations) != 0 {
		t.Fatalf("remaining relations = %#v", unlinked.Relations)
	}

	versionBefore := unlinked.Source.Version
	callTestTool(t, session, "tasking_unlink_related", map[string]any{
		"id": string(fixture.mirror), "related_id": string(fixture.source),
	}, &unlinked)
	if unlinked.Removed || unlinked.Source.Version.Digest != versionBefore.Digest {
		t.Fatalf("repeated unlink changed data: removed=%v version=%#v", unlinked.Removed, unlinked.Source.Version)
	}
	if len(unlinked.Relations) != 0 {
		t.Fatalf("relations after repeat = %#v", unlinked.Relations)
	}

	var sourceView mcpserver.UnlinkRelatedOutput
	callTestTool(t, session, "tasking_unlink_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.mirror),
	}, &sourceView)
	if sourceView.Removed || len(sourceView.Relations) != 1 || sourceView.Relations[0].Entity.ID != fixture.bug {
		t.Fatalf("source-side no-op = %#v", sourceView)
	}

	var related mcpserver.RelatedOutput
	callTestTool(t, session, "tasking_related", map[string]any{"id": string(fixture.mirror)}, &related)
	if len(related.Relations) != 0 {
		t.Fatalf("related after unlink = %#v", related)
	}

	after, err := service.Open(fixture.entityService.Root())
	if err != nil {
		t.Fatal(err)
	}
	mirror, err := after.Get(fixture.mirror)
	if err != nil {
		t.Fatal(err)
	}
	if mirror.ParentID == "" || mirror.Kind != domain.KindTask {
		t.Fatalf("entity damaged by unlink: %#v", mirror)
	}
}

func TestUnlinkRelatedToolErrors(t *testing.T) {
	fixture, session := linkRelatedFixture(t)
	defer session.Close()

	raw := callRawTool(t, session, "tasking_unlink_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.source),
	})
	assertToolError(t, raw, "invalid_argument", string(fixture.source))

	raw = callRawTool(t, session, "tasking_unlink_related", map[string]any{
		"id": "TSK-unknown", "related_id": string(fixture.mirror),
	})
	assertToolError(t, raw, "not_found", "TSK-unknown")

	var linked mcpserver.LinkRelatedOutput
	callTestTool(t, session, "tasking_link_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.host),
	}, &linked)
	stale := linked.Source.Version
	stale.Digest = "0000000000000000000000000000000000000000000000000000000000000000"
	raw = callRawTool(t, session, "tasking_unlink_related", map[string]any{
		"id": string(fixture.source), "related_id": string(fixture.host),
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
	if len(sourceRelated) != 2 {
		t.Fatalf("partial write detected: %v", sourceRelated)
	}
}
