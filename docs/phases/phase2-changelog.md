# 阶段 2 Changelog

## 新增能力

1. 新增 `scheduler.PriorityQueue`，对外提供并发安全的 `Push`、`Pop`、`Len`。
2. 新增底层 `taskHeap`，实现 `container/heap` 需要的 5 个接口方法。
3. 明确优先级规则：`Priority` 数值越小，任务越优先出队。
4. `Scheduler` 从阶段 1 的占位切片升级为 `taskQueue *PriorityQueue`。
5. 新增优先级队列单元测试，验证弹出顺序、空队列和 nil task。

## 手写核心代码行数

本阶段真正必须手写的是 `scheduler/priority_queue.go` 中 `taskHeap` 的 5 个方法：

1. `Len`
2. `Less`
3. `Swap`
4. `Push`
5. `Pop`

建议你做一次练习：先读懂当前实现，然后把这 5 个方法删掉重写。不要背代码，要能解释每一行为什么存在。

## 解决的问题

1. 普通切片只能按插入顺序存任务，无法动态维护最高优先级任务。
2. `container/heap` 可以用 `O(log n)` 的成本维护优先级队列。
3. `sync.Mutex` 保护队列，避免后续多个 goroutine 同时入队/出队造成数据竞争。

## 遗留待优化点

1. 同优先级任务目前不保证 FIFO。后续如果需要公平性，可以给 `Task` 增加递增序号。
2. 当前 `Scheduler` 还没有 `Submit`，阶段 3 会把提交逻辑接到 `PriorityQueue.Push`。
3. 当前 `Pop` 是立即返回，阶段 3 调度循环需要处理空队列时的等待策略，避免 CPU 空转。
