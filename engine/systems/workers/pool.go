// Package workers has a worker pool for asyncronous tasks.
package workers

import (
	"context"
	"errors"
	"fmt"
	"sync"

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

	muClose         sync.RWMutex
	isClosed        bool
	workerWaitGroup sync.WaitGroup
	SignalError     events.Signal[error]
}

// NewPool creates and initializes a new pool.
//
// When timeout duration is 0, then there is no timeout, jobs get an unlimited amount of execution time.
//
// Workers exist until the pool is destroyed, and they are only created when the pool is created. Therefore their worker ids are stable.
func NewPool(parent context.Context, workerCount, queueSize uint) *Pool {
	p := new(Pool)

	p.ctx, p.cancel = context.WithCancel(parent)
	p.jobs = make(chan Job, queueSize)
	p.workerWaitGroup.Add(int(workerCount))
	for i := range workerCount {
		go p.worker(i)
	}

	return p
}

func (p *Pool) doJob(workerId uint, job Job) {
	defer func() {
		if err := recover(); err != nil {
			if err, ok := err.(error); ok {
				// This is separate, because this way it is guaranteed that err will be wrapped and can be unwrapped for error checking.
				p.SignalError.Emit(fmt.Errorf("worker %d recovered: %w", workerId, err))
				return
			}
			p.SignalError.Emit(fmt.Errorf("worker %d recovered: %v", workerId, err))

		}
	}()

	err := job(p.ctx, workerId)
	if err != nil {
		p.SignalError.Emit(fmt.Errorf("worker %d: %w", workerId, err))
	}
}
func (p *Pool) worker(workerId uint) {
	defer p.workerWaitGroup.Done()

	for {
		select {
		case job := <-p.jobs:
			if p.ctx.Err() != nil {
				return
			}

			p.doJob(workerId, job)
		case <-p.ctx.Done():
			return
		}
	}
}
func (p *Pool) isNotClosed() error {
	p.muClose.RLock()
	if p.isClosed {
		return ErrPoolClosed
	}
	p.muClose.RUnlock()

	return nil
}

// JobCount returns the number of jobs still in the queue.
func (p *Pool) JobCount() int {
	return len(p.jobs)
}

// Submit submits a job to the queue.
//
// If the queue is full, blocks the thread until it can submit to the queue.
//
// Once the pool is closed, a couple submissions might still succeed, but those jobs will probably be ignored by the workers.
func (p *Pool) Submit(j Job) error {
	if j == nil {
		return ErrNilJob
	}
	if err := p.isNotClosed(); err != nil {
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
//
// Once the pool is closed, a couple submissions might still succeed, but those jobs will probably be ignored by the workers.
func (p *Pool) TrySubmit(j Job) error {
	if j == nil {
		return ErrNilJob
	}
	if err := p.isNotClosed(); err != nil {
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

// SubmitOrInline submits a job to the queue.
//
// If the queue is full, it executes the job inline.
//
// Once the pool is closed, a couple submissions might still succeed, but those jobs will probably be ignored by the workers.
func (p *Pool) SubmitOrInline(workerId uint, j Job) error {
	err := p.TrySubmit(j)
	if err == nil {
		return nil
	}
	if !errors.Is(err, ErrQueueFull) {
		return err
	}

	if p.ctx.Err() != nil {
		return ErrPoolClosed
	}

	p.doJob(workerId, j)
	return nil
}

// Close cancels the worker context which stops workers from starting new jobs. Once all the workers have finished, it stops blocking the caller thread.
// Any submissions that were underway when the pool began closing down will finish, but
func (p *Pool) Close() error {
	p.muClose.Lock()
	if p.isClosed {
		p.muClose.Unlock()
		return ErrPoolClosed
	}
	p.isClosed = true
	p.muClose.Unlock()

	p.cancel()
	p.workerWaitGroup.Wait()
	return nil
}
