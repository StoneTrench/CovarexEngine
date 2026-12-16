// Package guestalloc is used by the guest allocator to centralize allocations.
package guestalloc

import "unsafe"

var wasmGuestAllocations = map[uint32][]byte{}
var wasmGuestBufferAllocations = map[*[]byte]uint32{}

//go:wasmexport __wasm_alloc
func WasmAllocGuestBuffer(size uint32) uint32 {
	if size == 0 {
		return 0
	}
	buffer := make([]byte, int(size))
	ptr := uint32(uintptr(unsafe.Pointer(&buffer[0])))
	wasmGuestAllocations[ptr] = buffer
	return ptr
}

func WasmRegisterGuestBuffer(buffer *[]byte, ptr uint32, size uint32) {
	if size == 0 {
		*buffer = nil
		return
	}
	if ptr == 0 {
		panic("WasmRegisterGuestBuffer: host returned a nil pointer for a non-empty buffer")
	}
	*buffer = unsafe.Slice((*byte)(unsafe.Pointer(uintptr(ptr))), int(size))
	wasmGuestBufferAllocations[buffer] = uint32(uintptr(ptr))
}

func WasmBufferConsume(buffer *[]byte, size int) {
	if len(*buffer) == 0 {
		panic("WasmBufferConsume: buffer was empty, cannot consume from empty buffer")
	}
	if buffer == nil {
		panic("WasmBufferConsume: buffer was nil")
	}
	*buffer = (*buffer)[size:]
	if len(*buffer) == 0 {
		if ptr, ok := wasmGuestBufferAllocations[buffer]; ok {
			delete(wasmGuestBufferAllocations, buffer)
			if ptr != 0 {
				delete(wasmGuestAllocations, ptr)
			}
			*buffer = nil
		}
	}
}
