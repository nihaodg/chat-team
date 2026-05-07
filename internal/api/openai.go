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

// OpenAIClient OpenAI API 客户端
type OpenAIClient struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

// ChatRequest OpenAI 聊天请求
type ChatRequest struct {
	Model       string          `json:"model"`
	Messages    []ChatMessageReq `json:"messages"`
	Stream      bool            `json:"stream"`
	Temperature float64         `json:"temperature"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
}

// ChatMessageReq 请求消息
type ChatMessageReq struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponse OpenAI 聊天响应
type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index        int `json:"index"`
		Message      struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// StreamChunk 流式响应块
type StreamChunk struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index int `json:"index"`
		Delta struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

// ErrorResponse API 错误响应
type ErrorResponse struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error"`
}

// NewOpenAIClient 创建 OpenAI 客户端
func NewOpenAIClient(role *models.AIRole) (*OpenAIClient, error) {
	baseURL := role.BaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	// 移除末尾的斜杠
	baseURL = strings.TrimRight(baseURL, "/")

	return &OpenAIClient{
		baseURL:    baseURL,
		apiKey:     role.APIKey,
		model:      role.Model,
		httpClient: &http.Client{Timeout: 120 * time.Second},
	}, nil
}

// Chat 发送聊天请求
func (c *OpenAIClient) Chat(ctx context.Context, messages []models.ChatMessage, role *models.AIRole) (string, error) {
	reqBody := ChatRequest{
		Model:       c.model,
		Messages:    c.buildMessages(messages, role),
		Stream:      false,
		Temperature: 0.7,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/chat/completions", strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.handleError(resp)
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return chatResp.Choices[0].Message.Content, nil
}

// ChatStream 流式聊天
func (c *OpenAIClient) ChatStream(ctx context.Context, messages []models.ChatMessage, role *models.AIRole, callback func(chunk string)) error {
	reqBody := ChatRequest{
		Model:       c.model,
		Messages:    c.buildMessages(messages, role),
		Stream:      true,
		Temperature: 0.7,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/chat/completions", strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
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
func (c *OpenAIClient) buildMessages(history []models.ChatMessage, role *models.AIRole) []ChatMessageReq {
	msgs := make([]ChatMessageReq, 0, len(history)+1)

	// 添加系统提示词
	if role.SystemPrompt != "" {
		msgs = append(msgs, ChatMessageReq{
			Role:    "system",
			Content: role.SystemPrompt,
		})
	}

	// 添加历史消息
	for _, m := range history {
		if m.RoleID == "user" || m.RoleID == "" {
			msgs = append(msgs, ChatMessageReq{Role: "user", Content: m.Content})
		} else {
			msgs = append(msgs, ChatMessageReq{Role: "assistant", Content: m.Content})
		}
	}

	return msgs
}

// readStream 读取 SSE 流
func (c *OpenAIClient) readStream(body io.ReadCloser, callback func(chunk string)) error {
	scanner := bufio.NewScanner(body)
	scanner.Split(bufio.ScanLines)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			break
		}

		var chunk StreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}

		if len(chunk.Choices) > 0 {
			content := chunk.Choices[0].Delta.Content
			if content != "" {
				callback(content)
			}
		}
	}

	return scanner.Err()
}

// handleError 处理错误响应
func (c *OpenAIClient) handleError(resp *http.Response) (string, error) {
	body, _ := io.ReadAll(resp.Body)
	var errResp ErrorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error.Message != "" {
		return "", fmt.Errorf("API error: %s (%s)", errResp.Error.Message, errResp.Error.Type)
	}
	return "", fmt.Errorf("API error: %s - %s", resp.Status, string(body))
}
