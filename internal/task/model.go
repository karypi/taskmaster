// 作用：定义"任务"长什么样，有什么属性。
// 类比：就像设计一张表格的表头，规定每列填什么内容。

package task // 包名：这个文件属于 task 包

import "time" // 导入时间包，用于记录创建时间

// 定义"优先级"类型（其实是字符串的别名）
type Priority string

// 定义三个常量，限制优先级只能是这三个值
const (
	PriorityLow    Priority = "low"    // 低优先级
	PriorityMedium Priority = "medium" // 中优先级
	PriorityHigh   Priority = "high"   // 高优先级
)

// Task 结构体 = 一条任务的数据格式
type Task struct {
	ID          int        `json:"id"`                     // 任务唯一编号
	Title       string     `json:"title"`                  // 任务标题
	Done        bool       `json:"done"`                   // 是否完成（true/false）
	Priority    Priority   `json:"priority"`               // 优先级
	Tags        []string   `json:"tags"`                   // 标签数组，如 ["study", "work"]
	CreatedAt   time.Time  `json:"created_at"`             // 创建时间
	CompletedAt *time.Time `json:"completed_at,omitempty"` // 完成时间（指针，可能为空）
}

// Complete method: mark task as completed
func (t *Task) Complete() {
	now := time.Now()    // current time
	t.Done = true        // mark as completed
	t.CompletedAt = &now // record completion time
}
