package mcpserver

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/ux"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type UXCreateTasksInput struct {
	ReportID    string    `json:"report_id"`
	ParentID    domain.ID `json:"parent_id"`
	MinSeverity string    `json:"min_severity"`
	DryRun      *bool     `json:"dry_run,omitempty"`
	Priority    *int64    `json:"priority,omitempty"`
}

type UXBugDraft struct {
	FindingID   string `json:"finding_id"`
	Fingerprint string `json:"fingerprint"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    int64  `json:"priority"`
}

type UXDuplicate struct {
	FindingID   string       `json:"finding_id"`
	Fingerprint string       `json:"fingerprint"`
	EntityID    domain.ID    `json:"entity_id"`
	State       domain.State `json:"state"`
}

type UXSkippedFinding struct {
	FindingID   string `json:"finding_id"`
	Fingerprint string `json:"fingerprint"`
	Reason      string `json:"reason"`
}

type UXCreationConflict struct {
	FindingID   string    `json:"finding_id"`
	Fingerprint string    `json:"fingerprint"`
	EntityID    domain.ID `json:"entity_id,omitempty"`
	State       string    `json:"state,omitempty"`
	Error       string    `json:"error"`
}

type UXCreateTasksOutput struct {
	DryRun     bool                 `json:"dry_run"`
	Planned    []UXBugDraft         `json:"planned"`
	Duplicates []UXDuplicate        `json:"duplicates"`
	Created    []EntityView         `json:"created"`
	Reopened   []EntityView         `json:"reopened,omitempty"`
	Skipped    []UXSkippedFinding   `json:"skipped"`
	Conflicts  []UXCreationConflict `json:"conflicts"`
}

func (s *Server) registerUXCreateTasksTool() {
	addTool(s.MCP, s.version, &mcp.Tool{Name: "tasking_ux_create_tasks", Description: "Create deduplicated bug drafts from a UX report. Creating a bug in a completed task reopens that task with its completed story and epic automatically."}, s.uxCreateTasksTool)
}

func (s *Server) uxCreateTasksTool(ctx context.Context, _ *mcp.CallToolRequest, input UXCreateTasksInput) (*mcp.CallToolResult, UXCreateTasksOutput, error) {
	minimum, ok := severityRank(input.MinSeverity)
	if !ok {
		return nil, UXCreateTasksOutput{}, fmt.Errorf("unknown min_severity %q", input.MinSeverity)
	}
	report, err := ux.NewStore(s.Service.Root()).Load(input.ReportID)
	if err != nil {
		return nil, UXCreateTasksOutput{}, err
	}
	dryRun := input.DryRun == nil || *input.DryRun
	output := UXCreateTasksOutput{
		DryRun: dryRun, Planned: []UXBugDraft{}, Duplicates: []UXDuplicate{}, Created: []EntityView{},
		Skipped: []UXSkippedFinding{}, Conflicts: []UXCreationConflict{},
	}
	seen := map[string]domain.ID{}
	reopened := map[domain.ID]bool{}
	entities := s.Service.Entities()
	for _, finding := range report.Findings {
		fingerprint := finding.Fingerprint
		if fingerprint == "" {
			fingerprint = ux.FingerprintFinding(finding)
		}
		rank, known := severityRank(finding.Severity)
		if !known || rank < minimum {
			output.Skipped = append(output.Skipped, UXSkippedFinding{FindingID: finding.ID, Fingerprint: fingerprint, Reason: "below_min_severity"})
			continue
		}
		if existing := findFingerprintEntity(entities, fingerprint); existing != nil {
			duplicate := UXDuplicate{FindingID: finding.ID, Fingerprint: fingerprint, EntityID: existing.ID, State: domain.EntityState(entities, existing.ID)}
			if duplicate.State == domain.StateDone || duplicate.State == domain.StateDeleted {
				output.Conflicts = append(output.Conflicts, UXCreationConflict{
					FindingID: finding.ID, Fingerprint: fingerprint, EntityID: existing.ID, State: string(duplicate.State),
					Error: "completed or deleted duplicate requires explicit reopen or restore",
				})
			} else {
				output.Duplicates = append(output.Duplicates, duplicate)
			}
			continue
		}
		if previous, exists := seen[fingerprint]; exists {
			output.Duplicates = append(output.Duplicates, UXDuplicate{FindingID: finding.ID, Fingerprint: fingerprint, EntityID: previous, State: domain.StateReady})
			continue
		}
		var priority int64
		if input.Priority != nil {
			priority = *input.Priority
		} else {
			var configured int
			configured, err = s.Config.Int("default_priority.bug")
			priority = int64(configured)
			if err != nil {
				return nil, UXCreateTasksOutput{}, err
			}
		}
		draft := UXBugDraft{
			FindingID: finding.ID, Fingerprint: fingerprint,
			Title:       fmt.Sprintf("UX %s: %s", finding.ScenarioID, finding.Expected),
			Description: uxBugMarkdown(report, finding, fingerprint), Priority: int64(priority),
		}
		output.Planned = append(output.Planned, draft)
		if dryRun {
			seen[fingerprint] = ""
			continue
		}
		outcome, err := s.Service.CreateWithReopen(ctx, service.CreateInput{
			Kind: domain.KindBug, Title: draft.Title, Description: draft.Description,
			Priority: &draft.Priority, ParentID: input.ParentID,
		})
		if err != nil {
			output.Conflicts = append(output.Conflicts, UXCreationConflict{FindingID: finding.ID, Fingerprint: fingerprint, Error: err.Error()})
			continue
		}
		for _, id := range outcome.Reopened {
			reopened[id] = true
		}
		seen[fingerprint] = outcome.Entity.ID
		entities[outcome.Entity.ID] = outcome.Entity
		output.Created = append(output.Created, s.entityView(outcome.Entity, true))
	}
	ids := make([]string, 0, len(reopened))
	for id := range reopened {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, id := range ids {
		entity, err := s.Service.Get(domain.ID(id))
		if err != nil {
			return nil, UXCreateTasksOutput{}, err
		}
		output.Reopened = append(output.Reopened, s.entityView(entity, true))
	}
	return nil, output, nil
}

func severityRank(value string) (int, bool) {
	ranks := map[string]int{"info": 0, "low": 1, "medium": 2, "high": 3, "critical": 4}
	rank, ok := ranks[strings.ToLower(strings.TrimSpace(value))]
	return rank, ok
}

func findFingerprintEntity(entities map[domain.ID]*domain.Entity, fingerprint string) *domain.Entity {
	marker := fingerprintMarker(fingerprint)
	ids := make([]domain.ID, 0, len(entities))
	for id := range entities {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		if strings.Contains(entities[id].Description, marker) {
			return entities[id]
		}
	}
	return nil
}

func fingerprintMarker(fingerprint string) string {
	return "<!-- tasking-ux:fingerprint=" + fingerprint + " -->"
}

func uxBugMarkdown(report ux.Report, finding ux.Finding, fingerprint string) string {
	var text strings.Builder
	fmt.Fprintf(&text, "## User scenario\n\n%s\n\n", finding.ScenarioID)
	text.WriteString("## Steps to reproduce\n\nReview the linked snapshots and action log for the observed sequence.\n\n")
	fmt.Fprintf(&text, "## Expected\n\n%s\n\n## Actual\n\n%s\n\n## Impact\n\n%s\n\n", finding.Expected, finding.Actual, finding.Impact)
	if finding.Suggestion != "" {
		fmt.Fprintf(&text, "## Suggestion\n\n%s\n\n", finding.Suggestion)
	}
	text.WriteString("## Evidence\n\n")
	fmt.Fprintf(&text, "- Report: `%s`\n", report.ID)
	if finding.ControlID != "" {
		fmt.Fprintf(&text, "- Control: `%s`\n", finding.ControlID)
	}
	for _, evidenceID := range finding.EvidenceIDs {
		path := evidenceID
		for _, evidence := range report.Evidence {
			if evidence.ID == evidenceID && evidence.Path != "" {
				path = evidence.Path
				break
			}
		}
		fmt.Fprintf(&text, "- `%s`: `%s`\n", evidenceID, path)
	}
	text.WriteString("\n" + fingerprintMarker(fingerprint))
	return text.String()
}
