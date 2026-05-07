package main

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"aichat/internal/ai"
	"aichat/internal/message"
	"aichat/internal/models"
	"aichat/internal/store"
)

// App struct
type App struct {
	ctx         context.Context
	manager     *ai.Manager
	bus         *message.Bus
	store       *store.Store
	mu          sync.Mutex
	chatHistory []models.ChatMessage
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		chatHistory: make([]models.ChatMessage, 0),
	}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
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
		// 加载历史消息
		msgs, err := a.store.GetMessages(100)
		if err == nil {
			a.chatHistory = msgs
		}
	}
}

// GetGreeting returns a greeting
func (a *App) GetGreeting() string {
	return "欢迎使用 AI 群聊助手！"
}

// AddAIRole 添加 AI 角色
func (a *App) AddAIRole(role models.AIRole) error {
	role.ID = store.GenerateID()
	if err := a.manager.AddRole(&role); err != nil {
		return err
	}
	if a.store != nil {
		return a.store.SaveAIRole(&role)
	}
	return nil
}

// RemoveAIRole 删除 AI 角色
func (a *App) RemoveAIRole(id string) error {
	if err := a.manager.RemoveRole(id); err != nil {
		return err
	}
	if a.store != nil {
		return a.store.DeleteAIRole(id)
	}
	return nil
}

// GetAIRoles 获取所有 AI 角色
func (a *App) GetAIRoles() []*models.AIRole {
	return a.manager.ListRoles()
}

// GetRoleMentions 获取角色名到 ID 的映射（用于 @ 补全）
func (a *App) GetRoleMentions() map[string]string {
	roles := a.manager.ListRoles()
	result := make(map[string]string)
	for _, role := range roles {
		result[role.Name] = role.ID
	}
	return result
}

// SendMessage 发送消息并获取 AI 回复
func (a *App) SendMessage(content string) string {
	if content == "" {
		return ""
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	// 保存用户消息
	userMsg := models.ChatMessage{
		ID:        store.GenerateID(),
		RoleID:    "user",
		Content:   content,
		Timestamp: store.Now(),
		Mentions:  a.bus.ParseMentions(content),
	}
	a.chatHistory = append(a.chatHistory, userMsg)
	if a.store != nil {
		a.store.SaveMessage(&userMsg)
	}

	// 解析提及的角色
	mentions := userMsg.Mentions
	if len(mentions) == 0 {
		// 如果没有 @ 任何人，返回空，由前端决定如何处理
		return ""
	}

	return strings.Join(mentions, ",")
}

// QueryAI 查询 AI（同步）
func (a *App) QueryAI(roleID string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	role, err := a.manager.GetRole(roleID)
	if err != nil {
		return "", err
	}

	// 获取最近的消息作为上下文
	history := a.getRecentHistory(20)

	reply, err := a.manager.QueryAI(a.ctx, "", role, history)
	if err != nil {
		return "", err
	}

	// 保存 AI 回复
	aiMsg := models.ChatMessage{
		ID:        store.GenerateID(),
		RoleID:    roleID,
		Content:   reply,
		Timestamp: store.Now(),
	}
	a.chatHistory = append(a.chatHistory, aiMsg)
	if a.store != nil {
		a.store.SaveMessage(&aiMsg)
	}

	return reply, nil
}

// GetMessages 获取历史消息
func (a *App) GetMessages(limit int) []models.ChatMessage {
	a.mu.Lock()
	defer a.mu.Unlock()

	if limit <= 0 || limit > len(a.chatHistory) {
		limit = len(a.chatHistory)
	}

	start := len(a.chatHistory) - limit
	if start < 0 {
		start = 0
	}

	result := make([]models.ChatMessage, len(a.chatHistory)-start)
	copy(result, a.chatHistory[start:])
	return result
}

// ClearChat 清空聊天记录
func (a *App) ClearChat() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.chatHistory = make([]models.ChatMessage, 0)
	if a.store != nil {
		a.store.ClearMessages()
	}
}

// StartDebate 启动辩论模式
func (a *App) StartDebate(topic string, roleIDs []string) []string {
	a.mu.Lock()
	defer a.mu.Unlock()

	if len(roleIDs) < 2 {
		return nil
	}

	var replies []string
	history := a.getRecentHistory(10)

	// 添加辩论主题到历史
	topicMsg := models.ChatMessage{
		ID:        store.GenerateID(),
		RoleID:    "user",
		Content:   fmt.Sprintf("【辩论主题】%s\n请各位 AI 依次发表观点。", topic),
		Timestamp: store.Now(),
	}
	a.chatHistory = append(a.chatHistory, topicMsg)

	// 每个 AI 依次发言
	for _, roleID := range roleIDs {
		role, err := a.manager.GetRole(roleID)
		if err != nil {
			continue
		}

		debatePrompt := fmt.Sprintf("当前辩论主题：%s\n请发表你的观点和论据。", topic)
		ctxWithPrompt := append(history, models.ChatMessage{
			RoleID:  "user",
			Content: debatePrompt,
		})

		reply, err := a.manager.QueryAI(a.ctx, "", role, ctxWithPrompt)
		if err != nil {
			continue
		}

		replies = append(replies, reply)

		aiMsg := models.ChatMessage{
			ID:        store.GenerateID(),
			RoleID:    roleID,
			Content:   reply,
			Timestamp: store.Now(),
		}
		a.chatHistory = append(a.chatHistory, aiMsg)
		if a.store != nil {
			a.store.SaveMessage(&aiMsg)
		}
	}

	return replies
}

// ExportChatJSON 导出聊天记录为 JSON
func (a *App) ExportChatJSON() string {
	a.mu.Lock()
	defer a.mu.Unlock()

	var sb strings.Builder
	sb.WriteString("[\n")

	for i, msg := range a.chatHistory {
		if i > 0 {
			sb.WriteString(",\n")
		}
		sb.WriteString(fmt.Sprintf(`  {
    "id": "%s",
    "role": "%s",
    "content": "%s",
    "timestamp": "%s"
  }`, msg.ID, msg.RoleID, escapeJSON(msg.Content), msg.Timestamp.Format("2006-01-02 15:04:05")))
	}

	sb.WriteString("\n]")
	return sb.String()
}

// ExportChatMarkdown 导出聊天记录为 Markdown
func (a *App) ExportChatMarkdown() string {
	a.mu.Lock()
	defer a.mu.Unlock()

	roles := a.manager.ListRoles()
	roleMap := make(map[string]string)
	for _, r := range roles {
		roleMap[r.ID] = r.Name
	}

	var sb strings.Builder
	sb.WriteString("# AI 群聊记录\n\n")
	sb.WriteString(fmt.Sprintf("导出时间：%s\n\n", store.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString("---\n\n")

	for _, msg := range a.chatHistory {
		sender := "我"
		if msg.RoleID != "user" {
			if name, ok := roleMap[msg.RoleID]; ok {
				sender = name
			} else {
				sender = msg.RoleID
			}
		}

		sb.WriteString(fmt.Sprintf("### %s\n*%s*\n\n%s\n\n---\n\n",
			sender, msg.Timestamp.Format("15:04"), msg.Content))
	}

	return sb.String()
}

// getRecentHistory 获取最近的历史消息
func (a *App) getRecentHistory(n int) []models.ChatMessage {
	if n <= 0 || n > len(a.chatHistory) {
		n = len(a.chatHistory)
	}
	start := len(a.chatHistory) - n
	if start < 0 {
		start = 0
	}
	return a.chatHistory[start:]
}

// escapeJSON 转义 JSON 字符串中的特殊字符
func escapeJSON(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}

// GetStats 获取统计信息
func (a *App) GetStats() map[string]interface{} {
	a.mu.Lock()
	defer a.mu.Unlock()

	roles := a.manager.ListRoles()
	roleCount := make(map[string]int)
	for _, msg := range a.chatHistory {
		if msg.RoleID != "user" {
			roleCount[msg.RoleID]++
		}
	}

	stats := map[string]interface{}{
		"totalMessages": len(a.chatHistory),
		"totalRoles":    len(roles),
		"roleStats":     roleCount,
	}

	return stats
}
