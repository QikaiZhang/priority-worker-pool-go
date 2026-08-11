package scheduler

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// ShutdownOnSignal 监听系统信号，收到信号后触发 Shutdown。
func (s *Scheduler) ShutdownOnSignal(ctx context.Context, signals ...os.Signal) <-chan error {
	if ctx == nil {
		ctx = context.Background()
	}

	if len(signals) == 0 {
		signals = []os.Signal{syscall.SIGINT, syscall.SIGTERM}
	}

	errCh := make(chan error, 1)
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, signals...)

	go func() {
		defer close(errCh)
		defer signal.Stop(signalCh)

		select {
		case <-ctx.Done():
			errCh <- ctx.Err()
		case <-signalCh:
			_, err := s.Shutdown(ctx)
			errCh <- err
		}
	}()

	return errCh
}
