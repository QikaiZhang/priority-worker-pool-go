# 阶段 6 Changelog

## 新增能力

1. 新增 `Start`，统一启动 dispatcher、worker pool 和 collector。
2. 新增 `Shutdown(ctx)`，停止接收新任务，排空队列，等待 worker 和 collector 完成。
3. 新增 `ShutdownOnSignal(ctx, signals...)`，支持收到 `SIGINT`、`SIGTERM` 或自定义信号后触发关闭。
4. Dispatcher 支持 `drainDispatcher`，队列为空并收到排空信号后关闭 `taskChan`。
5. `Submit` 新增 `acceptingTasks` 检查，Shutdown 开始后拒绝新任务。
6. 新增优雅关闭测试、关闭超时测试和信号触发关闭测试。

## 手写核心代码行数

本阶段必须重点手写：

1. `Shutdown` 完整关闭顺序。
2. `dispatch` 对 `drainDispatcher` 的处理。
3. `Submit` 停止接收新任务的判断。
4. `ShutdownOnSignal` 中的 `signal.Notify` 和 goroutine 监听逻辑。
5. channel 关闭顺序：`taskChan`、`resultChan`、collector。

## 解决的问题

1. 程序可以优雅退出，不再依赖手动关闭 dispatcher。
2. Shutdown 会尽量执行完队列中的存量任务，而不是直接丢弃。
3. worker 全部退出后才关闭 `resultChan`，避免向已关闭 channel 发送导致 panic。
4. collector 读完 `resultChan` 后退出，最终结果可以完整返回。

## 遗留待优化点

1. 不监听 `ctx.Done()` 的任务无法被 context 强制杀死，这是 Go 协作式取消的限制。
2. 当前结果按 `TaskID` 存 map，同 ID 会覆盖旧结果。
3. 当前还没有独立 demo 程序，后续可以新增 `cmd/scheduler-demo`。
