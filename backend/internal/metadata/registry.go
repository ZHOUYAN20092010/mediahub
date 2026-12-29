// Package metadata keeps a registry of metadata providers so new scrapers can
// be plugged in without changing the hub or API layers.
package metadata

import (
	"sync"

	"mediahub/internal/domain"
)

type Registry struct {
	mu        sync.RWMutex
	providers []domain.MetadataProvider
}

func NewRegistry() *Registry {
	return &Registry{}
}

func (r *Registry) Register(p domain.MetadataProvider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers = append(r.providers, p)
}

func (r *Registry) List() []domain.MetadataProvider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.MetadataProvider, len(r.providers))
	copy(out, r.providers)
	return out
}

// Enrich runs every provider that declares support for the asset kind.
func (r *Registry) Enrich(asset *domain.Asset) []string {
	var used []string
	for _, p := range r.List() {
		for _, k := range p.Kinds() {
			if k == asset.Kind || k == "*" {
				if err := p.Enrich(asset); err == nil {
					used = append(used, p.Name())
				}
				break
			}
		}
	}
	return used
}
