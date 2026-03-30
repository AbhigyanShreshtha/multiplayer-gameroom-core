package game

import (
	"fmt"
	"strings"
	"sync"
)

type Registry struct {
	mu      sync.RWMutex
	engines map[string]Engine
}

func NewRegistry() *Registry {
	return &Registry{
		engines: make(map[string]Engine),
	}
}

func (r *Registry) Register(engine Engine) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.engines[strings.ToLower(engine.Name())] = engine
}

func (r *Registry) Get(name string) (Engine, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		key = "noop"
	}

	engine, ok := r.engines[key]
	if !ok {
		return nil, fmt.Errorf("unknown engine %q", name)
	}

	return engine, nil
}
