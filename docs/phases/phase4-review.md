# 阶段 4 复盘与提问

## 本阶段思考

### 1. 我理解的核心机制

Worker Pool 的核心是固定启动 N 个 goroutine，让它们共同消费同一个 `taskChan`。这样任务数量再多，也不会无限创建 goroutine，最大并发数被 `maxWorkers` 限住。

### 2. 我踩的坑/差点写错的地方

1. 不能让每个任务都 `go func()`，否则任务一多就会 goroutine 爆炸。
2. `resultChan` 不能由 worker 自己关闭，因为多个 worker 同时发送，谁关闭都可能导致其他 worker 向已关闭 channel 发送。
3. `resultChan` 应该在所有 worker 退出后统一关闭。
4. 结果 map 需要加锁，因为 collector 和测试读取可能并发发生。
5. worker 内部必须 recover，否则一个任务 panic 会让整个 worker goroutine 退出。

### 3. 如果让我重新设计，我会怎么优化

如果结果需要保留提交顺序，可以把结果 map 改成 slice 或同时维护 `[]TaskResult`。如果任务 ID 可能重复，则不能只用 `map[string]TaskResult`。

### 4. 面试口述话术

我用固定 Worker Pool 控制最大并发。Dispatcher 把任务送入 `taskChan` 后，N 个 worker 共同消费这个 channel。每个 worker 执行任务后把 `TaskResult` 发到 `resultChan`，由单独 collector 聚合结果。`resultChan` 的关闭由等待所有 worker 结束的 goroutine 负责，避免多个 worker 竞争关闭 channel。

## 必答复盘问题

### 问题 1：如果不限制 worker 数量，大量任务提交会发生什么？

参考回答：每个任务都启动 goroutine 会导致 goroutine 数量失控，占用大量内存和调度资源，严重时会拖垮进程。

你的回答：

> TODO(你手写):

### 问题 2：为什么结果要单独 channel 收集，不直接打印？

参考回答：直接打印会把执行逻辑和输出逻辑耦合，无法统一测试、统计、返回 API 或做错误处理。`resultChan` 可以把 worker 和 collector 解耦。

你的回答：

> TODO(你手写):

### 问题 3：为什么不能让任意一个 worker 关闭 `resultChan`？

参考回答：因为多个 worker 都可能还在发送结果。某个 worker 提前关闭后，其他 worker 再发送就会 panic。正确做法是等所有 worker 退出后统一关闭。

你的回答：

> TODO(你手写):
