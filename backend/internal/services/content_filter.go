package services

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ContentFilter 内容过滤器
type ContentFilter struct {
	llmService LLMServiceInterface // LLM服务，用于智能筛选
}

// NewContentFilter 创建内容过滤器
func NewContentFilter(llmService LLMServiceInterface) *ContentFilter {
	return &ContentFilter{
		llmService: llmService,
	}
}

// FilterOptions 过滤选项
type FilterOptions struct {
	TimeRangeHours uint     // 时间范围（小时）
	Keywords       []string // 关键词列表
	LLMPrompt      string   // LLM筛选提示词
	MaxItems       int      // 最大条目数
}

// FilterContent 过滤内容
func (f *ContentFilter) FilterContent(items []FeedItem, options FilterOptions) ([]FeedItem, error) {
	var filtered []FeedItem
	
	// 第一步：时间过滤
	if options.TimeRangeHours > 0 {
		items = f.filterByTime(items, options.TimeRangeHours)
	}
	
	// 第二步：关键词过滤
	if len(options.Keywords) > 0 {
		items = f.filterByKeywords(items, options.Keywords)
	}
	
	// 第三步：LLM智能筛选
	if options.LLMPrompt != "" && f.llmService != nil {
		var err error
		items, err = f.filterByLLM(items, options.LLMPrompt)
		if err != nil {
			return nil, fmt.Errorf("LLM filtering failed: %w", err)
		}
	}
	
	// 第四步：按发布时间排序（最新的在前）
	sort.Slice(items, func(i, j int) bool {
		return items[i].PubDate.After(items[j].PubDate)
	})
	
	// 第五步：限制数量
	if options.MaxItems > 0 && len(items) > options.MaxItems {
		items = items[:options.MaxItems]
	}
	
	filtered = items
	return filtered, nil
}

// filterByTime 按时间过滤
func (f *ContentFilter) filterByTime(items []FeedItem, hours uint) []FeedItem {
	if hours == 0 {
		return items
	}
	
	cutoffTime := time.Now().Add(-time.Duration(hours) * time.Hour)
	var filtered []FeedItem
	
	for _, item := range items {
		// 如果没有发布时间，保留该条目
		if item.PubDate.IsZero() || item.PubDate.After(cutoffTime) {
			filtered = append(filtered, item)
		}
	}
	
	return filtered
}

// filterByKeywords 按关键词过滤
func (f *ContentFilter) filterByKeywords(items []FeedItem, keywords []string) []FeedItem {
	if len(keywords) == 0 {
		return items
	}
	
	var filtered []FeedItem
	
	for _, item := range items {
		if f.containsKeywords(item, keywords) {
			filtered = append(filtered, item)
		}
	}
	
	return filtered
}

// containsKeywords 检查条目是否包含关键词
func (f *ContentFilter) containsKeywords(item FeedItem, keywords []string) bool {
	// 将标题、描述和内容合并为一个字符串进行搜索
	content := strings.ToLower(fmt.Sprintf("%s %s %s", item.Title, item.Description, item.Content))
	
	for _, keyword := range keywords {
		keyword = strings.ToLower(strings.TrimSpace(keyword))
		if keyword == "" {
			continue
		}
		
		// 支持正则表达式
		if strings.HasPrefix(keyword, "/") && strings.HasSuffix(keyword, "/") {
			pattern := keyword[1 : len(keyword)-1]
			if matched, err := regexp.MatchString(pattern, content); err == nil && matched {
				return true
			}
		} else {
			// 普通字符串匹配
			if strings.Contains(content, keyword) {
				return true
			}
		}
	}
	
	return false
}

// filterByLLM 使用LLM进行智能筛选
func (f *ContentFilter) filterByLLM(items []FeedItem, prompt string) ([]FeedItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	
	// 为了避免LLM调用过于频繁，我们批量处理
	batchSize := 10
	var filtered []FeedItem
	
	for i := 0; i < len(items); i += batchSize {
		end := i + batchSize
		if end > len(items) {
			end = len(items)
		}
		
		batch := items[i:end]
		filteredBatch, err := f.filterBatchByLLM(batch, prompt)
		if err != nil {
			// 如果LLM筛选失败，保留原始批次
			filtered = append(filtered, batch...)
		} else {
			filtered = append(filtered, filteredBatch...)
		}
	}
	
	return filtered, nil
}

// filterBatchByLLM 使用LLM筛选一批内容
func (f *ContentFilter) filterBatchByLLM(items []FeedItem, prompt string) ([]FeedItem, error) {
	// 构建LLM输入
	var itemsText strings.Builder
	itemsText.WriteString("请根据以下筛选要求，从下面的文章列表中选择符合要求的文章。\n\n")
	itemsText.WriteString("筛选要求：\n")
	itemsText.WriteString(prompt)
	itemsText.WriteString("\n\n文章列表：\n")
	
	for i, item := range items {
		itemsText.WriteString(fmt.Sprintf("%d. 标题：%s\n", i+1, item.Title))
		itemsText.WriteString(fmt.Sprintf("   描述：%s\n", item.Description))
		itemsText.WriteString(fmt.Sprintf("   链接：%s\n", item.Link))
		itemsText.WriteString("\n")
	}
	
	itemsText.WriteString("请返回符合要求的文章编号（用逗号分隔，例如：1,3,5）：")
	
	// 调用LLM
	response, err := f.llmService.GenerateContent(itemsText.String())
	if err != nil {
		return nil, err
	}
	
	// 解析LLM响应
	selectedIndices := f.parseLLMResponse(response)
	
	// 根据选择的索引返回过滤后的条目
	var filtered []FeedItem
	for _, index := range selectedIndices {
		if index >= 1 && index <= len(items) {
			filtered = append(filtered, items[index-1])
		}
	}
	
	return filtered, nil
}

// parseLLMResponse 解析LLM响应，提取选中的文章编号
func (f *ContentFilter) parseLLMResponse(response string) []int {
	var indices []int
	
	// 查找数字模式
	re := regexp.MustCompile(`\d+`)
	matches := re.FindAllString(response, -1)
	
	for _, match := range matches {
		if index := parseInt(match); index > 0 {
			indices = append(indices, index)
		}
	}
	
	return indices
}

// parseInt 安全地解析整数
func parseInt(s string) int {
	var result int
	for _, r := range s {
		if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
		} else {
			break
		}
	}
	return result
}

// GetFilterStats 获取过滤统计信息
func (f *ContentFilter) GetFilterStats(originalCount, filteredCount int) map[string]interface{} {
	return map[string]interface{}{
		"original_count": originalCount,
		"filtered_count": filteredCount,
		"filter_rate":    float64(filteredCount) / float64(originalCount) * 100,
	}
}