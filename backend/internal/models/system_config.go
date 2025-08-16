package models

import (
	"time"

	"gorm.io/gorm"
)

// SystemConfig 系统配置模型
type SystemConfig struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	ConfigKey   string         `json:"config_key" gorm:"uniqueIndex;size:100;not null"`
	ConfigValue string         `json:"config_value" gorm:"type:text"`
	Description string         `json:"description" gorm:"type:text"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 指定表名
func (SystemConfig) TableName() string {
	return "system_configs"
}

// SystemConfigCreateRequest 系统配置创建请求
type SystemConfigCreateRequest struct {
	ConfigKey   string `json:"config_key" binding:"required,max=100"`
	ConfigValue string `json:"config_value" binding:"required"`
	Description string `json:"description"`
}

// SystemConfigUpdateRequest 系统配置更新请求
type SystemConfigUpdateRequest struct {
	ConfigValue string `json:"config_value" binding:"required"`
	Description string `json:"description"`
}

// SystemConfigResponse 系统配置响应
type SystemConfigResponse struct {
	ID          uint      `json:"id"`
	ConfigKey   string    `json:"config_key"`
	ConfigValue string    `json:"config_value"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ToResponse 转换为响应格式
func (sc *SystemConfig) ToResponse() *SystemConfigResponse {
	return &SystemConfigResponse{
		ID:          sc.ID,
		ConfigKey:   sc.ConfigKey,
		ConfigValue: sc.ConfigValue,
		Description: sc.Description,
		CreatedAt:   sc.CreatedAt,
		UpdatedAt:   sc.UpdatedAt,
	}
}

// 预定义的系统配置键
const (
	ConfigAppName               = "app_name"
	ConfigAppVersion            = "app_version"
	ConfigMaxConcurrentTasks    = "max_concurrent_tasks"
	ConfigDefaultTimeout        = "default_timeout"
	ConfigEnableEmailNotifications = "enable_email_notifications"
	ConfigLLMAPIKey             = "llm_api_key"
	ConfigLLMBaseURL            = "llm_base_url"
	ConfigSMTPHost              = "smtp_host"
	ConfigSMTPPort              = "smtp_port"
	ConfigSMTPUsername          = "smtp_username"
	ConfigSMTPPassword          = "smtp_password"
)

// GetDefaultConfigs 获取默认配置
func GetDefaultConfigs() []SystemConfig {
	return []SystemConfig{
		{
			ConfigKey:   ConfigAppName,
			ConfigValue: "LingShu",
			Description: "应用名称",
		},
		{
			ConfigKey:   ConfigAppVersion,
			ConfigValue: "1.0.0",
			Description: "应用版本",
		},
		{
			ConfigKey:   ConfigMaxConcurrentTasks,
			ConfigValue: "10",
			Description: "最大并发任务数",
		},
		{
			ConfigKey:   ConfigDefaultTimeout,
			ConfigValue: "300",
			Description: "默认超时时间（秒）",
		},
		{
			ConfigKey:   ConfigEnableEmailNotifications,
			ConfigValue: "false",
			Description: "是否启用邮件通知",
		},
	}
}