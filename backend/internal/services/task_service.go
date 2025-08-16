package services

import (
	"errors"
	"fmt"
	"time"

	"lingshu-backend/internal/models"

	"gorm.io/gorm"
)

// SchedulerInterface 调度器接口
type SchedulerInterface interface {
	AddTask(task *models.Task) error
	RemoveTask(taskID uint) error
	UpdateTask(task *models.Task) error
}

type TaskService struct {
	db        *gorm.DB
	scheduler SchedulerInterface
}

func NewTaskService(db *gorm.DB) *TaskService {
	return &TaskService{
		db: db,
	}
}

// SetScheduler 设置调度器（在应用启动后调用）
func (s *TaskService) SetScheduler(scheduler SchedulerInterface) {
	s.scheduler = scheduler
}

// CreateTask 创建新任务
func (s *TaskService) CreateTask(userID uint, req *models.TaskCreateRequest) (*models.Task, error) {
	// 验证必填字段
	if req.Name == "" {
		return nil, errors.New("任务名称不能为空")
	}
	if req.ScheduleType == "" {
		return nil, errors.New("调度类型不能为空")
	}
	if req.ScheduleType == "cron" && req.CronExpression == "" {
		return nil, errors.New("Cron表达式不能为空")
	}

	// 创建任务
	task := &models.Task{
		UserID:         userID,
		Name:           req.Name,
		Description:    req.Description,
		ScheduleType:   req.ScheduleType,
		CronExpression: req.CronExpression,
		IsActive:       true,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 保存到数据库
	if err := s.db.Create(task).Error; err != nil {
		return nil, fmt.Errorf("创建任务失败: %v", err)
	}

	// 创建任务配置
	config := &models.TaskConfiguration{
		TaskID:                  task.ID,
		RSSSources:              models.StringArray(req.Configuration.RSSSources),
		FilterLLMPrompt:         req.Configuration.FilterLLMPrompt,
		FilterKeywords:          models.StringArray(req.Configuration.FilterKeywords),
		FilterTimeRangeHours:    req.Configuration.FilterTimeRangeHours,
		ProcessLLMPrompt:        req.Configuration.ProcessLLMPrompt,
		OutputLanguage:          req.Configuration.OutputLanguage,
		StyleKeywords:           models.StringArray(req.Configuration.StyleKeywords),
		OutputFormat:            req.Configuration.OutputFormat,
		PublishEmailTo:          models.StringArray(req.Configuration.PublishEmailTo),
		PublishWebhookURL:       req.Configuration.PublishWebhookURL,
		PublishPlatformConfig:   req.Configuration.PublishPlatformConfig,
	}

	if err := s.db.Create(config).Error; err != nil {
		return nil, fmt.Errorf("创建任务配置失败: %v", err)
	}

	task.Configuration = config
	return task, nil
}

// GetTaskByID 根据ID获取任务
func (s *TaskService) GetTaskByID(taskID, userID uint) (*models.Task, error) {
	var task models.Task
	err := s.db.Preload("Configuration").Preload("Runs").Where("id = ? AND user_id = ?", taskID, userID).First(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("任务不存在")
		}
		return nil, fmt.Errorf("获取任务失败: %v", err)
	}
	return &task, nil
}

// GetTasksByUser 获取用户的所有任务
func (s *TaskService) GetTasksByUser(userID uint, page, pageSize int) ([]*models.Task, int64, error) {
	var tasks []*models.Task
	var total int64

	// 计算总数
	if err := s.db.Model(&models.Task{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取任务总数失败: %v", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := s.db.Preload("Configuration").Where("user_id = ?", userID).
		Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&tasks).Error
	if err != nil {
		return nil, 0, fmt.Errorf("获取任务列表失败: %v", err)
	}

	return tasks, total, nil
}

// UpdateTask 更新任务
func (s *TaskService) UpdateTask(taskID, userID uint, req *models.TaskUpdateRequest) (*models.Task, error) {
	// 先获取任务
	task, err := s.GetTaskByID(taskID, userID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Name != "" {
		task.Name = req.Name
	}
	if req.Description != "" {
		task.Description = req.Description
	}
	if req.ScheduleType != "" {
		task.ScheduleType = req.ScheduleType
	}
	if req.CronExpression != "" {
		task.CronExpression = req.CronExpression
	}
	if req.IsActive != nil {
		task.IsActive = *req.IsActive
	}
	task.UpdatedAt = time.Now()

	// 保存更新
	if err := s.db.Save(task).Error; err != nil {
		return nil, fmt.Errorf("更新任务失败: %v", err)
	}

	// 更新配置
	if req.Configuration != nil && task.Configuration != nil {
		config := task.Configuration
		if len(req.Configuration.RSSSources) > 0 {
			config.RSSSources = models.StringArray(req.Configuration.RSSSources)
		}
		if req.Configuration.FilterLLMPrompt != "" {
			config.FilterLLMPrompt = req.Configuration.FilterLLMPrompt
		}
		if len(req.Configuration.FilterKeywords) > 0 {
			config.FilterKeywords = models.StringArray(req.Configuration.FilterKeywords)
		}
		if req.Configuration.FilterTimeRangeHours > 0 {
			config.FilterTimeRangeHours = req.Configuration.FilterTimeRangeHours
		}
		if req.Configuration.ProcessLLMPrompt != "" {
			config.ProcessLLMPrompt = req.Configuration.ProcessLLMPrompt
		}
		if req.Configuration.OutputLanguage != "" {
			config.OutputLanguage = req.Configuration.OutputLanguage
		}
		if len(req.Configuration.StyleKeywords) > 0 {
			config.StyleKeywords = models.StringArray(req.Configuration.StyleKeywords)
		}
		if req.Configuration.OutputFormat != "" {
			config.OutputFormat = req.Configuration.OutputFormat
		}
		if len(req.Configuration.PublishEmailTo) > 0 {
			config.PublishEmailTo = models.StringArray(req.Configuration.PublishEmailTo)
		}
		if req.Configuration.PublishWebhookURL != "" {
			config.PublishWebhookURL = req.Configuration.PublishWebhookURL
		}
		if req.Configuration.PublishPlatformConfig != "" {
			config.PublishPlatformConfig = req.Configuration.PublishPlatformConfig
		}

		if err := s.db.Save(config).Error; err != nil {
			return nil, fmt.Errorf("更新任务配置失败: %v", err)
		}
	}

	return task, nil
}

// DeleteTask 删除任务
func (s *TaskService) DeleteTask(taskID, userID uint) error {
	// 先检查任务是否存在
	_, err := s.GetTaskByID(taskID, userID)
	if err != nil {
		return err
	}

	// 开始事务
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 删除任务运行记录
	if err := tx.Where("task_id = ?", taskID).Delete(&models.TaskRun{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("删除任务运行记录失败: %v", err)
	}

	// 删除任务配置
	if err := tx.Where("task_id = ?", taskID).Delete(&models.TaskConfiguration{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("删除任务配置失败: %v", err)
	}

	// 删除任务
	if err := tx.Where("id = ? AND user_id = ?", taskID, userID).Delete(&models.Task{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("删除任务失败: %v", err)
	}

	return tx.Commit().Error
}

// ToggleTaskStatus 切换任务激活状态
func (s *TaskService) ToggleTaskStatus(taskID, userID uint) error {
	task, err := s.GetTaskByID(taskID, userID)
	if err != nil {
		return err
	}

	task.IsActive = !task.IsActive
	task.UpdatedAt = time.Now()

	err = s.db.Save(task).Error
	if err != nil {
		return fmt.Errorf("更新任务状态失败: %v", err)
	}
	return nil
}

// GetActiveTasks 获取激活的任务
func (s *TaskService) GetActiveTasks() ([]*models.Task, error) {
	var tasks []*models.Task
	err := s.db.Preload("Configuration").Where("is_active = ?", true).Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("获取任务失败: %v", err)
	}
	return tasks, nil
}

// CreateTaskRun 创建任务运行记录
func (s *TaskService) CreateTaskRun(taskID uint) (*models.TaskRun, error) {
	run := &models.TaskRun{
		TaskID:    taskID,
		Status:    "running",
		StartedAt: time.Now(),
	}

	if err := s.db.Create(run).Error; err != nil {
		return nil, fmt.Errorf("创建任务运行记录失败: %v", err)
	}

	return run, nil
}

// UpdateTaskRun 更新任务运行记录
func (s *TaskService) UpdateTaskRun(runID uint, status, logMessage string) error {
	updates := map[string]interface{}{
		"status": status,
	}

	if status == "success" || status == "failed" {
		now := time.Now()
		updates["finished_at"] = &now
	}

	if logMessage != "" {
		updates["log_message"] = logMessage
	}

	err := s.db.Model(&models.TaskRun{}).Where("id = ?", runID).Updates(updates).Error
	if err != nil {
		return fmt.Errorf("更新任务运行记录失败: %v", err)
	}

	return nil
}

// GetTaskRuns 获取任务运行记录
func (s *TaskService) GetTaskRuns(taskID uint, page, pageSize int) ([]*models.TaskRun, int64, error) {
	var runs []*models.TaskRun
	var total int64

	// 计算总数
	if err := s.db.Model(&models.TaskRun{}).Where("task_id = ?", taskID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("获取运行记录总数失败: %v", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := s.db.Where("task_id = ?", taskID).
		Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&runs).Error
	if err != nil {
		return nil, 0, fmt.Errorf("获取运行记录失败: %v", err)
	}

	return runs, total, nil
}