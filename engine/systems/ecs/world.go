package ecs

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

var (
	ErrTooManyComponents = fmt.Errorf("only up to %d component types are allowed to be declared at one time", MAX_COMPONENT_TYPES)
	ErrInvalidComponent  = errors.New("invalid component store id")
	ErrOutdatedEntity    = errors.New("outdated entity id, entity was already removed")
	ErrInvalidStride     = errors.New("invalid value for component store stride, must be greater than zero")
)

const MAX_COMPONENT_TYPES = 64

type Entity struct {
	id  csize_t
	gen uint16
}

type World struct {
	mu sync.RWMutex

	dead       []csize_t
	entityMask []uint64
	gens       []uint16
	stores     []store
}

// Declare a component type -> automatically creates a store for it
// Add Get Remove Has functions take in an entity and a component id

func NewWorld() *World {
	return &World{}
}

func impl_Validate(w *World, e Entity, component csize_t) error {
	if csize_t(len(w.stores)) <= component {
		return ErrInvalidComponent
	}
	if csize_t(len(w.gens)) <= e.id {
		return ErrInvalidEntityId
	}
	if w.gens[e.id] != e.gen {
		return ErrOutdatedEntity
	}
	if component >= MAX_COMPONENT_TYPES {
		return ErrInvalidComponent
	}
	return nil
}

func impl_SetComponent[T any](w *World, e Entity, component csize_t, value *T) error {
	err := w.stores[component].SetComponent(e, toBytes(value))
	if err != nil {
		return err
	}
	w.entityMask[e.id] |= 1 << component
	return nil
}
func impl_RemoveComponent(w *World, e Entity, component csize_t) error {
	if !impl_HasComponent(w, e, component) {
		return ErrNoComponent
	}
	err := w.stores[component].RemoveComponent(e)
	if err != nil {
		return err
	}
	w.entityMask[e.id] &= ^(1 << component)
	return nil
}
func impl_GetComponent[T any](w *World, e Entity, component csize_t) (T, error) {
	var NA T
	if !impl_HasComponent(w, e, component) {
		return NA, ErrNoComponent
	}
	b, err := w.stores[component].impl_GetComponentUnsafe(e)
	if err != nil {
		return NA, err
	}
	return fromBytes[T](b)
}
func impl_HasComponent(w *World, e Entity, component csize_t) bool {
	return ((w.entityMask[e.id]) & (1 << component)) > 0
}

func SetComponent[T any](w *World, e Entity, component csize_t, value T) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := impl_Validate(w, e, component); err != nil {
		return err
	}

	return impl_SetComponent(w, e, component, &value)
}
func RemoveComponent(w *World, e Entity, component csize_t) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := impl_Validate(w, e, component); err != nil {
		return err
	}

	return impl_RemoveComponent(w, e, component)
}
func GetComponent[T any](w *World, e Entity, component csize_t) (T, error) {
	var NA T
	w.mu.RLock()
	defer w.mu.RUnlock()

	if err := impl_Validate(w, e, component); err != nil {
		return NA, err
	}

	return impl_GetComponent[T](w, e, component)
}
func HasComponent(w *World, e Entity, component csize_t) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if err := impl_Validate(w, e, component); err != nil {
		return false
	}
	return impl_HasComponent(w, e, component)
}

func NewComponent[T any](w *World) (csize_t, error) {
	var NA T
	stride := int(unsafe.Sizeof(NA))
	return NewOpaqueComponent(w, stride)
}
func NewOpaqueComponent(w *World, stride int) (csize_t, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if stride <= 0 {
		return 0, ErrInvalidStride
	}

	id := csize_t(len(w.stores))
	if id >= MAX_COMPONENT_TYPES {
		return 0, ErrTooManyComponents
	}
	w.stores = append(w.stores, store{
		Stride:            csize_t(stride),
		EntityToComponent: make([]csize_t, len(w.gens)),
	})

	return id, nil
}

// CreateEntity creates a new entity, either from the open set or by making a new id, and returns the reference to it.
func CreateEntity(w *World) Entity {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.dead) == 0 {
		e := Entity{
			id:  csize_t(len(w.gens)),
			gen: 0,
		}
		w.gens = append(w.gens, 0)
		w.entityMask = append(w.entityMask, 0)
		for i := range w.stores {
			w.stores[i].Resize(e)
		}
		return e
	}

	last_index := len(w.dead) - 1
	id := w.dead[last_index]
	w.dead = w.dead[:last_index]

	g := w.gens[id]
	return Entity{
		id:  id,
		gen: g,
	}
}

// DestroyEntity destroys the entity, increments the global generation counter for it, and adds the id to the open set to be recycled.
func DestroyEntity(w *World, e Entity) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if csize_t(len(w.gens)) <= e.id {
		return ErrInvalidEntityId
	}
	if w.gens[e.id] != e.gen {
		return ErrOutdatedEntity
	}
	for i := range w.stores {
		c := csize_t(i)
		if impl_HasComponent(w, e, c) {
			err := impl_RemoveComponent(w, e, c)
			if err != nil {
				return err
			}
		}
	}
	w.gens[e.id] += 1
	w.entityMask[e.id] = 0
	w.dead = append(w.dead, e.id)
	return nil
}

// IsFresh returns true if this entity still exists, and wasn't deleted.
func IsFresh(w *World, e Entity) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if csize_t(len(w.gens)) <= e.id {
		return false
	}
	return w.gens[e.id] == e.gen
}
