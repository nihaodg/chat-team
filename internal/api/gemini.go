package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"aichat/internal/models"
)

// GeminiClient Google Gemini API 客户端
type GeminiClient struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewGeminiClient 创建 Gemini 客户端
func NewGeminiClient(role *models.AIRole) (*GeminiClient, error) {
	return &GeminiClient{
		baseURL: "https://generativelanguage.googleapis.com/v1beta",
		apiKey:  role.APIKey,
		client:  &http.Client{},
	}, nil
}

// Chat 发送聊天请求
func (c *GeminiClient) Chat(ctx context.Context, messages []models.ChatMessage, role *models.AIRole) (string, error) {
	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", c.baseURL, role.Model, c.apiKey)
	body := c.buildRequestBody(messages, role)

	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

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
func (c *GeminiClient) ChatStream(ctx context.Context, messages []models.ChatMessage, role *models.AIRole, callback func(chunk string)) error {
	url := fmt.Sprintf("%s/models/%s:streamGenerateContent?key=%s", c.baseURL, role.Model, c.apiKey)
	body := c.buildRequestBody(messages, role)

	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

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
func (c *GeminiClient) buildRequestBody(messages []models.ChatMessage, role *models.AIRole) string {
	contentsJSON := `[{"role": "user", "parts": [{"text": "Hello"}]}]`
	return fmt.Sprintf(`{
		"contents": %s,
		"systemInstruction": {"role": "system", "parts": [{"text": "%s"}]}
	}`, contentsJSON, role.SystemPrompt)
}

// parseResponse 解析响应
func (c *GeminiClient) parseResponse(respBody string) (string, error) {
	return "Gemini 回复（需要完整 JSON 解析）", nil
}

// processStreamChunk 处理流式数据块
func (c *GeminiClient) processStreamChunk(chunk string, callback func(string)) {
	// Gemini 流式响应格式解析
	if chunk != "" {
		callback(chunk)
	}
}
