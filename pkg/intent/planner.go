package intent

import (
	"fmt"
	"sort"

	"github.com/ravi/intent-compiler/pkg/model"
)

// Plan represents an ordered set of operations to execute on a DPU.
type Plan struct {
	IntentName string
	DeviceID   string
	Vendor     model.Vendor
	Operations []Operation
	Warnings   []string
}

// Planner validates operations against phase constraints and vendor capabilities,
// then orders them into an executable plan.
type Planner struct {
	catalog      *model.FeatureCatalog
	currentPhase model.Phase
}

func NewPlanner(catalog *model.FeatureCatalog, currentPhase model.Phase) *Planner {
	return &Planner{
		catalog:      catalog,
		currentPhase: currentPhase,
	}
}

// BuildPlan takes a set of operations and produces a validated, ordered plan.
func (p *Planner) BuildPlan(intentName string, ops []Operation, vendorCaps []model.FeatureID) (*Plan, error) {
	if len(ops) == 0 {
		return nil, fmt.Errorf("no operations to plan")
	}

	plan := &Plan{
		IntentName: intentName,
		DeviceID:   ops[0].DeviceID,
		Vendor:     ops[0].Vendor,
	}

	capSet := make(map[model.FeatureID]bool)
	for _, c := range vendorCaps {
		capSet[c] = true
	}

	var validOps []Operation
	for _, op := range ops {
		// Phase gate: reject operations above current phase
		if op.Phase > p.currentPhase {
			plan.Warnings = append(plan.Warnings,
				fmt.Sprintf("BLOCKED: feature %q requires Phase %d but current phase is %d",
					op.Feature, op.Phase, p.currentPhase))
			continue
		}

		// Capability check: ensure vendor supports this feature
		if !capSet[op.Feature] {
			plan.Warnings = append(plan.Warnings,
				fmt.Sprintf("UNSUPPORTED: feature %q is not supported by vendor %q",
					op.Feature, op.Vendor))
			continue
		}

		validOps = append(validOps, op)
	}

	if len(validOps) == 0 && len(plan.Warnings) > 0 {
		return plan, fmt.Errorf("all operations blocked or unsupported")
	}

	// Sort operations by phase (lower phases first), then by category priority
	sort.Slice(validOps, func(i, j int) bool {
		if validOps[i].Phase != validOps[j].Phase {
			return validOps[i].Phase < validOps[j].Phase
		}
		return categoryPriority(validOps[i].Category) < categoryPriority(validOps[j].Category)
	})

	plan.Operations = validOps
	return plan, nil
}

// categoryPriority defines the execution order within a phase.
// Telemetry and security go first (observability), then networking, then storage.
func categoryPriority(cat model.Category) int {
	switch cat {
	case model.CategoryTelemetry:
		return 1
	case model.CategorySecurity:
		return 2
	case model.CategoryNetworking:
		return 3
	case model.CategoryVirtualization:
		return 4
	case model.CategoryStorage:
		return 5
	default:
		return 99
	}
}

// PlanSummary returns a human-readable summary of the plan.
func PlanSummary(plan *Plan) string {
	s := fmt.Sprintf("Plan: %s\n", plan.IntentName)
	s += fmt.Sprintf("Device: %s (vendor: %s)\n", plan.DeviceID, plan.Vendor.DisplayName())
	s += fmt.Sprintf("Operations: %d\n", len(plan.Operations))
	s += "---\n"

	for i, op := range plan.Operations {
		s += fmt.Sprintf("  [%d] Phase %d | %s | %s | %s\n",
			i+1, op.Phase, op.Category, op.Feature, op.Action)
	}

	if len(plan.Warnings) > 0 {
		s += "---\nWarnings:\n"
		for _, w := range plan.Warnings {
			s += fmt.Sprintf("  ! %s\n", w)
		}
	}

	return s
}
