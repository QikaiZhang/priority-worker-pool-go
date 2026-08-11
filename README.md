# priority-worker-pool-go

一个用 Go 实现的优先级并发任务调度器。项目覆盖优先级队列、固定 Worker Pool、任务超时、context 取消传播、结果收集、panic 隔离和优雅关闭。

这个仓库也是一个分阶段学习项目：每个阶段都有独立分支、实现代码、Changelog、复盘问题和学习文档。

## 功能特性

1. 支持提交带优先级的任务，`Priority` 数值越小越优先执行。
2. 使用 `container/heap` 实现优先级队列。
3. 使用 `sync.Mutex` 保护队列并发访问。
4. 使用固定 Worker Pool 控制最大并发数。
5. 使用 `context.WithTimeout` 支持任务级超时。
6. 支持根 context 取消传播到运行中任务。
7. worker 内部 recover，单个任务 panic 不会打崩调度器。
8. 使用 `resultChan` 和 collector 汇总任务结果。
9. 支持 `Shutdown(ctx)` 优雅关闭。
10. 支持 `SIGINT/SIGTERM` 信号触发关闭。

## 架构

```text
Submit
  -> PriorityQueue
  -> Dispatcher
  -> taskChan
  -> Worker Pool
  -> resultChan
  -> Result Collector
  -> ResultsSnapshot / Shutdown result
```

关闭链路：

```text
Shutdown
  -> 停止接收新任务
  -> Dispatcher 排空队列
  -> close(taskChan)
  -> Worker 退出
  -> close(resultChan)
  -> Collector 退出
  -> 返回结果
```

## 快速示例

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/QikaiZhang/priority-worker-pool-go/scheduler"
)

func main() {
	s, err := scheduler.NewScheduler(2)
	if err != nil {
		panic(err)
	}

	_ = s.Submit(&scheduler.Task{
		ID:       "high",
		Priority: 1,
		Timeout:  time.Second,
		Handler: func(ctx context.Context) (any, error) {
			return "high priority result", nil
		},
	})

	_ = s.Submit(&scheduler.Task{
		ID:       "low",
		Priority: 10,
		Timeout:  time.Second,
		Handler: func(ctx context.Context) (any, error) {
			return "low priority result", nil
		},
	})

	results, err := s.Shutdown(context.Background())
	if err != nil {
		panic(err)
	}

	for taskID, result := range results {
		fmt.Printf("%s: value=%v err=%v\n", taskID, result.Value, result.Err)
	}
}
```

注意：`Shutdown(ctx)` 会自动启动调度器、停止接收新任务、排空队列并等待结果。任务取消是协作式的，任务函数需要主动监听 `ctx.Done()` 才能及时响应超时或全局取消。

## 核心 API

### `NewScheduler`

```go
s, err := scheduler.NewScheduler(maxWorkers)
```

创建调度器。`maxWorkers` 必须大于 0。

### `Submit`

```go
err := s.Submit(&scheduler.Task{
	ID:       "task-id",
	Priority: 1,
	Timeout:  time.Second,
	Handler:  handler,
})
```

提交任务到优先级队列。`Handler` 不能为空。

### `Start`

```go
s.Start()
```

启动 dispatcher、worker pool 和结果收集器。多数简单场景可以不手动调用，因为 `Shutdown` 会自动调用 `Start`。

### `Shutdown`

```go
results, err := s.Shutdown(ctx)
```

停止接收新任务，排空队列，等待 worker 和 collector 退出，最后返回结果快照。

### `ShutdownOnSignal`

```go
errCh := s.ShutdownOnSignal(ctx)
```

默认监听 `SIGINT` 和 `SIGTERM`。收到信号后触发 `Shutdown(ctx)`。

## 项目结构

```text
.
├── scheduler/
│   ├── task.go              # Task / TaskResult
│   ├── priority_queue.go    # heap 优先级队列
│   ├── scheduler.go         # Scheduler、Submit、Dispatcher
│   ├── worker.go            # Worker Pool、任务执行、结果收集
│   ├── shutdown.go          # 优雅关闭
│   └── signal.go            # 信号监听
├── docs/
│   ├── roadmap.md           # 分阶段学习路线
│   ├── ai_develop_readme.md # AI + 人工开发过程档案
│   └── phases/              # 每阶段 Changelog、复盘、学习文档
├── go.mod
└── README.md
```

## 运行测试

```bash
go test ./...
go test -race ./...
```

如果本地 Go build cache 权限受限：

```bash
mkdir -p .cache/go-build
GOCACHE=$(pwd)/.cache/go-build go test ./...
GOCACHE=$(pwd)/.cache/go-build go test -race ./...
```

## 阶段分支

```text
main
phase/2-priority-queue
phase/3-dispatcher
phase/4-worker-pool
phase/5-context-timeout
phase/6-graceful-shutdown
```

每个阶段都基于上一个阶段继续开发，适合逐步 review 学习。

## 学习文档

1. [分阶段开发路线](docs/roadmap.md)
2. [AI 辅助开发档案](docs/ai_develop_readme.md)
3. [阶段 1 文档](docs/phases/phase1-study-notes.md)
4. [阶段 2 文档](docs/phases/phase2-study-notes.md)
5. [阶段 3 文档](docs/phases/phase3-study-notes.md)
6. [阶段 4 文档](docs/phases/phase4-study-notes.md)
7. [阶段 5 文档](docs/phases/phase5-study-notes.md)
8. [阶段 6 文档](docs/phases/phase6-study-notes.md)

## 可继续优化

1. 增加 `cmd/scheduler-demo` 示例程序。
2. 同优先级任务支持 FIFO。
3. 增加任务状态：queued、running、succeeded、failed、canceled。
4. 增加指标：队列长度、成功数、失败数、平均耗时。
