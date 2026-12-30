// Package assets has an asset registry.
package assets

import (
	"errors"
	"fmt"
	"iter"
	"slices"
	"sync"

	"github.com/StoneTrench/CovarexEngine/engine/resources"
)

var (
	ErrRegistryEntryExists   = errors.New("entry already exists")
	ErrRegistryEntryNotFound = errors.New("entry was not found")
	ErrRegistryIndexInvalid  = errors.New("index was outside the bounds of the slice")
)

func newIdentifier(moduleId, name string) (string, error) {
	return fmt.Sprintf("%s:%s", moduleId, name), errors.Join(
		resources.CheckName(moduleId),
		resources.CheckName(name),
	)
}

type Registry[T any] struct {
	mu sync.RWMutex

	name    string
	version int

	entries []T
	mapping map[string]int
}

func NewRegistry[T any](name string) *Registry[T] {
	return &Registry[T]{
		name:    name,
		version: 0,
		entries: nil,
		mapping: make(map[string]int),
	}
}

func (r *Registry[T]) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.entries = nil
	r.mapping = make(map[string]int)
	r.version++
}
func (r *Registry[T]) GetVersion() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.version
}

func (r *Registry[T]) errorf(format string, args ...any) error {
	return fmt.Errorf("registry %q: %w", r.name, fmt.Errorf(format, args...))
}

func (r *Registry[T]) implRegister(ident string, entry T) (int, error) {
	if _, exists := r.mapping[ident]; exists {
		return 0, r.errorf("%w: %v", ErrRegistryEntryExists, ident)
	}

	index := len(r.entries)
	r.entries = append(r.entries, entry)
	r.mapping[ident] = index
	return index, nil
}
func (r *Registry[T]) implGetByIdent(ident string) (int, error) {
	index, exists := r.mapping[ident]
	if !exists {
		return -1, r.errorf("%w: %v", ErrRegistryEntryNotFound, ident)
	}

	return r.implGetByIndex(index)
}
func (r *Registry[T]) implGetByIndex(index int) (int, error) {
	if index < 0 || index >= len(r.entries) {
		return -1, r.errorf("%w: %v", ErrRegistryIndexInvalid, index)
	}

	return index, nil
}

func (r *Registry[T]) Register(moduleId, name string, entry T) (string, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ident, err := newIdentifier(moduleId, name)
	if err != nil {
		return ident, -1, r.errorf("invalid identifier: %w", err)
	}
	index, err := r.implRegister(ident, entry)
	if err != nil {
		return ident, -1, err
	}
	return ident, index, nil
}
func (r *Registry[T]) GetByIdent(ident string) (*T, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	index, err := r.implGetByIdent(ident)
	if err != nil {
		return nil, err
	}
	return &r.entries[index], nil
}
func (r *Registry[T]) GetByIndex(index int) (*T, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	index, err := r.implGetByIndex(index)
	if err != nil {
		return nil, err
	}
	return &r.entries[index], nil
}

func (r *Registry[T]) Pairs() iter.Seq2[int, T] {
	r.mu.RLock()
	entries := slices.Clone(r.entries)
	r.mu.RUnlock()

	return func(yield func(int, T) bool) {
		for i, e := range entries {
			if !yield(i, e) {
				return
			}
		}
	}
}
func (r *Registry[T]) All() iter.Seq[T] {
	r.mu.RLock()
	entries := slices.Clone(r.entries)
	r.mu.RUnlock()

	return func(yield func(T) bool) {
		for _, e := range entries {
			if !yield(e) {
				return
			}
		}
	}
}
