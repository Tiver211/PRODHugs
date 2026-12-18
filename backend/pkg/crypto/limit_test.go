package crypto

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestWorkLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newWorkLimit(2, 1, time.Second)
		ctx := t.Context()
		for range 2 {
			if err := l.acquire(ctx); err != nil {
				t.Fatal(err)
			}
		}
		waitCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		result := make(chan error, 1)
		go func() { result <- l.acquire(waitCtx) }()
		synctest.Wait()
		if len(l.active) != 2 || len(l.admitted) != 3 {
			t.Fatal("expected two running and one queued")
		}
		if err := l.acquire(ctx); !errors.Is(err, ErrBusy) {
			t.Fatalf("overflow: %v", err)
		}
		cancel()
		if err := <-result; !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel: %v", err)
		}
		if len(l.admitted) != 2 {
			t.Fatal("cancelled request still in queue")
		}
		start := time.Now()
		if err := l.acquire(ctx); !errors.Is(err, ErrBusy) || time.Since(start) != time.Second {
			t.Fatalf("timeout: %v", err)
		}
		go func() { result <- l.acquire(ctx) }()
		synctest.Wait()
		l.release()
		if err := <-result; err != nil {
			t.Fatalf("handoff: %v", err)
		}
		l.release()
		l.release()
		if len(l.active) != 0 || len(l.admitted) != 0 {
			t.Fatal("capacity leaked")
		}
	})
}

func TestProcessBudgets(t *testing.T) {
	original := passwordWork
	defer func() { passwordWork = original }()
	for _, running := range []int{4, 2} {
		if running == 2 {
			UseWorkerBudget()
		}
		if cap(passwordWork.active) != running || cap(passwordWork.admitted) != running+20 || passwordWork.wait != 2*time.Second {
			t.Fatalf("unexpected capacity for %d active tasks", running)
		}
	}
}

func TestPasswordBudgetShared(t *testing.T) {
	original := passwordWork
	defer func() { passwordWork = original }()
	passwordWork = newWorkLimit(1, 0, time.Second)
	ctx := t.Context()
	// Occupy all active slots without allocating Argon2 buffers.
	for range cap(passwordWork.active) {
		if err := passwordWork.acquire(ctx); err != nil {
			t.Fatal(err)
		}
		defer passwordWork.release()
	}
	if _, err := GenerateHashAfter(ctx, "test", func() error {
		t.Fatal("one-time proof consumed during overload")
		return nil
	}); !errors.Is(err, ErrBusy) {
		t.Fatalf("generate: %v", err)
	}
	if _, err := ComparePasswordAndHash(ctx, "test", "unused"); !errors.Is(err, ErrBusy) {
		t.Fatalf("compare: %v", err)
	}
}
