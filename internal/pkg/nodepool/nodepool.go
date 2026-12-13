package nodepool

import (
	"errors"
	"slices"
	"strings"
)

// ErrNoEligibleNode indicates no runtime node satisfies the selector and capacity constraints.
var ErrNoEligibleNode = errors.New("no eligible runtime node available")

// Node represents a registered Docker-capable runtime node.
type Node struct {
	ID         string
	Region     string
	Labels     map[string]string
	Healthy    bool
	Draining   bool
	ActiveJobs int
	MaxJobs    int
}

// Selector defines pool affinity and failover preferences for scheduling.
type Selector struct {
	RequiredLabels   map[string]string
	PreferredRegions []string
	AllowFallback    bool
}

// SelectNode chooses the best eligible runtime node matching selector,
// preferring nodes in PreferredRegions and with the lowest load ratio.
func SelectNode(nodes []Node, selector Selector) (Node, error) {
	candidates := filterEligible(nodes, selector.RequiredLabels)
	if len(candidates) == 0 {
		return Node{}, ErrNoEligibleNode
	}

	if len(selector.PreferredRegions) > 0 {
		preferred := filterByRegions(candidates, selector.PreferredRegions)
		if len(preferred) > 0 {
			return pickLeastLoaded(preferred), nil
		}
		if !selector.AllowFallback {
			return Node{}, ErrNoEligibleNode
		}
	}

	return pickLeastLoaded(candidates), nil
}

func filterEligible(nodes []Node, required map[string]string) []Node {
	eligible := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if !n.Healthy || n.Draining || n.MaxJobs <= 0 || n.ActiveJobs >= n.MaxJobs {
			continue
		}
		if !matchesLabels(n.Labels, required) {
			continue
		}
		eligible = append(eligible, n)
	}
	return eligible
}

func matchesLabels(nodeLabels, required map[string]string) bool {
	for k, v := range required {
		if nodeLabels[k] != v {
			return false
		}
	}
	return true
}

func filterByRegions(nodes []Node, regions []string) []Node {
	filtered := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if slices.Contains(regions, n.Region) {
			filtered = append(filtered, n)
		}
	}
	return filtered
}

func pickLeastLoaded(nodes []Node) Node {
	best := nodes[0]
	for _, n := range nodes[1:] {
		if compareNodeLoad(n, best) < 0 {
			best = n
		}
	}
	return best
}

func compareNodeLoad(a, b Node) int {
	// Cross-multiply ActiveJobs/MaxJobs to avoid floating-point drift.
	lhs := a.ActiveJobs * b.MaxJobs
	rhs := b.ActiveJobs * a.MaxJobs
	if lhs < rhs {
		return -1
	}
	if lhs > rhs {
		return 1
	}
	return strings.Compare(a.ID, b.ID)
}
