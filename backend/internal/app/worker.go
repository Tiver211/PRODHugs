package app

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"go-service-template/internal/logging"

	"github.com/jackc/pgx/v5"
)

const workerLock int64 = 0x50524f4448554753 // PRODHUGS

type periodicJob struct {
	name     string
	interval time.Duration
	run      func(context.Context) error
}

// A dedicated PostgreSQL session owns leadership. Never release a session
// holding an advisory lock into the pool. Standbys wait on the lock.
func (a *App) runWorker(ctx context.Context, bot func(context.Context), jobs []periodicJob) error {
	logger := a.l.With("component", "worker")
	conn, err := pgx.ConnectConfig(ctx, a.dbPool.Config().ConnConfig)
	if err != nil {
		if ctx.Err() == nil {
			logger.Error("worker connection", "error_kind", logging.ErrorKind(err))
		}
		return fmt.Errorf("worker connection: %w", err)
	}
	defer func() {
		a.workerStatus.setLockHeld(false)
		if err := conn.Close(context.Background()); err != nil {
			logger.Warn("close worker connection", "error_kind", logging.ErrorKind(err))
		}
	}()
	logger.Info("waiting for worker leadership")
	if _, err = conn.Exec(ctx, "SELECT pg_advisory_lock($1)", workerLock); err != nil {
		if ctx.Err() == nil {
			logger.Error("acquire worker lock", "error_kind", logging.ErrorKind(err))
		}
		return fmt.Errorf("acquire worker lock: %w", err)
	}
	logger.Info("worker leadership acquired")
	a.workerStatus.setLockHeld(true)
	run, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	wg.Go(func() {
		if a.workerTelegramEnabled {
			a.workerStatus.setTelegramPolling(true)
			defer a.workerStatus.setTelegramPolling(false)
		}
		bot(run)
	})
	for _, job := range jobs {
		wg.Go(func() {
			ticker := time.NewTicker(job.interval)
			defer ticker.Stop()
			failed := false
			for {
				select {
				case <-run.Done():
					return
				case <-ticker.C:
					failed = a.runJob(run, logger, job, failed)
				}
			}
		})
	}
	check := time.NewTicker(3 * time.Second)
	defer check.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-check.C:
			ping, stop := context.WithTimeout(ctx, 2*time.Second)
			err := conn.Ping(ping)
			stop()
			if err != nil {
				if ctx.Err() == nil {
					logger.Error("worker leadership lost", "error_kind", logging.ErrorKind(err))
				}
				return fmt.Errorf("worker leadership lost: %w", err)
			}
		}
	}
}

// Report recovery once per job, without logging every successful tick.
func (a *App) runJob(ctx context.Context, logger *slog.Logger, job periodicJob, failed bool) bool {
	start := time.Now()
	if err := job.run(ctx); err != nil {
		a.workerStatus.jobFailed()
		if ctx.Err() == nil {
			logger.Error("worker job failed", "job", job.name, "error_kind", logging.ErrorKind(err), "latency_ms", time.Since(start).Milliseconds())
		}
		return true
	}
	a.workerStatus.jobSucceeded()
	if failed {
		logger.Info("worker job recovered", "job", job.name, "latency_ms", time.Since(start).Milliseconds())
	}
	return false
}
