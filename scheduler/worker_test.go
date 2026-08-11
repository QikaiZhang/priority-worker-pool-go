package scheduler

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestWorkersExecuteTasksAndCollectResults(t *testing.T) {
	s, err := NewScheduler(2)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	tasks := []*Task{
		{
			ID:       "task-a",
			Priority: 2,
			Handler: func(ctx context.Context) (any, error) {
				return "A", nil
			},
		},
		{
			ID:       "task-b",
			Priority: 1,
			Handler: func(ctx context.Context) (any, error) {
				return "B", nil
			},
		},
	}

	for _, task := range tasks {
		if err := s.Submit(task); err != nil {
			t.Fatalf("Submit(%q) returned error: %v", task.ID, err)
		}
	}

	s.StartWorkers()
	s.StartDispatcher()
	waitForResultCount(t, s, 2)
	s.StopDispatcher()

	results := s.WaitResults()
	if results["task-a"].Value != "A" {
		t.Fatalf("task-a result = %v, want A", results["task-a"].Value)
	}
	if results["task-b"].Value != "B" {
		t.Fatalf("task-b result = %v, want B", results["task-b"].Value)
	}
}

func TestWorkerCollectsTaskError(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	wantErr := errors.New("task failed")
	if err := s.Submit(&Task{
		ID:       "bad-task",
		Priority: 1,
		Handler: func(ctx context.Context) (any, error) {
			return nil, wantErr
		},
	}); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	s.StartWorkers()
	s.StartDispatcher()
	waitForResultCount(t, s, 1)
	s.StopDispatcher()

	results := s.WaitResults()
	if !errors.Is(results["bad-task"].Err, wantErr) {
		t.Fatalf("bad-task error = %v, want %v", results["bad-task"].Err, wantErr)
	}
}

func TestWorkerRecoversTaskPanic(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	if err := s.Submit(&Task{
		ID:       "panic-task",
		Priority: 1,
		Handler: func(ctx context.Context) (any, error) {
			panic("boom")
		},
	}); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	s.StartWorkers()
	s.StartDispatcher()
	waitForResultCount(t, s, 1)
	s.StopDispatcher()

	results := s.WaitResults()
	if results["panic-task"].Err == nil {
		t.Fatal("panic-task error is nil, want panic converted to error")
	}
}

func TestWorkersRespectMaxConcurrency(t *testing.T) {
	s, err := NewScheduler(2)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	var mu sync.Mutex
	currentRunning := 0
	maxRunning := 0

	for i := 0; i < 6; i++ {
		task := &Task{
			ID:       string(rune('a' + i)),
			Priority: i,
			Handler: func(ctx context.Context) (any, error) {
				mu.Lock()
				currentRunning++
				if currentRunning > maxRunning {
					maxRunning = currentRunning
				}
				mu.Unlock()

				time.Sleep(20 * time.Millisecond)

				mu.Lock()
				currentRunning--
				mu.Unlock()
				return nil, nil
			},
		}

		if err := s.Submit(task); err != nil {
			t.Fatalf("Submit returned error: %v", err)
		}
	}

	s.StartWorkers()
	s.StartDispatcher()
	waitForResultCount(t, s, 6)
	s.StopDispatcher()
	s.WaitResults()

	if maxRunning > 2 {
		t.Fatalf("max running workers = %d, want <= 2", maxRunning)
	}
}

func TestSubmitRejectsNilHandler(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	err = s.Submit(&Task{ID: "missing-handler", Priority: 1})
	if !errors.Is(err, ErrNilTaskHandler) {
		t.Fatalf("Submit error = %v, want %v", err, ErrNilTaskHandler)
	}
}

func waitForResultCount(t *testing.T, s *Scheduler, want int) {
	t.Helper()

	deadline := time.After(time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		if s.ResultCount() == want {
			return
		}

		select {
		case <-deadline:
			t.Fatalf("timed out waiting for %d results, got %d", want, s.ResultCount())
		case <-ticker.C:
		}
	}
}
