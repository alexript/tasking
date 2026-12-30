package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/service"
)

func TestUXBaselineSaveScreenMapsNewPolicyErrors(t *testing.T) {
	screen := &UXBaselineSaveScreen{}
	goalMsg := screen.saveError(&service.UXBaselineGoalError{ReportID: "RPT-X", GoalAchieved: false}).Error()
	if !strings.Contains(goalMsg, "RPT-X") || !strings.Contains(goalMsg, "-") {
		t.Fatalf("goal error mapping = %q", goalMsg)
	}
	replayMsg := screen.saveError(&service.UXBaselineReplayReportError{ReportID: "RPT-R", ReplayOfReportID: "RPT-0"}).Error()
	if !strings.Contains(replayMsg, "RPT-R") || !strings.Contains(replayMsg, "RPT-0") || strings.Contains(replayMsg, "%!") {
		t.Fatalf("replay error mapping = %q", replayMsg)
	}
}
