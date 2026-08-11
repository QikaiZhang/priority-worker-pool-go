package scheduler

import "context"

// Shutdown 停止接收新任务，排空队列，等待 worker 和 collector 退出。
func (s *Scheduler) Shutdown(ctx context.Context) (map[string]TaskResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	s.Start()
	s.stopAccepting()
	s.requestDrain()

	if err := waitForDone(ctx, s.dispatcherDone); err != nil {
		s.rootCancel()
		return s.ResultsSnapshot(), err
	}

	if err := waitForDone(ctx, s.collectorDone); err != nil {
		s.rootCancel()
		return s.ResultsSnapshot(), err
	}

	s.rootCancel()
	return s.ResultsSnapshot(), nil
}
