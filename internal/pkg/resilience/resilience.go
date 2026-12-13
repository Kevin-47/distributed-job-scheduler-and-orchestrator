package resilience

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// ErrDrillFailed indicates a chaos verification drill violated an invariant.
var ErrDrillFailed = errors.New("chaos drill failed")

// Snapshot represents a database or log-store backup artifact.
type Snapshot struct {
	ID        string
	Store     string
	CreatedAt time.Time
	Verified  bool
}

// RetentionPolicy governs how many verified snapshots to retain.
type RetentionPolicy struct {
	KeepCount int
	MinAge    time.Duration
}

// PlanPrune returns the IDs of verified snapshots eligible for deletion,
// always preserving at least KeepCount newest verified snapshots.
func PlanPrune(snapshots []Snapshot, policy RetentionPolicy, now time.Time) []string {
	if policy.KeepCount < 0 {
		policy.KeepCount = 0
	}

	verified := make([]Snapshot, 0, len(snapshots))
	for _, snap := range snapshots {
		if snap.Verified {
			verified = append(verified, snap)
		}
	}

	slices.SortFunc(verified, func(a, b Snapshot) int {
		if a.CreatedAt.After(b.CreatedAt) {
			return -1
		}
		if a.CreatedAt.Before(b.CreatedAt) {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})

	if len(verified) <= policy.KeepCount {
		return nil
	}

	prune := make([]string, 0, len(verified)-policy.KeepCount)
	for _, snap := range verified[policy.KeepCount:] {
		if now.Sub(snap.CreatedAt) >= policy.MinAge {
			prune = append(prune, snap.ID)
		}
	}
	return prune
}

// FaultKind identifies a chaos engineering fault scenario.
type FaultKind string

const (
	// FaultNodeLoss simulates sudden loss of a runtime-agent node.
	FaultNodeLoss FaultKind = "NODE_LOSS"
	// FaultKafkaRebalance simulates consumer group partition reassignment.
	FaultKafkaRebalance FaultKind = "KAFKA_REBALANCE"
	// FaultProxyCertRotation simulates overlapping CA/client cert rotation.
	FaultProxyCertRotation FaultKind = "PROXY_CERT_ROTATION"
)

// DrillResult summarizes the outcome of a chaos verification drill.
type DrillResult struct {
	Fault    FaultKind
	Duration time.Duration
	Passed   bool
}

// RunDrill executes inject and verify in order under ctx and records timing.
func RunDrill(
	ctx context.Context,
	fault FaultKind,
	inject func(context.Context) error,
	verify func(context.Context) error,
) (DrillResult, error) {
	start := time.Now()
	if inject == nil || verify == nil {
		return DrillResult{Fault: fault}, fmt.Errorf("%w: inject and verify callbacks are required", ErrDrillFailed)
	}

	if err := inject(ctx); err != nil {
		return DrillResult{Fault: fault, Duration: time.Since(start)}, fmt.Errorf("%w: inject %s: %w", ErrDrillFailed, fault, err)
	}

	if err := verify(ctx); err != nil {
		return DrillResult{Fault: fault, Duration: time.Since(start)}, fmt.Errorf("%w: verify %s: %w", ErrDrillFailed, fault, err)
	}

	return DrillResult{
		Fault:    fault,
		Duration: time.Since(start),
		Passed:   true,
	}, nil
}
