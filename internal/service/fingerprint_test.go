package service

import (
	"testing"

	"github.com/alexript/tasking/internal/domain"
)

func TestTreeFingerprintStableAndSensitive(t *testing.T) {
	ctx := t.Context()
	service := newTestService(t)
	priority := int64(10)
	epic, err := service.Create(ctx, CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(ctx, CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.Create(ctx, CreateInput{Kind: domain.KindTask, Title: "Task", Priority: &priority, ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}

	baseline := service.TreeFingerprint()
	if baseline == 0 {
		t.Fatal("fingerprint of a non-empty project is zero")
	}
	if again := service.TreeFingerprint(); again != baseline {
		t.Fatal("fingerprint is not stable without changes")
	}

	description := "Only the description changed."
	if err := service.Update(ctx, task.ID, UpdateInput{Description: &description}); err != nil {
		t.Fatal(err)
	}
	if after := service.TreeFingerprint(); after != baseline {
		t.Fatal("description-only update must not change the tree fingerprint")
	}

	lowered := int64(5)
	if err := service.Update(ctx, task.ID, UpdateInput{Priority: &lowered}); err != nil {
		t.Fatal(err)
	}
	afterPriority := service.TreeFingerprint()
	if afterPriority == baseline {
		t.Fatal("priority change did not change the fingerprint")
	}

	if err := service.Complete(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if afterComplete := service.TreeFingerprint(); afterComplete == afterPriority {
		t.Fatal("completion did not change the fingerprint")
	}

	if err := service.Delete(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if afterDelete := service.TreeFingerprint(); afterDelete == afterPriority {
		t.Fatal("deletion did not change the fingerprint")
	}
}
