package storage

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

const (
	relatedTaskID  = "TSK-01ARZ3NDEKTSV4RRFFQ69G5FAV"
	relatedBugID   = "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAW"
	relatedBugID2  = "BUG-01ARZ3NDEKTSV4RRFFQ69G5FAX"
	relatedStoryID = "STO-01ARZ3NDEKTSV4RRFFQ69G5FAY"
	relatedEpicID  = "EPI-01ARZ3NDEKTSV4RRFFQ69G5FAZ"
)

func TestRelatedToRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	entity, err := domain.NewEntity(domain.KindTask, "Related", relatedStoryID, now)
	if err != nil {
		t.Fatal(err)
	}
	entity.RelatedTo = []domain.ID{
		relatedBugID,
		relatedBugID2,
		relatedBugID,
		relatedTaskID,
	}
	data, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	again, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, again) {
		t.Fatal("serialization is not deterministic")
	}
	text := string(data)
	expectedBlock := "related_to:\n    - " + relatedBugID + "\n    - " + relatedBugID2 + "\n    - " + relatedTaskID + "\n"
	if !strings.Contains(text, expectedBlock) {
		t.Fatalf("related_to is not sorted and deduplicated:\n%s", text)
	}
	decoded, err := ParseEntity(data)
	if err != nil {
		t.Fatal(err)
	}
	expected := []domain.ID{relatedBugID, relatedBugID2, relatedTaskID}
	if !reflect.DeepEqual(decoded.RelatedTo, expected) {
		t.Fatalf("decoded related_to = %#v", decoded.RelatedTo)
	}
}

func TestParseEntityRejectsInvalidRelatedTo(t *testing.T) {
	tests := []struct {
		name    string
		related string
		message string
	}{
		{"malformed id", `related_to: [broken-id]`, "invalid related_to ID"},
		{"unknown kind prefix", `related_to: [XYZ-01ARZ3NDEKTSV4RRFFQ69G5FAV]`, "invalid related_to ID"},
		{"self link", "related_to: [" + relatedTaskID + "]", "related to itself"},
		{"duplicate id", "related_to:\n    - " + relatedBugID + "\n    - " + relatedBugID, "duplicate related_to ID"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := strings.Replace(testEntityFrontMatter(t, relatedTaskID), "title: Related\n", "title: Related\n"+test.related+"\n", 1)
			_, err := ParseEntity([]byte(data))
			if err == nil {
				t.Fatal("expected parse error")
			}
			if !strings.Contains(err.Error(), test.message) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestParseEntityReadsLegacyFiles(t *testing.T) {
	data := testEntityFrontMatter(t, relatedTaskID)
	entity, err := ParseEntity([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if entity.RelatedTo != nil {
		t.Fatalf("related_to = %#v", entity.RelatedTo)
	}
	withNull := strings.Replace(data, "title: Related\n", "title: Related\nrelated_to: null\n", 1)
	entity, err = ParseEntity([]byte(withNull))
	if err != nil {
		t.Fatal(err)
	}
	if entity.RelatedTo != nil {
		t.Fatalf("null related_to = %#v", entity.RelatedTo)
	}
}

func TestRelatedToCapabilityHandshake(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	entity, err := domain.NewEntity(domain.KindTask, "Related", relatedStoryID, now)
	if err != nil {
		t.Fatal(err)
	}
	entity.RelatedTo = []domain.ID{relatedBugID}
	data, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	legacy := []string{CapabilityEntityResult, CapabilityEntityReopenedAt}
	_, err = ParseEntityWithCapabilities(data, legacy)
	var compatibility *CompatibilityError
	if !errors.As(err, &compatibility) || !errors.Is(err, ErrStorageIncompatible) {
		t.Fatalf("compatibility error = %#v, %v", compatibility, err)
	}
	if !reflect.DeepEqual(compatibility.RequiredCapabilities, []string{CapabilityEntityRelatedTo}) {
		t.Fatalf("required capabilities = %#v", compatibility.RequiredCapabilities)
	}
	nullified := strings.Replace(string(data), "related_to:\n    - "+relatedBugID+"\n", "related_to: null\n", 1)
	if _, err := ParseEntityWithCapabilities([]byte(nullified), legacy); err != nil {
		t.Fatalf("legacy process cannot skip null related_to: %v", err)
	}
}

func TestValidateEntitiesRelations(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	epic, _ := domain.NewEntity(domain.KindEpic, "Epic", "", now)
	story, _ := domain.NewEntity(domain.KindStory, "Story", epic.ID, now)
	first, _ := domain.NewEntity(domain.KindTask, "First", story.ID, now)
	second, _ := domain.NewEntity(domain.KindTask, "Second", story.ID, now)
	tests := []struct {
		name    string
		related []domain.ID
		code    string
	}{
		{"missing relation", []domain.ID{relatedBugID}, "missing_relation"},
		{"invalid related kind", []domain.ID{epic.ID}, "invalid_relation"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			entities := map[domain.ID]*domain.Entity{epic.ID: epic, story.ID: story, first.ID: first, second.ID: second}
			first.RelatedTo = test.related
			issues := ValidateEntities(entities)
			if !relationIssueReported(issues, test.code) {
				t.Fatalf("issues = %#v", issues)
			}
			first.RelatedTo = nil
		})
	}
	t.Run("invalid holder kind", func(t *testing.T) {
		epic.RelatedTo = []domain.ID{second.ID}
		entities := map[domain.ID]*domain.Entity{epic.ID: epic, story.ID: story, first.ID: first, second.ID: second}
		issues := ValidateEntities(entities)
		if !relationIssueReported(issues, "invalid_relation") {
			t.Fatalf("issues = %#v", issues)
		}
		epic.RelatedTo = nil
	})
	t.Run("duplicate relation", func(t *testing.T) {
		first.RelatedTo = []domain.ID{second.ID}
		second.RelatedTo = []domain.ID{first.ID}
		entities := map[domain.ID]*domain.Entity{epic.ID: epic, story.ID: story, first.ID: first, second.ID: second}
		issues := ValidateEntities(entities)
		if !relationIssueReported(issues, "duplicate_relation") {
			t.Fatalf("issues = %#v", issues)
		}
		first.RelatedTo = nil
		second.RelatedTo = nil
	})
	t.Run("valid relation", func(t *testing.T) {
		first.RelatedTo = []domain.ID{second.ID}
		entities := map[domain.ID]*domain.Entity{epic.ID: epic, story.ID: story, first.ID: first, second.ID: second}
		if issues := ValidateEntities(entities); len(issues) != 0 {
			t.Fatalf("issues = %#v", issues)
		}
		first.RelatedTo = nil
	})
}

func TestLoadProjectWithRelations(t *testing.T) {
	root := t.TempDir()
	_, _, task := validHierarchy(t, root)
	bug, err := domain.NewEntity(domain.KindBug, "Bug", task.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	first, second := task, bug
	if second.ID < first.ID {
		first, second = second, first
	}
	first.RelatedTo = []domain.ID{second.ID}
	writeEntity(t, root, first)
	writeEntity(t, root, second)
	project, err := LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if !project.Valid() {
		t.Fatalf("issues = %#v", project.Issues)
	}
	if !reflect.DeepEqual(project.Entities[first.ID].RelatedTo, []domain.ID{second.ID}) {
		t.Fatalf("related_to = %#v", project.Entities[first.ID].RelatedTo)
	}
}

func TestLoadProjectReportsRelationIssues(t *testing.T) {
	root := t.TempDir()
	_, _, task := validHierarchy(t, root)
	task.RelatedTo = []domain.ID{relatedBugID}
	writeEntity(t, root, task)
	project, err := LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if project.Valid() {
		t.Fatal("project with unknown relation is valid")
	}
	if !relationIssueReported(project.Issues, "missing_relation") {
		t.Fatalf("issues = %#v", project.Issues)
	}
}

func testEntityFrontMatter(t *testing.T, id domain.ID) string {
	t.Helper()
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	entity, err := domain.NewEntity(domain.KindTask, "Related", relatedStoryID, now)
	if err != nil {
		t.Fatal(err)
	}
	entity.ID = id
	data, err := MarshalEntity(entity)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func relationIssueReported(issues []Issue, code string) bool {
	for _, issue := range issues {
		if issue.Code == code {
			return true
		}
	}
	return false
}
