package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// OutputFormatter 输出格式化器
type OutputFormatter struct {
	outputDir string
}

// NewOutputFormatter 创建输出格式化器
func NewOutputFormatter(outputDir string) *OutputFormatter {
	if outputDir == "" {
		outputDir = "./output"
	}
	return &OutputFormatter{
		outputDir: outputDir,
	}
}

// FormatOutput 格式化输出
func (f *OutputFormatter) FormatOutput(content string, format string, taskName string) (string, error) {
	// 确保输出目录存在
	if err := f.ensureOutputDir(); err != nil {
		return "", err
	}
	
	// 生成文件名
	timestamp := time.Now().Format("20060102_150405")
	safeTaskName := f.sanitizeFileName(taskName)
	
	switch format {
	case "markdown_folder":
		return f.createMarkdownFolder(content, safeTaskName, timestamp)
	case "pdf":
		return f.createPDF(content, safeTaskName, timestamp)
	default:
		return "", fmt.Errorf("unsupported output format: %s", format)
	}
}

// createMarkdownFolder 创建Markdown文件夹
func (f *OutputFormatter) createMarkdownFolder(content, taskName, timestamp string) (string, error) {
	// 创建任务专用文件夹
	folderName := fmt.Sprintf("%s_%s", taskName, timestamp)
	folderPath := filepath.Join(f.outputDir, folderName)
	
	if err := os.MkdirAll(folderPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create folder %s: %w", folderPath, err)
	}
	
	// 创建主要内容文件
	mainFile := filepath.Join(folderPath, "README.md")
	if err := f.writeFile(mainFile, content); err != nil {
		return "", err
	}
	
	// 创建元数据文件
	metadataFile := filepath.Join(folderPath, "metadata.md")
	metadata := f.generateMetadata(taskName, timestamp)
	if err := f.writeFile(metadataFile, metadata); err != nil {
		return "", err
	}
	
	// 如果内容很长，尝试分割成多个文件
	if len(content) > 10000 {
		if err := f.splitContentIntoFiles(content, folderPath); err != nil {
			// 分割失败不影响主要功能
			fmt.Printf("Warning: failed to split content: %v\n", err)
		}
	}
	
	return folderPath, nil
}

// createPDF 创建PDF文件
func (f *OutputFormatter) createPDF(content, taskName, timestamp string) (string, error) {
	// 注意：这里需要PDF生成库，如wkhtmltopdf或类似工具
	// 现在先创建HTML文件，后续可以转换为PDF
	
	fileName := fmt.Sprintf("%s_%s.html", taskName, timestamp)
	filePath := filepath.Join(f.outputDir, fileName)
	
	// 将Markdown内容转换为HTML
	htmlContent := f.markdownToHTML(content, taskName)
	
	if err := f.writeFile(filePath, htmlContent); err != nil {
		return "", err
	}
	
	// TODO: 这里应该调用PDF转换工具
	// 现在返回HTML文件路径
	return filePath, nil
}

// splitContentIntoFiles 将长内容分割成多个文件
func (f *OutputFormatter) splitContentIntoFiles(content, folderPath string) error {
	// 按章节分割内容
	sections := f.splitByHeaders(content)
	
	for i, section := range sections {
		if strings.TrimSpace(section) == "" {
			continue
		}
		
		fileName := fmt.Sprintf("section_%02d.md", i+1)
		filePath := filepath.Join(folderPath, fileName)
		
		if err := f.writeFile(filePath, section); err != nil {
			return err
		}
	}
	
	return nil
}

// splitByHeaders 按标题分割内容
func (f *OutputFormatter) splitByHeaders(content string) []string {
	lines := strings.Split(content, "\n")
	var sections []string
	var currentSection strings.Builder
	
	for _, line := range lines {
		// 检查是否是标题行
		if strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ") {
			// 保存当前章节
			if currentSection.Len() > 0 {
				sections = append(sections, currentSection.String())
				currentSection.Reset()
			}
		}
		
		currentSection.WriteString(line + "\n")
	}
	
	// 添加最后一个章节
	if currentSection.Len() > 0 {
		sections = append(sections, currentSection.String())
	}
	
	return sections
}

// markdownToHTML 将Markdown转换为HTML
func (f *OutputFormatter) markdownToHTML(content, title string) string {
	var html strings.Builder
	
	html.WriteString("<!DOCTYPE html>\n")
	html.WriteString("<html lang=\"zh-CN\">\n")
	html.WriteString("<head>\n")
	html.WriteString("    <meta charset=\"UTF-8\">\n")
	html.WriteString("    <meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n")
	html.WriteString(fmt.Sprintf("    <title>%s</title>\n", title))
	html.WriteString("    <style>\n")
	html.WriteString(f.getHTMLStyles())
	html.WriteString("    </style>\n")
	html.WriteString("</head>\n")
	html.WriteString("<body>\n")
	html.WriteString("    <div class=\"container\">\n")
	
	// 简单的Markdown到HTML转换
	htmlContent := f.simpleMarkdownToHTML(content)
	html.WriteString(htmlContent)
	
	html.WriteString("    </div>\n")
	html.WriteString("</body>\n")
	html.WriteString("</html>\n")
	
	return html.String()
}

// simpleMarkdownToHTML 简单的Markdown到HTML转换
func (f *OutputFormatter) simpleMarkdownToHTML(content string) string {
	lines := strings.Split(content, "\n")
	var html strings.Builder
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		if line == "" {
			html.WriteString("<br>\n")
			continue
		}
		
		// 标题
		if strings.HasPrefix(line, "### ") {
			html.WriteString(fmt.Sprintf("<h3>%s</h3>\n", line[4:]))
		} else if strings.HasPrefix(line, "## ") {
			html.WriteString(fmt.Sprintf("<h2>%s</h2>\n", line[3:]))
		} else if strings.HasPrefix(line, "# ") {
			html.WriteString(fmt.Sprintf("<h1>%s</h1>\n", line[2:]))
		} else if strings.HasPrefix(line, "- ") {
			// 列表项
			html.WriteString(fmt.Sprintf("<li>%s</li>\n", line[2:]))
		} else {
			// 普通段落
			html.WriteString(fmt.Sprintf("<p>%s</p>\n", line))
		}
	}
	
	return html.String()
}

// getHTMLStyles 获取HTML样式
func (f *OutputFormatter) getHTMLStyles() string {
	return `
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
        }
        .container {
            background: white;
            padding: 30px;
            border-radius: 8px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1, h2, h3 {
            color: #2c3e50;
            margin-top: 30px;
            margin-bottom: 15px;
        }
        h1 {
            border-bottom: 2px solid #3498db;
            padding-bottom: 10px;
        }
        p {
            margin-bottom: 15px;
            text-align: justify;
        }
        li {
            margin-bottom: 5px;
        }
        code {
            background: #f8f9fa;
            padding: 2px 4px;
            border-radius: 3px;
            font-family: 'Monaco', 'Consolas', monospace;
        }
    `
}

// generateMetadata 生成元数据
func (f *OutputFormatter) generateMetadata(taskName, timestamp string) string {
	var metadata strings.Builder
	
	metadata.WriteString("# 任务执行元数据\n\n")
	metadata.WriteString(fmt.Sprintf("- **任务名称**: %s\n", taskName))
	metadata.WriteString(fmt.Sprintf("- **生成时间**: %s\n", timestamp))
	metadata.WriteString(fmt.Sprintf("- **生成日期**: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	metadata.WriteString("- **格式版本**: 1.0\n")
	metadata.WriteString("\n## 文件说明\n\n")
	metadata.WriteString("- `README.md`: 主要内容文件\n")
	metadata.WriteString("- `metadata.md`: 本元数据文件\n")
	metadata.WriteString("- `section_*.md`: 内容分章节文件（如果适用）\n")
	
	return metadata.String()
}

// ensureOutputDir 确保输出目录存在
func (f *OutputFormatter) ensureOutputDir() error {
	return os.MkdirAll(f.outputDir, 0755)
}

// writeFile 写入文件
func (f *OutputFormatter) writeFile(filePath, content string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", filePath, err)
	}
	defer file.Close()
	
	if _, err := file.WriteString(content); err != nil {
		return fmt.Errorf("failed to write to file %s: %w", filePath, err)
	}
	
	return nil
}

// sanitizeFileName 清理文件名
func (f *OutputFormatter) sanitizeFileName(name string) string {
	// 移除或替换不安全的字符
	replacer := strings.NewReplacer(
		" ", "_",
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	
	clean := replacer.Replace(name)
	
	// 限制长度
	if len(clean) > 50 {
		clean = clean[:50]
	}
	
	// 移除开头和结尾的下划线
	clean = strings.Trim(clean, "_")
	
	if clean == "" {
		clean = "untitled"
	}
	
	return clean
}

// GetOutputPath 获取输出路径
func (f *OutputFormatter) GetOutputPath() string {
	return f.outputDir
}

// CleanOldFiles 清理旧文件（可选功能）
func (f *OutputFormatter) CleanOldFiles(maxAge time.Duration) error {
	entries, err := os.ReadDir(f.outputDir)
	if err != nil {
		return err
	}
	
	cutoff := time.Now().Add(-maxAge)
	
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		
		if info.ModTime().Before(cutoff) {
			filePath := filepath.Join(f.outputDir, entry.Name())
			if entry.IsDir() {
				os.RemoveAll(filePath)
			} else {
				os.Remove(filePath)
			}
		}
	}
	
	return nil
}