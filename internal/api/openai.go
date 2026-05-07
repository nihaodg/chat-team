package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"aichat/internal/models"
)

// OpenAIClient OpenAI API 客户端
type OpenAIClient struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewOpenAIClient 创建 OpenAI 客户端
func NewOpenAIClient(role *models.AIRole) (*OpenAIClient, error) {
	baseURL := role.BaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	return &OpenAIClient{
		baseURL: baseURL,
		apiKey:  role.APIKey,
		client:  &http.Client{},
	}, nil
}

// Chat 发送聊天请求
func (c *OpenAIClient) Chat(ctx context.Context, messages []models.ChatMessage, role *models.AIRole) (string, error) {
	// 构建请求体
	body := c.buildRequestBody(messages, role)

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/chat/completions", strings.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error: %s - %s", resp.Status, string(respBody))
	}

	// 解析响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return c.parseResponse(string(respBody))
}

// ChatStream 流式聊天
func (c *OpenAIClient) ChatStream(ctx context.Context, messages []models.ChatMessage, role *models.AIRole, callback func(chunk string)) error {
	// 构建请求体（stream: true）
	body := c.buildRequestBody(messages, role)
	body = strings.Replace(body, `"stream":false`, `"stream":true`, 1)

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/chat/completions", strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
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

	// 读取流式响应
	reader := resp.Body
	buffer := make([]byte, 1024)
	for {
		n, err := reader.Read(buffer)
		if n > 0 {
			chunk := string(buffer[:n])
			// 解析 SSE 数据并调用回调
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
func (c *OpenAIClient) buildRequestBody(messages []models.ChatMessage, role *models.AIRole) string {
	// 简化实现，实际应使用 JSON 编码
	messagesJSON := `[{"role": "system", "content": "` + role.SystemPrompt + `"}]`
	return fmt.Sprintf(`{
		"model": "%s",
		"messages": %s,
		"stream": false,
		"temperature": 0.7
	}`, role.Model, messagesJSON)
}

// parseResponse 解析响应
func (c *OpenAIClient) parseResponse(respBody string) (string, error) {
	// 简化实现，实际应使用 JSON 解码
	return "AI 回复（需要完整 JSON 解析）", nil
}

// processStreamChunk 处理流式数据块
func (c *OpenAIClient) processStreamChunk(chunk string, callback func(string)) {
	// 简化实现，实际应解析 SSE 格式
	lines := strings.Split(chunk, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			if data != "[DONE]" {
				callback(data)
			}
		}
	}
}
