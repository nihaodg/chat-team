package context

import (
	"fmt"
	"strings"
	"time"

	"chat-team/internal/models"
)

// Manager 智能上下文管理器
type Manager struct {
	maxHistoryMessages int
	maxContextTokens   int
	summaryThreshold   int // 超过此数量的消息会触发摘要
}

// NewManager 创建上下文管理器
func NewManager() *Manager {
	return &Manager{
		maxHistoryMessages: 30,   // 最多保留 30 条历史消息
		maxContextTokens:   8000, // 最大上下文 token 数
		summaryThreshold:   15,   // 超过 15 条消息时生成摘要
	}
}

// BuildContext 为指定角色构建上下文
func (m *Manager) BuildContext(messages []models.ChatMessage, targetRoleID string, systemPrompt string) []models.ChatMessage {
	var context []models.ChatMessage

	// 1. 添加系统提示词
	if systemPrompt != "" {
		context = append(context, models.ChatMessage{
			RoleID:    "system",
			Content:   systemPrompt,
			Timestamp: time.Now(),
		})
	}

	// 2. 添加上下文摘要（如果消息太多）
	if len(messages) > m.summaryThreshold {
		summary := m.generateSummary(messages[:len(messages)-m.summaryThreshold])
		if summary != "" {
			context = append(context, models.ChatMessage{
				RoleID:    "system",
				Content:   fmt.Sprintf("[历史对话摘要]\n%s\n\n[以下是最近的对话]", summary),
				Timestamp: time.Now(),
			})
		}
	}

	// 3. 添加最近的消息
	startIdx := 0
	if len(messages) > m.maxHistoryMessages {
		startIdx = len(messages) - m.maxHistoryMessages
	}

	for _, msg := range messages[startIdx:] {
		context = append(context, msg)
	}

	return context
}

// generateSummary 生成历史对话摘要
func (m *Manager) generateSummary(messages []models.ChatMessage) string {
	if len(messages) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("之前的讨论涉及以下话题：\n")

	// 提取关键话题（简化版，实际可用 AI 生成）
	topics := make(map[string]int)
	for _, msg := range messages {
		// 简单提取前 50 字符作为话题标识
		content := msg.Content
		if len(content) > 50 {
			content = content[:50] + "..."
		}
		topics[content]++
	}

	i := 1
	for topic := range topics {
		if i > 5 {
			break
		}
		sb.WriteString(fmt.Sprintf("- %s\n", topic))
		i++
	}

	return sb.String()
}

// GetRelevantMessages 获取与当前问题最相关的消息
func (m *Manager) GetRelevantMessages(messages []models.ChatMessage, currentInput string, limit int) []models.ChatMessage {
	if len(messages) <= limit {
		return messages
	}

	// 简单的相关性评分（基于关键词匹配）
	type scoredMsg struct {
		msg   models.ChatMessage
		score int
	}

	keywords := extractKeywords(currentInput)
	var scored []scoredMsg

	for _, msg := range messages {
		score := 0
		for _, kw := range keywords {
			if strings.Contains(strings.ToLower(msg.Content), strings.ToLower(kw)) {
				score++
			}
		}
		scored = append(scored, scoredMsg{msg, score})
	}

	// 按分数排序
	for i := 0; i < len(scored); i++ {
		for j := i + 1; j < len(scored); j++ {
			if scored[j].score > scored[i].score {
				scored[i], scored[j] = scored[j], scored[i]
			}
		}
	}

	// 取前 limit 条
	result := make([]models.ChatMessage, 0, limit)
	for i := 0; i < limit && i < len(scored); i++ {
		result = append(result, scored[i].msg)
	}

	return result
}

// extractKeywords 提取关键词
func extractKeywords(text string) []string {
	// 简化版关键词提取
	words := strings.Fields(text)
	var keywords []string

	// 过滤停用词
	stopWords := map[string]bool{
		"的": true, "了": true, "是": true, "在": true, "我": true,
		"有": true, "和": true, "就": true, "不": true, "人": true,
		"都": true, "你": true, "他": true, "她": true, "它": true,
		"a": true, "an": true, "the": true, "is": true, "are": true,
		"to": true, "for": true, "of": true, "in": true, "on": true,
	}

	for _, word := range words {
		word = strings.Trim(word, ".,!?;:\"'()[]{}<>")
		if len(word) > 1 && !stopWords[strings.ToLower(word)] {
			keywords = append(keywords, word)
		}
	}

	return keywords
}
