# 阶段 3 复盘与提问

## 本阶段思考

### 1. 我理解的核心机制

Dispatcher 是队列和 worker 之间的调度层。`Submit` 只负责把任务放入优先级队列，不直接交给 worker；dispatcher 负责从队列中取出当前最高优先级任务，再发送到 `taskChan`。

### 2. 我踩的坑/差点写错的地方

1. 空队列不能用无限循环一直 `Pop`，否则会 CPU 空转。
2. 向 `taskChan` 发送任务时要同时监听 `ctx.Done()`，否则停止时可能卡在发送上。
3. `taskChan` 不是优先级队列。任务一旦进入 channel，顺序就固定了。
4. 唤醒 dispatcher 的 channel 要用非阻塞发送，避免连续 `Submit` 时提交方被唤醒信号卡住。

### 3. 如果让我重新设计，我会怎么优化

后续可以用 `sync.Cond` 或带条件变量的队列来替代 `wakeDispatcher`。当前阶段用 channel 做唤醒，代码更直接，学习成本更低。

### 4. 面试口述话术

我把任务提交和任务执行中间加了一层 dispatcher。外部调用 `Submit` 时只进入受锁保护的优先级队列，dispatcher 协程负责按优先级取出任务并发送到 `taskChan`。这样 worker 不需要直接竞争优先级队列，调度规则集中在一个地方，也更容易控制退出。

## 必答复盘问题

### 问题 1：为什么必须单独一个 Dispatcher，不能让 worker 直接抢优先级队列？

参考回答：worker 直接抢队列会让排序、锁竞争和退出逻辑分散到多个 goroutine 中。Dispatcher 集中负责出队和分发，worker 只消费 `taskChan`，职责更清晰。

你的回答：

> TODO(你手写):

### 问题 2：Dispatcher 循环会阻塞在哪里？如何避免 CPU 空转？

参考回答：队列为空时会阻塞在 `wakeDispatcher` 或 `ctx.Done()` 上；发送任务时可能阻塞在 `taskChan`。这两个地方都用 `select` 管住退出条件。

你的回答：

> TODO(你手写):

### 问题 3：为什么高优先级任务不一定能超过已经进入 `taskChan` 的低优先级任务？

参考回答：优先级队列只管理还在队列里的任务。任务一旦被 dispatcher 发送到 channel，channel 就按发送顺序保存，后来的任务不能插队。

你的回答：

> TODO(你手写):
