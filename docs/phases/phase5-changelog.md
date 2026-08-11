# 阶段 5 Changelog

## 新增能力

1. worker 执行任务时不再使用 `context.Background()`，改为从 `rootCtx` 派生任务 context。
2. 支持 `Task.Timeout`，超时任务会收到 `context.DeadlineExceeded`。
3. 支持全局取消传播，调用 `StopDispatcher` 后运行中任务会收到 `context.Canceled`。
4. 新增 `contextForTask`，集中管理任务级 context 创建逻辑。
5. 新增 context 相关测试，验证超时、全局取消和无超时任务。

## 手写核心代码行数

本阶段必须重点手写：

1. `contextForTask`：根据 `Task.Timeout` 决定 `WithTimeout` 或 `WithCancel`。
2. worker 中的 `taskCtx, cancel := s.contextForTask(task)`。
3. `defer` 或显式 `cancel()`：任务结束后释放 context 资源。
4. 任务函数中监听 `ctx.Done()` 的测试逻辑。

## 解决的问题

1. 任务现在能感知超时。
2. 根 context 取消可以传播到运行中的任务。
3. worker 不再和 `context.Background()` 强绑定，后续能接入信号监听和完整 Shutdown。

## 遗留待优化点

1. Go 的 context 取消是协作式的，无法强行杀死不监听 `ctx.Done()` 的任务。
2. 当前 `StopDispatcher` 仍是阶段性停止 API，第六阶段会升级为完整 `Shutdown`。
3. 当前没有系统信号监听，SIGINT 接入留到阶段 6。
