package scheduler

import "testing"

func TestPriorityQueuePopsLowestPriorityValueFirst(t *testing.T) {
	q := NewPriorityQueue()

	tasks := []*Task{
		{ID: "middle", Priority: 5},
		{ID: "highest", Priority: 1},
		{ID: "lowest", Priority: 9},
	}

	for _, task := range tasks {
		if err := q.Push(task); err != nil {
			t.Fatalf("Push(%q) returned error: %v", task.ID, err)
		}
	}

	wantOrder := []string{"highest", "middle", "lowest"}
	for _, wantID := range wantOrder {
		got, ok := q.Pop()
		if !ok {
			t.Fatalf("Pop() ok = false, want task %q", wantID)
		}
		if got.ID != wantID {
			t.Fatalf("Pop() ID = %q, want %q", got.ID, wantID)
		}
	}
}

func TestPriorityQueuePopEmpty(t *testing.T) {
	q := NewPriorityQueue()

	got, ok := q.Pop()
	if ok {
		t.Fatalf("Pop() ok = true, got task %+v", got)
	}
	if got != nil {
		t.Fatalf("Pop() task = %+v, want nil", got)
	}
}

func TestPriorityQueueRejectsNilTask(t *testing.T) {
	q := NewPriorityQueue()

	if err := q.Push(nil); err == nil {
		t.Fatal("Push(nil) returned nil error")
	}
}
