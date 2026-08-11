package scheduler

import (
	"context"
	"testing"
	"time"
)

func TestSubmitQueuesTask(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	if err := s.Submit(&Task{ID: "task-1", Priority: 1, Handler: noopHandler}); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	if s.PendingCount() != 1 {
		t.Fatalf("PendingCount() = %d, want 1", s.PendingCount())
	}
}

func TestDispatcherDeliversHighestPriorityTaskFirst(t *testing.T) {
	s, err := NewScheduler(3)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}
	defer s.StopDispatcher()

	tasks := []*Task{
		{ID: "middle", Priority: 5, Handler: noopHandler},
		{ID: "highest", Priority: 1, Handler: noopHandler},
		{ID: "lowest", Priority: 9, Handler: noopHandler},
	}
	for _, task := range tasks {
		if err := s.Submit(task); err != nil {
			t.Fatalf("Submit(%q) returned error: %v", task.ID, err)
		}
	}

	s.StartDispatcher()

	wantOrder := []string{"highest", "middle", "lowest"}
	for _, wantID := range wantOrder {
		got := readTask(t, s.TaskChan())
		if got.ID != wantID {
			t.Fatalf("dispatched task ID = %q, want %q", got.ID, wantID)
		}
	}
}

func TestDispatcherWaitsForSubmittedTask(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}
	defer s.StopDispatcher()

	s.StartDispatcher()

	if err := s.Submit(&Task{ID: "late-task", Priority: 1, Handler: noopHandler}); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	got := readTask(t, s.TaskChan())
	if got.ID != "late-task" {
		t.Fatalf("dispatched task ID = %q, want late-task", got.ID)
	}
}

func TestStopDispatcherClosesTaskChan(t *testing.T) {
	s, err := NewScheduler(1)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	s.StartDispatcher()
	s.StopDispatcher()

	_, ok := <-s.TaskChan()
	if ok {
		t.Fatal("TaskChan is open after StopDispatcher")
	}
}

func readTask(t *testing.T, taskChan <-chan *Task) *Task {
	t.Helper()

	select {
	case task, ok := <-taskChan:
		if !ok {
			t.Fatal("TaskChan closed before task was dispatched")
		}
		return task
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for dispatched task")
		return nil
	}
}

func noopHandler(ctx context.Context) (any, error) {
	return nil, nil
}
