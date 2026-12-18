package crypto

import (
	"context"
	"errors"
	"time"
)

// Each active Argon2id calculation uses 64 MiB with the current parameters.
// Share one budget across all password operations in this process, including
// the worker. Never release a running calculation early on cancellation:
// argon2.IDKey itself cannot be interrupted.
var passwordWork = newWorkLimit(4, queueSize, maxWait)

const (
	queueSize = 20
	maxWait   = 2 * time.Second
)

// UseWorkerBudget is called only at startup, before launching any goroutines.
// The standalone Telegram worker has half the API pod's memory budget.
func UseWorkerBudget() {
	passwordWork = newWorkLimit(2, queueSize, maxWait)
}

var ErrBusy = errors.New("password processing at capacity")

type workLimit struct {
	active   chan struct{}
	admitted chan struct{}
	wait     time.Duration
}

func newWorkLimit(running, waiting int, wait time.Duration) *workLimit {
	return &workLimit{active: make(chan struct{}, running), admitted: make(chan struct{}, running+waiting), wait: wait}
}

func (l *workLimit) acquire(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case l.admitted <- struct{}{}:
	default:
		return ErrBusy
	}
	timer := time.NewTimer(l.wait)
	defer timer.Stop()
	select {
	case l.active <- struct{}{}:
		if err := ctx.Err(); err != nil {
			l.release()
			return err
		}
		return nil
	case <-ctx.Done():
		<-l.admitted
		return ctx.Err()
	case <-timer.C:
		<-l.admitted
		return ErrBusy
	}
}

func (l *workLimit) release() {
	<-l.active
	<-l.admitted
}
