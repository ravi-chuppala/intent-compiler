package phase

import (
	"fmt"

	"github.com/ravi/intent-compiler/pkg/model"
)

// Manager tracks the current migration phase and gates feature access.
type Manager struct {
	current model.Phase
}

func NewManager(current model.Phase) *Manager {
	return &Manager{current: current}
}

// Current returns the active migration phase.
func (m *Manager) Current() model.Phase {
	return m.current
}

// Promote advances to the next phase.
func (m *Manager) Promote() error {
	next := m.current + 1
	if next > model.Phase4 {
		return fmt.Errorf("already at maximum phase (Phase %d)", model.Phase4)
	}
	m.current = next
	return nil
}

// PromoteTo sets a specific phase.
func (m *Manager) PromoteTo(target model.Phase) error {
	if target < model.Phase1 || target > model.Phase4 {
		return fmt.Errorf("invalid phase: %d (must be 1-4)", target)
	}
	if target < m.current {
		return fmt.Errorf("cannot demote from Phase %d to Phase %d", m.current, target)
	}
	m.current = target
	return nil
}

// IsAllowed checks if a feature's phase is at or below the current phase.
func (m *Manager) IsAllowed(featurePhase model.Phase) bool {
	return featurePhase <= m.current
}

// Status returns a summary of all phases and their status.
func (m *Manager) Status() []PhaseStatus {
	var out []PhaseStatus
	for _, p := range model.AllPhases {
		info := model.GetPhaseInfo(p)
		status := "locked"
		if p < m.current {
			status = "completed"
		} else if p == m.current {
			status = "active"
		}
		out = append(out, PhaseStatus{
			Phase:       p,
			Name:        info.Name,
			Risk:        info.Risk,
			Status:      status,
			Description: info.Description,
			FeatureCount: len(info.Features),
		})
	}
	return out
}

// PhaseStatus represents the current state of a single phase.
type PhaseStatus struct {
	Phase        model.Phase
	Name         string
	Risk         string
	Status       string // locked, active, completed
	Description  string
	FeatureCount int
}

// FormatStatus returns a human-readable phase status table.
func FormatStatus(phases []PhaseStatus) string {
	s := "Migration Phase Status\n"
	s += "======================\n\n"
	for _, p := range phases {
		marker := "  "
		switch p.Status {
		case "active":
			marker = "> "
		case "completed":
			marker = "* "
		}
		s += fmt.Sprintf("%sPhase %d: %s [%s] (%s risk, %d features)\n",
			marker, p.Phase, p.Name, p.Status, p.Risk, p.FeatureCount)
		s += fmt.Sprintf("    %s\n\n", p.Description)
	}
	return s
}
