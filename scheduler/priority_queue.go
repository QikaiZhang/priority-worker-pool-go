package scheduler

import (
	"container/heap"
	"errors"
	"sync"
)

var (
	// ErrNilTask 表示不能把 nil 任务放进队列。
	ErrNilTask = errors.New("task must not be nil")
)

// PriorityQueue 是并发安全的优先级任务队列。
type PriorityQueue struct {
	mu    sync.Mutex
	items taskHeap
}

// NewPriorityQueue 创建空优先级队列。
func NewPriorityQueue() *PriorityQueue {
	q := &PriorityQueue{
		items: make(taskHeap, 0),
	}
	heap.Init(&q.items)
	return q
}

// Push 把任务放入队列。
func (q *PriorityQueue) Push(task *Task) error {
	if task == nil {
		return ErrNilTask
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	heap.Push(&q.items, task)
	return nil
}

// Pop 取出优先级最高的任务。
func (q *PriorityQueue) Pop() (*Task, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.items.Len() == 0 {
		return nil, false
	}

	task, ok := heap.Pop(&q.items).(*Task)
	if !ok {
		return nil, false
	}

	return task, true
}

// Len 返回队列中的任务数量。
func (q *PriorityQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()

	return q.items.Len()
}

// taskHeap 是 container/heap 使用的底层堆。
//
// 核心手写区：阶段 2 你必须能默写下面 5 个方法。
// 约定：Priority 数值越小，任务越优先执行。
type taskHeap []*Task

// Len 是 heap.Interface 必需方法。
func (h taskHeap) Len() int {
	// TODO(你手写): 用自己的话补充：Len 为什么不需要加锁？锁为什么放在 PriorityQueue 外层？
	return len(h)
}

// Less 决定堆里的任务排序规则。
func (h taskHeap) Less(i, j int) bool {
	// TODO(你手写): 这是阶段 2 最重要的一行。解释为什么 < 表示小 Priority 先出队。
	return h[i].Priority < h[j].Priority
}

// Swap 交换两个任务的位置。
func (h taskHeap) Swap(i, j int) {
	// TODO(你手写): 解释 heap 调整结构时为什么需要频繁交换元素。
	h[i], h[j] = h[j], h[i]
}

// Push 是 heap 调用的底层追加方法。
func (h *taskHeap) Push(x any) {
	// TODO(你手写): 注意这里是给 container/heap 调用的底层 Push，不是 PriorityQueue.Push。
	*h = append(*h, x.(*Task))
}

// Pop 是 heap 调用的底层删除方法。
func (h *taskHeap) Pop() any {
	// TODO(你手写): 注意 container/heap 会先把堆顶移动到切片末尾，再调用这个 Pop。
	old := *h
	n := len(old)
	task := old[n-1]
	*h = old[:n-1]
	return task
}
