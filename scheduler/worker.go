package scheduler

import (
	"context"
	"time"
)

// StartWorkers 启动固定数量的 worker 和结果收集器。
func (s *Scheduler) StartWorkers() {
	s.collectorOnce.Do(func() {
		go s.collectResults()
	})

	s.workersOnce.Do(func() {
		s.workersDone.Add(s.maxWorkers)
		for workerID := 0; workerID < s.maxWorkers; workerID++ {
			go s.worker(workerID)
		}

		go func() {
			s.workersDone.Wait()
			close(s.resultChan)
		}()
	})
}

// WaitResults 等待结果收集器退出，并返回最终结果快照。
func (s *Scheduler) WaitResults() map[string]TaskResult {
	<-s.collectorDone
	return s.ResultsSnapshot()
}

func (s *Scheduler) worker(workerID int) {
	defer s.workersDone.Done()

	for task := range s.taskChan {
		_ = workerID // 预留给日志或指标。
		taskCtx, cancel := s.contextForTask(task)
		s.resultChan <- executeTask(taskCtx, task)
		cancel()
	}
}

func (s *Scheduler) contextForTask(task *Task) (context.Context, context.CancelFunc) {
	if task.Timeout > 0 {
		// TODO(你手写): 用自己的话补充：为什么任务级 timeout 要从 rootCtx 派生？
		return context.WithTimeout(s.rootCtx, task.Timeout)
	}

	// TODO(你手写): 用自己的话补充：没有 timeout 的任务为什么仍然要从 rootCtx 派生？
	return context.WithCancel(s.rootCtx)
}

func executeTask(ctx context.Context, task *Task) (result TaskResult) {
	result = TaskResult{
		TaskID:     task.ID,
		FinishedAt: time.Now(),
	}

	defer func() {
		if value := recover(); value != nil {
			result.Err = panicToError(value)
			result.FinishedAt = time.Now()
		}
	}()

	value, err := task.Handler(ctx)
	result.Value = value
	result.Err = err
	result.FinishedAt = time.Now()
	return result
}

func (s *Scheduler) collectResults() {
	defer close(s.collectorDone)

	for result := range s.resultChan {
		s.resultsMu.Lock()
		s.results[result.TaskID] = result
		s.resultsMu.Unlock()
	}
}
