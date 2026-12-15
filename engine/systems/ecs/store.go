package ecs

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

type csize_t uint32

var (
	ErrInvalidSize      = errors.New("invalid component size")
	ErrInvalidEntityId  = errors.New("invalid entity id")
	ErrCapacityExceeded = errors.New("component set capacity exceeded")
	ErrInvalidState     = errors.New("invalid state")
	ErrNoComponent      = errors.New("entity does not have this component")
)

const (
	__ERR_INVALID_SIZE  = "%w: expected %d got %d bytes"
	__ERR_INVALID_EID   = "%w (probably forgot to resize): index outside the bounds of the array (%d)[%d]"
	__ERR_INVALID_STATE = "%w: there are no components, and yet this entity %d claims to have a component from this set with component id %d"
)

// store is a byte array, that stores the components as raw bytes, to allow for new component types at runtime.
type store struct {
	mu sync.RWMutex

	// Stride is the size of a single component
	Stride csize_t

	// 0 is a sentinel value, meaning there is no component attached
	EntityToComponent []csize_t
	// there is no sentinel value
	ComponentToEntity []csize_t

	// Components is the raw byte array representing the components
	Components []byte
}

// Resize resizes the set when a new entity is added.
func (s *store) Resize(e Entity) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := e.id + 1
	if n > csize_t(len(s.EntityToComponent)) {
		s.EntityToComponent = append(s.EntityToComponent, make([]csize_t, n)...)
	}
}

func (s *store) impl_GetComponentUnsafe(e Entity) ([]byte, error) {
	if e.id >= csize_t(len(s.EntityToComponent)) {
		return nil, fmt.Errorf(__ERR_INVALID_EID, ErrInvalidEntityId, len(s.EntityToComponent), e.id)
	}
	cid := s.EntityToComponent[e.id]
	if cid == 0 {
		return nil, nil
	}

	index := cid - 1
	cptr := index * s.Stride
	return s.Components[cptr:(cptr + s.Stride)], nil
}

// SetComponent adds a new component to an entity, or overwrites an existing one on the entity.
func (s *store) SetComponent(e Entity, src []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if csize_t(len(src)) != s.Stride {
		return fmt.Errorf(__ERR_INVALID_SIZE, ErrInvalidSize, s.Stride, len(src))
	}
	if e.id >= csize_t(len(s.EntityToComponent)) {
		return fmt.Errorf(__ERR_INVALID_EID, ErrInvalidEntityId, len(s.EntityToComponent), e.id)
	}

	component_id := s.EntityToComponent[e.id]
	if component_id == 0 {
		count := csize_t(len(s.Components)) / s.Stride
		if count >= (^csize_t(0)) {
			return ErrCapacityExceeded
		}

		s.Components = append(s.Components, src...)
		s.ComponentToEntity = append(s.ComponentToEntity, e.id)

		s.EntityToComponent[e.id] = count + 1
	} else {
		// keeps the same component id
		// same mapping too
		// just replaces it with the new value

		index := component_id - 1
		component_ptr := index * s.Stride
		copy(s.Components[component_ptr:(component_ptr+s.Stride)], src)
	}
	return nil
}

// CopyComponent copies the raw bytes of a component to the destination buffer.
func (s *store) CopyComponent(e Entity, dst []byte) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if csize_t(len(dst)) != s.Stride {
		return false, fmt.Errorf(__ERR_INVALID_SIZE, ErrInvalidSize, s.Stride, len(dst))
	}

	component, err := s.impl_GetComponentUnsafe(e)
	if err != nil {
		return false, err
	}
	copy(dst, component)
	return true, nil
}

// CopyComponentInternal copies the raw bytes of a component from one entity to the other inside the store.
func (s *store) CopyComponentInternal(dst Entity, src Entity) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	c_dst, err := s.impl_GetComponentUnsafe(dst)
	if err != nil {
		return false, err
	}
	c_src, err := s.impl_GetComponentUnsafe(src)
	if err != nil {
		return false, err
	}

	copy(c_dst, c_src)
	return true, nil
}

// RemoveComponent removes a component from the entity.
func (s *store) RemoveComponent(e Entity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e.id >= csize_t(len(s.EntityToComponent)) {
		return fmt.Errorf(__ERR_INVALID_EID, ErrInvalidEntityId, len(s.EntityToComponent), e.id)
	}

	cid_remove := s.EntityToComponent[e.id]           // get the component id
	cid_last := csize_t(len(s.Components)) / s.Stride // get the last component's id

	if cid_remove == 0 {
		return ErrNoComponent
	}
	if cid_last == 0 {
		return fmt.Errorf(__ERR_INVALID_STATE, ErrInvalidState, e.id, cid_remove)
		// return // there are no components, therefore entity shouldn't have had a component to begin with, which technically makes this an invalid state
	}

	c_index_remove := cid_remove - 1
	c_index_last := cid_last - 1

	cptr_remove := c_index_remove * s.Stride
	cptr_last := c_index_last * s.Stride

	s.EntityToComponent[e.id] = 0 // set the component id to the sentinel value

	// move the last component to the target component
	if cid_last != cid_remove {
		copy(s.Components[cptr_remove:(cptr_remove+s.Stride)], s.Components[cptr_last:(cptr_last+s.Stride)])
		c := s.ComponentToEntity[c_index_last]
		s.EntityToComponent[c] = cid_remove
		s.ComponentToEntity[c_index_remove] = c
	}
	// shrink the slice by 1
	s.Components = s.Components[:cptr_last]
	s.ComponentToEntity = s.ComponentToEntity[:c_index_last]
	return nil
}

func toBytes[T any](v *T) []byte {
	return unsafe.Slice(
		(*byte)(unsafe.Pointer(v)),
		int(unsafe.Sizeof(*v)),
	)
}
func fromBytes[T any](b []byte) (T, error) {
	var out T
	dst := unsafe.Slice(
		(*byte)(unsafe.Pointer(&out)),
		int(unsafe.Sizeof(out)),
	)
	if len(b) != len(dst) {
		return out, fmt.Errorf("wrong byte length: got %d, want %d", len(b), len(dst))
	}
	copy(dst, b)
	return out, nil
}
