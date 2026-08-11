# AI 辅助开发过程档案

这个文档保留项目早期的需求梳理、学习规划和 AI + 人工协作过程。面向 GitHub 首页和项目使用说明的正式文档请看根目录 [README.md](../README.md)。

---

# priority-worker-pool-go

Go 优先级并发任务调度器学习项目。目标是用 AI 辅助生成结构和文档，你手写核心并发逻辑，最终完成一个包含优先级队列、Worker Pool、任务超时、优雅关闭和结果收集的调度器。

## 当前进度

已完成：

1. 阶段 1：基础模型定义。
2. 阶段 2：并发安全优先级队列。
3. 阶段 3：Dispatcher 调度分发逻辑。
4. 阶段 4：Worker 池并发执行和结果收集。
5. 阶段 5：Context 超时和层级取消链路。
6. 阶段 6：信号监听和生产级优雅关闭。

当前主线能力已经完成。后续可以补：

1. 示例程序和命令行 demo。
2. 更完整的 README 使用示例。
3. 同优先级 FIFO、公平性和指标统计。

## 项目结构

```text
.
├── scheduler/        # 调度器核心代码
├── docs/
│   ├── roadmap.md    # 分阶段学习开发路线
│   └── phases/       # 每个阶段的 changelog、复盘、学习文档
├── go.mod
└── README.md
```

## 运行测试

```bash
go test ./...
```

如果本地 Go build cache 权限受限，可以使用项目内缓存：

```bash
mkdir -p .cache/go-build
GOCACHE=$(pwd)/.cache/go-build go test ./...
```

## 分支策略

后续每个阶段使用独立分支，并基于上一个阶段分支继续开发：

```text
main
└── phase/3-dispatcher
    └── phase/4-worker-pool
        └── phase/5-context-timeout
            └── phase/6-graceful-shutdown
```

当前代码已经包含阶段 1 到阶段 6 的完整产物。

---

# 原始需求梳理

## 一、完整需求清单
### 业务功能
1. **提交带优先级任务**：客户端可以提交任务，每个任务附带优先级，高优先级任务优先被调度执行。
2. **最大并发数控制 Worker Pool**：限制同时运行的goroutine数量，防止goroutine爆炸。
3. **任务超时自动取消**：每个任务支持超时，借助context做取消传播，超时任务终止执行。
4. **优雅关闭**：监听SIGINT信号，收到信号后不再接收新任务，等待正在执行的任务全部完成再退出程序。
5. **结果&错误收集汇总**：worker执行完任务，把返回结果、错误送入结果channel，收集器统一汇总。

### 架构流程（对照流程图）
1. Client调用`Submit()`提交任务，任务进入**受mutex保护的优先级队列**。
2. Dispatcher调度核心不断从队列取出最高优先级任务，推送到任务channel。
3. Worker池里N个worker消费任务channel，拿到任务执行；根context负责全局取消，取消信号传播到所有worker。
4. worker执行完毕，把结果/错误推给结果channel。
5. ResultCollector从结果channel读取，汇总全部任务输出。
6. OS发送SIGINT信号，触发根context cancel，驱动整体优雅退出。

### 技术栈映射
|功能|技术实现|
| ---- | ---- |
|任务分发|goroutine + channel|
|优先级队列并发保护|sync.Mutex|
|超时、任务取消|context.Context|
|信号监听优雅关闭|os/signal|
|并发限流|Worker Pool 工作池|
|结果收集|channel|

---

## 二、实现过程拆解
### 1. 定义数据结构体
1. `Task`结构体：任务函数、优先级、任务超时时间、任务ID。
2. `TaskResult`结构体：任务ID、执行结果、error错误。
3. `PriorityQueue`优先级队列：内部切片，需要实现堆接口（`container/heap`），加`sync.Mutex`做并发保护。
4. `Scheduler`调度器核心：
    - 优先级队列
    - 任务channel，分发任务给worker
    - 结果channel，接收worker返回结果
    - worker最大并发数
    - rootCtx，全局用于信号关闭
    - cancelFunc
5. `Worker`：worker结构体，绑定任务channel、结果channel、上下文。

### 2. 优先级队列（heap）
Go标准库`container/heap`，需要实现5个接口：`Len() Less() Swap() Push() Pop()`。
> Less方法决定优先级，数值越小优先级越高，或者反过来。**这是本项目的核心难点，不能绕过**。队列会被多个goroutine读写，必须加mutex锁。

### 3. Scheduler调度器
1. `Submit()`：接收外部任务，上锁push到优先级队列。
2. `Dispatcher()`调度协程：循环从优先级队列取出最高优先级任务，写入taskChan。
3. 启动Worker Pool：启动N个worker goroutine。worker循环读取taskChan，拿到任务，给任务生成带超时的子context，执行任务函数；捕获panic，把结果/错误发送到resultChan。
4. ResultCollector收集协程：读取resultChan，把所有任务结果保存。
5. 信号监听协程：监听`syscall.SIGINT`，收到信号调用rootCancel，触发全局取消。
6. `Shutdown()`优雅关闭：停止接收新任务，等待所有worker完成工作，关闭channel，汇总结果返回。

### 4. Context取消链路
- rootCtx：信号触发cancel，全局关闭。
- 每个任务：基于rootCtx派生`WithTimeout`子context，任务超时自动取消；父context取消，子context跟着取消，实现取消传播。
- worker执行任务时，监听ctx.Done()，任务超时/关闭信号来了，立刻终止任务。

### 5. 优雅关闭细节
1. SIGINT触发rootCancel。
2. Dispatcher感知ctx取消，停止从队列取任务。
3. taskChan关闭，worker处理完手里现存任务，退出循环。
4. worker全部退出后关闭resultChan。
5. ResultCollector读完channel全部结果，汇总返回。

---

## 三、最小手写：哪些必须手写，哪些可以复制/标准库，哪些不能绕过
> 目标：**最少手写代码，吃透整个项目，面试可以讲清楚，可以现场写核心片段**

### ✅【绝对不能绕过，必须手写，面试高频】（一定要自己敲，不能直接复制）
1. **优先级队列 heap 5个接口实现**
`Len / Less / Swap / Push / Pop`。Less决定优先级排序逻辑，堆的Pop是返回堆顶最高优先级元素。
> 坑：heap.Push/heap.Pop不是调用结构体自己的Push/Pop，标准库函数调用，很多人写错。并发访问队列必须加mutex。

2. **Dispatcher调度循环逻辑**
循环：锁队列拿最高优先级任务 → 发送到taskChan；同时监听ctx.Done()做退出。
> 这是调度核心，理解“从优先级队列取任务，分发到worker池”，面试会问。

3. **Worker执行任务完整逻辑**
- 从taskChan接收任务
- 基于rootCtx创建任务级WithTimeout子ctx
- 执行任务函数，defer recover捕获panic
- 任务完成/取消，把TaskResult推到resultChan
- 监听ctx.Done，任务超时要退出执行。

4. **优雅关闭完整链路**
`signal.Notify`监听SIGINT信号 → 调用rootCancel() → context取消传播 → dispatcher退出 → worker退出 → 关闭channel → collector汇总结果。
> 重点理解context取消传播，不是直接kill goroutine，靠ctx.Done让goroutine自己退出。面试高频：Go如何优雅关闭goroutine。

5. **Scheduler对外API：Submit()、Shutdown()**
Submit上锁入队；Shutdown流程：停止提交新任务，等待worker全部完成，返回全部结果。

### ⚠️【可以参考复制，但要读懂，不能完全不看】
1. ResultCollector结果收集循环：range读取resultChan，把结果存map。代码简单，但要理解channel关闭后range退出。
2. 结构体定义Task / TaskResult / Scheduler / Worker。结构体字段可以抄，但是每个字段含义必须懂。

### 📦【标准库直接调用，完全不用手写】
1. `container/heap` 堆操作函数 `heap.Push() heap.Pop()`，标准库实现，我们只需要实现接口。
2. `context.WithCancel / context.WithTimeout`，标准库。
3. `signal.Notify`信号监听，标准库。
4. sync.Mutex锁，直接调用Lock/Unlock。

> 最小手写版本思路：
> 结构体复制，**堆接口、dispatcher循环、worker主循环、shutdown信号逻辑自己手写**，其他辅助代码可以复制。这几块吃透，整个项目就完全掌握。

## 四、做完这个项目技术提升点（面试可以写简历）
1. **goroutine + channel工程实践**：不是简单go func，掌握worker池模型，限制并发，防止goroutine泄漏。
2. **container/heap堆的使用**：实现自定义优先级队列，理解堆的底层，任务优先级调度。
3. **Context深度理解**：WithCancel、WithTimeout，取消传播机制；区分全局根context、任务子context；goroutine如何通过ctx.Done安全退出，而不是暴力kill。
4. **并发安全**：临界资源（优先级队列）加锁保护，理解什么时候需要mutex，什么时候channel解决并发。
5. **信号处理&优雅关闭**：生产级服务如何处理SIGINT，完整的关闭流程，等待在跑任务完成，goroutine泄漏防范。
6. **任务结果收集模式**：worker输出结果到channel，单独协程做聚合，生产者消费者模型。
7. **panic捕获**：worker内部recover，单个任务panic不会搞崩整个调度器。

## 五、面试话术提炼（简历&口述）
> 我实现一个支持优先级的并发任务调度器。使用`container/heap`实现优先级队列，mutex保证队列并发安全；Dispatcher协程持续取出最高优先级任务分发到Worker Pool控制最大并发。使用context实现任务超时和全局取消；监听SIGINT信号触发根context取消，完成优雅关闭；worker执行任务输出结果到result channel，收集器汇总所有任务结果。单个任务panic做recover隔离，不会影响整体调度器。

## 六、额外避坑点（写代码会踩坑）
1. heap的Pop返回的是interface{}，需要类型断言，非常容易panic。
2. mutex一定要成对Lock/Unlock，出任何分支都要解锁，defer unlock。
3. channel不要重复关闭，会panic。关闭时机：所有发送goroutine退出之后，再关闭channel。
4. context不要忘记cancel，避免内存泄漏。
5. worker池的数量：初始化Scheduler的时候启动固定N个worker，不是来了任务动态开goroutine。
6. 优雅关闭的时候，不能直接丢弃队列中未执行任务；需求如果是关闭不再处理新任务，队列剩余任务可以选择丢弃或者执行完。

如果你需要，我可以直接给一份**最小可运行Go代码版本**，上面标记出哪些是必须手写的部分。
