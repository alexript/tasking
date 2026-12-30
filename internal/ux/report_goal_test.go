package ux

import (
	"testing"
	"time"
)

func TestCriteriaGoalAchieved(t *testing.T) {
	if CriteriaGoalAchieved(nil) || CriteriaGoalAchieved([]CriterionResult{}) {
		t.Fatal("empty criteria must not be a goal")
	}
	if !CriteriaGoalAchieved([]CriterionResult{{CriterionID: "a", Achieved: true}, {CriterionID: "b", Achieved: true}}) {
		t.Fatal("all-achieved criteria must be a goal")
	}
	if CriteriaGoalAchieved([]CriterionResult{{CriterionID: "a", Achieved: true}, {CriterionID: "b", Achieved: false}}) {
		t.Fatal("criteria with a failed item must not be a goal")
	}
}

func TestBuildReportDerivesGoalFromEvaluatedCriteria(t *testing.T) {
	snap := UXSnapshot{Page: "main", Width: 80, Height: 24}
	session := Session{
		ID: "UXS-goal-1", PersonaID: "newcomer",
		Scenario: Scenario{
			ID: "goal-scenario", Version: CurrentScenarioVersion,
			Fixture: Fixture{Version: CurrentFixtureVersion},
			SuccessCriteria: []SuccessCriteria{
				{ID: "on_main", Page: "main"},
				{ID: "impossible_page", Page: "never-page"},
			},
		},
		StartedAt: time.Now(), FinishedAt: time.Now(), EndReason: "finished",
		Initial: snap, Final: &snap, Steps: []Step{},
	}
	report := BuildReport(session, "summary")
	if report.GoalAchieved {
		t.Fatal("BuildReport set goal_achieved=true while a criterion failed")
	}
	session.Scenario.SuccessCriteria = session.Scenario.SuccessCriteria[:1]
	report = BuildReport(session, "summary")
	if !report.GoalAchieved {
		t.Fatal("BuildReport set goal_achieved=false when all criteria are achieved")
	}
}
