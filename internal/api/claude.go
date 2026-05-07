package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"chat-team/internal/models"
)

// ClaudeClient Claude API 客户端
type ClaudeClient struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

// ClaudeRequest Claude 聊天请求
type ClaudeRequest struct {
	Model       string              `json:"model"`
	MaxTokens   int                 `json:"max_tokens"`
	System      string              `json:"system,omitempty"`
	Messages    []ClaudeMessage     `json:"messages"`
	Stream      bool                `json:"stream"`
	Temperature float64             `json:"temperature"`
}

// ClaudeMessage Claude 消息
type ClaudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ClaudeResponse Claude 响应
type ClaudeResponse struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Role       string `json:"role"`
	Content    []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Model         string `json:"model"`
	StopReason    string `json:"stop_reason"`
	StopSequence  string `json:"stop_sequence,omitempty"`
	Usage         struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// ClaudeStreamEvent 流式事件
type ClaudeStreamEvent struct {
	Type  string `json:"type"`
	Index int    `json:"index,omitempty"`
	Delta *struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"delta,omitempty"`
	ContentBlock *struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content_block,omitempty"`
	Message *struct {
		ID         string `json:"id"`
		Type       string `json:"type"`
		Role       string `json:"role"`
		Content    []struct{} `json:"content"`
		Model      string `json:"model"`
		StopReason string `json:"stop_reason"`
	} `json:"message,omitempty"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// ClaudeError API 错误
type ClaudeError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// ClaudeErrorResponse 错误响应
type ClaudeErrorResponse struct {
	Error ClaudeError `json:"error"`
}

// NewClaudeClient 创建 Claude 客户端
func NewClaudeClient(role *models.AIRole) (*ClaudeClient, error) {
	baseURL := role.BaseURL
	if baseURL == "" {
		baseURL = "https://api.anthropic.com/v1"
	}
	baseURL = strings.TrimRight(baseURL, "/")

	return &ClaudeClient{
		baseURL:    baseURL,
		apiKey:     role.APIKey,
		model:      role.Model,
		httpClient: &http.Client{Timeout: 120 * time.Second},
	}, nil
}

// Chat 发送聊天请求
func (c *ClaudeClient) Chat(ctx context.Context, messages []models.ChatMessage, role *models.AIRole) (string, error) {
	reqBody := ClaudeRequest{
		Model:       c.model,
		MaxTokens:   4096,
		System:      role.SystemPrompt,
		Messages:    c.buildMessages(messages),
		Stream:      false,
		Temperature: 0.7,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/messages", strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.handleError(resp)
	}

	var claudeResp ClaudeResponse
	if err := json.NewDecoder(resp.Body).Decode(&claudeResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(claudeResp.Content) == 0 {
		return "", fmt.Errorf("no content in response")
	}

	return claudeResp.Content[0].Text, nil
}

// ChatStream 流式聊天
func (c *ClaudeClient) ChatStream(ctx context.Context, messages []models.ChatMessage, role *models.AIRole, callback func(chunk string)) error {
	reqBody := ClaudeRequest{
		Model:       c.model,
		MaxTokens:   4096,
		System:      role.SystemPrompt,
		Messages:    c.buildMessages(messages),
		Stream:      true,
		Temperature: 0.7,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/messages", strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = c.handleError(resp)
		return fmt.Errorf("API returned non-200 status")
	}

	return c.readStream(resp.Body, callback)
}

// buildMessages 构建消息列表
func (c *ClaudeClient) buildMessages(history []models.ChatMessage) []ClaudeMessage {
	msgs := make([]ClaudeMessage, 0, len(history))
	for _, m := range history {
		if m.RoleID == "user" || m.RoleID == "" {
			msgs = append(msgs, ClaudeMessage{Role: "user", Content: m.Content})
		} else {
			msgs = append(msgs, ClaudeMessage{Role: "assistant", Content: m.Content})
		}
	}
	return msgs
}

// readStream 读取 SSE 流
func (c *ClaudeClient) readStream(body io.ReadCloser, callback func(chunk string)) error {
	scanner := bufio.NewScanner(body)
	scanner.Split(bufio.ScanLines)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		var event ClaudeStreamEvent
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}

		switch event.Type {
		case "content_block_delta":
			if event.Delta != nil && event.Delta.Text != "" {
				callback(event.Delta.Text)
			}
		case "error":
			if event.Error != nil {
				return fmt.Errorf("stream error: %s", event.Error.Message)
			}
		}
	}

	return scanner.Err()
}

// handleError 处理错误响应
func (c *ClaudeClient) handleError(resp *http.Response) (string, error) {
	body, _ := io.ReadAll(resp.Body)
	var errResp ClaudeErrorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error.Message != "" {
		return "", fmt.Errorf("API error: %s (%s)", errResp.Error.Message, errResp.Error.Type)
	}
	return "", fmt.Errorf("API error: %s - %s", resp.Status, string(body))
}
