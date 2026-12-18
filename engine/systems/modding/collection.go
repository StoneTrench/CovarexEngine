package modding

import (
	"errors"
	"fmt"
)

var (
	// ErrModuleIdDuplicate is returned when a module header with an identical name already exists.
	ErrModuleIdDuplicate = errors.New("duplicate module id")
	// ErrModuleIdFailedToFind is when the module cannot be found.
	ErrModuleIdFailedToFind = errors.New("failed to find module")
)

type HeaderCollection struct {
	Headers []GuestModuleHeader
	IdMap   map[string]int
}

// Len returns the number of headers this collection contains.
func (h *HeaderCollection) Len() int {
	return len(h.Headers)
}

// Init initializes the header collections map.
func (h *HeaderCollection) Init() *HeaderCollection {
	h.Headers = make([]GuestModuleHeader, 0)
	h.IdMap = make(map[string]int)

	return h
}

// Add adds a new header to the map.
func (h *HeaderCollection) Add(gst GuestModuleHeader) error {
	if _, exists := h.IdMap[gst.ModuleId]; exists {
		return fmt.Errorf("%q already exists: %w", gst.ModuleId, ErrModuleIdDuplicate)
	}

	id := len(h.Headers)
	h.Headers = append(h.Headers, gst)
	h.IdMap[gst.ModuleId] = id

	return nil
}

// FindIndex finds the index of the module with the given id.
func (h *HeaderCollection) FindIndex(module_id string) (int, error) {
	if index, exists := h.IdMap[module_id]; exists {
		return index, nil
	}
	return -1, fmt.Errorf("%w %q", ErrModuleIdFailedToFind, module_id)
}
