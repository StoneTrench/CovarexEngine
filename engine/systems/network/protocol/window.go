package protocol

import (
	"errors"
	"fmt"
)

/*
- Produces the sequence numbers
	- Sender
		- Entries arrive to the back of the queue, they get a continuously self reusing seqnum (it repeats: (front) 0 1 2 [3 0 1 2] 3 (back))
			- The window expands backwards to accomodate, until it is full
			- If it is full, returns an error I guess
		- Entries get removed when an acknowledgement is received
			- When the frontmost entry is removed, the window shrinks from the front util it reaches the next frontmost entry or reaches a length of 0

	- Receiver
		- The window keeps track of the first seqnum
		- Entries arrive anywhere into the window
			- If they are before or after the window, they are discarded
		- If the first seqnum is received, the window shrinks from the front until it hits the next empty slot
			- The window size is constant
		- The window needs padding, so we know what's before and what's after
*/

var (
	ErrInvalidSequence  = errors.New("cycle sizes don't match between peers or packet sequence number was corrupted")
	ErrDuplicateArrived = errors.New("a packet with this sequence is already waiting in the buffer")
	ErrLateArrival      = errors.New("a packet arrived too late or too soon")

	ErrAcceptInactive = errors.New("packet with this seqnum isn't in the window")

	ErrInvalidCycle = errors.New("cycle must be at least twice as large as the window size")
	ErrInvalidSize  = errors.New("size must be greater than zero")
)

//#region Receiver

type RecWindow struct {
	window [][]byte
	active []bool

	// cycle is the point at which the cycle repeats.
	//
	// Must be A LOT larger than the window size, to minimize the chances of a late packet getting through ahead of where it was supposed to.
	cycle int

	// seqOffset is the starting position of the window in the sequence.
	//
	// When incremented, it is automatically wrapped around to keep it between 0 and the cycle.
	seqOffset int

	// idxOffset is the starting position inside the window.
	//
	// This is the index of the first element.
	//
	// When incremented, it is automatically wrapped around to keep it between 0 and the window size.
	idxOffset int
}

func NewRecWindow(size, cycle int) (RecWindow, error) {
	if size <= 0 {
		return RecWindow{}, ErrInvalidSize
	}
	if cycle < (size * 2) {
		return RecWindow{}, ErrInvalidCycle
	}

	return RecWindow{
		window:    make([][]byte, size),
		active:    make([]bool, size),
		cycle:     cycle,
		seqOffset: 0,
		idxOffset: 0,
	}, nil
}

func (w *RecWindow) Submit(b []byte, seq int) error {
	if seq < 0 || seq >= w.cycle {
		return fmt.Errorf("seqnum %d: %w", seq, ErrInvalidSequence)
	}

	delta := seq - w.seqOffset
	if delta < 0 {
		delta = (delta + w.cycle) % w.cycle
	}
	if delta < 0 || delta >= len(w.window) {
		return fmt.Errorf("seqnum %d: %w", seq, ErrLateArrival)
	}

	index := (delta + w.idxOffset) % len(w.window)

	if w.active[index] {
		return fmt.Errorf("seqnum %d: %w", seq, ErrDuplicateArrived)
	}
	w.window[index] = b
	w.active[index] = true
	return nil
}
func (w *RecWindow) Skip() ([]byte, bool) {
	val := w.window[w.idxOffset]
	ok := w.active[w.idxOffset]
	w.window[w.idxOffset] = nil
	w.active[w.idxOffset] = false

	w.idxOffset++
	w.seqOffset++

	w.idxOffset %= len(w.window)
	w.seqOffset %= w.cycle

	return val, ok
}
func (w *RecWindow) Poll() [][]byte {
	res := [][]byte{}
	for w.active[w.idxOffset] {
		val, _ := w.Skip()
		res = append(res, val)
	}
	return res
}

//#endregion Receiver

//#region Sender

type SndWindow struct {
	window [][]byte
	active []bool

	// cycle is the point at which the cycle repeats.
	//
	// Must be A LOT larger than the window size, to minimize the chances of a late packet getting through ahead of where it was supposed to.
	cycle int

	// seqOffset is the starting position of the window in the sequence.
	//
	// When incremented, it is automatically wrapped around to keep it between 0 and the cycle.
	seqOffset int

	// idxOffset is the starting position inside the window.
	//
	// This is the index of the first element.
	//
	// When incremented, it is automatically wrapped around to keep it between 0 and the window size.
	idxOffset int

	// wndSize is the size of the window. This is constantly changing.
	wndSize int
}

func NewSndWindow(size, cycle int) (SndWindow, error) {
	if size <= 0 {
		return SndWindow{}, ErrInvalidSize
	}
	if cycle < (size * 2) {
		return SndWindow{}, ErrInvalidCycle
	}

	return SndWindow{
		window:    make([][]byte, size),
		active:    make([]bool, size),
		cycle:     cycle,
		seqOffset: 0,
		idxOffset: 0,
		wndSize:   0,
	}, nil
}

func (w *SndWindow) Submit(b []byte) (int, error) {
	seq := (w.seqOffset + w.wndSize) % w.cycle

	delta := seq - w.seqOffset
	if delta < 0 {
		delta = (delta + w.cycle) % w.cycle
	}
	if delta < 0 || delta >= len(w.window) {
		return seq, fmt.Errorf("seqnum %d: %w", seq, ErrLateArrival)
	}

	index := (delta + w.idxOffset) % len(w.window)

	w.window[index] = b
	w.active[index] = true
	w.wndSize++

	return seq, nil
}
func (w *SndWindow) Accept(seq int) error {
	if seq < 0 || seq >= w.cycle {
		return fmt.Errorf("seqnum %d: %w", seq, ErrInvalidSequence)
	}
	if w.wndSize == 0 {
		return ErrAcceptInactive
	}

	delta := seq - w.seqOffset
	if delta < 0 {
		delta = (delta + w.cycle) % w.cycle
	}
	if delta < 0 || delta >= len(w.window) {
		return fmt.Errorf("seqnum %d: %w", seq, ErrLateArrival)
	}

	index := (delta + w.idxOffset) % len(w.window)

	if !w.active[index] {
		return ErrAcceptInactive
	}

	w.window[index] = nil
	w.active[index] = false

	return nil
}
func (w *SndWindow) Skip() ([]byte, bool) {
	if w.wndSize == 0 {
		return nil, false
	}

	val := w.window[w.idxOffset]
	ok := w.active[w.idxOffset]
	w.window[w.idxOffset] = nil
	w.active[w.idxOffset] = false

	w.idxOffset++
	w.seqOffset++

	w.idxOffset %= len(w.window)
	w.seqOffset %= w.cycle
	w.wndSize--

	return val, ok
}
func (w *SndWindow) SkipAccepted() {
	for w.wndSize > 0 && !w.active[w.idxOffset] {
		w.Skip()
	}
}
func (w *SndWindow) Poll() ([][]byte, []int) {
	if w.wndSize == 0 {
		return nil, nil
	}

	res := [][]byte{}
	seq := []int{}
	for i := range len(w.window) {
		if w.active[i] {
			res = append(res, w.window[i])
			seq = append(seq, (i+w.seqOffset)%w.cycle)
		}
	}
	return res, seq
}

//#endregion Sender
