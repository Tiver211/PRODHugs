package app

import (
	"sync/atomic"
	"time"
)

// WorkerStatus is the observable state of the singleton background worker.
// Timestamps are Unix nanoseconds and remain zero until the corresponding
// operation has completed successfully.
type WorkerStatus struct {
	lockHeld         atomic.Bool
	telegramRequired atomic.Bool
	telegram         atomic.Bool
	lastJobOK        atomic.Int64
	lastJobFailed    atomic.Int64
}

type WorkerStatusSnapshot struct {
	LockHeld         bool
	TelegramRequired bool
	TelegramPolling  bool
	LastJobSuccess   time.Time
	LastJobFailure   time.Time
}

func (s *WorkerStatus) Snapshot() WorkerStatusSnapshot {
	if s == nil {
		return WorkerStatusSnapshot{}
	}
	return WorkerStatusSnapshot{
		LockHeld:         s.lockHeld.Load(),
		TelegramRequired: s.telegramRequired.Load(),
		TelegramPolling:  s.telegram.Load(),
		LastJobSuccess:   unixNanoTime(s.lastJobOK.Load()),
		LastJobFailure:   unixNanoTime(s.lastJobFailed.Load()),
	}
}

func unixNanoTime(value int64) time.Time {
	if value == 0 {
		return time.Time{}
	}
	return time.Unix(0, value)
}

// Ready reports whether the worker owns its lock, has active Telegram polling,
// and has completed a background job successfully without a newer failure.
func (s *WorkerStatus) Ready() bool {
	snapshot := s.Snapshot()
	return snapshot.LockHeld && (!snapshot.TelegramRequired || snapshot.TelegramPolling) && !snapshot.LastJobSuccess.IsZero() &&
		(snapshot.LastJobFailure.IsZero() || !snapshot.LastJobFailure.After(snapshot.LastJobSuccess))
}

func (s *WorkerStatus) setLockHeld(value bool)         { s.lockHeld.Store(value) }
func (s *WorkerStatus) setTelegramRequired(value bool) { s.telegramRequired.Store(value) }
func (s *WorkerStatus) setTelegramPolling(value bool)  { s.telegram.Store(value) }
func (s *WorkerStatus) jobSucceeded()                  { s.lastJobOK.Store(time.Now().UnixNano()) }
func (s *WorkerStatus) jobFailed()                     { s.lastJobFailed.Store(time.Now().UnixNano()) }
