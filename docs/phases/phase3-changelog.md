# 阶段 3 Changelog

## 新增能力

1. 新增 `Submit`，外部可以把任务提交到优先级队列。
2. 新增 `taskChan`，承接 dispatcher 分发后的任务。
3. 新增 `StartDispatcher`，启动调度协程。
4. 新增 `StopDispatcher`，停止当前阶段的 dispatcher。
5. 新增 `TaskChan`，测试和后续 worker 可以读取已调度任务。
6. 新增唤醒通道 `wakeDispatcher`，避免 dispatcher 在空队列时 CPU 空转。

## 手写核心代码行数

本阶段必须重点手写：

1. `Submit`：入队后唤醒 dispatcher。
2. `dispatch` 主循环：取队列、判断空队列、发送到 `taskChan`、监听 `ctx.Done()`。
3. `notifyDispatcher`：用非阻塞发送避免重复唤醒卡住提交方。

## 解决的问题

1. 队列中的任务现在可以流转到 `taskChan`。
2. Dispatcher 成为优先级队列和 worker 池之间的唯一调度者。
3. 空队列时 dispatcher 会等待新任务或退出信号，不会 busy loop。

## 遗留待优化点

1. 当前还没有 worker，`taskChan` 只在测试中读取。
2. 当前停止逻辑只是阶段 3 的 `StopDispatcher`，阶段 6 会升级为完整 `Shutdown`。
3. 已经分发到 `taskChan` 的低优先级任务，不能被后提交的高优先级任务反超；优先级只保证队列内的出队顺序。
