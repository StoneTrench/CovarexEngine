package modding

import (
	"errors"
	"fmt"
	"iter"
)

var (
	// ErrModuleIdDuplicate is returned when a module header with an identical name already exists.
	ErrModuleIdDuplicate = errors.New("duplicate module id")
	// ErrModuleIdFailedToFind is when the module cannot be found.
	ErrModuleIdFailedToFind = errors.New("failed to find module")
)

type HeaderCollection struct {
	headers []GuestModuleHeader
	mapping map[string]int
}

// Len returns the number of headers this collection contains.
func (h *HeaderCollection) Len() int {
	return len(h.headers)
}
func (h *HeaderCollection) All() iter.Seq[GuestModuleHeader] {
	return func(yield func(GuestModuleHeader) bool) {
		for _, h := range h.headers {
			if !yield(h) {
				return
			}
		}
	}
}
func (h *HeaderCollection) Pairs() iter.Seq2[int, GuestModuleHeader] {
	return func(yield func(int, GuestModuleHeader) bool) {
		for i, h := range h.headers {
			if !yield(i, h) {
				return
			}
		}
	}
}

// Init initializes the header collections map.
func (h *HeaderCollection) Init() *HeaderCollection {
	h.headers = make([]GuestModuleHeader, 0)
	h.mapping = make(map[string]int)

	return h
}

// Add adds a new header to the map.
func (h *HeaderCollection) Add(gst GuestModuleHeader) error {
	if _, exists := h.mapping[gst.ModuleId]; exists {
		return fmt.Errorf("%q already exists: %w", gst.ModuleId, ErrModuleIdDuplicate)
	}

	id := len(h.headers)
	h.headers = append(h.headers, gst)
	h.mapping[gst.ModuleId] = id

	return nil
}

// FindIndex finds the index of the module with the given id.
func (h *HeaderCollection) FindIndex(module_id string) (int, error) {
	if index, exists := h.mapping[module_id]; exists {
		return index, nil
	}
	return -1, fmt.Errorf("%w %q", ErrModuleIdFailedToFind, module_id)
}
