package main

import (
	"context"
	"fmt"

	"aichat/internal/ai"
	"aichat/internal/message"
	"aichat/internal/models"
	"aichat/internal/store"
)

// App struct
type App struct {
	ctx     context.Context
	manager *ai.Manager
	bus     *message.Bus
	store   *store.Store
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 初始化组件
	a.manager = ai.NewManager()
	a.bus = message.NewBus()

	// 初始化存储
	var err error
	a.store, err = store.NewStore("aichat.db")
	if err != nil {
		fmt.Printf("Warning: Failed to initialize store: %v\n", err)
	} else {
		// 加载已保存的角色
		roles, err := a.store.GetAIRoles()
		if err == nil {
			for _, role := range roles {
				a.manager.AddRole(role)
			}
		}
	}

	// 注册消息处理器
	a.setupMessageHandlers()
}

// setupMessageHandlers 设置消息处理器
func (a *App) setupMessageHandlers() {
	a.bus.OnAny(func(msg message.Message) {
		// 全局消息处理（例如保存到数据库）
		if a.store != nil {
			chatMsg := &models.ChatMessage{
				ID:      store.GenerateID(),
				Content: msg.Content,
			}
			a.store.SaveMessage(chatMsg)
		}
	})
}

// GetGreeting returns a greeting
func (a *App) GetGreeting() string {
	return "欢迎使用 AI 群聊助手！"
}

// AddAIRole 添加 AI 角色
func (a *App) AddAIRole(role models.AIRole) error {
	if err := a.manager.AddRole(&role); err != nil {
		return err
	}

	// 保存到数据库
	if a.store != nil {
		return a.store.SaveAIRole(&role)
	}
	return nil
}

// RemoveAIRole 删除 AI 角色
func (a *App) RemoveAIRole(id string) error {
	return a.manager.RemoveRole(id)
}

// GetAIRoles 获取所有 AI 角色
func (a *App) GetAIRoles() []*models.AIRole {
	return a.manager.ListRoles()
}

// SendMessage 发送消息
func (a *App) SendMessage(content string) []*models.AIRole {
	msg := message.Message{
		Sender:  "user",
		Content: content,
	}

	// 解析提及
	mentions := a.bus.ParseMentions(content)

	// 保存用户消息
	if a.store != nil {
		a.store.SaveMessage(&models.ChatMessage{
			ID:       store.GenerateID(),
			Content:  content,
			Mentions: mentions,
		})
	}

	// 发送消息到总线
	a.bus.Send(msg)

	// 返回被提及的角色列表
	var mentionedRoles []*models.AIRole
	for _, mention := range mentions {
		if role, err := a.manager.GetRole(mention); err == nil {
			mentionedRoles = append(mentionedRoles, role)
		}
	}

	return mentionedRoles
}

// QueryAI 查询 AI（同步）
func (a *App) QueryAI(roleID string, content string, history []models.ChatMessage) (string, error) {
	role, err := a.manager.GetRole(roleID)
	if err != nil {
		return "", err
	}

	return a.manager.QueryAI(a.ctx, content, role, history)
}

// QueryAIStream 查询 AI（流式）
func (a *App) QueryAIStream(roleID string, content string, history []models.ChatMessage, callback func(string)) error {
	role, err := a.manager.GetRole(roleID)
	if err != nil {
		return err
	}

	return a.manager.QueryAIStream(a.ctx, content, role, history, callback)
}

// GetMessages 获取历史消息
func (a *App) GetMessages(limit int) ([]*models.ChatMessage, error) {
	if a.store == nil {
		return nil, fmt.Errorf("store not initialized")
	}
	return a.store.GetMessages(limit)
}

// SaveMessage 保存消息
func (a *App) SaveMessage(msg models.ChatMessage) error {
	if a.store == nil {
		return fmt.Errorf("store not initialized")
	}
	return a.store.SaveMessage(&msg)
}
