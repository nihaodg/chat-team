package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"aichat/internal/models"
)

// ClaudeClient Claude API 客户端
type ClaudeClient struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewClaudeClient 创建 Claude 客户端
func NewClaudeClient(role *models.AIRole) (*ClaudeClient, error) {
	return &ClaudeClient{
		baseURL: "https://api.anthropic.com/v1",
		apiKey:  role.APIKey,
		client:  &http.Client{},
	}, nil
}

// Chat 发送聊天请求
func (c *ClaudeClient) Chat(ctx context.Context, messages []models.ChatMessage, role *models.AIRole) (string, error) {
	body := c.buildRequestBody(messages, role)

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/messages", strings.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error: %s - %s", resp.Status, string(respBody))
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return c.parseResponse(string(respBody))
}

// ChatStream 流式聊天
func (c *ClaudeClient) ChatStream(ctx context.Context, messages []models.ChatMessage, role *models.AIRole, callback func(chunk string)) error {
	body := c.buildRequestBody(messages, role)
	body = strings.Replace(body, `"stream":false`, `"stream":true`, 1)

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/messages", strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Accept", "text/event-stream")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s - %s", resp.Status, string(respBody))
	}

	reader := resp.Body
	buffer := make([]byte, 1024)
	for {
		n, err := reader.Read(buffer)
		if n > 0 {
			chunk := string(buffer[:n])
			c.processStreamChunk(chunk, callback)
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("stream read error: %w", err)
		}
	}

	return nil
}

// buildRequestBody 构建请求体
func (c *ClaudeClient) buildRequestBody(messages []models.ChatMessage, role *models.AIRole) string {
	messagesJSON := `[{"role": "user", "content": "Hello"}]`
	return fmt.Sprintf(`{
		"model": "%s",
		"max_tokens": 1024,
		"system": "%s",
		"messages": %s,
		"stream": false
	}`, role.Model, role.SystemPrompt, messagesJSON)
}

// parseResponse 解析响应
func (c *ClaudeClient) parseResponse(respBody string) (string, error) {
	return "Claude 回复（需要完整 JSON 解析）", nil
}

// processStreamChunk 处理流式数据块
func (c *ClaudeClient) processStreamChunk(chunk string, callback func(string)) {
	lines := strings.Split(chunk, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			if data != "" {
				callback(data)
			}
		}
	}
}
