# TaskMaster 项目入门指南

欢迎来到 **TaskMaster**！这是一个用 Go 语言开发的命令行任务管理工具。作为初学者，我会用最简单的方式带你了解这个项目。

---

## 一、项目整体结构

```
taskmaster/
├── cmd/                    # 命令行接口（用户交互层）
│   ├── add.go             # 添加任务命令
│   ├── delete.go          # 删除任务命令
│   ├── done.go            # 标记完成命令
│   ├── list.go            # 列表命令
│   ├── stats.go           # 统计命令
│   └── root.go            # 根命令入口
├── internal/
│   └── task/              # 核心业务逻辑
│       ├── model.go       # 数据模型（Task结构定义）
│       ├── service.go     # 业务逻辑（核心处理）
│       ├── storage.go     # 数据持久化（文件读写）
│       └── service_test.go# 单元测试
├── main.go                # 程序入口
├── go.mod                 # 依赖管理
└── go.sum                 # 依赖校验
```

---

## 二、核心概念解析

### 1. 分层架构（从外到内）

| 层级       | 文件         | 职责                     | 类比             |
| ---------- | ------------ | ------------------------ | ---------------- |
| **命令层** | `cmd/*.go`   | 接收用户输入，调用业务层 | 公司前台         |
| **业务层** | `service.go` | 核心逻辑处理             | 公司业务部门     |
| **模型层** | `model.go`   | 定义数据结构             | 公司员工档案模板 |
| **存储层** | `storage.go` | 读写文件保存数据         | 公司档案室       |

### 2. 核心数据结构：Task

在 `internal/task/model.go` 中定义：

```go
type Task struct {
    ID          int        // 任务唯一编号（如：1, 2, 3）
    Title       string     // 任务标题（如："完成项目文档"）
    Done        bool       // 是否完成（true=已完成，false=未完成）
    Priority    Priority   // 优先级（high/medium/low）
    Tags        []string   // 标签列表（如：["work", "important"]）
    CreatedAt   time.Time  // 创建时间
    CompletedAt *time.Time // 完成时间（可为空）
}
```

### 3. 核心功能（Service层方法）

在 internal/task/service.go 中实现：

| 方法                         | 功能         | 示例                                         |
| ---------------------------- | ------------ | -------------------------------------------- |
| `Add(title, priority, tags)` | 添加新任务   | `svc.Add("学习Go", PriorityHigh, ["study"])` |
| `List(filterTag, showAll)`   | 获取任务列表 | `svc.List("work", false)`                    |
| `Done(id)`                   | 标记任务完成 | `svc.Done(1)`                                |
| `Delete(id)`                 | 删除任务     | `svc.Delete(1)`                              |
| `Stats()`                    | 获取统计信息 | `total, completed, pending := svc.Stats()`   |

---

## 三、工作流程演示

### 场景：添加一个任务

```
用户执行命令：task add "完成项目文档" --priority=high --tags=work

流程：
1. cmd/add.go 解析命令参数
2. 调用 service.Add("完成项目文档", PriorityHigh, ["work"])
3. service.go 创建 Task 对象并添加到内存列表
4. 调用 storage.Save() 写入文件 ~/.taskmaster/tasks.json
5. 返回成功信息给用户
```

### 关键技术点

数据持久化：任务数据保存在 ~/.taskmaster/tasks.json 文件中
并发安全：使用 sync.RWMutex 防止同时读写文件
原子写入：先写临时文件，再重命名，保证数据不损坏

---

## 四、入门实践

### 1. 运行项目

```bash
# 进入项目目录
cd D:\GolangProjects\taskmaster

# 构建项目
go build -o task.exe

# 运行命令
./task.exe list        # 查看任务列表
./task.exe add "学习Go" --priority=high
```

### 2. 阅读代码建议（按顺序）

先看 model.go：理解 Task 结构体定义
再看 service.go：理解核心业务逻辑
然后看 cmd/add.go：理解命令如何调用业务层
最后看 storage.go：理解数据如何保存到文件

### 3. 调试技巧

```bash
# 运行单元测试
cd internal/task
go test -v

# 查看测试覆盖率
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

---

## 五、常见问题

Q1：数据保存在哪里？
A：默认保存在用户目录下的 ~/.taskmaster/tasks.json

Q2：如何添加新命令？
A：在 cmd/ 目录下新建文件（如 edit.go），参考 add.go 的结构

Q3：优先级是如何定义的？
A：在 `model.go` 中定义：

```go
type Priority string
const (
    PriorityHigh   Priority = "high"
    PriorityMedium Priority = "medium"
    PriorityLow    Priority = "low"
)
```

---

## 六、学习路径建议

作为 Go 初学者，推荐学习顺序：

基础语法：变量、函数、结构体、方法
项目结构：理解分层架构的设计思想
核心模块：重点学习 service.go 的业务逻辑
命令行框架：了解 Cobra 框架的使用 5. **测试入门**：通过 `service_test.go` 学习单元测试

---

## 技术栈

- **语言**: Go 1.20+
- **框架**: Cobra (命令行框架)
- **依赖**:
  - `github.com/spf13/cobra` - 命令行解析
  - `github.com/fatih/color` - 彩色输出
  - `github.com/olekukonko/tablewriter` - 表格输出

## 许可证

MIT License
