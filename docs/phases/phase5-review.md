# 阶段 5 复盘与提问

## 本阶段思考

### 1. 我理解的核心机制

`rootCtx` 是整个调度器的取消根节点。每个任务执行前都会从 `rootCtx` 派生自己的任务 context：有 `Timeout` 就用 `context.WithTimeout`，没有 timeout 就用 `context.WithCancel`。父 context 取消时，所有子 context 都会收到取消信号。

### 2. 我踩的坑/差点写错的地方

1. context 不是 goroutine killer。任务必须主动监听 `ctx.Done()` 才能及时退出。
2. `WithTimeout` 返回的 `cancel` 必须调用，否则定时器资源会滞留到超时时间结束。
3. 任务超时和全局关闭是两种不同错误：前者通常是 `context.DeadlineExceeded`，后者通常是 `context.Canceled`。
4. 不要在 worker 中继续用 `context.Background()`，否则根取消链路会断掉。

### 3. 如果让我重新设计，我会怎么优化

如果任务函数可能不遵守 context，可以把任务执行放到单独 goroutine，再用 select 等待 handler 返回或 ctx 取消。但这只能让 worker 不阻塞，不能真正停止不协作的任务 goroutine，还会引入泄漏风险。本项目先坚持协作式取消。

### 4. 面试口述话术

我用根 context 管理调度器生命周期，每个任务执行前基于根 context 派生任务级 context。如果任务配置了 timeout，就使用 `context.WithTimeout`；否则使用 `context.WithCancel`。这样全局取消会传播到所有运行中任务，单个任务也能因为超时独立取消。任务函数通过监听 `ctx.Done()` 主动退出。

## 必答复盘问题

### 问题 1：context 的本质是什么？是定时器吗？

参考回答：context 是取消信号、截止时间和请求级值的传播载体，不只是定时器。`WithTimeout` 内部会带定时能力，但 context 的核心作用是跨 API 传递取消和 deadline。

你的回答：

> TODO(你手写):

### 问题 2：忘记调用 cancel 会造成什么问题？

参考回答：`WithTimeout` 或 `WithCancel` 创建的子 context 可能持有关联资源，比如定时器、父子关系引用。忘记 cancel 会让这些资源更晚释放。

你的回答：

> TODO(你手写):

### 问题 3：为什么 context 不能强制杀死 goroutine？

参考回答：Go 没有安全的外部杀 goroutine 机制。context 只关闭 `Done()` channel 并记录错误，goroutine 必须自己检查这个信号并返回。

你的回答：

> TODO(你手写):
