package plugins

import (
	"fmt"
	"sync"

	"poc-hire/pkg/domain"
)

// Registry manages available crawler plugins.
type Registry struct {
	mu      sync.RWMutex
	plugins map[string]domain.CrawlerPlugin
}

var (
	defaultRegistry *Registry
	once            sync.Once
)

// DefaultRegistry returns the singleton plugin registry.
func DefaultRegistry() *Registry {
	once.Do(func() {
		defaultRegistry = &Registry{
			plugins: make(map[string]domain.CrawlerPlugin),
		}
	})
	return defaultRegistry
}

// Register registers a plugin with the default singleton registry.
func Register(plugin domain.CrawlerPlugin) {
	DefaultRegistry().Register(plugin)
}

// Register adds a plugin to the registry.
func (r *Registry) Register(plugin domain.CrawlerPlugin) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.plugins == nil {
		r.plugins = make(map[string]domain.CrawlerPlugin)
	}
	r.plugins[plugin.Name()] = plugin
}

// Get returns a plugin by its name.
func (r *Registry) Get(name string) (domain.CrawlerPlugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, exists := r.plugins[name]
	if !exists {
		return nil, fmt.Errorf("crawler plugin not found: %s", name)
	}
	return p, nil
}

// FindForTarget returns the appropriate plugin for a given target.
func (r *Registry) FindForTarget(target domain.PortalTarget) (domain.CrawlerPlugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// First try direct lookup by portal type
	if p, exists := r.plugins[target.PortalType]; exists && p.Supports(target) {
		return p, nil
	}

	// Fallback to checking all plugins
	for _, p := range r.plugins {
		if p.Supports(target) {
			return p, nil
		}
	}

	return nil, fmt.Errorf("no crawler plugin available for target: company=%s type=%s base_url=%s",
		target.Company, target.PortalType, target.BaseURL)
}

// List returns names of all registered plugins.
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]string, 0, len(r.plugins))
	for name := range r.plugins {
		list = append(list, name)
	}
	return list
}
