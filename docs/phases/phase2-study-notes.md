# 阶段 2 学习技术文档

## 本阶段目标

阶段 2 解决一个问题：任务已经有了 `Priority` 字段，如何保证每次都能取出最高优先级任务？

普通切片的问题是：插入简单，但每次找最高优先级都要遍历。优先级队列的目标是让“插入任务”和“取出最高优先级任务”都保持稳定的较低成本。

## 为什么用堆

堆是一种适合实现优先级队列的数据结构。

在 Go 中，标准库 `container/heap` 提供堆调整算法，但它不知道你的业务对象是什么，也不知道什么叫优先级。你必须告诉它：

1. 当前有多少元素：`Len`
2. 哪个元素应该排在前面：`Less`
3. 如何交换两个元素：`Swap`
4. 如何追加一个元素：`Push`
5. 如何删除最后一个元素：`Pop`

## 本项目的优先级规则

本项目约定：

```go
Priority 数值越小，优先级越高
```

所以核心排序逻辑是：

```go
return h[i].Priority < h[j].Priority
```

如果任务优先级是 `1`、`5`、`9`，出队顺序应该是：

```text
1 -> 5 -> 9
```

## 最容易混淆的 Push 和 Pop

你写的 `Push` 和 `Pop` 不是给业务代码直接调用的完整队列操作，而是给标准库 `container/heap` 调用的底层接口。

业务代码应该调用：

```go
heap.Push(&h, task)
heap.Pop(&h)
```

而不是直接调用：

```go
h.Push(task)
h.Pop()
```

原因是标准库函数会在调用你写的底层方法前后维护堆结构。

## 为什么锁放在 `PriorityQueue`

`taskHeap` 只负责实现堆接口，不负责并发安全。并发安全放在外层 `PriorityQueue`：

```go
q.mu.Lock()
defer q.mu.Unlock()
heap.Push(&q.items, task)
```

这样锁住的是一次完整业务操作。后续多个 goroutine 同时提交任务或调度任务时，不会同时修改底层切片。

## 设计思路

本阶段用了两层结构：

1. `taskHeap`：只关心堆算法需要的接口。
2. `PriorityQueue`：只关心业务侧安全调用和错误处理。

这种分层能让代码职责更清楚：底层数据结构保持简单，外层队列负责并发边界。

## 下一阶段预告

阶段 3 会实现 `Submit` 和 Dispatcher。

任务流向会变成：

```text
Submit -> PriorityQueue -> Dispatcher -> taskChan
```

Dispatcher 会反复从优先级队列里 `Pop` 任务，然后发送给 worker 池消费。
