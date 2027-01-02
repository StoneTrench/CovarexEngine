package reliable

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type pendingPacket struct {
	Body     []byte
	Retries  int
	NextSend time.Time
}

type Sender struct {
	mu sync.Mutex

	w             *Window[pendingPacket]
	fnSend        func(d []byte) error
	resendTimeout time.Duration
	maxRetries    int
}

func NewSender(cycle int, retryTimeout time.Duration, retryCount int, fnSend func([]byte) error) (Sender, error) {
	w, err := NewWindow[pendingPacket](0, cycle/2, cycle)
	if err != nil {
		return Sender{}, err
	}

	return Sender{
		w:             w,
		fnSend:        fnSend,
		resendTimeout: retryTimeout,
		maxRetries:    retryCount,
	}, nil
}

func (r *Sender) Send(fn func(seq int) ([]byte, error)) error {
	if fn == nil {
		return ErrNilCallback
	}

	r.mu.Lock()
	d, err := fn(r.w.GetNextSeq())
	if err != nil {
		r.mu.Unlock()
		return fmt.Errorf("failed to build packet: %w", err)
	}
	err = r.w.Push(pendingPacket{
		Body:     d,
		Retries:  0,
		NextSend: time.Now().Add(r.resendTimeout),
	})
	r.mu.Unlock()
	if err != nil {
		return fmt.Errorf("failed to push packet: %w", err)
	}

	return r.send(d)
}

func (r *Sender) TryResend() error {
	var errlist []error
	now := time.Now()
	for seq, v := range r.w.Filter(true) {
		if v.NextSend.After(now) {
			continue
		}
		if v.Retries >= r.maxRetries {
			_, _, err := r.w.Clear(seq)
			if err != nil {
				errlist = append(errlist, fmt.Errorf("failed to clear pending packet: %w", err))
			}
			continue
		}

		v.NextSend = now.Add(r.resendTimeout)
		v.Retries++
		err := r.send(v.Body)
		if err != nil {
			errlist = append(errlist, fmt.Errorf("failed to send pending packet: %w", err))
		}
		err = r.w.Update(seq, v)
		if err != nil {
			errlist = append(errlist, fmt.Errorf("failed to update pending packet: %w", err))
		}
	}

	r.w.AdvanceAll(false, true)

	return errors.Join(errlist...)
}
func (r *Sender) OnAck(seq int) error {
	_, _, err := r.w.Clear(seq)
	if err != nil {
		return fmt.Errorf("failed to acknowledge packet: %w", err)
	}
	return nil
}

func (r *Sender) send(d []byte) error {
	if r.fnSend == nil {
		return ErrNilCallback
	}
	err := r.fnSend(d)
	if err != nil {
		return fmt.Errorf("callback failed: %w", err)
	}
	return nil
}
