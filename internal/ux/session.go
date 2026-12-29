package ux

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/oklog/ulid/v2"
)

const (
	UnknownSession  = "unknown_session"
	SessionActive   = "session_active"
	SessionFinished = "session_finished"
	StepLimit       = "step_limit"
	InvalidAction   = "invalid_action"
	TUIFailure      = "tui_failure"

	DefaultIdleTimeout = 5 * time.Minute
)

var (
	ErrUnknownSession  = errors.New("unknown UX session")
	ErrSessionActive   = errors.New("a UX session is already active")
	ErrSessionFinished = errors.New("UX session is finished")
	ErrStepLimit       = errors.New("UX session step limit reached")
	ErrInvalidAction   = errors.New("invalid UX action")
	ErrTUIFailure      = errors.New("TUI driver failure")
)

type SessionError struct {
	Code      string `json:"code"`
	SessionID string `json:"session_id,omitempty"`
	EndReason string `json:"end_reason,omitempty"`
	ReportID  string `json:"report_id,omitempty"`
	Err       error  `json:"-"`
}

func (e *SessionError) Error() string {
	message := fmt.Sprintf("%s: %v", e.Code, e.Err)
	if e.SessionID != "" {
		message = fmt.Sprintf("%s: %s: %v", e.Code, e.SessionID, e.Err)
	}
	details := []string{}
	if e.EndReason != "" {
		details = append(details, "end_reason="+e.EndReason)
	}
	if e.ReportID != "" {
		details = append(details, "report_id="+e.ReportID)
	}
	if len(details) > 0 {
		message += " (" + strings.Join(details, ", ") + ")"
	}
	return message
}

func (e *SessionError) Unwrap() error { return e.Err }

type SessionDriver interface {
	Perform(context.Context, Action) error
	Snapshot(context.Context) (UXSnapshot, error)
	Close(context.Context) error
}

type SessionOptions struct {
	Width       int
	Height      int
	MaxSteps    int
	IdleTimeout time.Duration
	// Locale pins the interface locale for the session so screens and
	// criteria are reproducible regardless of the server process locale.
	// Empty falls back to the scenario locale and then the canonical default.
	Locale string
}

type SessionDriverFactory func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error)

type Session struct {
	ID         string
	PersonaID  string
	Scenario   Scenario
	Locale     string
	Initial    UXSnapshot
	Steps      []Step
	Findings   []Finding
	Final      *UXSnapshot
	StartedAt  time.Time
	FinishedAt time.Time
	EndReason  string

	driver         SessionDriver
	cancel         context.CancelFunc
	timer          *time.Timer
	IdleTimeout    time.Duration
	previousLocale string
}

type SessionManager struct {
	mu        sync.Mutex
	factory   SessionDriverFactory
	active    *Session
	completed map[string]Session
}

func NewSessionManager(factory SessionDriverFactory) *SessionManager {
	return &SessionManager{factory: factory, completed: map[string]Session{}}
}

func (m *SessionManager) Start(ctx context.Context, scenario Scenario, persona Persona, options SessionOptions) (Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active != nil {
		return Session{}, sessionError(SessionActive, m.active.ID, ErrSessionActive)
	}
	if options.MaxSteps == 0 {
		options.MaxSteps = scenario.MaxSteps
	}
	if options.MaxSteps <= 0 {
		return Session{}, sessionError(InvalidAction, "", fmt.Errorf("%w: max_steps must be positive", ErrInvalidAction))
	}
	if options.IdleTimeout == 0 {
		options.IdleTimeout = DefaultIdleTimeout
	}
	if options.IdleTimeout < 0 {
		return Session{}, sessionError(InvalidAction, "", fmt.Errorf("%w: idle timeout must be positive", ErrInvalidAction))
	}
	if m.factory == nil {
		return Session{}, sessionError(TUIFailure, "", fmt.Errorf("%w: no driver factory", ErrTUIFailure))
	}
	locale := options.Locale
	if locale == "" {
		locale = scenario.Locale
	}
	if locale == "" {
		locale = l10n.DefaultLocale
	}
	options.Locale = locale
	previousLocale := l10n.Locale()
	if err := l10n.SetLocale(locale); err != nil {
		return Session{}, sessionError(InvalidAction, "", fmt.Errorf("%w: locale: %v", ErrInvalidAction, err))
	}
	restoreLocale := func() {
		if previousLocale != l10n.Locale() {
			_ = l10n.SetLocale(previousLocale)
		}
	}
	sessionContext, cancel := context.WithCancel(ctx)
	driver, err := m.factory(sessionContext, scenario, persona, options)
	if err != nil {
		cancel()
		restoreLocale()
		if errors.Is(err, ErrSessionActive) {
			return Session{}, sessionError(SessionActive, "", err)
		}
		return Session{}, sessionError(TUIFailure, "", fmt.Errorf("%w: %v", ErrTUIFailure, err))
	}
	id, err := newSessionID(time.Now())
	if err != nil {
		cancel()
		_ = driver.Close(context.Background())
		restoreLocale()
		return Session{}, sessionError(TUIFailure, "", err)
	}
	initial, err := driver.Snapshot(sessionContext)
	if err != nil {
		cancel()
		_ = driver.Close(context.Background())
		restoreLocale()
		return Session{}, sessionError(TUIFailure, "", fmt.Errorf("%w: %v", ErrTUIFailure, err))
	}
	scenario.MaxSteps = options.MaxSteps
	session := &Session{
		ID: id, PersonaID: persona.ID, Scenario: scenario, Locale: locale, Initial: initial.Canonical(), Steps: []Step{},
		StartedAt: time.Now().UTC(), driver: driver, cancel: cancel, IdleTimeout: options.IdleTimeout,
		previousLocale: previousLocale,
	}
	m.active = session
	m.resetTimerLocked(options.IdleTimeout)
	go func() {
		<-sessionContext.Done()
		_, _ = m.finish(context.Background(), id, "cancelled")
	}()
	return session.snapshot(), nil
}

func (m *SessionManager) Action(ctx context.Context, sessionID, expectation string, action Action) (Step, error) {
	if strings.TrimSpace(expectation) == "" {
		return Step{}, sessionError(InvalidAction, sessionID, fmt.Errorf("%w: expectation is required", ErrInvalidAction))
	}
	if err := action.Validate(); err != nil {
		return Step{}, sessionError(InvalidAction, sessionID, fmt.Errorf("%w: %v", ErrInvalidAction, err))
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	session, err := m.activeSession(sessionID)
	if err != nil {
		return Step{}, err
	}
	if len(session.Steps) >= session.Scenario.MaxSteps {
		return Step{}, sessionError(StepLimit, sessionID, ErrStepLimit)
	}
	before, err := session.driver.Snapshot(ctx)
	if err != nil {
		return Step{}, sessionError(TUIFailure, sessionID, fmt.Errorf("%w: %v", ErrTUIFailure, err))
	}
	if err := session.driver.Perform(ctx, action); err != nil {
		return Step{}, sessionError(TUIFailure, sessionID, fmt.Errorf("%w: %v", ErrTUIFailure, err))
	}
	after, err := session.driver.Snapshot(ctx)
	if err != nil {
		return Step{}, sessionError(TUIFailure, sessionID, fmt.Errorf("%w: %v", ErrTUIFailure, err))
	}
	step := Step{
		Number: len(session.Steps) + 1, Timestamp: time.Now().UTC(), Expectation: expectation,
		Action: resolveClickControlID(action, before), Before: snapshotPointer(before), After: snapshotPointer(after),
		StateChanges: DiffSnapshots(before, after),
	}
	step.LimitReached = step.Number == session.Scenario.MaxSteps
	step.EvidenceIDs = []string{fmt.Sprintf("screen-step-%06d-before", step.Number), fmt.Sprintf("screen-step-%06d-after", step.Number), "action-log"}
	session.Steps = append(session.Steps, step)
	m.resetTimerLocked(0)
	return step, nil
}

// resolveClickControlID enriches a coordinate-only click with the control
// under the cursor in the pre-action snapshot, so recorded steps stay stable
// across layout shifts. Execution still uses the original coordinates; only
// the recorded action gains the control id, with coordinates kept as a
// fallback for replays where the control no longer exists.
func resolveClickControlID(action Action, before UXSnapshot) Action {
	recorded := action.Canonical()
	if action.Click == nil || action.Click.ControlID != "" {
		return recorded
	}
	control, ok := ControlAtPoint(before, action.Click.X, action.Click.Y)
	if !ok {
		return recorded
	}
	click := *recorded.Click
	click.ControlID = control.ControlID
	recorded.Click = &click
	return recorded
}

type Observation struct {
	Category   string
	Severity   string
	Expected   string
	Actual     string
	Impact     string
	ControlID  string
	Suggestion string
}

func (m *SessionManager) Observe(ctx context.Context, sessionID string, observation Observation) (Finding, error) {
	if strings.TrimSpace(observation.Expected) == "" || strings.TrimSpace(observation.Actual) == "" || strings.TrimSpace(observation.Impact) == "" {
		return Finding{}, sessionError(InvalidAction, sessionID, fmt.Errorf("%w: expected, actual, and impact are required", ErrInvalidAction))
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	session, err := m.activeSession(sessionID)
	if err != nil {
		return Finding{}, err
	}
	snapshot, err := session.driver.Snapshot(ctx)
	if err != nil {
		return Finding{}, sessionError(TUIFailure, sessionID, fmt.Errorf("%w: %v", ErrTUIFailure, err))
	}
	screenEvidence := "screen-initial"
	if len(session.Steps) > 0 {
		screenEvidence = fmt.Sprintf("screen-step-%06d-after", len(session.Steps))
	}
	finding := Finding{
		ID: fmt.Sprintf("FND-%06d", len(session.Findings)+1), Origin: FindingOriginAgent,
		Category: observation.Category, Severity: observation.Severity, ScenarioID: session.Scenario.ID,
		Screen: snapshot.Page, ControlID: observation.ControlID, Expected: observation.Expected,
		Actual: observation.Actual, Impact: observation.Impact, Suggestion: observation.Suggestion,
		EvidenceIDs: []string{screenEvidence, "action-log"},
	}
	finding.Fingerprint = FingerprintFinding(finding)
	if err := finding.Validate(); err != nil {
		return Finding{}, sessionError(InvalidAction, sessionID, fmt.Errorf("%w: %v", ErrInvalidAction, err))
	}
	session.Findings = append(session.Findings, finding)
	m.resetTimerLocked(0)
	return finding, nil
}

func (m *SessionManager) Finish(ctx context.Context, sessionID string) (Session, error) {
	return m.finish(ctx, sessionID, "finished")
}

func (m *SessionManager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	if m.active == nil {
		m.mu.Unlock()
		return nil
	}
	id := m.active.ID
	m.mu.Unlock()
	_, err := m.finish(ctx, id, "server_stopped")
	return err
}

func (m *SessionManager) Active() (Session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return Session{}, false
	}
	return m.active.snapshot(), true
}

func (m *SessionManager) activeSession(id string) (*Session, error) {
	if m.active != nil && m.active.ID == id {
		return m.active, nil
	}
	if completed, ok := m.completed[id]; ok {
		return nil, &SessionError{
			Code: SessionFinished, SessionID: id, EndReason: completed.EndReason,
			ReportID: ReportIDForSession(id), Err: ErrSessionFinished,
		}
	}
	return nil, sessionError(UnknownSession, id, ErrUnknownSession)
}

func (m *SessionManager) finish(ctx context.Context, id, reason string) (Session, error) {
	m.mu.Lock()
	if m.active == nil || m.active.ID != id {
		if completed, ok := m.completed[id]; ok {
			m.mu.Unlock()
			return completed.snapshot(), nil
		}
		m.mu.Unlock()
		return Session{}, sessionError(UnknownSession, id, ErrUnknownSession)
	}
	session := m.active
	recordedReason := reason
	var snapshotErr error
	if reason == "finished" {
		final, err := session.driver.Snapshot(ctx)
		if err != nil {
			snapshotErr = sessionError(TUIFailure, id, fmt.Errorf("%w: %v", ErrTUIFailure, err))
			recordedReason = "tui_stopped"
		} else {
			session.Final = snapshotPointer(final)
		}
	}
	m.active = nil
	if session.timer != nil {
		session.timer.Stop()
	}
	session.cancel()
	session.FinishedAt = time.Now().UTC()
	session.EndReason = recordedReason
	result := session.snapshot()
	m.completed[id] = result
	m.mu.Unlock()
	closeErr := session.driver.Close(ctx)
	if session.previousLocale != "" && session.previousLocale != l10n.Locale() {
		_ = l10n.SetLocale(session.previousLocale)
	}
	if snapshotErr != nil {
		return Session{}, snapshotErr
	}
	if closeErr != nil {
		return Session{}, sessionError(TUIFailure, id, fmt.Errorf("%w: %v", ErrTUIFailure, closeErr))
	}
	return result, nil
}

func (m *SessionManager) resetTimerLocked(timeout time.Duration) {
	if m.active == nil {
		return
	}
	if timeout == 0 {
		timeout = m.active.IdleTimeout
	}
	if m.active.timer != nil {
		m.active.timer.Stop()
	}
	id := m.active.ID
	m.active.timer = time.AfterFunc(timeout, func() {
		_, _ = m.finish(context.Background(), id, "idle_timeout")
	})
}

func (s *Session) snapshot() Session {
	result := *s
	result.Steps = append([]Step(nil), s.Steps...)
	result.Findings = append([]Finding(nil), s.Findings...)
	result.driver = nil
	result.cancel = nil
	result.timer = nil
	return result
}

func DiffSnapshots(before, after UXSnapshot) []StateChange {
	changes := []StateChange{}
	add := func(path string, left, right any) {
		leftText, rightText := stateValue(left), stateValue(right)
		if leftText != rightText {
			changes = append(changes, StateChange{Path: path, Before: leftText, After: rightText})
		}
	}
	add("page", before.Page, after.Page)
	add("width", before.Width, after.Width)
	add("height", before.Height, after.Height)
	add("text", before.Text, after.Text)
	add("controls", before.Controls, after.Controls)
	add("focus_control_id", before.FocusControlID, after.FocusControlID)
	add("status.text", before.Status.Text, after.Status.Text)
	add("status.level", before.Status.Level, after.Status.Level)
	add("bindings", before.Bindings, after.Bindings)
	add("cursor", before.Cursor, after.Cursor)
	add("state.mode", before.State.Mode, after.State.Mode)
	add("state.selected_entity_id", before.State.SelectedEntityID, after.State.SelectedEntityID)
	add("state.entity_count", before.State.EntityCount, after.State.EntityCount)
	add("state.dirty", before.State.Dirty, after.State.Dirty)
	add("state.busy", before.State.Busy, after.State.Busy)
	return changes
}

func stateValue(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	data, err := json.Marshal(value)
	if err == nil {
		return string(data)
	}
	return fmt.Sprint(value)
}

func snapshotPointer(snapshot UXSnapshot) *UXSnapshot {
	canonical := snapshot.Canonical()
	return &canonical
}

func newSessionID(now time.Time) (string, error) {
	value, err := ulid.New(ulid.Timestamp(now), rand.Reader)
	if err != nil {
		return "", fmt.Errorf("generate UX session ID: %w", err)
	}
	return "UXS-" + value.String(), nil
}

func sessionError(code, id string, err error) *SessionError {
	return &SessionError{Code: code, SessionID: id, Err: err}
}
