package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"strings"
	"time"
)

// ContentPublisher 内容发布器
type ContentPublisher struct {
	client     *http.Client
	emailConfig EmailConfig
}

// EmailConfig 邮件配置
type EmailConfig struct {
	SMTPHost     string
	SMTPPort     string
	Username     string
	Password     string
	FromAddress  string
	FromName     string
}

// WebhookPayload Webhook负载
type WebhookPayload struct {
	TaskName    string    `json:"task_name"`
	Content     string    `json:"content"`
	OutputPath  string    `json:"output_path"`
	Timestamp   time.Time `json:"timestamp"`
	Status      string    `json:"status"`
	Message     string    `json:"message"`
}

// PlatformConfig 平台配置
type PlatformConfig struct {
	Type   string                 `json:"type"`   // 平台类型：slack, discord, telegram等
	Config map[string]interface{} `json:"config"` // 平台特定配置
}

// NewContentPublisher 创建内容发布器
func NewContentPublisher(emailConfig EmailConfig) *ContentPublisher {
	return &ContentPublisher{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		emailConfig: emailConfig,
	}
}

// PublishContent 发布内容
func (p *ContentPublisher) PublishContent(content, outputPath, taskName string, emailAddresses []string, webhookURL string, platformConfigs []PlatformConfig) error {
	var errors []string
	
	// 发送邮件
	if len(emailAddresses) > 0 {
		if err := p.sendEmails(content, outputPath, taskName, emailAddresses); err != nil {
			errors = append(errors, fmt.Sprintf("Email sending failed: %v", err))
		}
	}
	
	// 调用Webhook
	if webhookURL != "" {
		if err := p.callWebhook(content, outputPath, taskName, webhookURL); err != nil {
			errors = append(errors, fmt.Sprintf("Webhook call failed: %v", err))
		}
	}
	
	// 发布到平台
	for _, config := range platformConfigs {
		if err := p.publishToPlatform(content, outputPath, taskName, config); err != nil {
			errors = append(errors, fmt.Sprintf("Platform %s publishing failed: %v", config.Type, err))
		}
	}
	
	// 如果有错误但不是全部失败，记录警告
	if len(errors) > 0 {
		return fmt.Errorf("some publishing operations failed: %s", strings.Join(errors, "; "))
	}
	
	return nil
}

// sendEmails 发送邮件
func (p *ContentPublisher) sendEmails(content, outputPath, taskName string, emailAddresses []string) error {
	if p.emailConfig.SMTPHost == "" {
		return fmt.Errorf("SMTP configuration not provided")
	}
	
	// 构建邮件内容
	subject := fmt.Sprintf("任务执行完成: %s", taskName)
	body := p.buildEmailBody(content, outputPath, taskName)
	
	// 连接SMTP服务器
	auth := smtp.PlainAuth("", p.emailConfig.Username, p.emailConfig.Password, p.emailConfig.SMTPHost)
	addr := fmt.Sprintf("%s:%s", p.emailConfig.SMTPHost, p.emailConfig.SMTPPort)
	
	for _, email := range emailAddresses {
		if err := p.sendSingleEmail(auth, addr, email, subject, body); err != nil {
			return fmt.Errorf("failed to send email to %s: %w", email, err)
		}
	}
	
	return nil
}

// sendSingleEmail 发送单个邮件
func (p *ContentPublisher) sendSingleEmail(auth smtp.Auth, addr, to, subject, body string) error {
	msg := p.buildEmailMessage(to, subject, body)
	return smtp.SendMail(addr, auth, p.emailConfig.FromAddress, []string{to}, []byte(msg))
}

// buildEmailMessage 构建邮件消息
func (p *ContentPublisher) buildEmailMessage(to, subject, body string) string {
	var msg strings.Builder
	
	msg.WriteString(fmt.Sprintf("From: %s <%s>\r\n", p.emailConfig.FromName, p.emailConfig.FromAddress))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", to))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(body)
	
	return msg.String()
}

// buildEmailBody 构建邮件正文
func (p *ContentPublisher) buildEmailBody(content, outputPath, taskName string) string {
	var body strings.Builder
	
	body.WriteString("<!DOCTYPE html>\n")
	body.WriteString("<html>\n")
	body.WriteString("<head>\n")
	body.WriteString("    <meta charset=\"UTF-8\">\n")
	body.WriteString("    <style>\n")
	body.WriteString("        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }\n")
	body.WriteString("        .header { background: #3498db; color: white; padding: 20px; text-align: center; }\n")
	body.WriteString("        .content { padding: 20px; }\n")
	body.WriteString("        .footer { background: #f8f9fa; padding: 15px; text-align: center; font-size: 12px; }\n")
	body.WriteString("        .summary { background: #e8f4fd; padding: 15px; border-left: 4px solid #3498db; margin: 20px 0; }\n")
	body.WriteString("    </style>\n")
	body.WriteString("</head>\n")
	body.WriteString("<body>\n")
	
	body.WriteString("    <div class=\"header\">\n")
	body.WriteString(fmt.Sprintf("        <h1>任务执行完成</h1>\n"))
	body.WriteString(fmt.Sprintf("        <p>任务名称: %s</p>\n", taskName))
	body.WriteString("    </div>\n")
	
	body.WriteString("    <div class=\"content\">\n")
	body.WriteString("        <h2>执行摘要</h2>\n")
	body.WriteString("        <div class=\"summary\">\n")
	body.WriteString(fmt.Sprintf("            <p><strong>完成时间:</strong> %s</p>\n", time.Now().Format("2006-01-02 15:04:05")))
	body.WriteString(fmt.Sprintf("            <p><strong>输出路径:</strong> %s</p>\n", outputPath))
	body.WriteString("        </div>\n")
	
	body.WriteString("        <h2>生成内容</h2>\n")
	body.WriteString("        <div style=\"border: 1px solid #ddd; padding: 15px; background: #f9f9f9;\">\n")
	
	// 截取内容前1000个字符作为预览
	preview := content
	if len(preview) > 1000 {
		preview = preview[:1000] + "...\n\n[内容已截断，完整内容请查看输出文件]"
	}
	
	body.WriteString(fmt.Sprintf("            <pre style=\"white-space: pre-wrap; word-wrap: break-word;\">%s</pre>\n", preview))
	body.WriteString("        </div>\n")
	body.WriteString("    </div>\n")
	
	body.WriteString("    <div class=\"footer\">\n")
	body.WriteString("        <p>此邮件由LingShu自动化系统发送</p>\n")
	body.WriteString("    </div>\n")
	
	body.WriteString("</body>\n")
	body.WriteString("</html>\n")
	
	return body.String()
}

// callWebhook 调用Webhook
func (p *ContentPublisher) callWebhook(content, outputPath, taskName, webhookURL string) error {
	payload := WebhookPayload{
		TaskName:   taskName,
		Content:    content,
		OutputPath: outputPath,
		Timestamp:  time.Now(),
		Status:     "completed",
		Message:    "Task execution completed successfully",
	}
	
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook payload: %w", err)
	}
	
	resp, err := p.client.Post(webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to call webhook: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("webhook returned status %d: %s", resp.StatusCode, string(body))
	}
	
	return nil
}

// publishToPlatform 发布到指定平台
func (p *ContentPublisher) publishToPlatform(content, outputPath, taskName string, config PlatformConfig) error {
	switch config.Type {
	case "slack":
		return p.publishToSlack(content, outputPath, taskName, config.Config)
	case "discord":
		return p.publishToDiscord(content, outputPath, taskName, config.Config)
	case "telegram":
		return p.publishToTelegram(content, outputPath, taskName, config.Config)
	default:
		return fmt.Errorf("unsupported platform: %s", config.Type)
	}
}

// publishToSlack 发布到Slack
func (p *ContentPublisher) publishToSlack(content, outputPath, taskName string, config map[string]interface{}) error {
	webhookURL, ok := config["webhook_url"].(string)
	if !ok {
		return fmt.Errorf("slack webhook_url not provided")
	}
	
	channel, _ := config["channel"].(string)
	username, _ := config["username"].(string)
	
	if username == "" {
		username = "LingShu Bot"
	}
	
	// 构建Slack消息
	message := map[string]interface{}{
		"text":     fmt.Sprintf("任务 '%s' 执行完成", taskName),
		"username": username,
	}
	
	if channel != "" {
		message["channel"] = channel
	}
	
	// 添加附件
	attachment := map[string]interface{}{
		"color":  "good",
		"title":  fmt.Sprintf("任务: %s", taskName),
		"text":   p.truncateContent(content, 500),
		"footer": "LingShu",
		"ts":     time.Now().Unix(),
	}
	
	if outputPath != "" {
		attachment["fields"] = []map[string]interface{}{
			{
				"title": "输出路径",
				"value": outputPath,
				"short": true,
			},
		}
	}
	
	message["attachments"] = []map[string]interface{}{attachment}
	
	return p.sendJSONWebhook(webhookURL, message)
}

// publishToDiscord 发布到Discord
func (p *ContentPublisher) publishToDiscord(content, outputPath, taskName string, config map[string]interface{}) error {
	webhookURL, ok := config["webhook_url"].(string)
	if !ok {
		return fmt.Errorf("discord webhook_url not provided")
	}
	
	username, _ := config["username"].(string)
	if username == "" {
		username = "LingShu Bot"
	}
	
	// 构建Discord消息
	message := map[string]interface{}{
		"username": username,
		"embeds": []map[string]interface{}{
			{
				"title":       fmt.Sprintf("任务执行完成: %s", taskName),
				"description": p.truncateContent(content, 1000),
				"color":       3447003, // 蓝色
				"timestamp":   time.Now().Format(time.RFC3339),
				"footer": map[string]interface{}{
					"text": "LingShu",
				},
			},
		},
	}
	
	if outputPath != "" {
		embed := message["embeds"].([]map[string]interface{})[0]
		embed["fields"] = []map[string]interface{}{
			{
				"name":   "输出路径",
				"value":  outputPath,
				"inline": true,
			},
		}
	}
	
	return p.sendJSONWebhook(webhookURL, message)
}

// publishToTelegram 发布到Telegram
func (p *ContentPublisher) publishToTelegram(content, outputPath, taskName string, config map[string]interface{}) error {
	botToken, ok := config["bot_token"].(string)
	if !ok {
		return fmt.Errorf("telegram bot_token not provided")
	}
	
	chatID, ok := config["chat_id"].(string)
	if !ok {
		return fmt.Errorf("telegram chat_id not provided")
	}
	
	// 构建消息文本
	var msgText strings.Builder
	msgText.WriteString(fmt.Sprintf("🎉 *任务执行完成*\n\n"))
	msgText.WriteString(fmt.Sprintf("📋 **任务名称**: %s\n", taskName))
	msgText.WriteString(fmt.Sprintf("⏰ **完成时间**: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	
	if outputPath != "" {
		msgText.WriteString(fmt.Sprintf("📁 **输出路径**: %s\n", outputPath))
	}
	
	msgText.WriteString("\n📄 **内容预览**:\n```\n")
	msgText.WriteString(p.truncateContent(content, 500))
	msgText.WriteString("\n```")
	
	// 发送消息
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	message := map[string]interface{}{
		"chat_id":    chatID,
		"text":       msgText.String(),
		"parse_mode": "Markdown",
	}
	
	return p.sendJSONWebhook(url, message)
}

// sendJSONWebhook 发送JSON Webhook
func (p *ContentPublisher) sendJSONWebhook(url string, payload interface{}) error {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}
	
	resp, err := p.client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("webhook returned status %d: %s", resp.StatusCode, string(body))
	}
	
	return nil
}

// truncateContent 截断内容
func (p *ContentPublisher) truncateContent(content string, maxLength int) string {
	if len(content) <= maxLength {
		return content
	}
	return content[:maxLength] + "..."
}

// TestEmailConfig 测试邮件配置
func (p *ContentPublisher) TestEmailConfig() error {
	if p.emailConfig.SMTPHost == "" {
		return fmt.Errorf("SMTP configuration not provided")
	}
	
	// 尝试连接SMTP服务器
	auth := smtp.PlainAuth("", p.emailConfig.Username, p.emailConfig.Password, p.emailConfig.SMTPHost)
	addr := fmt.Sprintf("%s:%s", p.emailConfig.SMTPHost, p.emailConfig.SMTPPort)
	
	// 发送测试邮件给自己
	subject := "LingShu 邮件配置测试"
	body := "这是一封测试邮件，用于验证邮件配置是否正确。"
	
	return p.sendSingleEmail(auth, addr, p.emailConfig.FromAddress, subject, body)
}