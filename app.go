package main

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"chat-team/internal/ai"
	ctxmanager "chat-team/internal/context"
	"chat-team/internal/message"
	"chat-team/internal/models"
	"chat-team/internal/skill"
	"chat-team/internal/store"
)

// App struct
type App struct {
	ctx             context.Context
	manager         *ai.Manager
	bus             *message.Bus
	store           *store.Store
	skillRegistry   *skill.Registry
	contextManager  *ctxmanager.Manager
	mu              sync.Mutex
	sessions        []*models.ChatSession
	activeSessionID string
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.manager = ai.NewManager()
	a.bus = message.NewBus()
	a.skillRegistry = skill.NewRegistry()
	a.contextManager = ctxmanager.NewManager()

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

	// 加载会话
	a.sessions, err = a.store.GetSessions()
	if err == nil && len(a.sessions) > 0 {
		a.activeSessionID = a.sessions[0].ID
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

// ====== 技能管理 ======

func (a *App) GetSkills() []*models.Skill {
	skills := a.skillRegistry.List()
	result := make([]*models.Skill, 0, len(skills))
	for _, s := range skills {
		result = append(result, &models.Skill{
			ID:          s.ID,
			Name:        s.Name,
			Description: s.Description,
			Category:    s.Category,
			Enabled:     s.Enabled,
		})
	}
	return result
}

func (a *App) UpdateRoleSkills(roleID string, skillIDs []string) error {
	role, err := a.manager.GetRole(roleID)
	if err != nil {
		return err
	}
	role.SkillIDs = skillIDs
	return a.store.SaveAIRole(role)
}

// ====== 会话管理 ======

func (a *App) GetSessions() []*models.ChatSession {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sessions
}

func (a *App) CreateSession(name string, roleIDs []string) (*models.ChatSession, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if name == "" {
		name = fmt.Sprintf("新对话 %d", len(a.sessions)+1)
	}

	sess := &models.ChatSession{
		ID:        store.GenerateID(),
		Name:      name,
		RoleIDs:   roleIDs,
		CreatedAt: store.Now(),
		UpdatedAt: store.Now(),
	}

	if err := a.store.CreateSession(sess); err != nil {
		return nil, err
	}

	a.sessions = append([]*models.ChatSession{sess}, a.sessions...)
	a.activeSessionID = sess.ID
	return sess, nil
}

func (a *App) DeleteSession(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.store.DeleteSession(id); err != nil {
		return err
	}

	for i, s := range a.sessions {
		if s.ID == id {
			a.sessions = append(a.sessions[:i], a.sessions[i+1:]...)
			break
		}
	}

	if a.activeSessionID == id && len(a.sessions) > 0 {
		a.activeSessionID = a.sessions[0].ID
	} else if len(a.sessions) == 0 {
		a.activeSessionID = ""
	}

	return nil
}

func (a *App) SwitchSession(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.activeSessionID = id
}

func (a *App) RenameSession(id string, name string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	for _, s := range a.sessions {
		if s.ID == id {
			s.Name = name
			s.UpdatedAt = store.Now()
			return a.store.UpdateSession(s)
		}
	}
	return fmt.Errorf("session not found")
}

func (a *App) GetActiveSessionID() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.activeSessionID
}

// ====== 消息 ======

func (a *App) SendMessage(content string) string {
	if content == "" || a.activeSessionID == "" {
		return ""
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	sessionID := a.activeSessionID

	userMsg := models.ChatMessage{
		ID:        store.GenerateID(),
		SessionID: sessionID,
		RoleID:    "user",
		Content:   content,
		Timestamp: store.Now(),
		Mentions:  a.bus.ParseMentions(content),
	}
	if err := a.store.SaveMessage(&userMsg); err != nil {
		return ""
	}

	for _, s := range a.sessions {
		if s.ID == sessionID {
			s.MessageCount++
			break
		}
	}

	mentions := userMsg.Mentions
	if len(mentions) == 0 {
		return ""
	}

	return strings.Join(mentions, ",")
}

// QueryAI 查询 AI（带智能上下文和技能匹配）
func (a *App) QueryAI(roleID string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.activeSessionID == "" {
		return "", fmt.Errorf("no active session")
	}

	role, err := a.manager.GetRole(roleID)
	if err != nil {
		return "", err
	}

	// 获取当前会话的所有消息
	allMessages, _ := a.store.GetMessagesBySession(a.activeSessionID, 200)

	// 智能构建上下文
	contextMsgs := a.contextManager.BuildContext(allMessages, roleID, role.SystemPrompt)

	// 如果角色是 Agent 且绑定了技能，自动匹配并调用
	if role.IsAgent && len(role.SkillIDs) > 0 {
		// 获取最新消息用于技能匹配
		if len(allMessages) > 0 {
			latestMsg := allMessages[len(allMessages)-1]
			matchedSkills := a.skillRegistry.MatchSkills(latestMsg.Content, 2)
			
			for _, matchedSkill := range matchedSkills {
				// 检查是否在角色的技能列表中
				for _, roleSkillID := range role.SkillIDs {
					if roleSkillID == matchedSkill.ID {
						skillResult, err := matchedSkill.Execute(a.ctx, latestMsg.Content, nil)
						if err == nil {
							// 将技能结果加入上下文
							contextMsgs = append(contextMsgs, models.ChatMessage{
								RoleID:    "system",
								Content:   fmt.Sprintf("[技能执行结果: %s]\n%s", matchedSkill.Name, skillResult),
								Timestamp: store.Now(),
							})
						}
						break
					}
				}
			}
		}
	}

	reply, err := a.manager.QueryAI(a.ctx, role, contextMsgs)
	if err != nil {
		return "", err
	}

	aiMsg := models.ChatMessage{
		ID:        store.GenerateID(),
		SessionID: a.activeSessionID,
		RoleID:    roleID,
		Content:   reply,
		Timestamp: store.Now(),
	}
	a.store.SaveMessage(&aiMsg)

	return reply, nil
}

func (a *App) GetMessages(limit int) []models.ChatMessage {
	a.mu.Lock()
	sessionID := a.activeSessionID
	a.mu.Unlock()

	if sessionID == "" {
		return nil
	}

	msgs, _ := a.store.GetMessagesBySession(sessionID, limit)
	return msgs
}

func (a *App) ClearChat() {
	a.mu.Lock()
	sessionID := a.activeSessionID
	a.mu.Unlock()

	if sessionID == "" {
		return
	}

	a.store.ClearSessionMessages(sessionID)
}

// ====== 辩论 ======

func (a *App) StartDebate(topic string, roleIDs []string) []string {
	a.mu.Lock()
	defer a.mu.Unlock()

	if len(roleIDs) < 2 || a.activeSessionID == "" {
		return nil
	}

	sessionID := a.activeSessionID
	history, _ := a.store.GetMessagesBySession(sessionID, 10)

	topicMsg := models.ChatMessage{
		ID:        store.GenerateID(),
		SessionID: sessionID,
		RoleID:    "user",
		Content:   fmt.Sprintf("【辩论主题】%s\n请各位 AI 依次发表观点。", topic),
		Timestamp: store.Now(),
	}
	a.store.SaveMessage(&topicMsg)

	var replies []string
	for _, roleID := range roleIDs {
		role, err := a.manager.GetRole(roleID)
		if err != nil {
			continue
		}

		debatePrompt := fmt.Sprintf("当前辩论主题：%s\n请发表你的观点和论据。", topic)
		ctxMsg := append(history, models.ChatMessage{RoleID: "user", Content: debatePrompt})

		// 构建智能上下文
		contextMsgs := a.contextManager.BuildContext(ctxMsg, roleID, role.SystemPrompt)

		reply, err := a.manager.QueryAI(a.ctx, role, contextMsgs)
		if err != nil {
			continue
		}

		replies = append(replies, reply)

		aiMsg := models.ChatMessage{
			ID:        store.GenerateID(),
			SessionID: sessionID,
			RoleID:    roleID,
			Content:   reply,
			Timestamp: store.Now(),
		}
		a.store.SaveMessage(&aiMsg)
	}

	return replies
}

// ====== 导出 ======

func (a *App) ExportChatJSON() string {
	a.mu.Lock()
	sessionID := a.activeSessionID
	msgs, _ := a.store.GetMessagesBySession(sessionID, 0)
	a.mu.Unlock()

	var sb strings.Builder
	sb.WriteString("[\n")
	for i, msg := range msgs {
		if i > 0 {
			sb.WriteString(",\n")
		}
		sb.WriteString(fmt.Sprintf(`  {"id":"%s","role":"%s","content":"%s","timestamp":"%s"}`,
			msg.ID, msg.RoleID, escapeJSON(msg.Content), msg.Timestamp.Format("2006-01-02 15:04:05")))
	}
	sb.WriteString("\n]")
	return sb.String()
}

func (a *App) ExportChatMarkdown() string {
	a.mu.Lock()
	sessionID := a.activeSessionID
	msgs, _ := a.store.GetMessagesBySession(sessionID, 0)
	roles := a.manager.ListRoles()
	a.mu.Unlock()

	roleMap := make(map[string]string)
	for _, r := range roles {
		roleMap[r.ID] = r.Name
	}

	var sb strings.Builder
	sb.WriteString("# Chat Team 群聊记录\n\n")
	sb.WriteString(fmt.Sprintf("导出时间：%s\n\n---\n\n", store.Now().Format("2006-01-02 15:04:05")))

	for _, msg := range msgs {
		sender := "我"
		if msg.RoleID != "user" {
			if name, ok := roleMap[msg.RoleID]; ok {
				sender = name
			} else {
				sender = msg.RoleID
			}
		}
		sb.WriteString(fmt.Sprintf("### %s\n*%s*\n\n%s\n\n---\n\n", sender, msg.Timestamp.Format("15:04"), msg.Content))
	}

	return sb.String()
}

// ====== 统计 ======

func (a *App) GetStats() map[string]interface{} {
	a.mu.Lock()
	sessionID := a.activeSessionID
	msgs, _ := a.store.GetMessagesBySession(sessionID, 0)
	a.mu.Unlock()

	roleCount := make(map[string]int)
	for _, msg := range msgs {
		if msg.RoleID != "user" {
			roleCount[msg.RoleID]++
		}
	}

	return map[string]interface{}{
		"totalMessages": len(msgs),
		"roleStats":     roleCount,
	}
}

func escapeJSON(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}
