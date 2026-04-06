package bridge

import (
	"fmt"
	"sync"

	"github.com/ravi/intent-compiler/pkg/model"
)

// Registry holds registered vendor bridges keyed by vendor.
type Registry struct {
	mu      sync.RWMutex
	bridges map[model.Vendor]Bridge
}

// NewRegistry creates an empty bridge registry.
func NewRegistry() *Registry {
	return &Registry{
		bridges: make(map[model.Vendor]Bridge),
	}
}

// Register adds a bridge for a vendor. Returns error if already registered.
func (r *Registry) Register(b Bridge) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	v := b.Vendor()
	if _, exists := r.bridges[v]; exists {
		return fmt.Errorf("bridge already registered for vendor %q", v)
	}
	r.bridges[v] = b
	return nil
}

// Get returns the bridge for a vendor.
func (r *Registry) Get(v model.Vendor) (Bridge, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	b, ok := r.bridges[v]
	if !ok {
		return nil, fmt.Errorf("no bridge registered for vendor %q", v)
	}
	return b, nil
}

// All returns all registered bridges.
func (r *Registry) All() []Bridge {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]Bridge, 0, len(r.bridges))
	for _, b := range r.bridges {
		out = append(out, b)
	}
	return out
}

// Vendors returns all registered vendor names.
func (r *Registry) Vendors() []model.Vendor {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]model.Vendor, 0, len(r.bridges))
	for v := range r.bridges {
		out = append(out, v)
	}
	return out
}
