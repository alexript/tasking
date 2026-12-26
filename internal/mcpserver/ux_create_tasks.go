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
	creator := newUXTaskCreator(s, input, report, minimum)
	if err := creator.planFindings(ctx); err != nil {
		return nil, UXCreateTasksOutput{}, err
	}
	if err := creator.collectReopened(); err != nil {
		return nil, UXCreateTasksOutput{}, err
	}
	return nil, creator.output, nil
}

// uxTaskCreator plans and creates deduplicated bug drafts from a UX report,
// collecting skipped findings, duplicates, conflicts, and reopened parents
// along the way.
type uxTaskCreator struct {
	server   *Server
	input    UXCreateTasksInput
	report   ux.Report
	minimum  int
	dryRun   bool
	output   UXCreateTasksOutput
	seen     map[string]domain.ID
	reopened map[domain.ID]bool
	entities map[domain.ID]*domain.Entity
}

func newUXTaskCreator(server *Server, input UXCreateTasksInput, report ux.Report, minimum int) *uxTaskCreator {
	dryRun := input.DryRun == nil || *input.DryRun
	return &uxTaskCreator{
		server: server, input: input, report: report, minimum: minimum, dryRun: dryRun,
		output: UXCreateTasksOutput{
			DryRun: dryRun, Planned: []UXBugDraft{}, Duplicates: []UXDuplicate{}, Created: []EntityView{},
			Skipped: []UXSkippedFinding{}, Conflicts: []UXCreationConflict{},
		},
		seen:     map[string]domain.ID{},
		reopened: map[domain.ID]bool{},
		entities: server.Service.Entities(),
	}
}

func (c *uxTaskCreator) planFindings(ctx context.Context) error {
	for _, finding := range c.report.Findings {
		if err := c.planFinding(ctx, finding); err != nil {
			return err
		}
	}
	return nil
}

// planFinding classifies one finding as skipped, duplicate, conflict, or a
// draft to create, and creates it unless the run is a dry run.
func (c *uxTaskCreator) planFinding(ctx context.Context, finding ux.Finding) error {
	fingerprint := finding.Fingerprint
	if fingerprint == "" {
		fingerprint = ux.FingerprintFinding(finding)
	}
	rank, known := severityRank(finding.Severity)
	if !known || rank < c.minimum {
		c.output.Skipped = append(c.output.Skipped, UXSkippedFinding{FindingID: finding.ID, Fingerprint: fingerprint, Reason: "below_min_severity"})
		return nil
	}
	if existing := findFingerprintEntity(c.entities, fingerprint); existing != nil {
		duplicate := UXDuplicate{FindingID: finding.ID, Fingerprint: fingerprint, EntityID: existing.ID, State: domain.EntityState(c.entities, existing.ID)}
		if duplicate.State == domain.StateDone || duplicate.State == domain.StateDeleted {
			c.output.Conflicts = append(c.output.Conflicts, UXCreationConflict{
				FindingID: finding.ID, Fingerprint: fingerprint, EntityID: existing.ID, State: string(duplicate.State),
				Error: "completed or deleted duplicate requires explicit reopen or restore",
			})
		} else {
			c.output.Duplicates = append(c.output.Duplicates, duplicate)
		}
		return nil
	}
	if previous, exists := c.seen[fingerprint]; exists {
		c.output.Duplicates = append(c.output.Duplicates, UXDuplicate{FindingID: finding.ID, Fingerprint: fingerprint, EntityID: previous, State: domain.StateReady})
		return nil
	}
	draft, err := c.bugDraft(finding, fingerprint)
	if err != nil {
		return err
	}
	c.output.Planned = append(c.output.Planned, draft)
	if c.dryRun {
		c.seen[fingerprint] = ""
		return nil
	}
	outcome, err := c.server.Service.CreateWithReopen(ctx, service.CreateInput{
		Kind: domain.KindBug, Title: draft.Title, Description: draft.Description,
		Priority: &draft.Priority, ParentID: c.input.ParentID,
	})
	if err != nil {
		c.output.Conflicts = append(c.output.Conflicts, UXCreationConflict{FindingID: finding.ID, Fingerprint: fingerprint, Error: err.Error()})
		return nil
	}
	for _, id := range outcome.Reopened {
		c.reopened[id] = true
	}
	c.seen[fingerprint] = outcome.Entity.ID
	c.entities[outcome.Entity.ID] = outcome.Entity
	c.output.Created = append(c.output.Created, c.server.entityView(outcome.Entity, true))
	return nil
}

// bugDraft builds the bug draft for a finding.
func (c *uxTaskCreator) bugDraft(finding ux.Finding, fingerprint string) (UXBugDraft, error) {
	priority, err := c.bugPriority()
	if err != nil {
		return UXBugDraft{}, err
	}
	return UXBugDraft{
		FindingID: finding.ID, Fingerprint: fingerprint,
		Title:       fmt.Sprintf("UX %s: %s", finding.ScenarioID, finding.Expected),
		Description: uxBugMarkdown(c.report, finding, fingerprint), Priority: priority,
	}, nil
}

// bugPriority resolves the bug priority from the input or the configured
// default bug priority.
func (c *uxTaskCreator) bugPriority() (int64, error) {
	if c.input.Priority != nil {
		return *c.input.Priority, nil
	}
	configured, err := c.server.Config.Int("default_priority.bug")
	if err != nil {
		return 0, err
	}
	return int64(configured), nil
}

// collectReopened loads the entities reopened by the creations in ascending
// ID order and appends their views to the output.
func (c *uxTaskCreator) collectReopened() error {
	ids := make([]string, 0, len(c.reopened))
	for id := range c.reopened {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, id := range ids {
		entity, err := c.server.Service.Get(domain.ID(id))
		if err != nil {
			return err
		}
		c.output.Reopened = append(c.output.Reopened, c.server.entityView(entity, true))
	}
	return nil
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
