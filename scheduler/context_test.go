package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTaskTimeoutCancelsHandler(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	if err := s.Submit(&Task{
		ID:       "timeout-task",
		Priority: 1,
		Timeout:  20 * time.Millisecond,
		Handler: func(ctx context.Context) (any, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	s.StartWorkers()
	s.StartDispatcher()
	waitForResultCount(t, s, 1)
	s.StopDispatcher()

	results := s.WaitResults()
	if !errors.Is(results["timeout-task"].Err, context.DeadlineExceeded) {
		t.Fatalf("timeout-task error = %v, want %v", results["timeout-task"].Err, context.DeadlineExceeded)
	}
}

func TestRootCancelPropagatesToRunningTask(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	started := make(chan struct{})
	if err := s.Submit(&Task{
		ID:       "cancel-task",
		Priority: 1,
		Handler: func(ctx context.Context) (any, error) {
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	s.StartWorkers()
	s.StartDispatcher()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for task to start")
	}

	s.StopDispatcher()

	results := s.WaitResults()
	if !errors.Is(results["cancel-task"].Err, context.Canceled) {
		t.Fatalf("cancel-task error = %v, want %v", results["cancel-task"].Err, context.Canceled)
	}
}

func TestTaskWithoutTimeoutUsesRootContext(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	if err := s.Submit(&Task{
		ID:       "root-task",
		Priority: 1,
		Handler: func(ctx context.Context) (any, error) {
			if ctx == nil {
				t.Fatal("handler received nil context")
			}
			return "done", nil
		},
	}); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	s.StartWorkers()
	s.StartDispatcher()
	waitForResultCount(t, s, 1)
	s.StopDispatcher()

	results := s.WaitResults()
	if results["root-task"].Value != "done" {
		t.Fatalf("root-task result = %v, want done", results["root-task"].Value)
	}
	if results["root-task"].Err != nil {
		t.Fatalf("root-task error = %v, want nil", results["root-task"].Err)
	}
}
