package nodepool_test

import (
	"errors"
	"testing"

	"github.com/hitesh22rana/chronoverse/internal/pkg/nodepool"
)

func TestSelectNode(t *testing.T) {
	t.Parallel()

	nodes := []nodepool.Node{
		{
			ID:         "node-eu-1",
			Region:     "eu-west-1",
			Labels:     map[string]string{"pool": "gpu"},
			Healthy:    true,
			ActiveJobs: 3,
			MaxJobs:    4,
		},
		{
			ID:         "node-us-1",
			Region:     "us-east-1",
			Labels:     map[string]string{"pool": "gpu"},
			Healthy:    true,
			ActiveJobs: 1,
			MaxJobs:    4,
		},
		{
			ID:         "node-us-draining",
			Region:     "us-east-1",
			Labels:     map[string]string{"pool": "gpu"},
			Healthy:    true,
			Draining:   true,
			ActiveJobs: 0,
			MaxJobs:    4,
		},
		{
			ID:         "node-cpu",
			Region:     "us-east-1",
			Labels:     map[string]string{"pool": "cpu"},
			Healthy:    true,
			ActiveJobs: 0,
			MaxJobs:    8,
		},
	}

	got, err := nodepool.SelectNode(nodes, nodepool.Selector{
		RequiredLabels:   map[string]string{"pool": "gpu"},
		PreferredRegions: []string{"eu-west-1"},
		AllowFallback:    false,
	})
	if err != nil {
		t.Fatalf("SelectNode(eu gpu) err = %v", err)
	}
	if got.ID != "node-eu-1" {
		t.Fatalf("SelectNode(eu gpu) = %s, want node-eu-1", got.ID)
	}

	if _, err := nodepool.SelectNode(nodes, nodepool.Selector{
		RequiredLabels:   map[string]string{"pool": "gpu"},
		PreferredRegions: []string{"ap-south-1"},
		AllowFallback:    false,
	}); !errors.Is(err, nodepool.ErrNoEligibleNode) {
		t.Fatalf("SelectNode(no fallback) err = %v, want ErrNoEligibleNode", err)
	}

	fallback, err := nodepool.SelectNode(nodes, nodepool.Selector{
		RequiredLabels:   map[string]string{"pool": "gpu"},
		PreferredRegions: []string{"ap-south-1"},
		AllowFallback:    true,
	})
	if err != nil {
		t.Fatalf("SelectNode(fallback) err = %v", err)
	}
	if fallback.ID != "node-us-1" {
		t.Fatalf("SelectNode(fallback) = %s, want least-loaded node-us-1", fallback.ID)
	}
}
