# 阶段 6 学习技术文档

## 本阶段目标

阶段 6 完成生产级生命周期：

```text
停止接收新任务
-> dispatcher 排空队列
-> close(taskChan)
-> worker 退出
-> close(resultChan)
-> collector 退出
-> 返回结果
```

## Shutdown 的职责

`Shutdown(ctx)` 做五件事：

1. 启动调度器，确保 dispatcher、worker、collector 存在。
2. 停止接收新任务。
3. 通知 dispatcher 排空优先级队列。
4. 等待 dispatcher 和 collector 退出。
5. 返回结果快照。

如果传入的 `ctx` 超时，Shutdown 会调用 `rootCancel()` 并返回 ctx 错误。

## 为什么要排空队列

优雅关闭的目标不是马上停，而是不再接收新任务，并尽量处理已经提交的任务。

所以第六阶段没有在 Shutdown 一开始调用 `rootCancel()`。如果立刻 cancel，运行中任务会收到 `context.Canceled`，队列中任务也可能还没执行就被丢弃。

## channel 关闭顺序

正确顺序：

```text
dispatcher 关闭 taskChan
worker 读完 taskChan 后退出
等待所有 worker
关闭 resultChan
collector 读完 resultChan 后退出
```

谁关闭 channel，取决于谁知道“不会再有发送者”。

`taskChan` 的唯一发送者是 dispatcher，所以 dispatcher 关闭它。

`resultChan` 的发送者是多个 worker，所以不能由某个 worker 关闭。必须等所有 worker 都退出，再统一关闭。

## signal.Notify 的作用

`ShutdownOnSignal` 使用：

```go
signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)
```

收到信号后调用：

```go
s.Shutdown(ctx)
```

这样 Ctrl+C 不会直接让程序退出，而是进入完整关闭流程。

## Shutdown 和 StopDispatcher 的区别

`Shutdown` 是优雅关闭：停止接收新任务，排空队列，等待结果。

`StopDispatcher` 是立即取消：调用 `rootCancel()`，用于测试或强制停止取消传播。

这两个 API 的语义不同，不能混用。

## 最终能力清单

项目现在包含：

1. 任务模型和结果模型。
2. 并发安全优先级队列。
3. Dispatcher 调度分发。
4. 固定 Worker Pool 并发执行。
5. result channel 和 collector。
6. 任务 timeout 和 context 取消传播。
7. signal 监听和优雅关闭。

## 后续可扩展方向

1. 新增 `cmd/scheduler-demo`，做一个可运行示例。
2. 支持同优先级 FIFO。
3. 增加任务状态：queued/running/succeeded/failed/canceled。
4. 增加指标：队列长度、成功数、失败数、平均耗时。
