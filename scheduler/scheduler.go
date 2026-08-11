package scheduler

import "errors"

var (
	// ErrInvalidWorkerCount 表示 worker 数量非法。
	ErrInvalidWorkerCount = errors.New("worker count must be greater than zero")
)

// Scheduler 统一托管任务调度需要的资源。
// 阶段 2 已接入优先级队列；channel、context、worker 生命周期后续再加。
type Scheduler struct {
	// TODO(你手写): 用自己的话补充：为什么调度器需要保存最大 worker 数，而不是每次提交任务时临时决定？
	maxWorkers int

	// TODO(你手写): 用自己的话补充：为什么这里从阶段 1 的 pendingTasks 切片升级成 PriorityQueue？
	taskQueue *PriorityQueue
}

// NewScheduler 创建调度器骨架，当前阶段不会启动 goroutine。
func NewScheduler(maxWorkers int) (*Scheduler, error) {
	if maxWorkers <= 0 {
		return nil, ErrInvalidWorkerCount
	}

	return &Scheduler{
		maxWorkers: maxWorkers,
		taskQueue:  NewPriorityQueue(),
	}, nil
}

// MaxWorkers 返回配置的 worker 上限。
func (s *Scheduler) MaxWorkers() int {
	return s.maxWorkers
}

// PendingCount 返回当前队列中的任务数量。
func (s *Scheduler) PendingCount() int {
	return s.taskQueue.Len()
}
