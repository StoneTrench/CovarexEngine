package reliable

import (
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"
	"sync"
)

var (
	ErrWindowSeqBounds   = errors.New("sequence was outside the bounds of the cycle")
	ErrWindowIndexBounds = errors.New("index was outside the bounds of the window")
	ErrWindowMaxSize     = errors.New("cannot expand window, window already at max length")
	ErrWindowEmpty       = errors.New("window or slot is empty")
	ErrWindowDuplicate   = errors.New("slot already contains an element")

	ErrWindowInitLength   = errors.New("length must be greater than or equal to zero and less than or equal to the capacity")
	ErrWindowInitCapacity = errors.New("capacity must be greater than zero")
	ErrWindowInitCycle    = errors.New("cycle must be larger than or equal to capacity")
)

type Window[T any] struct {
	mu sync.RWMutex

	wind   []T
	filled []bool

	// capacity is the max size the window can be.
	capacity int
	// length is the current length of the window.
	length int
	// cycle is the size of the sequence cycle.
	cycle int

	idx int
	seq int
}

/*

cap: 5
size: 5
cycle: 7

idx: 01234 01 234 0123 4 01234 0 1234 012 34 01234 ...
seq: 01234 56 012 3456 0 12345 6 0123 456 01 23456 ...



*/

func getIndex(seq, seqOfs, idxOfs, length, cycle, capacity int) int {
	delta := seq - seqOfs
	if delta < 0 {
		delta = (delta + cycle) % cycle
	}
	if delta < 0 || delta >= cycle || delta >= length {
		return -1
	}

	return (delta + idxOfs) % capacity
}
func getNextSeq(seq, length, cycle int) int {
	return (seq + length) % cycle
}

func NewWindow[T any](length, capacity, cycle int) (*Window[T], error) {
	if !(0 < capacity) {
		return nil, ErrWindowInitCapacity
	}
	if !(capacity <= cycle) {
		return nil, ErrWindowInitCycle
	}
	if !(0 <= length && length <= capacity) {
		return nil, ErrWindowInitLength
	}

	return &Window[T]{
		wind:   make([]T, capacity),
		filled: make([]bool, capacity),

		capacity: capacity,
		length:   length,
		cycle:    cycle,

		idx: 0,
		seq: 0,
	}, nil
}

func (w *Window[T]) GetNextSeq() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return getNextSeq(w.seq, w.length, w.cycle)
}
func (w *Window[T]) GetLastSeq() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return (w.seq + w.length - 1) % w.cycle
}
func (w *Window[T]) GetSeq() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.seq
}
func (w *Window[T]) GetIdx() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.idx
}

func (w *Window[T]) implSet(seq int, value T) error {
	if !(0 <= seq && seq < w.cycle) {
		return fmt.Errorf("seq %d: %w", seq, ErrWindowSeqBounds)
	}
	index := getIndex(seq, w.seq, w.idx, w.length, w.cycle, w.capacity)
	if index < 0 || index >= w.capacity {
		return fmt.Errorf("index %d: %w", index, ErrWindowIndexBounds)
	}
	if w.filled[index] {
		return fmt.Errorf("seq %d: %w", seq, ErrWindowDuplicate)
	}
	w.wind[index] = value
	w.filled[index] = true
	return nil
}
func (w *Window[T]) implUpdate(seq int, value T) error {
	if !(0 <= seq && seq < w.cycle) {
		return fmt.Errorf("seq %d: %w", seq, ErrWindowSeqBounds)
	}
	index := getIndex(seq, w.seq, w.idx, w.length, w.cycle, w.capacity)
	if index < 0 || index >= w.capacity {
		return fmt.Errorf("index %d: %w", index, ErrWindowIndexBounds)
	}
	if !w.filled[index] {
		return fmt.Errorf("seq %d: %w", seq, ErrWindowEmpty)
	}
	w.wind[index] = value
	w.filled[index] = true
	return nil
}
func (w *Window[T]) implGet(seq int) (T, bool, error) {
	var NA T
	if w.length == 0 {
		return NA, false, ErrWindowEmpty
	}
	if !(0 <= seq && seq < w.cycle) {
		return NA, false, fmt.Errorf("seq %d: %w", seq, ErrWindowSeqBounds)
	}
	index := getIndex(seq, w.seq, w.idx, w.length, w.cycle, w.capacity)
	if index < 0 || index >= w.capacity {
		return NA, false, fmt.Errorf("index %d: %w", index, ErrWindowIndexBounds)
	}

	value := w.wind[index]
	has := w.filled[index]
	return value, has, nil
}
func (w *Window[T]) implClear(seq int) (T, bool, error) {
	var NA T
	if w.length == 0 {
		return NA, false, nil
	}
	if !(0 <= seq && seq < w.cycle) {
		return NA, false, fmt.Errorf("seq %d: %w", seq, ErrWindowSeqBounds)
	}
	index := getIndex(seq, w.seq, w.idx, w.length, w.cycle, w.capacity)
	if index < 0 || index >= w.capacity {
		return NA, false, fmt.Errorf("index %d: %w", index, ErrWindowIndexBounds)
	}

	value := w.wind[index]
	has := w.filled[index]
	w.wind[index] = NA
	w.filled[index] = false
	return value, has, nil
}
func (w *Window[T]) implAdvance(shrink bool) (T, bool, int) {
	seq := w.seq
	value := w.wind[w.idx]
	has := w.filled[w.idx]
	var NA T
	w.wind[w.idx] = NA
	w.filled[w.idx] = false
	w.idx++
	w.seq++
	w.idx %= w.capacity
	w.seq %= w.cycle

	if shrink && w.length > 0 {
		w.length--
	}
	return value, has, seq
}

func (w *Window[T]) Set(seq int, value T) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.implSet(seq, value)
}
func (w *Window[T]) Update(seq int, value T) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.implUpdate(seq, value)
}
func (w *Window[T]) Get(seq int) (T, bool, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.implGet(seq)
}
func (w *Window[T]) Clear(seq int) (T, bool, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.implClear(seq)
}
func (w *Window[T]) Advance(shrink bool) (T, bool, int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.implAdvance(shrink)
}

func (w *Window[T]) Push(value T) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.length == w.capacity {
		return ErrWindowMaxSize
	}
	seq := getNextSeq(w.seq, w.length, w.cycle)
	w.length++
	err := w.implSet(seq, value)
	if err != nil {
		w.length--
		return err
	}
	return nil
}
func (w *Window[T]) AdvanceAll(filled, shrink bool) []T {
	w.mu.Lock()
	defer w.mu.Unlock()

	var res []T
	for w.length > 0 && w.filled[w.idx] == filled {
		v, _, _ := w.implAdvance(shrink)
		res = append(res, v)
	}
	return res
}

func (w *Window[T]) Triplets() func(func(T, bool, int) bool) {
	w.mu.RLock()
	wind := slices.Clone(w.wind)
	filled := slices.Clone(w.filled)
	length := w.length
	idx := w.idx
	seq := w.seq
	capacity := w.capacity
	cycle := w.cycle
	w.mu.RUnlock()

	return func(yield func(T, bool, int) bool) {
		for i := range length {
			idx := (i + idx) % capacity
			seq := (i + seq) % cycle
			if !yield(wind[idx], filled[idx], seq) {
				return
			}
		}
	}
}
func (w *Window[T]) All() iter.Seq[int] {
	triplets := w.Triplets()
	return func(yield func(int) bool) {
		triplets(func(t T, b bool, i int) bool {
			return yield(i)
		})
	}
}
func (w *Window[T]) Pairs() iter.Seq2[int, T] {
	triplets := w.Triplets()
	return func(yield func(int, T) bool) {
		triplets(func(t T, b bool, i int) bool {
			return yield(i, t)
		})
	}
}
func (w *Window[T]) Filter(filled bool) iter.Seq2[int, T] {
	triplets := w.Triplets()
	return func(yield func(int, T) bool) {
		triplets(func(t T, b bool, i int) bool {
			if b == filled {
				return yield(i, t)
			}
			return true
		})
	}
}

func (w *Window[T]) String() string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	b := new(strings.Builder)

	var seqs []string
	var idxs []string
	for i := range w.length {
		idx := (i + w.idx) % w.capacity
		seq := (i + w.seq) % w.cycle
		has := w.filled[idx]
		if has {
			seqs = append(seqs, fmt.Sprintf("%d", seq))
		} else {
			seqs = append(seqs, "-")
		}
		idxs = append(idxs, fmt.Sprintf("%d", idx))
	}

	fmt.Fprintf(b, "seq: %d [", (w.seq-1)%w.cycle)
	fmt.Fprintf(b, "%s", strings.Join(seqs, " "))
	fmt.Fprintf(b, "] %d", getNextSeq(w.seq, w.length, w.cycle))
	b.WriteString("\n")
	fmt.Fprintf(b, "idx: %d [", (w.idx-1)%w.capacity)
	fmt.Fprintf(b, "%s", strings.Join(idxs, " "))
	fmt.Fprintf(b, "] %d", (w.idx+w.length)%w.capacity)

	return b.String()
}
