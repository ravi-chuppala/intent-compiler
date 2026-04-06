package compiler

import (
	"fmt"
	"strings"

	"github.com/smartnic-orchestrator/dpu-intent-compiler/pkg/ir"
)

// Optimizer runs validation and optimization passes on IR graphs.
type Optimizer struct{}

type OptResult struct {
	Passed   bool
	Errors   []string
	Warnings []string
	Merged   int // number of nodes merged
	Removed  int // number of dead nodes removed
}

func (o *Optimizer) Run(g *ir.Graph) OptResult {
	r := OptResult{Passed: true}

	// Pass 1: Resource budget validation
	o.checkBudget(g, &r)

	// Pass 2: Vendor capability gate
	o.checkCapability(g, &r)

	// Pass 3: Dependency validation
	o.checkDependencies(g, &r)

	return r
}

func (o *Optimizer) checkBudget(g *ir.Graph, r *OptResult) {
	if g.Budget == nil {
		r.Warnings = append(r.Warnings, "no resource budget set; skipping budget check")
		return
	}

	var total ir.ResourceCost
	for _, n := range g.Nodes {
		total.FlowEntries += n.Cost.FlowEntries
		total.TCamEntries += n.Cost.TCamEntries
		total.CTEntries += n.Cost.CTEntries
		total.VNICount += n.Cost.VNICount
		total.VRFCount += n.Cost.VRFCount
		total.VFCount += n.Cost.VFCount
		total.ACLRules += n.Cost.ACLRules
		total.CryptoSAs += n.Cost.CryptoSAs
	}

	check := func(name string, used, max uint32) {
		if max > 0 && used > max {
			r.Passed = false
			r.Errors = append(r.Errors, fmt.Sprintf(
				"RESOURCE_EXCEEDED: %s uses %d, budget is %d on %s (%s)",
				name, used, max, g.TargetNode, g.TargetVendor))
		} else if max > 0 && float64(used)/float64(max) > 0.8 {
			r.Warnings = append(r.Warnings, fmt.Sprintf(
				"RESOURCE_WARNING: %s at %.0f%% (%d/%d) on %s",
				name, float64(used)/float64(max)*100, used, max, g.TargetNode))
		}
	}

	check("flow_entries", total.FlowEntries, g.Budget.MaxFlowEntries)
	check("tcam_entries", total.TCamEntries, g.Budget.MaxTCam)
	check("ct_entries", total.CTEntries, g.Budget.MaxCT)
	check("vni_count", total.VNICount, g.Budget.MaxVNIs)
	check("vrf_count", total.VRFCount, g.Budget.MaxVRFs)
	check("vf_count", total.VFCount, g.Budget.MaxVFs)
	check("acl_rules", total.ACLRules, g.Budget.MaxACLRules)
	check("crypto_sas", total.CryptoSAs, g.Budget.MaxCryptoSAs)
}

func (o *Optimizer) checkCapability(g *ir.Graph, r *OptResult) {
	for _, n := range g.Nodes {
		supported := true
		reason := ""

		switch g.TargetVendor {
		case ir.VendorBroadcom:
			switch n.Type {
			case ir.NodeTunnel, ir.NodeVRF, ir.NodeConnTrack, ir.NodeNAT, ir.NodeEVPN, ir.NodeBGPPeer:
				supported = false
				reason = "not supported on Broadcom Stingray"
			}
		case ir.VendorIntel:
			if n.Type == ir.NodeEVPN {
				// Intel supports EVPN via FRR but it's partial
				r.Warnings = append(r.Warnings, fmt.Sprintf(
					"node %s: EVPN support is partial on Intel IPU (FRR-only, no HW VTEP equivalent to HBN)",
					n.NodeID))
			}
		}

		if !supported {
			if n.Fallback == ir.FallbackSoftware {
				r.Warnings = append(r.Warnings, fmt.Sprintf(
					"node %s (%s): %s — using software fallback", n.NodeID, n.Type, reason))
			} else if n.Fallback == ir.FallbackSkip {
				r.Warnings = append(r.Warnings, fmt.Sprintf(
					"node %s (%s): %s — skipping", n.NodeID, n.Type, reason))
			} else {
				r.Passed = false
				r.Errors = append(r.Errors, fmt.Sprintf(
					"UNSUPPORTED: node %s (%s): %s (fallback=hardware_only)",
					n.NodeID, n.Type, reason))
			}
		}
	}
}

func (o *Optimizer) checkDependencies(g *ir.Graph, r *OptResult) {
	nodeSet := map[string]bool{}
	for _, n := range g.Nodes {
		nodeSet[n.NodeID] = true
	}
	for _, n := range g.Nodes {
		for _, dep := range n.Dependencies {
			if !nodeSet[dep] {
				r.Passed = false
				r.Errors = append(r.Errors, fmt.Sprintf(
					"BROKEN_DEP: node %s depends on %s which does not exist", n.NodeID, dep))
			}
		}
	}
}

// TopologicalSort orders nodes so dependencies come before dependents.
func TopologicalSort(nodes []*ir.Node) ([]*ir.Node, error) {
	nodeMap := map[string]*ir.Node{}
	for _, n := range nodes {
		nodeMap[n.NodeID] = n
	}

	visited := map[string]bool{}
	inStack := map[string]bool{}
	var result []*ir.Node

	var visit func(id string) error
	visit = func(id string) error {
		if inStack[id] {
			return fmt.Errorf("cycle detected at node %s", id)
		}
		if visited[id] {
			return nil
		}
		inStack[id] = true
		n := nodeMap[id]
		if n == nil {
			return fmt.Errorf("node %s not found", id)
		}
		for _, dep := range n.Dependencies {
			if err := visit(dep); err != nil {
				return err
			}
		}
		inStack[id] = false
		visited[id] = true
		result = append(result, n)
		return nil
	}

	for _, n := range nodes {
		if err := visit(n.NodeID); err != nil {
			return nil, err
		}
	}

	return result, nil
}

// PrintGraph prints a human-readable representation of the IR graph.
func PrintGraph(g *ir.Graph) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("═══ IR Graph: %s ═══\n", g.GraphID))
	sb.WriteString(fmt.Sprintf("  Intent:  %s (%s)\n", g.IntentID, g.IntentType))
	sb.WriteString(fmt.Sprintf("  Target:  %s [%s]\n", g.TargetNode, g.TargetVendor))
	sb.WriteString(fmt.Sprintf("  Nodes:   %d\n\n", len(g.Nodes)))

	sorted, err := TopologicalSort(g.Nodes)
	if err != nil {
		sb.WriteString(fmt.Sprintf("  ERROR sorting: %v\n", err))
		sorted = g.Nodes
	}

	for i, n := range sorted {
		sb.WriteString(fmt.Sprintf("  %2d. [%-12s] %s\n", i+1, n.Type, n.NodeID))
		if len(n.Dependencies) > 0 {
			sb.WriteString(fmt.Sprintf("      deps: %s\n", strings.Join(n.Dependencies, ", ")))
		}
		if n.Cost.FlowEntries > 0 || n.Cost.VNICount > 0 || n.Cost.VRFCount > 0 {
			sb.WriteString(fmt.Sprintf("      cost: flows=%d tcam=%d vni=%d vrf=%d vf=%d acl=%d\n",
				n.Cost.FlowEntries, n.Cost.TCamEntries, n.Cost.VNICount,
				n.Cost.VRFCount, n.Cost.VFCount, n.Cost.ACLRules))
		}
	}
	return sb.String()
}
