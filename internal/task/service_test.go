package task

import "testing"

// 测试添加任务
func TestService_Add(t *testing.T) {

	// 创建一个临时目录用于存储数据, t.TempDir() 在测试结束后会自动删除临时目录
	storage := NewStorage(t.TempDir())
	svc, err := NewService(storage)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	// 添加任务
	task := svc.Add("Test Task", PriorityHigh, []string{"test"})

	// 检查任务是否添加成功
	if task.ID == 0 {
		t.Errorf("expected task ID to be greater than 0, got %d", task.ID)
	}
	if task.Title != "Test Task" {
		t.Errorf("expected task title to be 'Test Task', got '%s'", task.Title)
	}
	if task.Priority != PriorityHigh {
		t.Errorf("expected task priority to be PriorityHigh, got %v", task.Priority)
	}
	if task.Done {
		t.Errorf("expected task to be not done, got done")
	}

	// 验证内部状态
	tasks := svc.List("", true)
	if len(tasks) != 1 {
		t.Errorf("expected 1 task, got %d", len(tasks))
	}
}

// 测试完成任务
func TestService_Complete(t *testing.T) {
	storage := NewStorage(t.TempDir())
	svc, _ := NewService(storage)

	//添加并完成任务
	svc.Add("Task 1", PriorityMedium, nil)
	err := svc.Done(1)

	// 验证

	if err != nil {
		t.Fatalf("failed to complete task: %v", err)
	}

	// 重复完成任务应该返回错误
	err = svc.Done(1)
	if err == nil {
		t.Errorf("expected error to be returned for repeated completion")
	}

	// 完成不存在的任务应该报错
	err = svc.Done(999)
	if err == nil {
		t.Errorf("expected error to be returned for non-existent task")
	}
}

// 测试列表筛选
func TestService_List(t *testing.T) {
	storage := NewStorage(t.TempDir())
	svc, _ := NewService(storage)

	// 添加测试数据
	svc.Add("Study Go", PriorityHigh, []string{"study"})
	svc.Add("Coding", PriorityMedium, []string{"code"})
	svc.Add("Complete Task", PriorityLow, []string{"work"})
	svc.Done(3) // 标记第3个任务完成

	// 测试1：查看所有未完成任务(默认隐藏已完成)
	tasks := svc.List("", false)
	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(tasks))
	}

	// 测试2：查看所有任务(包括已完成)
	tasks = svc.List("", true)
	if len(tasks) != 3 {
		t.Errorf("expected 3 tasks, got %d", len(tasks))
	}

	// 测试3：根据标签筛选任务
	tasks = svc.List("study", false)
	if len(tasks) != 1 {
		t.Errorf("expected 1 task with tag 'study', got %d", len(tasks))
	}

	// 测试4：验证排序(未完成在前，高优先级在前)
	tasks = svc.List("", false)
	if tasks[0].Title != "Study Go" {
		t.Errorf("expected first task to be 'Study Go', got '%s'", tasks[0].Title)
	}
}

// 测试删除任务
func TestService_Delete(t *testing.T) {
	storage := NewStorage(t.TempDir())
	svc, _ := NewService(storage)

	svc.Add("Task to Delete", PriorityMedium, nil)
	svc.Add("Another Task", PriorityLow, nil)

	// 删除任务
	err := svc.Delete(1)
	if err != nil {
		t.Errorf("failed to delete task: %v", err)
	}

	// 验证任务已删除
	tasks := svc.List("", true)
	if len(tasks) != 1 {
		t.Errorf("expected 1 task after deletion, got %d", len(tasks))
	}

	// 删除不存在的任务应该报错
	err = svc.Delete(999)
	if err == nil {
		t.Errorf("expected error to be returned for non-existent task deletion")
	}
}

// 测试统计
func TestService_Stats(t *testing.T) {
	storage := NewStorage(t.TempDir())
	svc, _ := NewService(storage)

	svc.Add("Task 1", PriorityHigh, nil)
	svc.Add("Task 2", PriorityMedium, nil)
	svc.Add("Task 3", PriorityLow, nil)
	svc.Done(2) // 标记第2个任务完成

	total, completed, pending := svc.Stats()
	if total != 3 || completed != 1 || pending != 2 {
		t.Errorf("expected stats to be (3, 1, 2), got (%d, %d, %d)", total, completed, pending)
	}
}
