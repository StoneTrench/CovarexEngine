// Package workers has a worker pool for asyncronous tasks.
package workers

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/StoneTrench/CovarexEngine/engine/core/events"
)

var (
	ErrNilJob     = errors.New("a nil job was submitted")
	ErrPoolClosed = errors.New("the pool is closed")
	ErrQueueFull  = errors.New("the job queue is full")
)

// Job is a function the workers execute.
//
// If the job sends or receives any data through a channel, you must do it through a select case and include a case for the context.
//
// Make sure to check if the context is done, otherwise the pool might not be able to close properly and keep the program open perpetually.
type Job func(ctx context.Context, worker uint) error

type Pool struct {
	ctx    context.Context
	cancel func()

	jobs chan Job

	mu_closed sync.Mutex
	is_closed bool

	worker_wg sync.WaitGroup
	once      sync.Once

	SignalError events.Signal[error]
}

// NewPool creates and initializes a new pool.
//
// When timeout duration is 0, then there is no timeout, jobs get an unlimited amount of execution time.
//
// Workers exist until the pool is destroyed, and they are only created when the pool is created. Therefore their worker ids are stable.
func NewPool(parent context.Context, worker_count uint, timeout time.Duration) *Pool {
	p := new(Pool)

	p.ctx, p.cancel = context.WithCancel(parent)
	p.jobs = make(chan Job, worker_count*2)
	p.worker_wg.Add(int(worker_count))
	for i := range worker_count {
		go p.worker(i, timeout)
	}

	return p
}

func (p *Pool) doJob(wrkr_id uint, job Job, ctx context.Context) {
	defer func() {
		if err := recover(); err != nil {
			if err, ok := err.(error); ok {
				// This is separate, because this way it is guaranteed that err will be wrapped and can be unwrapped for error checking.
				p.SignalError.Emit(fmt.Errorf("worker %d recovered: %w", wrkr_id, err))
				return
			}
			p.SignalError.Emit(fmt.Errorf("worker %d recovered: %v", wrkr_id, err))

		}
	}()

	err := job(ctx, wrkr_id)
	if err != nil {
		p.SignalError.Emit(fmt.Errorf("worker %d: %w", wrkr_id, err))
	}
}
func (p *Pool) worker(wrkr_id uint, timeout time.Duration) {
	defer p.worker_wg.Done()

	for {
		select {
		case <-p.ctx.Done():
			return
		case job := <-p.jobs:
			if p.ctx.Err() != nil {
				return
			}
			ctx := p.ctx
			var cancel func()
			if timeout > 0 {
				ctx, cancel = context.WithTimeout(ctx, timeout)
			}

			p.doJob(wrkr_id, job, ctx)

			if cancel != nil {
				cancel()
			}
		}
	}
}
func (p *Pool) checkCanSubmit(j Job) error {
	if j == nil {
		return ErrNilJob
	}
	p.mu_closed.Lock()
	if p.is_closed {
		p.mu_closed.Unlock()
		return ErrPoolClosed
	}
	p.mu_closed.Unlock()

	return nil
}

// Submit submits a job to the queue.
//
// If the queue is full, blocks the thread until it can submit to the queue.
func (p *Pool) Submit(j Job) error {
	if err := p.checkCanSubmit(j); err != nil {
		return err
	}

	select {
	case p.jobs <- j:
		return nil
	case <-p.ctx.Done():
		return ErrPoolClosed
	}
}

// TrySubmit submits a job to the queue.
//
// If the queue is full, returns an error and doesnt block.
func (p *Pool) TrySubmit(j Job) error {
	if err := p.checkCanSubmit(j); err != nil {
		return err
	}

	select {
	case p.jobs <- j:
		return nil
	case <-p.ctx.Done():
		return ErrPoolClosed
	default:
		return ErrQueueFull
	}
}

// Close is graceful synchronous shutdown, new jobs cannot be submitted, but existing jobs will get done. This will block the thread until all jobs finish.
func (p *Pool) Close() {
	p.once.Do(func() {
		p.mu_closed.Lock()
		p.is_closed = true
		p.mu_closed.Unlock()

		p.worker_wg.Wait()
		p.cancel()
	})
}

// CloseImmediate shuts down the workers and pool immediately, any submissions underway fail, and any jobs in the queue get dropped. This will block the thread until all workers die.
func (p *Pool) CloseImmediate() {
	p.once.Do(func() {
		p.mu_closed.Lock()
		p.is_closed = true
		p.mu_closed.Unlock()

		p.cancel()
		p.worker_wg.Wait()
	})
}
