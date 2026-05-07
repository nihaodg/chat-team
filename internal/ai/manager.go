package ai

import (
	"context"
	"fmt"
	"sync"

	"aichat/internal/api"
	"aichat/internal/models"
)

// Manager 管理所有 AI 角色
type Manager struct {
	mu     sync.RWMutex
	roles  map[string]*models.AIRole
	clients map[string]APIClient
}

// APIClient AI API 客户端接口
type APIClient interface {
	Chat(ctx context.Context, messages []models.ChatMessage, role *models.AIRole) (string, error)
	ChatStream(ctx context.Context, messages []models.ChatMessage, role *models.AIRole, callback func(chunk string)) error
}

// NewManager 创建 AI 管理器
func NewManager() *Manager {
	return &Manager{
		roles:   make(map[string]*models.AIRole),
		clients: make(map[string]APIClient),
	}
}

// AddRole 添加 AI 角色
func (m *Manager) AddRole(role *models.AIRole) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if role.ID == "" {
		return fmt.Errorf("role ID cannot be empty")
	}

	m.roles[role.ID] = role
	return nil
}

// RemoveRole 删除 AI 角色
func (m *Manager) RemoveRole(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.roles[id]; !ok {
		return fmt.Errorf("role not found: %s", id)
	}

	delete(m.roles, id)
	delete(m.clients, id)
	return nil
}

// GetRole 获取 AI 角色
func (m *Manager) GetRole(id string) (*models.AIRole, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	role, ok := m.roles[id]
	if !ok {
		return nil, fmt.Errorf("role not found: %s", id)
	}
	return role, nil
}

// ListRoles 列出所有 AI 角色
func (m *Manager) ListRoles() []*models.AIRole {
	m.mu.RLock()
	defer m.mu.RUnlock()

	roles := make([]*models.AIRole, 0, len(m.roles))
	for _, role := range m.roles {
		roles = append(roles, role)
	}
	return roles
}

// GetClient 获取 AI 角色的 API 客户端
func (m *Manager) GetClient(role *models.AIRole) (APIClient, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if client, ok := m.clients[role.ID]; ok {
		return client, nil
	}

	// 根据 provider 创建对应的客户端
	client, err := api.NewClientByProvider(role)
	if err != nil {
		return nil, err
	}

	m.clients[role.ID] = client
	return client, nil
}

// QueryAI 向指定 AI 角色发送消息并获取回复
func (m *Manager) QueryAI(ctx context.Context, message string, role *models.AIRole, history []models.ChatMessage) (string, error) {
	client, err := m.GetClient(role)
	if err != nil {
		return "", fmt.Errorf("failed to get client: %w", err)
	}

	return client.Chat(ctx, history, role)
}

// QueryAIStream 流式查询
func (m *Manager) QueryAIStream(ctx context.Context, message string, role *models.AIRole, history []models.ChatMessage, callback func(chunk string)) error {
	client, err := m.GetClient(role)
	if err != nil {
		return fmt.Errorf("failed to get client: %w", err)
	}

	return client.ChatStream(ctx, history, role, callback)
}
