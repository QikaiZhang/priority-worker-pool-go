# 阶段 4 学习技术文档

## 本阶段目标

阶段 4 把任务从“被调度”推进到“被执行并收集结果”。

任务流向变成：

```text
Submit -> PriorityQueue -> Dispatcher -> taskChan -> Worker Pool -> resultChan -> Collector
```

## 为什么需要 Worker Pool

如果每来一个任务就启动一个 goroutine：

```go
go task.Handler(ctx)
```

任务数量一多，goroutine 数量会失控。Worker Pool 的做法是固定启动 N 个 worker：

```go
for i := 0; i < maxWorkers; i++ {
	go worker(i)
}
```

所有 worker 共同消费 `taskChan`。这样同一时间最多只有 N 个任务在执行。

## worker 的职责

worker 只做三件事：

1. 从 `taskChan` 读取任务。
2. 执行任务函数。
3. 把 `TaskResult` 发送到 `resultChan`。

worker 不负责排序，不负责收集结果，也不负责关闭整个调度器。

## resultChan 的职责

`resultChan` 是 worker 和 collector 之间的数据通道。

worker 是生产者：

```go
resultChan <- result
```

collector 是消费者：

```go
for result := range resultChan {
	results[result.TaskID] = result
}
```

这种设计让执行逻辑和结果聚合解耦。

## channel 关闭顺序

本阶段的关闭链路是：

```text
StopDispatcher -> close(taskChan) -> worker range 退出 -> close(resultChan) -> collector range 退出
```

注意：`resultChan` 不能由任意 worker 关闭。因为多个 worker 都会发送结果，必须等所有 worker 全部退出后，再由统一 goroutine 关闭。

## panic recover 的意义

任务函数是外部传入的，可能 panic。如果不 recover，worker goroutine 会直接退出，严重时可能导致任务丢失。

本阶段把 panic 转成错误：

```go
defer func() {
	if value := recover(); value != nil {
		result.Err = panicToError(value)
	}
}()
```

这样单个任务失败不会影响整个 Worker Pool。

## 值得关注的设计边界

1. Dispatcher 决定任务顺序。
2. Worker Pool 控制并发执行。
3. Collector 统一保存结果。
4. channel 的关闭必须由“知道所有发送者已经退出”的一方执行。

## 下一阶段预告

阶段 5 会把 `context.Background()` 替换为任务级上下文：

```text
rootCtx -> context.WithTimeout -> task Handler
```

届时任务会支持超时取消和全局取消传播。
