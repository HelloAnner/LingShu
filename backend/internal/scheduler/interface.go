package scheduler

import "lingshu-backend/internal/models"

// SchedulerInterface 定义调度器的接口
type SchedulerInterface interface {
	// Start 启动调度器
	Start()
	
	// Stop 停止调度器
	Stop()
	
	// AddTask 添加任务到调度器
	AddTask(task *models.Task) error
	
	// RemoveTask 从调度器中移除任务
	RemoveTask(taskID uint) error
	
	// UpdateTask 更新调度器中的任务
	UpdateTask(task *models.Task) error
}

// 确保Scheduler实现了SchedulerInterface接口
var _ SchedulerInterface = (*Scheduler)(nil)