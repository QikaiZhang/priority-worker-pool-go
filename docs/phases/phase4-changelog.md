# 阶段 4 Changelog

## 新增能力

1. 新增固定数量 Worker Pool。
2. 新增 `resultChan`，worker 执行完任务后统一投递结果。
3. 新增结果收集器，把 `resultChan` 中的结果聚合到内存 map。
4. 新增 `StartWorkers`，启动 worker 和 collector。
5. 新增 `WaitResults`、`ResultsSnapshot`、`ResultCount`，方便测试和观察结果。
6. 新增任务 panic recover，单个任务 panic 会转成错误，不会打崩整个调度器。

## 手写核心代码行数

本阶段必须重点手写：

1. `worker` 主循环：从 `taskChan` 读取任务，执行后写入 `resultChan`。
2. `executeTask`：执行任务函数、记录结果、recover panic。
3. `collectResults`：range 读取 `resultChan`，保存到结果 map。
4. `StartWorkers`：启动固定数量 worker，并在所有 worker 退出后关闭 `resultChan`。

## 解决的问题

1. 任务不再只停留在 `taskChan`，现在能被 worker 真正执行。
2. 最大并发数由固定 worker 数控制，不会为每个任务无限创建 goroutine。
3. 执行结果和错误通过统一通道收集，执行逻辑和结果聚合解耦。

## 遗留待优化点

1. 当前任务执行使用 `context.Background()`，任务级超时和全局取消留到阶段 5。
2. 当前停止流程仍然依赖 `StopDispatcher`，完整优雅关闭留到阶段 6。
3. 当前结果 map 用 `TaskID` 覆盖保存，同 ID 任务会覆盖旧结果；后续可按需求改成列表。
