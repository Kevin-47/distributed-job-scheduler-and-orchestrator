package dlq_test

import (
	"errors"
	"testing"
	"time"

	"github.com/hitesh22rana/chronoverse/internal/pkg/dlq"
)

func TestStoreInspectAndAuditedReplay(t *testing.T) {
	t.Parallel()

	store := dlq.NewStore()
	t1 := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 6, 1, 11, 0, 0, 0, time.UTC)

	if err := store.Record(dlq.Entry{
		ID:            "dlq-1",
		Topic:         "jobs",
		Key:           "job-1",
		Payload:       []byte(`{"job_id":"job-1"}`),
		FailureReason: "lease expired",
		Attempts:      5,
		FailedAt:      t1,
	}); err != nil {
		t.Fatalf("Record(dlq-1) err = %v", err)
	}

	if err := store.Record(dlq.Entry{
		ID:            "dlq-2",
		Topic:         "workflows",
		Key:           "wf-1",
		Payload:       []byte(`{"workflow_id":"wf-1"}`),
		FailureReason: "image pull timeout",
		Attempts:      3,
		FailedAt:      t2,
	}); err != nil {
		t.Fatalf("Record(dlq-2) err = %v", err)
	}

	jobsPending := store.ListPending("jobs")
	if len(jobsPending) != 1 || jobsPending[0].ID != "dlq-1" {
		t.Fatalf("ListPending(jobs) = %+v, want [dlq-1]", jobsPending)
	}

	if _, err := store.Replay(dlq.ReplayRequest{EntryID: "dlq-1", OperatorID: "op-1"}); !errors.Is(err, dlq.ErrInvalidReplay) {
		t.Fatalf("Replay(missing reason) err = %v, want ErrInvalidReplay", err)
	}

	replayed, err := store.Replay(dlq.ReplayRequest{
		EntryID:    "dlq-1",
		OperatorID: "op-1",
		Reason:     "transient docker daemon outage resolved",
		Now:        t2,
	})
	if err != nil {
		t.Fatalf("Replay(valid) err = %v", err)
	}
	if replayed.ReplayedBy != "op-1" || replayed.ReplayedAt == nil {
		t.Fatalf("replayed audit metadata missing: %+v", replayed)
	}

	if _, err := store.Replay(dlq.ReplayRequest{
		EntryID:    "dlq-1",
		OperatorID: "op-1",
		Reason:     "duplicate click",
	}); !errors.Is(err, dlq.ErrAlreadyReplayed) {
		t.Fatalf("Replay(duplicate) err = %v, want ErrAlreadyReplayed", err)
	}

	if remaining := store.ListPending("jobs"); len(remaining) != 0 {
		t.Fatalf("ListPending(jobs) after replay = %d, want 0", len(remaining))
	}
}
