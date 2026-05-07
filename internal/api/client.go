package api

import (
	"context"
	"fmt"

	"chat-team/internal/models"
)

// NewClientByProvider 根据 provider 创建对应的 API 客户端
func NewClientByProvider(role *models.AIRole) (APIClient, error) {
	switch role.Provider {
	case "openai":
		return NewOpenAIClient(role)
	case "claude":
		return NewClaudeClient(role)
	case "gemini":
		return NewGeminiClient(role)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", role.Provider)
	}
}

// APIClient AI API 客户端接口
type APIClient interface {
	Chat(ctx context.Context, messages []models.ChatMessage, role *models.AIRole) (string, error)
	ChatStream(ctx context.Context, messages []models.ChatMessage, role *models.AIRole, callback func(chunk string)) error
}
