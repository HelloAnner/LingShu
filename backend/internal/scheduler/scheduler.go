package scheduler

import (
	"fmt"
	"lingshu-backend/internal/models"
	"lingshu-backend/internal/services"
	"log"
	"time"

	"github.com/go-co-op/gocron"
	"gorm.io/gorm"
)

type Scheduler struct {
	db       *gorm.DB
	cron     *gocron.Scheduler
	executor *services.TaskExecutor
	jobs     map[uint]*gocron.Job // 任务ID到Job的映射
}

func New(db *gorm.DB, emailConfig services.EmailConfig) *Scheduler {
	executor := services.NewTaskExecutor(db, emailConfig)
	s := gocron.NewScheduler(time.UTC)

	return &Scheduler{
		db:       db,
		cron:     s,
		executor: executor,
		jobs:     make(map[uint]*gocron.Job),
	}
}

// Start 启动调度器
func (s *Scheduler) Start() {
	// 加载所有活跃任务
	s.loadActiveTasks()

	// 启动调度器
	s.cron.StartAsync()
	log.Println("Task scheduler started")
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	s.cron.Stop()
	log.Println("Task scheduler stopped")
}

// loadActiveTasks 加载所有活跃任务到调度器
func (s *Scheduler) loadActiveTasks() {
	var tasks []models.Task
	if err := s.db.Where("is_active = ?", true).Preload("Configuration").Find(&tasks).Error; err != nil {
		log.Printf("Failed to load active tasks: %v", err)
		return
	}

	for _, task := range tasks {
		if err := s.AddTask(&task); err != nil {
			log.Printf("Failed to add task %d to scheduler: %v", task.ID, err)
		}
	}

	log.Printf("Loaded %d active tasks", len(tasks))
}

// AddTask 添加任务到调度器
func (s *Scheduler) AddTask(task *models.Task) error {
	// 如果任务已存在，先移除
	if existingJob, exists := s.jobs[task.ID]; exists {
		s.cron.RemoveByReference(existingJob)
		delete(s.jobs, task.ID)
	}

	var job *gocron.Job
	var err error

	// 根据调度类型创建任务
	switch task.ScheduleType {
	case "simple":
		// 简单调度，默认每天执行一次
		job, err = s.cron.Every(1).Day().Do(s.executeTask, task.ID)
	case "cron":
		// Cron表达式调度
		if task.CronExpression == "" {
			return fmt.Errorf("cron expression is required for cron schedule type")
		}
		job, err = s.cron.Cron(task.CronExpression).Do(s.executeTask, task.ID)
	default:
		return fmt.Errorf("unsupported schedule type: %s", task.ScheduleType)
	}

	if err != nil {
		return err
	}

	// 保存任务引用
	s.jobs[task.ID] = job
	log.Printf("Added task %d (%s) to scheduler", task.ID, task.Name)
	return nil
}

// RemoveTask 从调度器中移除任务
func (s *Scheduler) RemoveTask(taskID uint) error {
	if job, exists := s.jobs[taskID]; exists {
		s.cron.RemoveByReference(job)
		delete(s.jobs, taskID)
		log.Printf("Task %d removed from scheduler", taskID)
	}
	return nil
}

// UpdateTask 更新调度器中的任务
func (s *Scheduler) UpdateTask(task *models.Task) error {
	if !task.IsActive {
		// 如果任务被禁用，从调度器中移除
		s.RemoveTask(task.ID)
		return nil
	}

	// 重新添加任务
	return s.AddTask(task)
}

// executeTask 执行任务
func (s *Scheduler) executeTask(taskID uint) {
	log.Printf("Executing task %d", taskID)

	// 异步执行任务，避免阻塞调度器
	go func() {
		if err := s.executor.Execute(taskID); err != nil {
			log.Printf("Task %d execution failed: %v", taskID, err)
		} else {
			log.Printf("Task %d executed successfully", taskID)
		}
	}()
}
