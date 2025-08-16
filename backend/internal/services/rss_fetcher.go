package services

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// RSSItem RSS条目
type RSSItem struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	PubDate     string    `xml:"pubDate"`
	GUID        string    `xml:"guid"`
	Author      string    `xml:"author"`
	Category    []string  `xml:"category"`
	Content     string    `xml:"content:encoded"`
	ParsedDate  time.Time `xml:"-"`
}

// RSSChannel RSS频道
type RSSChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	PubDate     string    `xml:"pubDate"`
	Items       []RSSItem `xml:"item"`
}

// RSSFeed RSS源
type RSSFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel RSSChannel `xml:"channel"`
}

// AtomEntry Atom条目
type AtomEntry struct {
	Title   string `xml:"title"`
	Link    struct {
		Href string `xml:"href,attr"`
	} `xml:"link"`
	Summary   string    `xml:"summary"`
	Content   string    `xml:"content"`
	Published string    `xml:"published"`
	Updated   string    `xml:"updated"`
	Author    struct {
		Name string `xml:"name"`
	} `xml:"author"`
	ParsedDate time.Time `xml:"-"`
}

// AtomFeed Atom源
type AtomFeed struct {
	XMLName xml.Name    `xml:"feed"`
	Title   string      `xml:"title"`
	Link    string      `xml:"link"`
	Entries []AtomEntry `xml:"entry"`
}

// FeedItem 统一的Feed条目接口
type FeedItem struct {
	Title       string
	Link        string
	Description string
	Content     string
	PubDate     time.Time
	Author      string
	Source      string // RSS源URL
}

// RSSFetcher RSS抓取器
type RSSFetcher struct {
	client *http.Client
}

// NewRSSFetcher 创建RSS抓取器
func NewRSSFetcher() *RSSFetcher {
	return &RSSFetcher{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// FetchRSS 抓取RSS源
func (f *RSSFetcher) FetchRSS(url string) ([]FeedItem, error) {
	resp, err := f.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch RSS from %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error %d when fetching %s", resp.StatusCode, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// 尝试解析为RSS
	if items, err := f.parseRSS(body, url); err == nil {
		return items, nil
	}

	// 尝试解析为Atom
	if items, err := f.parseAtom(body, url); err == nil {
		return items, nil
	}

	return nil, fmt.Errorf("failed to parse feed from %s: unsupported format", url)
}

// parseRSS 解析RSS格式
func (f *RSSFetcher) parseRSS(data []byte, sourceURL string) ([]FeedItem, error) {
	var feed RSSFeed
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, err
	}

	var items []FeedItem
	for _, item := range feed.Channel.Items {
		pubDate := f.parseDate(item.PubDate)
		
		feedItem := FeedItem{
			Title:       strings.TrimSpace(item.Title),
			Link:        strings.TrimSpace(item.Link),
			Description: strings.TrimSpace(item.Description),
			Content:     strings.TrimSpace(item.Content),
			PubDate:     pubDate,
			Author:      strings.TrimSpace(item.Author),
			Source:      sourceURL,
		}
		
		// 如果没有内容，使用描述
		if feedItem.Content == "" {
			feedItem.Content = feedItem.Description
		}
		
		items = append(items, feedItem)
	}

	return items, nil
}

// parseAtom 解析Atom格式
func (f *RSSFetcher) parseAtom(data []byte, sourceURL string) ([]FeedItem, error) {
	var feed AtomFeed
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, err
	}

	var items []FeedItem
	for _, entry := range feed.Entries {
		pubDate := f.parseDate(entry.Published)
		if pubDate.IsZero() {
			pubDate = f.parseDate(entry.Updated)
		}
		
		feedItem := FeedItem{
			Title:       strings.TrimSpace(entry.Title),
			Link:        strings.TrimSpace(entry.Link.Href),
			Description: strings.TrimSpace(entry.Summary),
			Content:     strings.TrimSpace(entry.Content),
			PubDate:     pubDate,
			Author:      strings.TrimSpace(entry.Author.Name),
			Source:      sourceURL,
		}
		
		// 如果没有内容，使用摘要
		if feedItem.Content == "" {
			feedItem.Content = feedItem.Description
		}
		
		items = append(items, feedItem)
	}

	return items, nil
}

// parseDate 解析日期字符串
func (f *RSSFetcher) parseDate(dateStr string) time.Time {
	if dateStr == "" {
		return time.Time{}
	}
	
	// 常见的日期格式
	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC3339,
		time.RFC822Z,
		time.RFC822,
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"Mon, 02 Jan 2006 15:04:05 -0700",
		"Mon, 02 Jan 2006 15:04:05 MST",
	}
	
	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t
		}
	}
	
	return time.Time{}
}

// FetchMultipleRSS 批量抓取多个RSS源
func (f *RSSFetcher) FetchMultipleRSS(urls []string) ([]FeedItem, error) {
	var allItems []FeedItem
	var errors []string
	
	for _, url := range urls {
		items, err := f.FetchRSS(url)
		if err != nil {
			errors = append(errors, fmt.Sprintf("Failed to fetch %s: %v", url, err))
			continue
		}
		allItems = append(allItems, items...)
	}
	
	if len(errors) > 0 && len(allItems) == 0 {
		return nil, fmt.Errorf("all RSS sources failed: %s", strings.Join(errors, "; "))
	}
	
	return allItems, nil
}