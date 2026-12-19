package mcpserver

import (
	"fmt"
	"testing"

	"github.com/alexript/tasking/internal/storage"
)

func TestClassifyLockBusyIncludesRetryAction(t *testing.T) {
	structured := classifyError(fmt.Errorf("lock project: %w: retry after the holder releases the lock", storage.ErrLockBusy))
	if structured.Code != "lock_busy" {
		t.Fatalf("code = %q", structured.Code)
	}
	if structured.Action == "" {
		t.Fatalf("retry action is missing: %#v", structured)
	}
	if structured.Violations[0].Rule != "lock_busy" {
		t.Fatalf("violation = %#v", structured.Violations[0])
	}
}
