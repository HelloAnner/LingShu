package services

import (
	"encoding/json"
	"fmt"
	"log"
	"lingshu-backend/internal/models"
	"time"

	"gorm.io/gorm"
)

type TaskExecutor struct {
	db               *gorm.DB
	rssFetcher       *RSSFetcher
	contentFilter    *ContentFilter
	llmService       LLMServiceInterface
	outputFormatter  *OutputFormatter
	contentPublisher *ContentPublisher
}

func NewTaskExecutor(db *gorm.DB, emailConfig EmailConfig) *TaskExecutor {
	// 创建LLM服务（这里使用模拟服务，实际使用时需要配置真实的API）
	llmService := NewMockLLMService()
	
	return &TaskExecutor{
		db:               db,
		rssFetcher:       NewRSSFetcher(),
		contentFilter:    NewContentFilter(llmService),
		llmService:       llmService,
		outputFormatter:  NewOutputFormatter("./output"),
		contentPublisher: NewContentPublisher(emailConfig),
	}
}

// Execute 执行任务的完整流水线
func (e *TaskExecutor) Execute(taskID uint) error {
	// 创建任务运行记录
	taskRun := &models.TaskRun{
		TaskID:    taskID,
		Status:    "running",
		StartedAt: time.Now(),
	}

	if err := e.db.Create(taskRun).Error; err != nil {
		return fmt.Errorf("failed to create task run record: %w", err)
	}

	// 获取任务配置
	var task models.Task
	if err := e.db.Preload("Configuration").First(&task, taskID).Error; err != nil {
		e.updateTaskRun(taskRun, "failed", fmt.Sprintf("Failed to load task: %v", err))
		return fmt.Errorf("failed to load task: %w", err)
	}

	if task.Configuration == nil {
		e.updateTaskRun(taskRun, "failed", "Task configuration not found")
		return fmt.Errorf("task configuration not found")
	}

	log.Printf("Starting execution of task %d: %s", taskID, task.Name)

	// 执行五步流水线
	var logMessages []string

	// 第一步：信息获取 (Data Acquisition)
	log.Printf("Step 1: Data Acquisition for task %d", taskID)
	logMessages = append(logMessages, "Step 1: Data Acquisition started")
	items, err := e.dataAcquisition(task.Configuration)
	if err != nil {
		errorMsg := fmt.Sprintf("Data acquisition failed: %v", err)
		logMessages = append(logMessages, errorMsg)
		e.updateTaskRun(taskRun, "failed", joinLogMessages(logMessages))
		return err
	}
	logMessages = append(logMessages, "Step 1: Data Acquisition completed")

	// 第二步：内容筛选 (Content Filtering)
	log.Printf("Step 2: Content Filtering for task %d", taskID)
	logMessages = append(logMessages, "Step 2: Content Filtering started")
	filteredItems, err := e.contentFiltering(items, task.Configuration)
	if err != nil {
		errorMsg := fmt.Sprintf("Content filtering failed: %v", err)
		logMessages = append(logMessages, errorMsg)
		e.updateTaskRun(taskRun, "failed", joinLogMessages(logMessages))
		return err
	}
	logMessages = append(logMessages, "Step 2: Content Filtering completed")

	// 第三步：内容处理 (Content Processing)
	log.Printf("Step 3: Content Processing for task %d", taskID)
	logMessages = append(logMessages, "Step 3: Content Processing started")
	processedContent, err := e.contentProcessing(filteredItems, task.Configuration)
	if err != nil {
		errorMsg := fmt.Sprintf("Content processing failed: %v", err)
		logMessages = append(logMessages, errorMsg)
		e.updateTaskRun(taskRun, "failed", joinLogMessages(logMessages))
		return err
	}
	logMessages = append(logMessages, "Step 3: Content Processing completed")

	// 第四步：格式输出 (Format Output)
	log.Printf("Step 4: Format Output for task %d", taskID)
	logMessages = append(logMessages, "Step 4: Format Output started")
	outputPath, err := e.formatOutput(processedContent, task.Configuration, task.Name)
	if err != nil {
		errorMsg := fmt.Sprintf("Format output failed: %v", err)
		logMessages = append(logMessages, errorMsg)
		e.updateTaskRun(taskRun, "failed", joinLogMessages(logMessages))
		return err
	}
	logMessages = append(logMessages, "Step 4: Format Output completed")

	// 第五步：内容发布 (Content Publishing)
	log.Printf("Step 5: Content Publishing for task %d", taskID)
	logMessages = append(logMessages, "Step 5: Content Publishing started")
	if err := e.contentPublishing(processedContent, outputPath, task.Configuration, task.Name); err != nil {
		errorMsg := fmt.Sprintf("Content publishing failed: %v", err)
		logMessages = append(logMessages, errorMsg)
		e.updateTaskRun(taskRun, "failed", joinLogMessages(logMessages))
		return err
	}
	logMessages = append(logMessages, "Step 5: Content Publishing completed")

	// 任务执行成功
	logMessages = append(logMessages, "Task execution completed successfully")
	e.updateTaskRun(taskRun, "success", joinLogMessages(logMessages))
	log.Printf("Task %d executed successfully", taskID)
	return nil
}

// dataAcquisition 第一步：信息获取
func (e *TaskExecutor) dataAcquisition(config *models.TaskConfiguration) ([]FeedItem, error) {
	log.Printf("Processing %d RSS sources", len(config.RSSSources))
	
	if len(config.RSSSources) == 0 {
		return nil, fmt.Errorf("no RSS sources configured")
	}
	
	// 抓取所有RSS源
	items, err := e.rssFetcher.FetchMultipleRSS(config.RSSSources)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch RSS sources: %w", err)
	}
	
	log.Printf("Successfully fetched %d items from RSS sources", len(items))
	return items, nil
}

// contentFiltering 第二步：内容筛选
func (e *TaskExecutor) contentFiltering(items []FeedItem, config *models.TaskConfiguration) ([]FeedItem, error) {
	log.Printf("Filtering %d items with %d keywords, time range: %d hours", 
		len(items), len(config.FilterKeywords), config.FilterTimeRangeHours)
	
	filterOptions := FilterOptions{
		TimeRangeHours: config.FilterTimeRangeHours,
		Keywords:       config.FilterKeywords,
		LLMPrompt:      config.FilterLLMPrompt,
		MaxItems:       100, // 限制最大条目数
	}
	
	filteredItems, err := e.contentFilter.FilterContent(items, filterOptions)
	if err != nil {
		return nil, fmt.Errorf("content filtering failed: %w", err)
	}
	
	log.Printf("Filtered to %d items", len(filteredItems))
	return filteredItems, nil
}

// contentProcessing 第三步：内容处理
func (e *TaskExecutor) contentProcessing(items []FeedItem, config *models.TaskConfiguration) (string, error) {
	log.Printf("Processing %d items with LLM, output language: %s, style keywords: %d", 
		len(items), config.OutputLanguage, len(config.StyleKeywords))
	
	if len(items) == 0 {
		return "", fmt.Errorf("no items to process")
	}
	
	// 使用LLM处理内容
	processedContent, err := e.llmService.ProcessContent(
		items, 
		config.ProcessLLMPrompt, 
		config.OutputLanguage, 
		config.StyleKeywords,
	)
	if err != nil {
		return "", fmt.Errorf("LLM content processing failed: %w", err)
	}
	
	log.Printf("Successfully processed content, generated %d characters", len(processedContent))
	return processedContent, nil
}

// formatOutput 第四步：格式输出
func (e *TaskExecutor) formatOutput(content string, config *models.TaskConfiguration, taskName string) (string, error) {
	log.Printf("Generating output in format: %s", config.OutputFormat)
	
	outputPath, err := e.outputFormatter.FormatOutput(content, config.OutputFormat, taskName)
	if err != nil {
		return "", fmt.Errorf("output formatting failed: %w", err)
	}
	
	log.Printf("Successfully generated output at: %s", outputPath)
	return outputPath, nil
}

// contentPublishing 第五步：内容发布
func (e *TaskExecutor) contentPublishing(content, outputPath string, config *models.TaskConfiguration, taskName string) error {
	log.Printf("Publishing content to %d email addresses, webhook: %s", 
		len(config.PublishEmailTo), config.PublishWebhookURL)
	
	// 解析平台配置
	var platformConfigs []PlatformConfig
	if config.PublishPlatformConfig != "" {
		if err := json.Unmarshal([]byte(config.PublishPlatformConfig), &platformConfigs); err != nil {
			log.Printf("Warning: failed to parse platform config: %v", err)
			platformConfigs = []PlatformConfig{} // 使用空配置继续执行
		}
	}
	
	// 发布内容
	err := e.contentPublisher.PublishContent(
		content,
		outputPath,
		taskName,
		config.PublishEmailTo,
		config.PublishWebhookURL,
		platformConfigs,
	)
	
	if err != nil {
		return fmt.Errorf("content publishing failed: %w", err)
	}
	
	log.Printf("Successfully published content")
	return nil
}

// updateTaskRun 更新任务运行记录
func (e *TaskExecutor) updateTaskRun(taskRun *models.TaskRun, status, logMessage string) {
	now := time.Now()
	taskRun.Status = status
	taskRun.LogMessage = logMessage
	taskRun.FinishedAt = &now

	if err := e.db.Save(taskRun).Error; err != nil {
		log.Printf("Failed to update task run: %v", err)
	}
}

// joinLogMessages 连接日志消息
func joinLogMessages(messages []string) string {
	result := ""
	for i, msg := range messages {
		if i > 0 {
			result += "\n"
		}
		result += fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), msg)
	}
	return result
}