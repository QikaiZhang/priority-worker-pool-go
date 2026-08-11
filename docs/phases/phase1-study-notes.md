# 阶段 1 学习技术文档

## 核心设计思路

阶段 1 的关键不是“写很多代码”，而是把未来并发调度器的领域模型定清楚。

调度器后续会做五件事：

1. 接收任务。
2. 按优先级排序。
3. 限制并发执行。
4. 控制超时和取消。
5. 收集结果。

所以第一阶段至少要有三个模型：

1. `Task`：描述任务本身。
2. `TaskResult`：描述任务执行后的结果。
3. `Scheduler`：描述调度器拥有的资源。

## 为什么 `TaskFunc` 接收 `context.Context`

虽然阶段 1 还不实现超时，但函数签名提前接收 `context.Context` 是为了给阶段 5 留出取消通道。Go 不能强制杀死一个 goroutine，任务函数需要主动检查 `ctx.Done()`，然后自己退出。

如果写成：

```go
func() (any, error)
```

后续任务内部就无法感知超时或全局关闭。

当前设计：

```go
type TaskFunc func(ctx context.Context) (any, error)
```

这个签名让任务逻辑未来可以写：

```go
select {
case <-ctx.Done():
	return nil, ctx.Err()
default:
	// do work
}
```

## 为什么 `TaskResult` 要独立存在

worker 的职责是执行任务，不应该负责打印、保存或统计结果。把结果放进 `TaskResult` 后，后续可以统一发送到 `resultChan`，由收集器统一处理。

这是一种生产者消费者模型：

1. worker 是结果生产者。
2. result collector 是结果消费者。
3. `TaskResult` 是两者之间的数据契约。

## 为什么 `Scheduler` 要统一管理资源

并发程序最大的风险通常不是语法，而是生命周期混乱。

后续 `Scheduler` 会统一管理：

1. 优先级队列。
2. `taskChan`。
3. `resultChan`。
4. worker 数量。
5. 根 `context` 和取消函数。
6. shutdown 状态。

这些资源如果散落在不同函数里，关闭顺序会很难保证。统一放在 `Scheduler` 中，才能在 `Shutdown` 里按顺序停止提交、停止调度、等待 worker、关闭结果通道。

## 值得关注的设计原则

1. 先建模，再并发。模型错了，并发只会放大问题。
2. 任务输入和任务输出分离，方便测试和结果汇总。
3. 调度器统一托管资源，后续才能做优雅关闭。
4. 阶段 1 不写 goroutine，是为了避免提前混入生命周期问题。

## 下一阶段预告

阶段 2 会实现优先级队列。你必须手写 `container/heap` 的五个接口：

1. `Len`
2. `Less`
3. `Swap`
4. `Push`
5. `Pop`

其中最重要的是 `Less`，它决定优先级排序规则。
