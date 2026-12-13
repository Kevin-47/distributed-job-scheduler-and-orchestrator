package dag

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	// ErrInvalidGraph indicates a malformed DAG definition.
	ErrInvalidGraph = errors.New("invalid workflow DAG")
	// ErrCycleDetected indicates a cyclic dependency between workflow steps.
	ErrCycleDetected = errors.New("cycle detected in workflow DAG")
)

// Condition defines when a downstream step is eligible to run based on an
// upstream dependency's terminal state.
type Condition string

const (
	// ConditionOnSuccess runs the step only when the upstream step succeeded.
	ConditionOnSuccess Condition = "ON_SUCCESS"
	// ConditionOnFailure runs the step only when the upstream step failed.
	ConditionOnFailure Condition = "ON_FAILURE"
	// ConditionAlways runs the step once the upstream step reaches any terminal state.
	ConditionAlways Condition = "ALWAYS"
)

// StepStatus represents the execution state of a DAG step.
type StepStatus string

const (
	// StatusPending indicates the step has not started.
	StatusPending StepStatus = "PENDING"
	// StatusRunning indicates the step is currently executing.
	StatusRunning StepStatus = "RUNNING"
	// StatusSucceeded indicates the step completed successfully.
	StatusSucceeded StepStatus = "SUCCEEDED"
	// StatusFailed indicates the step failed.
	StatusFailed StepStatus = "FAILED"
	// StatusSkipped indicates the step was skipped because a condition was not met.
	StatusSkipped StepStatus = "SKIPPED"
)

// Dependency links a step to an upstream step with an optional condition.
type Dependency struct {
	StepID    string
	Condition Condition
}

// Step defines one node in a workflow DAG.
type Step struct {
	ID        string
	DependsOn []Dependency
}

// Validate checks that all step IDs are non-empty and unique, all dependency
// targets exist, conditions are valid, and the graph is acyclic.
func Validate(steps []Step) error {
	_, err := TopologicalOrder(steps)
	return err
}

// TopologicalOrder validates the DAG and returns a deterministic execution
// order of step IDs using Kahn's algorithm with lexicographical tie-breaking.
func TopologicalOrder(steps []Step) ([]string, error) {
	if len(steps) == 0 {
		return nil, fmt.Errorf("%w: at least one step is required", ErrInvalidGraph)
	}

	stepMap, err := indexSteps(steps)
	if err != nil {
		return nil, err
	}

	inDegree := make(map[string]int, len(steps))
	dependents := make(map[string][]string, len(steps))
	for _, step := range steps {
		if _, exists := inDegree[step.ID]; !exists {
			inDegree[step.ID] = 0
		}
		if regErr := registerDependencies(step, stepMap, inDegree, dependents); regErr != nil {
			return nil, regErr
		}
	}

	queue := make([]string, 0, len(steps))
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}
	slices.Sort(queue)

	order := make([]string, 0, len(steps))
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		order = append(order, current)

		for _, next := range dependents[current] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
		slices.Sort(queue)
	}

	if len(order) != len(steps) {
		return nil, ErrCycleDetected
	}

	return order, nil
}

// ReadySteps returns the sorted IDs of pending steps whose upstream
// dependencies are all terminal and satisfied, along with pending steps that
// should be marked skipped because an upstream condition can never be met.
func ReadySteps(steps []Step, states map[string]StepStatus) (ready, skipped []string, err error) {
	if valErr := Validate(steps); valErr != nil {
		return nil, nil, valErr
	}

	for _, step := range steps {
		if states[step.ID] != "" && states[step.ID] != StatusPending {
			continue
		}

		allTerminal, shouldSkip := evaluateDependencies(step.DependsOn, states)
		if shouldSkip {
			skipped = append(skipped, step.ID)
			continue
		}
		if allTerminal {
			ready = append(ready, step.ID)
		}
	}

	slices.Sort(ready)
	slices.Sort(skipped)
	return ready, skipped, nil
}

func indexSteps(steps []Step) (map[string]struct{}, error) {
	stepMap := make(map[string]struct{}, len(steps))
	for _, step := range steps {
		id := strings.TrimSpace(step.ID)
		if id == "" || id != step.ID {
			return nil, fmt.Errorf("%w: invalid step id %q", ErrInvalidGraph, step.ID)
		}
		if _, dup := stepMap[id]; dup {
			return nil, fmt.Errorf("%w: duplicate step id %q", ErrInvalidGraph, id)
		}
		stepMap[id] = struct{}{}
	}
	return stepMap, nil
}

func registerDependencies(
	step Step,
	stepMap map[string]struct{},
	inDegree map[string]int,
	dependents map[string][]string,
) error {
	seen := make(map[string]struct{}, len(step.DependsOn))
	for _, dep := range step.DependsOn {
		if dep.StepID == step.ID {
			return fmt.Errorf("%w: step %q depends on itself", ErrCycleDetected, step.ID)
		}
		if _, ok := stepMap[dep.StepID]; !ok {
			return fmt.Errorf("%w: step %q references unknown dependency %q", ErrInvalidGraph, step.ID, dep.StepID)
		}
		if _, dup := seen[dep.StepID]; dup {
			return fmt.Errorf("%w: step %q has duplicate dependency %q", ErrInvalidGraph, step.ID, dep.StepID)
		}
		if !validCondition(dep.Condition) {
			return fmt.Errorf("%w: step %q has invalid condition %q", ErrInvalidGraph, step.ID, dep.Condition)
		}
		seen[dep.StepID] = struct{}{}
		inDegree[step.ID]++
		dependents[dep.StepID] = append(dependents[dep.StepID], step.ID)
	}
	return nil
}

func validCondition(c Condition) bool {
	switch c {
	case "", ConditionOnSuccess, ConditionOnFailure, ConditionAlways:
		return true
	default:
		return false
	}
}

func evaluateDependencies(deps []Dependency, states map[string]StepStatus) (allTerminal, shouldSkip bool) {
	allTerminal = true
	for _, dep := range deps {
		st := states[dep.StepID]
		if !isTerminal(st) {
			allTerminal = false
			continue
		}
		if !conditionMet(dep.Condition, st) {
			return false, true
		}
	}
	return allTerminal, false
}

func isTerminal(s StepStatus) bool {
	return s == StatusSucceeded || s == StatusFailed || s == StatusSkipped
}

func conditionMet(cond Condition, upstream StepStatus) bool {
	if cond == "" {
		cond = ConditionOnSuccess
	}
	switch cond {
	case ConditionOnSuccess:
		return upstream == StatusSucceeded
	case ConditionOnFailure:
		return upstream == StatusFailed
	case ConditionAlways:
		return isTerminal(upstream)
	default:
		return false
	}
}
