package models

import "time"

// AI 角色定义
type AIRole struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Avatar      string    `json:"avatar"`
	Description string    `json:"description"`
	Provider    string    `json:"provider"`    // openai, claude, gemini, etc.
	Model       string    `json:"model"`       // gpt-4, claude-3, etc.
	APIKey      string    `json:"apiKey"`
	BaseURL     string    `json:"baseUrl"`     // 自定义 API 端点
	SystemPrompt string   `json:"systemPrompt"` // 系统提示词
	Color       string    `json:"color"`       // 聊天气泡颜色
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// 聊天消息
type ChatMessage struct {
	ID        string    `json:"id"`
	RoleID    string    `json:"roleId"`    // 发送者角色 ID，空表示用户
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
	Mentions  []string  `json:"mentions"`  // @的 AI 角色 ID 列表
	IsStreaming bool   `json:"isStreaming"`
}

// API 配置
type APIConfig struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseUrl"`
	APIKey   string `json:"apiKey"`
	Enabled  bool   `json:"enabled"`
}

// 聊天会话
type ChatSession struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Messages  []ChatMessage `json:"messages"`
	CreatedAt time.Time   `json:"createdAt"`
}
