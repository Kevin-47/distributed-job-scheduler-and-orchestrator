package resilience_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/hitesh22rana/chronoverse/internal/pkg/resilience"
)

func TestPlanPrune(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)
	snapshots := []resilience.Snapshot{
		{ID: "snap-1", Store: "postgres", CreatedAt: now.Add(-10 * 24 * time.Hour), Verified: true},
		{ID: "snap-2", Store: "postgres", CreatedAt: now.Add(-5 * 24 * time.Hour), Verified: true},
		{ID: "snap-3", Store: "postgres", CreatedAt: now.Add(-2 * 24 * time.Hour), Verified: true},
		{ID: "snap-unverified", Store: "postgres", CreatedAt: now.Add(-30 * 24 * time.Hour), Verified: false},
	}

	prune := resilience.PlanPrune(snapshots, resilience.RetentionPolicy{
		KeepCount: 1,
		MinAge:    3 * 24 * time.Hour,
	}, now)

	want := []string{"snap-2", "snap-1"}
	if !reflect.DeepEqual(prune, want) {
		t.Fatalf("PlanPrune() = %v, want %v", prune, want)
	}
}

func TestRunDrill(t *testing.T) {
	t.Parallel()

	res, err := resilience.RunDrill(
		context.Background(),
		resilience.FaultNodeLoss,
		func(context.Context) error { return nil },
		func(context.Context) error { return nil },
	)
	if err != nil {
		t.Fatalf("RunDrill(pass) err = %v", err)
	}
	if !res.Passed || res.Fault != resilience.FaultNodeLoss {
		t.Fatalf("unexpected drill result: %+v", res)
	}

	_, err = resilience.RunDrill(
		context.Background(),
		resilience.FaultKafkaRebalance,
		func(context.Context) error { return nil },
		func(context.Context) error { return errors.New("duplicate side effect detected") },
	)
	if !errors.Is(err, resilience.ErrDrillFailed) {
		t.Fatalf("RunDrill(fail) err = %v, want ErrDrillFailed", err)
	}
}
