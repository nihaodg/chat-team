package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"chat-team/internal/ai"
	"chat-team/internal/models"
	"chat-team/internal/store"
)

func ptrTime(t time.Time) *time.Time {
	return &t
}

// App struct
type App struct {
	ctx     context.Context
	manager *ai.Manager
	store   *store.Store
	mu      sync.Mutex
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called at application startup
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.manager = ai.NewManager()

	var err error
	a.store, err = store.NewStore("chat-team.db")
	if err != nil {
		fmt.Printf("Warning: Failed to initialize store: %v\n", err)
		return
	}

	// 加载角色
	roles, err := a.store.GetAIRoles()
	if err == nil {
		for _, role := range roles {
			a.manager.AddRole(role)
		}
	}
}

// ====== 角色管理 ======

func (a *App) AddAIRole(role models.AIRole) error {
	role.ID = store.GenerateID()
	if err := a.manager.AddRole(&role); err != nil {
		return err
	}
	return a.store.SaveAIRole(&role)
}

func (a *App) RemoveAIRole(id string) error {
	if err := a.manager.RemoveRole(id); err != nil {
		return err
	}
	return a.store.DeleteAIRole(id)
}

func (a *App) GetAIRoles() []*models.AIRole {
	return a.manager.ListRoles()
}

// ====== 聊天 ======

func (a *App) SendMessage(roleID, content string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	msg := &models.ChatMessage{
		ID:        store.GenerateID(),
		RoleID:    roleID,
		Content:   content,
		Timestamp: ptrTime(store.Now()),
	}

	if err := a.store.SaveMessage(msg); err != nil {
		return "", fmt.Errorf("save message failed: %w", err)
	}

	return msg.ID, nil
}

func (a *App) QueryAI(roleID string) string {
	a.mu.Lock()
	defer a.mu.Unlock()

	role, err := a.manager.GetRole(roleID)
	if err != nil {
		return fmt.Sprintf("Error: role not found")
	}

	// 获取历史消息
	msgs, err := a.store.GetMessages(50)
	if err != nil {
		msgs = []models.ChatMessage{}
	}

	reply, err := a.manager.QueryAI(a.ctx, role, msgs)
	if err != nil {
		return fmt.Sprintf("Error: %v", err)
	}

	// 保存 AI 回复
	msg := &models.ChatMessage{
		ID:        store.GenerateID(),
		RoleID:    roleID,
		Content:   reply,
		Timestamp: ptrTime(store.Now()),
	}
	a.store.SaveMessage(msg)

	return reply
}

func (a *App) GetMessages() []models.ChatMessage {
	msgs, err := a.store.GetMessages(100)
	if err != nil {
		return []models.ChatMessage{}
	}
	return msgs
}

func (a *App) ClearChat() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.store.ClearMessages()
}

// ====== 导出 ======

func (a *App) ExportChatMarkdown() string {
	msgs, err := a.store.GetMessages(1000)
	if err != nil {
		return "# Chat Export\n\nNo messages found."
	}

	result := "# Chat Export\n\n"
	for _, msg := range msgs {
		role, _ := a.manager.GetRole(msg.RoleID)
		name := "Unknown"
		if role != nil {
			name = role.Name
		}
		result += fmt.Sprintf("**%s**: %s\n\n", name, msg.Content)
	}
	return result
}

func (a *App) GetStats() string {
	roles := a.manager.ListRoles()
	msgs, _ := a.store.GetMessages(1000)
	return fmt.Sprintf("Roles: %d, Messages: %d", len(roles), len(msgs))
}
