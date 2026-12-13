package dag_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/hitesh22rana/chronoverse/internal/pkg/dag"
)

func TestTopologicalOrder(t *testing.T) {
	t.Parallel()

	steps := []dag.Step{
		{ID: "notify", DependsOn: []dag.Dependency{{StepID: "build", Condition: dag.ConditionAlways}}},
		{ID: "deploy", DependsOn: []dag.Dependency{{StepID: "test", Condition: dag.ConditionOnSuccess}}},
		{ID: "test", DependsOn: []dag.Dependency{{StepID: "build", Condition: dag.ConditionOnSuccess}}},
		{ID: "build"},
	}

	got, err := dag.TopologicalOrder(steps)
	if err != nil {
		t.Fatalf("TopologicalOrder() err = %v", err)
	}

	want := []string{"build", "notify", "test", "deploy"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TopologicalOrder() = %v, want %v", got, want)
	}
}

func TestValidateErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		steps   []dag.Step
		wantErr error
	}{
		{
			name:    "empty graph",
			steps:   nil,
			wantErr: dag.ErrInvalidGraph,
		},
		{
			name:    "blank step id",
			steps:   []dag.Step{{ID: " "}},
			wantErr: dag.ErrInvalidGraph,
		},
		{
			name:    "duplicate step id",
			steps:   []dag.Step{{ID: "a"}, {ID: "a"}},
			wantErr: dag.ErrInvalidGraph,
		},
		{
			name:    "unknown dependency",
			steps:   []dag.Step{{ID: "a", DependsOn: []dag.Dependency{{StepID: "missing"}}}},
			wantErr: dag.ErrInvalidGraph,
		},
		{
			name:    "duplicate dependency",
			steps:   []dag.Step{{ID: "a"}, {ID: "b", DependsOn: []dag.Dependency{{StepID: "a"}, {StepID: "a"}}}},
			wantErr: dag.ErrInvalidGraph,
		},
		{
			name:    "invalid condition",
			steps:   []dag.Step{{ID: "a"}, {ID: "b", DependsOn: []dag.Dependency{{StepID: "a", Condition: "ON_TIMEOUT"}}}},
			wantErr: dag.ErrInvalidGraph,
		},
		{
			name:    "self cycle",
			steps:   []dag.Step{{ID: "a", DependsOn: []dag.Dependency{{StepID: "a"}}}},
			wantErr: dag.ErrCycleDetected,
		},
		{
			name: "two-node cycle",
			steps: []dag.Step{
				{ID: "a", DependsOn: []dag.Dependency{{StepID: "b"}}},
				{ID: "b", DependsOn: []dag.Dependency{{StepID: "a"}}},
			},
			wantErr: dag.ErrCycleDetected,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := dag.Validate(tc.steps)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Validate() err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestReadySteps(t *testing.T) {
	t.Parallel()

	steps := []dag.Step{
		{ID: "build"},
		{ID: "deploy", DependsOn: []dag.Dependency{{StepID: "build", Condition: dag.ConditionOnSuccess}}},
		{ID: "rollback", DependsOn: []dag.Dependency{{StepID: "build", Condition: dag.ConditionOnFailure}}},
		{ID: "cleanup", DependsOn: []dag.Dependency{{StepID: "build", Condition: dag.ConditionAlways}}},
	}

	ready, skipped, err := dag.ReadySteps(steps, map[string]dag.StepStatus{
		"build": dag.StatusSucceeded,
	})
	if err != nil {
		t.Fatalf("ReadySteps() err = %v", err)
	}
	if !reflect.DeepEqual(ready, []string{"cleanup", "deploy"}) {
		t.Fatalf("ready = %v, want [cleanup deploy]", ready)
	}
	if !reflect.DeepEqual(skipped, []string{"rollback"}) {
		t.Fatalf("skipped = %v, want [rollback]", skipped)
	}

	ready, skipped, err = dag.ReadySteps(steps, map[string]dag.StepStatus{
		"build": dag.StatusFailed,
	})
	if err != nil {
		t.Fatalf("ReadySteps() err = %v", err)
	}
	if !reflect.DeepEqual(ready, []string{"cleanup", "rollback"}) {
		t.Fatalf("ready = %v, want [cleanup rollback]", ready)
	}
	if !reflect.DeepEqual(skipped, []string{"deploy"}) {
		t.Fatalf("skipped = %v, want [deploy]", skipped)
	}
}
