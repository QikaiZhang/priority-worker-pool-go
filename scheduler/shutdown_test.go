package scheduler

import (
	"context"
	"errors"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestShutdownDrainsQueuedTasks(t *testing.T) {
	s, err := NewScheduler(2)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	for i := 0; i < 4; i++ {
		taskID := string(rune('a' + i))
		if err := s.Submit(&Task{
			ID:       taskID,
			Priority: i,
			Handler: func(ctx context.Context) (any, error) {
				return "done", nil
			},
		}); err != nil {
			t.Fatalf("Submit returned error: %v", err)
		}
	}

	results, err := s.Shutdown(context.Background())
	if err != nil {
		t.Fatalf("Shutdown returned error: %v", err)
	}

	if len(results) != 4 {
		t.Fatalf("results count = %d, want 4", len(results))
	}
	if s.PendingCount() != 0 {
		t.Fatalf("PendingCount() = %d, want 0", s.PendingCount())
	}
}

func TestShutdownRejectsNewTasks(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	if _, err := s.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown returned error: %v", err)
	}

	err = s.Submit(&Task{
		ID:       "late-task",
		Priority: 1,
		Handler:  noopHandler,
	})
	if !errors.Is(err, ErrSchedulerStopped) {
		t.Fatalf("Submit error = %v, want %v", err, ErrSchedulerStopped)
	}
}

func TestShutdownReturnsContextError(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	taskStarted := make(chan struct{})
	taskDone := make(chan struct{})
	if err := s.Submit(&Task{
		ID:       "slow-task",
		Priority: 1,
		Handler: func(ctx context.Context) (any, error) {
			close(taskStarted)
			defer close(taskDone)
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	s.Start()
	select {
	case <-taskStarted:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for task to start")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err = s.Shutdown(shutdownCtx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Shutdown error = %v, want %v", err, context.DeadlineExceeded)
	}

	select {
	case <-taskDone:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for task to receive root cancel")
	}
}

func TestShutdownOnSignal(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	if err := s.Submit(&Task{
		ID:       "signal-task",
		Priority: 1,
		Handler: func(ctx context.Context) (any, error) {
			return "done", nil
		},
	}); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	errCh := s.ShutdownOnSignal(ctx, syscall.SIGUSR1)
	if err := syscall.Kill(os.Getpid(), syscall.SIGUSR1); err != nil {
		t.Fatalf("Kill returned error: %v", err)
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("ShutdownOnSignal error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for signal shutdown")
	}

	if s.ResultCount() != 1 {
		t.Fatalf("ResultCount() = %d, want 1", s.ResultCount())
	}
}
