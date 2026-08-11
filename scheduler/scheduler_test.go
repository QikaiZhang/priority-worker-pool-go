package scheduler

import "testing"

func TestNewScheduler(t *testing.T) {
	s, err := NewScheduler(3)
	if err != nil {
		t.Fatalf("NewScheduler returned error: %v", err)
	}

	if s.MaxWorkers() != 3 {
		t.Fatalf("MaxWorkers() = %d, want 3", s.MaxWorkers())
	}

	if s.PendingCount() != 0 {
		t.Fatalf("PendingCount() = %d, want 0", s.PendingCount())
	}
}

func TestNewSchedulerRejectsInvalidWorkerCount(t *testing.T) {
	_, err := NewScheduler(0)
	if err == nil {
		t.Fatal("NewScheduler(0) returned nil error")
	}
}
