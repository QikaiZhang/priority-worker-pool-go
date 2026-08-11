# 阶段 1 Changelog

## 新增能力

1. 新增 Go 模块 `task`。
2. 新增 `scheduler.TaskFunc`，统一描述任务函数签名。
3. 新增 `scheduler.Task`，承载任务 ID、优先级、超时时间和执行函数。
4. 新增 `scheduler.TaskResult`，承载任务结果、错误和完成时间。
5. 新增 `scheduler.Scheduler` 基础骨架，暂存最大 worker 数和阶段 1 占位任务列表。
6. 新增 `NewScheduler` 初始化函数和最小单元测试。

## 手写核心代码行数

本阶段不要求手写业务逻辑。你需要手写/补充的是代码里的 `TODO(你手写)` 字段注释。

重点补充位置：

1. `scheduler/task.go`：`Task.ID`、`Task.Priority`、`Task.Timeout`、`Task.Handler`、`TaskResult.TaskID`。
2. `scheduler/scheduler.go`：`Scheduler.maxWorkers`、`Scheduler.pendingTasks`。

## 解决的问题

1. 明确“任务”不是裸函数，而是带元数据的执行单元。
2. 明确“结果”需要独立建模，后续才能通过 channel 聚合。
3. 明确“调度器”是顶层资源所有者，后续队列、worker、context、channel 都会挂在这里。

## 遗留待优化点

1. `pendingTasks` 只是阶段 1 占位，阶段 2 会替换为优先级队列。
2. 当前没有 `Submit`，因为提交逻辑属于阶段 3。
3. 当前没有 worker、channel、context、signal，这些分别属于阶段 4、5、6。
