package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// LLMServiceInterface LLM服务接口
type LLMServiceInterface interface {
	GenerateContent(prompt string) (string, error)
	ProcessContent(items []FeedItem, prompt, outputLanguage string, styleKeywords []string) (string, error)
	SummarizeContent(content string, maxLength int) (string, error)
	TranslateContent(content, targetLanguage string) (string, error)
}

// LLMService LLM服务实现
type LLMService struct {
	client  *http.Client
	apiKey  string
	baseURL string
	model   string
}

// LLMRequest LLM请求结构
type LLMRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
}

// Message 消息结构
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// LLMResponse LLM响应结构
type LLMResponse struct {
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice 选择结构
type Choice struct {
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage 使用情况
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// NewLLMService 创建LLM服务
func NewLLMService(apiKey, baseURL, model string) *LLMService {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	if model == "" {
		model = "gpt-3.5-turbo"
	}
	
	return &LLMService{
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
	}
}

// GenerateContent 生成内容
func (s *LLMService) GenerateContent(prompt string) (string, error) {
	request := LLMRequest{
		Model: s.model,
		Messages: []Message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		MaxTokens:   2000,
		Temperature: 0.7,
	}
	
	return s.callLLM(request)
}

// ProcessContent 处理内容
func (s *LLMService) ProcessContent(items []FeedItem, prompt, outputLanguage string, styleKeywords []string) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("no items to process")
	}
	
	// 构建处理提示词
	var promptBuilder strings.Builder
	promptBuilder.WriteString("请根据以下要求处理这些文章内容：\n\n")
	promptBuilder.WriteString("处理要求：\n")
	promptBuilder.WriteString(prompt)
	promptBuilder.WriteString("\n\n")
	
	if outputLanguage != "" {
		promptBuilder.WriteString(fmt.Sprintf("输出语言：%s\n", outputLanguage))
	}
	
	if len(styleKeywords) > 0 {
		promptBuilder.WriteString(fmt.Sprintf("风格关键词：%s\n", strings.Join(styleKeywords, ", ")))
	}
	
	promptBuilder.WriteString("\n文章内容：\n")
	
	// 添加文章内容
	for i, item := range items {
		promptBuilder.WriteString(fmt.Sprintf("\n=== 文章 %d ===\n", i+1))
		promptBuilder.WriteString(fmt.Sprintf("标题：%s\n", item.Title))
		promptBuilder.WriteString(fmt.Sprintf("来源：%s\n", item.Source))
		promptBuilder.WriteString(fmt.Sprintf("发布时间：%s\n", item.PubDate.Format("2006-01-02 15:04:05")))
		promptBuilder.WriteString(fmt.Sprintf("内容：%s\n", item.Content))
	}
	
	promptBuilder.WriteString("\n请根据上述要求处理这些文章，生成一份综合报告。")
	
	return s.GenerateContent(promptBuilder.String())
}

// SummarizeContent 总结内容
func (s *LLMService) SummarizeContent(content string, maxLength int) (string, error) {
	prompt := fmt.Sprintf("请将以下内容总结为不超过%d字的摘要：\n\n%s", maxLength, content)
	return s.GenerateContent(prompt)
}

// TranslateContent 翻译内容
func (s *LLMService) TranslateContent(content, targetLanguage string) (string, error) {
	prompt := fmt.Sprintf("请将以下内容翻译为%s：\n\n%s", targetLanguage, content)
	return s.GenerateContent(prompt)
}

// callLLM 调用LLM API
func (s *LLMService) callLLM(request LLMRequest) (string, error) {
	// 序列化请求
	requestBody, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}
	
	// 创建HTTP请求
	req, err := http.NewRequest("POST", s.baseURL+"/chat/completions", bytes.NewBuffer(requestBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	
	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	
	// 发送请求
	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	// 读取响应
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}
	
	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LLM API error %d: %s", resp.StatusCode, string(responseBody))
	}
	
	// 解析响应
	var llmResponse LLMResponse
	if err := json.Unmarshal(responseBody, &llmResponse); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}
	
	// 检查响应是否有效
	if len(llmResponse.Choices) == 0 {
		return "", fmt.Errorf("no choices in LLM response")
	}
	
	return llmResponse.Choices[0].Message.Content, nil
}

// MockLLMService 模拟LLM服务（用于测试）
type MockLLMService struct{}

// NewMockLLMService 创建模拟LLM服务
func NewMockLLMService() *MockLLMService {
	return &MockLLMService{}
}

// GenerateContent 模拟生成内容
func (m *MockLLMService) GenerateContent(prompt string) (string, error) {
	// 简单的模拟响应
	if strings.Contains(prompt, "筛选") {
		return "1,2,3", nil // 模拟筛选结果
	}
	
	if strings.Contains(prompt, "处理") || strings.Contains(prompt, "生成") {
		return "这是一份基于提供内容生成的综合报告。\n\n## 主要内容\n\n根据分析，主要包含以下几个方面的内容...\n\n## 总结\n\n综合来看，这些内容反映了当前的重要趋势和发展方向。", nil
	}
	
	return "这是LLM生成的模拟响应内容。", nil
}

// ProcessContent 模拟处理内容
func (m *MockLLMService) ProcessContent(items []FeedItem, prompt, outputLanguage string, styleKeywords []string) (string, error) {
	return m.GenerateContent("处理内容")
}

// SummarizeContent 模拟总结内容
func (m *MockLLMService) SummarizeContent(content string, maxLength int) (string, error) {
	return "这是内容的简要总结。", nil
}

// TranslateContent 模拟翻译内容
func (m *MockLLMService) TranslateContent(content, targetLanguage string) (string, error) {
	return fmt.Sprintf("这是翻译为%s的内容。", targetLanguage), nil
}