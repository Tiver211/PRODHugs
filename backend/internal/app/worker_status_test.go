package app

import (
	"testing"
	"time"
)

func TestWorkerStatusReadinessTracksFailures(t *testing.T) {
	status := &WorkerStatus{}
	if status.Ready() {
		t.Fatal("worker must not be ready before it acquires leadership")
	}
	status.setLockHeld(true)
	status.setTelegramPolling(true)
	status.jobSucceeded()
	if !status.Ready() {
		t.Fatal("worker should be ready after leadership, polling, and a successful job")
	}
	status.jobFailed()
	if status.Ready() {
		t.Fatal("worker must become unready after a newer job failure")
	}
	status.jobSucceeded()
	if !status.Ready() {
		t.Fatal("worker should recover after a later successful job")
	}
	if status.Snapshot().LastJobSuccess.Before(time.Now().Add(-time.Second)) {
		t.Fatal("worker success timestamp was not recorded")
	}
}

func TestWorkerStatusReadinessAllowsDisabledTelegram(t *testing.T) {
	status := &WorkerStatus{}
	status.setLockHeld(true)
	status.jobSucceeded()
	if !status.Ready() {
		t.Fatal("worker with disabled Telegram should be ready without polling")
	}
	status.setTelegramRequired(true)
	if status.Ready() {
		t.Fatal("worker with enabled Telegram must wait for polling")
	}
	status.setTelegramPolling(true)
	if !status.Ready() {
		t.Fatal("worker with enabled Telegram should be ready after polling starts")
	}
}
