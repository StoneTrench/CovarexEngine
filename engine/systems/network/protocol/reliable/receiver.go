// Package reliable contains a sender and receiver for reliable packets, and only reliable packets.
package reliable

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type Receiver struct {
	w           *Window[[]byte]
	fnAck       func(int) error
	fnPayload   func([]byte) error
	skipTimeout time.Duration

	slideMu     sync.Mutex
	lastAdvance time.Time
}

func NewReceiver(cycle int, skipTimeout time.Duration, fnAck func(int) error, fnPayload func([]byte) error) (Receiver, error) {
	w, err := NewWindow[[]byte](cycle/2, cycle/2, cycle)
	if err != nil {
		return Receiver{}, err
	}

	return Receiver{
		w:           w,
		fnAck:       fnAck,
		fnPayload:   fnPayload,
		skipTimeout: skipTimeout,

		lastAdvance: time.Now(),
	}, nil
}

func (r *Receiver) OnReceive(seq int, d []byte) error {
	err := r.sendAck(seq)
	if err != nil {
		return fmt.Errorf("acknowledgement failed: %w", err)
	}

	err = r.w.Set(seq, d)
	if err != nil && !errors.Is(err, ErrWindowDuplicate) {
		return fmt.Errorf("window submission failed: %w", err)
	}

	got := r.slidePayloads()
	if got != nil {
		return r.handlePayloads(got)
	}
	return nil
}
func (r *Receiver) slidePayloads() [][]byte {
	r.slideMu.Lock()
	defer r.slideMu.Unlock()

	got := r.w.AdvanceAll(true, false)
	if len(got) > 0 {
		r.lastAdvance = time.Now()
		return got
	}

	if r.skipTimeout < time.Since(r.lastAdvance) {
		r.w.Advance(false)
		r.lastAdvance = time.Now()
	}

	got = r.w.AdvanceAll(true, false)
	if len(got) > 0 {
		return got
	}

	return nil
}
func (r *Receiver) handlePayloads(got [][]byte) error {
	var errlist []error
	for _, p := range got {
		err := r.handlePayload(p)
		if err != nil {
			errlist = append(errlist, err)
		}
	}
	err := errors.Join(errlist...)
	if err != nil {
		return fmt.Errorf("payload handling failure: %w", err)
	}
	return nil
}

func (r *Receiver) sendAck(seq int) error {
	if r.fnAck == nil {
		return ErrNilCallback
	}
	err := r.fnAck(seq)
	if err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}
	return nil
}
func (r *Receiver) handlePayload(d []byte) error {
	if r.fnPayload == nil {
		return ErrNilCallback
	}
	err := r.fnPayload(d)
	if err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}
	return nil
}
