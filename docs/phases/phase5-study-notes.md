# 阶段 5 学习技术文档

## 本阶段目标

阶段 5 解决任务取消问题：

```text
rootCtx -> taskCtx -> Task.Handler(ctx)
```

任务现在能感知两类取消：

1. 任务自己的超时取消。
2. 调度器根 context 的全局取消。

## rootCtx 的作用

`rootCtx` 是整个调度器的取消根节点。后续第六阶段监听 SIGINT 时，会调用 `rootCancel()`，然后取消信号会传播给 dispatcher 和所有任务子 context。

当前阶段中，`StopDispatcher()` 已经会调用 `rootCancel()`，所以可以先验证取消传播链路。

## 任务级 context

worker 执行任务前会创建任务级 context：

```go
if task.Timeout > 0 {
	return context.WithTimeout(rootCtx, task.Timeout)
}

return context.WithCancel(rootCtx)
```

这样有超时的任务能在 deadline 到达时取消；没有超时的任务也仍然挂在 rootCtx 下，可以响应全局取消。

## 为什么必须调用 cancel

`context.WithTimeout` 和 `context.WithCancel` 都会返回 `cancel` 函数。任务结束后应该调用：

```go
cancel()
```

原因是释放 context 关联资源，并从父 context 的子节点关系中尽快移除。

## context 是协作式取消

context 不会强行终止 goroutine。它只是发出信号：

```go
<-ctx.Done()
```

任务函数需要自己写：

```go
select {
case <-ctx.Done():
	return nil, ctx.Err()
default:
	// 执行业务逻辑
}
```

如果任务函数完全不检查 `ctx.Done()`，它不会因为超时自动停下。

## DeadlineExceeded 和 Canceled

常见错误有两个：

```go
context.DeadlineExceeded
context.Canceled
```

区别：

1. `DeadlineExceeded`：任务自己的 timeout 到期。
2. `Canceled`：父 context 或手动 cancel 触发取消。

测试时建议用：

```go
errors.Is(err, context.DeadlineExceeded)
errors.Is(err, context.Canceled)
```

## 下一阶段预告

阶段 6 会把当前阶段的取消链路接到系统信号和完整生命周期：

```text
SIGINT -> rootCancel -> dispatcher 退出 -> taskChan 关闭 -> worker 退出 -> resultChan 关闭 -> collector 退出
```
