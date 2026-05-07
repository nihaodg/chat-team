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

// GeminiClient Google Gemini API 客户端
type GeminiClient struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

// GeminiRequest Gemini 请求
type GeminiRequest struct {
	Contents         []GeminiContent    `json:"contents"`
	SystemInstruction *GeminiSystemInst `json:"systemInstruction,omitempty"`
	GenerationConfig *GeminiConfig      `json:"generationConfig,omitempty"`
}

// GeminiContent 内容
type GeminiContent struct {
	Role  string        `json:"role"`
	Parts []GeminiPart  `json:"parts"`
}

// GeminiPart 内容部分
type GeminiPart struct {
	Text string `json:"text"`
}

// GeminiSystemInst 系统指令
type GeminiSystemInst struct {
	Parts []GeminiPart `json:"parts"`
}

// GeminiConfig 生成配置
type GeminiConfig struct {
	Temperature  float64 `json:"temperature"`
	MaxOutputTokens int  `json:"maxOutputTokens"`
}

// GeminiResponse Gemini 响应
type GeminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
			Role string `json:"role"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		TotalTokenCount      int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}

// GeminiStreamResponse 流式响应
type GeminiStreamResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
			Role string `json:"role"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
	} `json:"usageMetadata"`
}

// GeminiError Gemini 错误
type GeminiError struct {
	Error struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

// NewGeminiClient 创建 Gemini 客户端
func NewGeminiClient(role *models.AIRole) (*GeminiClient, error) {
	baseURL := role.BaseURL
	if baseURL == "" {
		baseURL = "https://generativelanguage.googleapis.com/v1beta"
	}
	baseURL = strings.TrimRight(baseURL, "/")

	return &GeminiClient{
		baseURL:    baseURL,
		apiKey:     role.APIKey,
		model:      role.Model,
		httpClient: &http.Client{Timeout: 120 * time.Second},
	}, nil
}

// Chat 发送聊天请求
func (c *GeminiClient) Chat(ctx context.Context, messages []models.ChatMessage, role *models.AIRole) (string, error) {
	reqBody := GeminiRequest{
		Contents: c.buildContents(messages),
		GenerationConfig: &GeminiConfig{
			Temperature:     0.7,
			MaxOutputTokens: 4096,
		},
	}

	if role.SystemPrompt != "" {
		reqBody.SystemInstruction = &GeminiSystemInst{
			Parts: []GeminiPart{{Text: role.SystemPrompt}},
		}
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", c.baseURL, c.model, c.apiKey)

	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.handleError(resp)
	}

	var geminiResp GeminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no content in response")
	}

	return geminiResp.Candidates[0].Content.Parts[0].Text, nil
}

// ChatStream 流式聊天
func (c *GeminiClient) ChatStream(ctx context.Context, messages []models.ChatMessage, role *models.AIRole, callback func(chunk string)) error {
	reqBody := GeminiRequest{
		Contents: c.buildContents(messages),
		GenerationConfig: &GeminiConfig{
			Temperature:     0.7,
			MaxOutputTokens: 4096,
		},
	}

	if role.SystemPrompt != "" {
		reqBody.SystemInstruction = &GeminiSystemInst{
			Parts: []GeminiPart{{Text: role.SystemPrompt}},
		}
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/models/%s:streamGenerateContent?alt=sse&key=%s", c.baseURL, c.model, c.apiKey)

	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(jsonData)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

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

// buildContents 构建内容列表
func (c *GeminiClient) buildContents(history []models.ChatMessage) []GeminiContent {
	contents := make([]GeminiContent, 0, len(history))
	for _, m := range history {
		role := "user"
		if m.RoleID != "user" && m.RoleID != "" {
			role = "model"
		}
		contents = append(contents, GeminiContent{
			Role:  role,
			Parts: []GeminiPart{{Text: m.Content}},
		})
	}
	return contents
}

// readStream 读取 SSE 流
func (c *GeminiClient) readStream(body io.ReadCloser, callback func(chunk string)) error {
	scanner := bufio.NewScanner(body)
	scanner.Split(bufio.ScanLines)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		var resp GeminiStreamResponse
		if err := json.Unmarshal([]byte(data), &resp); err != nil {
			continue
		}

		if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
			text := resp.Candidates[0].Content.Parts[0].Text
			if text != "" {
				callback(text)
			}
		}
	}

	return scanner.Err()
}

// handleError 处理错误响应
func (c *GeminiClient) handleError(resp *http.Response) (string, error) {
	body, _ := io.ReadAll(resp.Body)
	var errResp GeminiError
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error.Message != "" {
		return "", fmt.Errorf("API error: %s (code: %d)", errResp.Error.Message, errResp.Error.Code)
	}
	return "", fmt.Errorf("API error: %s - %s", resp.Status, string(body))
}
