package scheduler

import (
	"context"
	"time"
)

// TaskFunc 是 worker 后续会执行的任务函数签名。
// 阶段 5 会用 ctx 实现超时和取消。
type TaskFunc func(ctx context.Context) (any, error)

// Task 表示一个提交给调度器的任务。
type Task struct {
	// TODO(你手写): 用自己的话补充：为什么任务必须有唯一 ID？如果删掉这个字段，结果收集会缺失什么能力？
	ID string

	// TODO(你手写): 用自己的话补充：Priority 后续如何影响调度顺序？本项目约定数值越小还是越大越优先？
	Priority int

	// TODO(你手写): 用自己的话补充：Timeout 和 context.WithTimeout 的关系是什么？
	Timeout time.Duration

	// TODO(你手写): 用自己的话补充：为什么任务函数要收 context.Context，而不是只写 func()？
	Handler TaskFunc
}

// TaskResult 表示一个任务的执行结果。
type TaskResult struct {
	// TODO(你手写): 用自己的话补充：TaskID 如何把执行结果关联回原始任务？
	TaskID string

	// Value 保存任务成功返回的数据。
	Value any

	// Err 保存任务失败、超时、取消或 panic 转换后的错误。
	Err error

	// FinishedAt 记录调度器观察到任务完成的时间。
	FinishedAt time.Time
}
