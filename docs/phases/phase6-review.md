# 阶段 6 复盘与提问

## 本阶段思考

### 1. 我理解的核心机制

优雅关闭不是直接 `os.Exit`，而是按生命周期顺序关闭资源：先停止接收新任务，再让 dispatcher 排空队列，然后关闭 `taskChan`，worker 读完 channel 后退出，所有 worker 退出后关闭 `resultChan`，collector 读完结果后退出。

### 2. 我踩的坑/差点写错的地方

1. Shutdown 一开始不能立刻取消 `rootCtx`，否则运行中的任务会直接收到取消，不符合“尽量跑完存量任务”。
2. 不能由任意 worker 关闭 `resultChan`，必须等所有 worker 退出后统一关闭。
3. `Submit` 必须和 Shutdown 的停止接收状态互斥，否则 Shutdown 开始后仍可能有任务进入队列。
4. signal handler 里不要做复杂逻辑，收到信号后交给 `Shutdown` 统一处理。
5. Shutdown 需要接收外部 ctx，否则遇到不退出的任务时调用方会永久等待。

### 3. 如果让我重新设计，我会怎么优化

可以把调度器状态建模成枚举，例如 `new/running/draining/stopped`。当前项目用 `acceptingTasks` 和 channel 控制生命周期，足够支撑学习目标；如果要做生产库，状态机更清晰。

### 4. 面试口述话术

我实现了完整优雅关闭链路。收到关闭信号后，调度器先停止接收新任务，然后通知 dispatcher 排空优先级队列。队列排空后 dispatcher 关闭 `taskChan`，worker 的 range 循环自然退出。所有 worker 退出后统一关闭 `resultChan`，collector 读取完所有结果后退出并返回汇总结果。整个过程通过 context 支持关闭超时，避免永久阻塞。

## 必答复盘问题

### 问题 1：为什么不能直接 `os.Exit` 退出？

参考回答：`os.Exit` 会立即终止进程，defer 不会执行，运行中的任务结果可能丢失，channel 和资源也没有机会按顺序关闭。

你的回答：

> TODO(你手写):

### 问题 2：如何保证所有 goroutine 正常退出？

参考回答：dispatcher 关闭 `taskChan`，worker range 退出；等待所有 worker 后关闭 `resultChan`，collector range 退出；Shutdown 等待 dispatcher 和 collector 的 done channel。

你的回答：

> TODO(你手写):

### 问题 3：优雅关闭为什么不应该一开始就 cancel rootCtx？

参考回答：一开始 cancel 会让运行中的任务立刻收到取消，存量任务可能无法完成。更合理的顺序是先停止接收新任务并排空队列，等 worker 和 collector 结束后再 cancel rootCtx 做资源释放。

你的回答：

> TODO(你手写):
