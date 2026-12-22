package mcpserver_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

type relatedFixture struct {
	entityService *service.Service
	source        domain.ID
	bug           domain.ID
	outsider      domain.ID
	epic          domain.ID
	story         domain.ID
}

func relatedProject(t *testing.T) relatedFixture {
	t.Helper()
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, err := service.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Related epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindStory, Title: "Related story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	source, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Related source", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	bug, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindBug, Title: "Related bug", ParentID: source.ID})
	if err != nil {
		t.Fatal(err)
	}
	outsider, err := entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Related outsider", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entityService.LinkRelated(context.Background(), source.ID, bug.ID); err != nil {
		t.Fatal(err)
	}
	return relatedFixture{entityService: entityService, source: source.ID, bug: bug.ID, outsider: outsider.ID, epic: epic.ID, story: story.ID}
}

func TestRelatedTool(t *testing.T) {
	fixture := relatedProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	holder, other := fixture.source, fixture.bug
	if fixture.bug < fixture.source {
		holder, other = fixture.bug, fixture.source
	}

	var fromSource mcpserver.RelatedOutput
	callTestTool(t, session, "tasking_related", map[string]any{"id": string(fixture.source)}, &fromSource)
	if fromSource.Source.ID != fixture.source || fromSource.Source.Kind != domain.KindTask {
		t.Fatalf("source view = %#v", fromSource.Source)
	}
	if len(fromSource.Relations) != 1 || fromSource.Relations[0].Entity.ID != fixture.bug {
		t.Fatalf("source relations = %#v", fromSource.Relations)
	}
	if pair := fromSource.Relations[0].Pair; pair.Holder != holder || pair.Other != other {
		t.Fatalf("source pair = %#v, want holder %s other %s", pair, holder, other)
	}
	if summary := fromSource.Relations[0].Entity; summary.Title == "" || summary.State == "" || summary.ParentID != fixture.source {
		t.Fatalf("related summary incomplete: %#v", summary)
	}

	var fromBug mcpserver.RelatedOutput
	callTestTool(t, session, "tasking_related", map[string]any{"id": string(fixture.bug)}, &fromBug)
	if fromBug.Source.ID != fixture.bug || fromBug.Source.Kind != domain.KindBug {
		t.Fatalf("bug source view = %#v", fromBug.Source)
	}
	if len(fromBug.Relations) != 1 || fromBug.Relations[0].Entity.ID != fixture.source {
		t.Fatalf("bug relations = %#v", fromBug.Relations)
	}
	if pair := fromBug.Relations[0].Pair; pair.Holder != holder || pair.Other != other {
		t.Fatalf("bug pair = %#v, want holder %s other %s", pair, holder, other)
	}

	repeat := mcpserver.RelatedOutput{}
	callTestTool(t, session, "tasking_related", map[string]any{"id": string(fixture.source)}, &repeat)
	first, err := json.Marshal(fromSource.Relations)
	if err != nil {
		t.Fatal(err)
	}
	second, err := json.Marshal(repeat.Relations)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("relation order is not stable:\n%s\n%s", first, second)
	}
}

func TestRelatedToolReverseStorage(t *testing.T) {
	fixture := relatedProject(t)
	first, err := fixture.entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Reverse first", ParentID: fixture.story})
	if err != nil {
		t.Fatal(err)
	}
	second, err := fixture.entityService.Create(context.Background(), service.CreateInput{Kind: domain.KindTask, Title: "Reverse second", ParentID: fixture.story})
	if err != nil {
		t.Fatal(err)
	}
	smaller, larger := first.ID, second.ID
	if larger < smaller {
		smaller, larger = larger, smaller
	}
	entities := fixture.entityService.Entities()
	holder := entities[larger]
	holder.RelatedTo = []domain.ID{smaller}
	data, err := storage.MarshalEntity(holder)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storage.EntityPath(fixture.entityService.Root(), larger), data, 0o600); err != nil {
		t.Fatal(err)
	}

	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var output mcpserver.RelatedOutput
	callTestTool(t, session, "tasking_related", map[string]any{"id": string(smaller)}, &output)
	if len(output.Relations) != 1 || output.Relations[0].Entity.ID != larger {
		t.Fatalf("reverse relations = %#v", output.Relations)
	}
	if pair := output.Relations[0].Pair; pair.Holder != smaller || pair.Other != larger {
		t.Fatalf("reverse pair = %#v", pair)
	}
}

func TestRelatedToolEmptyAndDeleted(t *testing.T) {
	fixture := relatedProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	var empty mcpserver.RelatedOutput
	callTestTool(t, session, "tasking_related", map[string]any{"id": string(fixture.outsider)}, &empty)
	if empty.Source.ID != fixture.outsider || empty.Relations == nil || len(empty.Relations) != 0 {
		t.Fatalf("empty relations = %#v", empty)
	}
	if err := fixture.entityService.Delete(context.Background(), fixture.bug); err != nil {
		t.Fatal(err)
	}
	var afterDelete mcpserver.RelatedOutput
	callTestTool(t, session, "tasking_related", map[string]any{"id": string(fixture.source)}, &afterDelete)
	if len(afterDelete.Relations) != 1 || afterDelete.Relations[0].Entity.ID != fixture.bug {
		t.Fatalf("relations after delete = %#v", afterDelete.Relations)
	}
	summary := afterDelete.Relations[0].Entity
	if summary.State != domain.StateDeleted || summary.DeletedAt == nil || summary.Title != "Related bug" {
		t.Fatalf("deleted related summary = %#v", summary)
	}
}

func TestRelatedToolErrors(t *testing.T) {
	fixture := relatedProject(t)
	session := connectTestServer(t, fixture.entityService.Root())
	defer session.Close()

	raw := callRawTool(t, session, "tasking_related", map[string]any{"id": "TSK-unknown"})
	assertToolError(t, raw, "not_found", "TSK-unknown")
	raw = callRawTool(t, session, "tasking_related", map[string]any{"id": string(fixture.epic)})
	assertToolError(t, raw, "invalid_argument", string(fixture.epic))
	raw = callRawTool(t, session, "tasking_related", map[string]any{"id": string(fixture.story)})
	assertToolError(t, raw, "invalid_argument", string(fixture.story))
}
