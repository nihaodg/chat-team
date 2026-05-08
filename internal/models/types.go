package models

import "time"

// AI 角色定义
type AIRole struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Avatar       string     `json:"avatar"`
	Description  string     `json:"description"`
	Provider     string     `json:"provider"`
	Model        string     `json:"model"`
	APIKey       string     `json:"apiKey"`
	BaseURL      string     `json:"baseUrl"`
	SystemPrompt string     `json:"systemPrompt"`
	Color        string     `json:"color"`
	CreatedAt    *time.Time `json:"createdAt,omitempty"`
	UpdatedAt    *time.Time `json:"updatedAt,omitempty"`
}

// 聊天消息
type ChatMessage struct {
	ID        string     `json:"id"`
	RoleID    string     `json:"roleId"`
	Content   string     `json:"content"`
	Timestamp *time.Time `json:"timestamp,omitempty"`
}
