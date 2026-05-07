package models

import "time"

// AI 角色定义
type AIRole struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Avatar       string    `json:"avatar"`
	Description  string    `json:"description"`
	Provider     string    `json:"provider"`
	Model        string    `json:"model"`
	APIKey       string    `json:"apiKey"`
	BaseURL      string    `json:"baseUrl"`
	SystemPrompt string    `json:"systemPrompt"`
	Color        string    `json:"color"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// 聊天消息
type ChatMessage struct {
	ID          string    `json:"id"`
	SessionID   string    `json:"sessionId"`
	RoleID      string    `json:"roleId"`
	Content     string    `json:"content"`
	Timestamp   time.Time `json:"timestamp"`
	Mentions    []string  `json:"mentions"`
	IsStreaming bool      `json:"isStreaming"`
}

// 聊天会话
type ChatSession struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	RoleIDs     []string  `json:"roleIds"`     // 会话中包含的 AI 角色
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	MessageCount int      `json:"messageCount"`
}

// API 配置
type APIConfig struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseUrl"`
	APIKey   string `json:"apiKey"`
	Enabled  bool   `json:"enabled"`
}
