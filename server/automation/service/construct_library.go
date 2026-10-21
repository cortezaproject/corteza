package service

import (
	"slices"
	"strings"
	"sync"

	"github.com/crusttech/human/server/automation/types"
)

type (
	constructRegistry struct {
		mux       *sync.RWMutex
		triggers  []types.ConstructTrigger
		functions []types.ConstructFunction
	}
)

var (
	defaultConstructRegistry = initConstructRegistry()
)

func ConstructLibrary() *constructRegistry {
	return defaultConstructRegistry
}

func initConstructRegistry() *constructRegistry {
	return &constructRegistry{
		mux:       &sync.RWMutex{},
		functions: make([]types.ConstructFunction, 0, 2),
		triggers:  make([]types.ConstructTrigger, 0, 2),
	}
}

func (r *constructRegistry) AddFunctions(ff ...types.ConstructFunction) {
	r.mux.Lock()
	defer r.mux.Unlock()

	for _, fn := range ff {
		replaced := false
		for i, existing := range r.functions {
			if existing.Ref == fn.Ref {
				r.functions[i] = fn
				replaced = true
				break
			}
		}
		if !replaced {
			r.functions = append(r.functions, fn)
		}
	}
}

// RemoveFunctions drops every function whose Ref has the given prefix. Used to
// clear a connection's stale functions before re-registering, since AddFunctions
// only replaces matching refs and never removes renamed or deleted ones.
func (r *constructRegistry) RemoveFunctions(refPrefix string) {
	r.mux.Lock()
	defer r.mux.Unlock()

	kept := make([]types.ConstructFunction, 0, len(r.functions))
	for _, fn := range r.functions {
		if !strings.HasPrefix(fn.Ref, refPrefix) {
			kept = append(kept, fn)
		}
	}
	r.functions = kept
}

// RemoveTriggers drops every trigger with the given resource type. Used to clear
// a connection's stale triggers before re-registering, since AddTriggers only
// replaces matching resource+event and never removes deleted ones.
func (r *constructRegistry) RemoveTriggers(resourceType string) {
	r.mux.Lock()
	defer r.mux.Unlock()

	kept := make([]types.ConstructTrigger, 0, len(r.triggers))
	for _, t := range r.triggers {
		if t.ResourceType != resourceType {
			kept = append(kept, t)
		}
	}
	r.triggers = kept
}

func (r *constructRegistry) AddTriggers(tt ...types.ConstructTrigger) {
	r.mux.Lock()
	defer r.mux.Unlock()

	for _, t := range tt {
		replaced := false
		for i, existing := range r.triggers {
			if existing.ResourceType == t.ResourceType && existing.EventType == t.EventType {
				r.triggers[i] = t
				replaced = true
				break
			}
		}
		if !replaced {
			r.triggers = append(r.triggers, t)
		}
	}
}

func (r *constructRegistry) Function(ref string) (out types.ConstructFunction, ok bool) {
	r.mux.RLock()
	defer r.mux.RUnlock()

	for _, fn := range r.functions {
		if fn.Ref == ref {
			return fn, true
		}
	}

	ok = false
	return
}

// Functions returns a copy; the registry changes while a connection reconnects
func (r *constructRegistry) Functions() []types.ConstructFunction {
	r.mux.RLock()
	defer r.mux.RUnlock()

	return slices.Clone(r.functions)
}

// Triggers returns a copy; the registry changes while a connection reconnects
func (r *constructRegistry) Triggers() []types.ConstructTrigger {
	r.mux.RLock()
	defer r.mux.RUnlock()

	return slices.Clone(r.triggers)
}
