// 作用：数据持久化（存取文件）把内存中的任务数据保存到硬盘，程序重启后数据不丢失。
// 关键设计：
// 锁（mu）：防止同时开两个终端操作同一个文件导致混乱
// 临时文件：防止写到一半断电，文件不完整导致数据丢失

package task

import (
	"encoding/json" // JSON 编码解码
	"fmt"           // 格式化输出
	"os"            // 文件操作
	"path/filepath" // 处理文件路径
	"sync"          // 并发锁
)

// Storage 结构体：负责文件读写
type Storage struct {
	filename string       // 文件路径，如 ~/.taskmaster/tasks.json
	mu       sync.RWMutex // 读写锁（防止多个命令同时读写文件冲突）
}

// 构造函数：创建 Storage 实例
func NewStorage(dataDir string) *Storage {
	return &Storage{
		filename: filepath.Join(dataDir, "tasks.json"), // 拼接完整路径
	}
}

// 定义 Storage 结构体的 Load 方法：用于从持久化存储中加载任务列表
func (s *Storage) Load() ([]Task, error) {
	s.mu.RLock()         // 加读锁（其他人不能写，但可以同时读）
	defer s.mu.RUnlock() // 函数结束时解锁

	// 如果文件不存在，返回空列表（不是错误）
	if _, err := os.Stat(s.filename); os.IsNotExist(err) {
		return []Task{}, nil
	}

	// 读取文件内容
	data, err := os.ReadFile(s.filename)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	// JSON 解析：把 JSON 字符串转成 Go 结构体数组
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("解析 JSON 失败: %w", err)
	}

	return tasks, nil
}

// Save 方法：保存任务到文件
func (s *Storage) Save(tasks []Task) error {
	s.mu.Lock()         // 加写锁（独占，其他人不能读写）
	defer s.mu.Unlock() // 函数结束时解锁

	// 确保目录存在（如 ~/.taskmaster/）
	dir := filepath.Dir(s.filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 先写入临时文件（防止写一半程序崩溃导致数据损坏）
	tmpFile := s.filename + ".tmp"

	// JSON 序列化：把结构体数组转成 JSON 字符串（带缩进）
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	// 写入临时文件
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return fmt.Errorf("写入临时文件失败: %w", err)
	}

	// 原子重命名：临时文件变成正式文件（瞬间完成，不会损坏）
	return os.Rename(tmpFile, s.filename)
}
