package message

import (
	"regexp"
	"strings"
	"sync"
)

// Bus 消息总线，负责消息路由和分发
type Bus struct {
	mu        sync.RWMutex
	handlers  map[string][]MessageHandler
	mentionRe *regexp.Regexp
}

// MessageHandler 消息处理器
type MessageHandler func(msg Message)

// Message 消息结构
type Message struct {
	Sender   string   `json:"sender"`
	Content  string   `json:"content"`
	Mentions []string `json:"mentions"`
}

// NewBus 创建消息总线
func NewBus() *Bus {
	return &Bus{
		handlers:  make(map[string][]MessageHandler),
		mentionRe: regexp.MustCompile(`@(\w+)`),
	}
}

// ParseMentions 从消息中解析 @ 提及
func (b *Bus) ParseMentions(content string) []string {
	matches := b.mentionRe.FindAllStringSubmatch(content, -1)
	mentions := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) > 1 {
			mentions = append(mentions, match[1])
		}
	}
	return mentions
}

// Send 发送消息
func (b *Bus) Send(msg Message) {
	// 解析提及
	msg.Mentions = b.ParseMentions(msg.Content)

	b.mu.RLock()
	defer b.mu.RUnlock()

	// 通知所有匹配的处理器
	for _, mention := range msg.Mentions {
		if handlers, ok := b.handlers[mention]; ok {
			for _, handler := range handlers {
				go handler(msg) // 异步处理
			}
		}
	}

	// 通知全局处理器
	if handlers, ok := b.handlers["*"]; ok {
		for _, handler := range handlers {
			go handler(msg)
		}
	}
}

// On 注册消息处理器
func (b *Bus) On(mention string, handler MessageHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers[mention] = append(b.handlers[mention], handler)
}

// OnAny 注册全局消息处理器
func (b *Bus) OnAny(handler MessageHandler) {
	b.On("*", handler)
}

// IsMentioned 检查消息是否提及了指定对象
func (b *Bus) IsMentioned(content, target string) bool {
	mentions := b.ParseMentions(content)
	for _, m := range mentions {
		if strings.EqualFold(m, target) {
			return true
		}
	}
	return false
}
