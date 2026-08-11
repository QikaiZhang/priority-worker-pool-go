# 阶段 3 学习技术文档

## 本阶段目标

阶段 3 把任务从“排队”推进到“被调度”。任务流向变成：

```text
Submit -> PriorityQueue -> Dispatcher -> taskChan
```

注意：本阶段仍然不执行任务。worker 池和结果收集属于阶段 4。

## Submit 的职责

`Submit` 只做两件事：

1. 把任务放进优先级队列。
2. 通知 dispatcher 有新任务。

它不直接执行任务，也不直接写入 `taskChan`。否则提交方会和调度逻辑耦合在一起，后续很难保证统一排序。

## Dispatcher 的职责

Dispatcher 是一个单独 goroutine，循环做三件事：

1. 从优先级队列 `Pop` 当前最高优先级任务。
2. 如果队列为空，就等待新任务唤醒。
3. 如果拿到任务，就发送到 `taskChan`。

核心伪代码：

```go
for {
	select {
	case <-ctx.Done():
		return
	default:
	}

	task, ok := queue.Pop()
	if !ok {
		select {
		case <-ctx.Done():
			return
		case <-wakeDispatcher:
			continue
		}
	}

	select {
	case <-ctx.Done():
		return
	case taskChan <- task:
	}
}
```

## 为什么需要 wakeDispatcher

如果队列为空时 dispatcher 继续无限循环 `Pop`，CPU 会被白白消耗。

`wakeDispatcher` 的作用是让 dispatcher 在没任务时睡眠：

```go
select {
case <-ctx.Done():
	return
case <-wakeDispatcher:
	continue
}
```

`Submit` 入队后调用 `notifyDispatcher` 唤醒它。

## 为什么通知要非阻塞

`wakeDispatcher` 是容量为 1 的 channel。只要里面已经有一个唤醒信号，就说明 dispatcher 迟早会醒，不需要再塞第二个。

所以通知逻辑写成：

```go
select {
case wakeDispatcher <- struct{}{}:
default:
}
```

这样连续提交很多任务时，提交方不会卡在通知 channel 上。

## 值得关注的设计边界

1. `PriorityQueue` 管理排序。
2. `Dispatcher` 管理出队和分发。
3. `taskChan` 管理 worker 消费顺序。
4. `Worker` 后续只需要读 `taskChan`，不需要知道 heap 和 mutex。

## 下一阶段预告

阶段 4 会新增 Worker Pool：

```text
taskChan -> Worker Pool -> resultChan -> ResultCollector
```

届时 `taskChan` 会从测试读取变成 worker 消费。
