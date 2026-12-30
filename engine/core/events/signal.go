// Package events contains event system related things.
package events

import (
	"errors"
	"sync"
)

// SubId is the id of the callback listener handler thing.
type SubId uint16

// Handler is the function that gets called by the SignalSource when an event is emitted.
type Handler[T any] func(e T) error

// Signal is an event handler that has subscriber functions that it calls when this event is emitted.
// The default initializer for a signal is ready for use.
// It is thread safe, and calls the subscribed handlers inline when emitting an event.
//
// You can think of a signal as a function pointer callback, that can call multiple functions at once.
type Signal[T any] struct {
	mu sync.RWMutex

	// fns is the list of subscribed handlers.
	fns []Handler[T]
	// ids contains the ids of the subscribed handlers.
	ids []SubId

	// next_id exists because the index of the listener and the id of the listener don't necessarily line up. See Unsubscribe.
	next_id SubId
}

// Emit calls all the subscribers with event.
//
// It takes a snapshot of the handlers and calls them with the event. If a handler is unsubscribed after the snapshot is taken, but before they run, it will still run once.
func (e *Signal[T]) Emit(event T) error {
	e.mu.RLock()
	handlers := make([]Handler[T], len(e.fns))
	copy(handlers, e.fns)
	e.mu.RUnlock()

	var errlist []error
	for _, h := range handlers {
		err := h(event)
		if err != nil {
			errlist = append(errlist, err)
		}
	}
	return errors.Join(errlist...)
}

// Subscribe adds a subscriber to the signal, and returns the corresponding subscriber id.
func (e *Signal[T]) Subscribe(fn Handler[T]) SubId {
	e.mu.Lock()
	defer e.mu.Unlock()
	id := e.next_id
	e.next_id++
	e.fns = append(e.fns, fn)
	e.ids = append(e.ids, id)
	return id
}

// Link subscibes the entire child signal to this parent signal.
//
// When the parent emits a signal, it also emits it though child. But when the child emits, it doesnt propagate up to the parent.
//
// Make sure to not link the two signals in a circle, that will probably cause a stack overflow.
func (e *Signal[T]) Link(child *Signal[T]) SubId {
	return e.Subscribe(func(e T) error { return child.Emit(e) })
}

// Unsubscribe removes the subscribed handler. It uses swap-remove, where it replaces the removed element with the last element and shrinks the handler array by 1.
//
// If a handler is unsubscribed after the snapshot is taken, but before they run, it will still run once.
func (e *Signal[T]) Unsubscribe(id SubId) {
	e.mu.Lock()
	defer e.mu.Unlock()
	last := len(e.ids) - 1
	for i := range e.ids {
		if e.ids[i] == id {
			e.fns[i] = e.fns[last]
			e.fns = e.fns[:last]

			e.ids[i] = e.ids[last]
			e.ids = e.ids[:last]
			return
		}
	}
}
