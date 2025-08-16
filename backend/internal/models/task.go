package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// StringArray 自定义类型用于存储字符串数组
type StringArray []string

func (s StringArray) Value() (driver.Value, error) {
	return json.Marshal(s)
}

func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}
	return json.Unmarshal(value.([]byte), s)
}

// Task 任务主表
type Task struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	UserID         uint           `json:"user_id" gorm:"not null;index"`
	Name           string         `json:"name" gorm:"not null"`
	Description    string         `json:"description"`
	ScheduleType   string         `json:"schedule_type" gorm:"default:'simple'"`
	CronExpression string         `json:"cron_expression"`
	IsActive       bool           `json:"is_active" gorm:"default:true"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联关系
	User          User               `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Configuration *TaskConfiguration `json:"configuration,omitempty" gorm:"foreignKey:TaskID"`
	Runs          []TaskRun          `json:"runs,omitempty" gorm:"foreignKey:TaskID"`
}

// TaskConfiguration 任务配置表
type TaskConfiguration struct {
	TaskID                  uint        `json:"task_id" gorm:"primaryKey"`
	RSSSources              StringArray `json:"rss_sources" gorm:"type:json"`
	FilterLLMPrompt         string      `json:"filter_llm_prompt" gorm:"type:text"`
	FilterKeywords          StringArray `json:"filter_keywords" gorm:"type:json"`
	FilterTimeRangeHours    uint        `json:"filter_time_range_hours"`
	ProcessLLMPrompt        string      `json:"process_llm_prompt" gorm:"type:text"`
	OutputLanguage          string      `json:"output_language"`
	StyleKeywords           StringArray `json:"style_keywords" gorm:"type:json"`
	OutputFormat            string      `json:"output_format" gorm:"default:'markdown_folder'"`
	PublishEmailTo          StringArray `json:"publish_email_to" gorm:"type:json"`
	PublishWebhookURL       string      `json:"publish_webhook_url"`
	PublishPlatformConfig   string      `json:"publish_platform_config" gorm:"type:json"`

	// 关联关系
	Task Task `json:"task,omitempty" gorm:"foreignKey:TaskID"`
}

// TaskRun 任务执行记录表
type TaskRun struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	TaskID     uint      `json:"task_id" gorm:"not null;index"`
	Status     string    `json:"status" gorm:"not null"`
	LogMessage string    `json:"log_message" gorm:"type:mediumtext"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`

	// 关联关系
	Task Task `json:"task,omitempty" gorm:"foreignKey:TaskID"`
}

// 请求和响应结构体
type TaskCreateRequest struct {
	Name           string              `json:"name" binding:"required"`
	Description    string              `json:"description"`
	ScheduleType   string              `json:"schedule_type" binding:"required,oneof=simple cron"`
	CronExpression string              `json:"cron_expression"`
	Configuration  TaskConfigurationRequest `json:"configuration" binding:"required"`
}

type TaskConfigurationRequest struct {
	RSSSources              []string `json:"rss_sources" binding:"required,min=1"`
	FilterLLMPrompt         string   `json:"filter_llm_prompt"`
	FilterKeywords          []string `json:"filter_keywords"`
	FilterTimeRangeHours    uint     `json:"filter_time_range_hours"`
	ProcessLLMPrompt        string   `json:"process_llm_prompt" binding:"required"`
	OutputLanguage          string   `json:"output_language" binding:"required"`
	StyleKeywords           []string `json:"style_keywords"`
	OutputFormat            string   `json:"output_format" binding:"required,oneof=markdown_folder pdf"`
	PublishEmailTo          []string `json:"publish_email_to"`
	PublishWebhookURL       string   `json:"publish_webhook_url"`
	PublishPlatformConfig   string   `json:"publish_platform_config"`
}

type TaskUpdateRequest struct {
	Name           string                    `json:"name"`
	Description    string                    `json:"description"`
	ScheduleType   string                    `json:"schedule_type" binding:"omitempty,oneof=simple cron"`
	CronExpression string                    `json:"cron_expression"`
	IsActive       *bool                     `json:"is_active"`
	Configuration  *TaskConfigurationRequest `json:"configuration"`
}

type TaskResponse struct {
	ID             uint               `json:"id"`
	Name           string             `json:"name"`
	Description    string             `json:"description"`
	ScheduleType   string             `json:"schedule_type"`
	CronExpression string             `json:"cron_expression"`
	IsActive       bool               `json:"is_active"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
	Configuration  *TaskConfiguration `json:"configuration,omitempty"`
	LastRun        *TaskRun           `json:"last_run,omitempty"`
}

type TaskListResponse struct {
	Tasks []TaskResponse `json:"tasks"`
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}