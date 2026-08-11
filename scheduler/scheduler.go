package scheduler

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	// ErrInvalidWorkerCount 表示 worker 数量非法。
	ErrInvalidWorkerCount = errors.New("worker count must be greater than zero")

	// ErrSchedulerStopped 表示调度器已经停止接收新任务。
	ErrSchedulerStopped = errors.New("scheduler has stopped")

	// ErrNilTaskHandler 表示任务没有可执行函数。
	ErrNilTaskHandler = errors.New("task handler must not be nil")
)

// Scheduler 统一托管任务调度需要的资源。
// 阶段 6 已接入完整优雅关闭生命周期。
type Scheduler struct {
	// TODO(你手写): 用自己的话补充：为什么调度器需要保存最大 worker 数，而不是每次提交任务时临时决定？
	maxWorkers int

	// TODO(你手写): 用自己的话补充：为什么这里从阶段 1 的 pendingTasks 切片升级成 PriorityQueue？
	taskQueue *PriorityQueue

	// TODO(你手写): 用自己的话补充：taskChan 为什么只承接“已调度任务”，而不是直接替代优先级队列？
	taskChan chan *Task

	// wakeDispatcher 用来唤醒空队列等待中的 dispatcher，避免空转消耗 CPU。
	wakeDispatcher chan struct{}

	// drainDispatcher 通知 dispatcher 排空队列后退出。
	drainDispatcher chan struct{}

	// rootCtx 是全局取消根节点。
	rootCtx    context.Context
	rootCancel context.CancelFunc

	// resultChan 承接 worker 执行后的结果。
	resultChan chan TaskResult

	// results 保存收集器聚合后的任务结果。
	results   map[string]TaskResult
	resultsMu sync.Mutex

	dispatcherOnce    sync.Once
	dispatcherDone    chan struct{}
	lifecycleMu       sync.Mutex
	dispatcherStarted bool
	acceptingTasks    bool
	drainOnce         sync.Once

	workersOnce   sync.Once
	workersDone   sync.WaitGroup
	collectorOnce sync.Once
	collectorDone chan struct{}
}

// NewScheduler 创建调度器骨架，当前阶段不会启动 goroutine。
func NewScheduler(maxWorkers int) (*Scheduler, error) {
	if maxWorkers <= 0 {
		return nil, ErrInvalidWorkerCount
	}

	rootCtx, rootCancel := context.WithCancel(context.Background())

	return &Scheduler{
		maxWorkers:      maxWorkers,
		taskQueue:       NewPriorityQueue(),
		taskChan:        make(chan *Task, maxWorkers),
		resultChan:      make(chan TaskResult, maxWorkers),
		wakeDispatcher:  make(chan struct{}, 1),
		drainDispatcher: make(chan struct{}),
		rootCtx:         rootCtx,
		rootCancel:      rootCancel,
		results:         make(map[string]TaskResult),
		dispatcherDone:  make(chan struct{}),
		acceptingTasks:  true,
		collectorDone:   make(chan struct{}),
	}, nil
}

// Submit 把任务提交到优先级队列，等待 dispatcher 分发。
func (s *Scheduler) Submit(task *Task) error {
	select {
	case <-s.rootCtx.Done():
		return ErrSchedulerStopped
	default:
	}

	if task != nil && task.Handler == nil {
		return ErrNilTaskHandler
	}

	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()

	if !s.acceptingTasks {
		return ErrSchedulerStopped
	}

	if err := s.taskQueue.Push(task); err != nil {
		return err
	}

	s.notifyDispatcher()
	return nil
}

// Start 启动 dispatcher、worker pool 和结果收集器。
func (s *Scheduler) Start() {
	s.StartWorkers()
	s.StartDispatcher()
}

// StartDispatcher 启动调度协程，把优先级队列中的任务送入 taskChan。
func (s *Scheduler) StartDispatcher() {
	s.dispatcherOnce.Do(func() {
		s.lifecycleMu.Lock()
		s.dispatcherStarted = true
		s.lifecycleMu.Unlock()

		go s.dispatch()
	})
}

// StopDispatcher 立即取消 rootCtx 并停止 dispatcher。
func (s *Scheduler) StopDispatcher() {
	s.stopAccepting()
	s.rootCancel()

	s.lifecycleMu.Lock()
	started := s.dispatcherStarted
	done := s.dispatcherDone
	s.lifecycleMu.Unlock()

	if started {
		<-done
	}
}

// TaskChan 返回 dispatcher 分发后的只读任务通道。
func (s *Scheduler) TaskChan() <-chan *Task {
	return s.taskChan
}

// ResultsSnapshot 返回当前已收集结果的快照。
func (s *Scheduler) ResultsSnapshot() map[string]TaskResult {
	s.resultsMu.Lock()
	defer s.resultsMu.Unlock()

	results := make(map[string]TaskResult, len(s.results))
	for taskID, result := range s.results {
		results[taskID] = result
	}
	return results
}

// MaxWorkers 返回配置的 worker 上限。
func (s *Scheduler) MaxWorkers() int {
	return s.maxWorkers
}

// PendingCount 返回当前队列中的任务数量。
func (s *Scheduler) PendingCount() int {
	return s.taskQueue.Len()
}

// ResultCount 返回当前已收集的结果数量。
func (s *Scheduler) ResultCount() int {
	s.resultsMu.Lock()
	defer s.resultsMu.Unlock()

	return len(s.results)
}

func (s *Scheduler) dispatch() {
	defer close(s.taskChan)
	defer close(s.dispatcherDone)

	for {
		select {
		case <-s.rootCtx.Done():
			return
		default:
		}

		task, ok := s.taskQueue.Pop()
		if !ok {
			select {
			case <-s.rootCtx.Done():
				return
			case <-s.drainDispatcher:
				return
			case <-s.wakeDispatcher:
				continue
			}
		}

		select {
		case <-s.rootCtx.Done():
			return
		case s.taskChan <- task:
		}
	}
}

func (s *Scheduler) notifyDispatcher() {
	select {
	case s.wakeDispatcher <- struct{}{}:
	default:
	}
}

func (s *Scheduler) stopAccepting() {
	s.lifecycleMu.Lock()
	s.acceptingTasks = false
	s.lifecycleMu.Unlock()
}

func (s *Scheduler) requestDrain() {
	s.drainOnce.Do(func() {
		close(s.drainDispatcher)
		s.notifyDispatcher()
	})
}

func waitForDone(ctx context.Context, done <-chan struct{}) error {
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func panicToError(value any) error {
	return fmt.Errorf("task panic: %v", value)
}
