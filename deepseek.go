package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const apiURL = "https://api.deepseek.com/chat/completions"

// Message 是一条对话消息。
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatRequest 是发给 DeepSeek 的请求体，格式和 OpenAI 的 chat completions 一样。
type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
}

// chatResponse 只取用得到的字段。
type chatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// getAPIKey 先读 DEEPSEEK_API_KEY，没有再读 OPENAI_API_KEY。
func getAPIKey() string {
	key := os.Getenv("DEEPSEEK_API_KEY")
	if key == "" {
		key = os.Getenv("OPENAI_API_KEY")
	}
	return key
}

// getModel 默认用 deepseek-flash，可以用环境变量 DEEPSEEK_MODEL 换。
func getModel() string {
	model := os.Getenv("DEEPSEEK_MODEL")
	if model == "" {
		model = "deepseek-flash"
	}
	return model
}

// callDeepSeek 发送系统提示和用户消息，返回模型的回答文本。
func callDeepSeek(apiKey string, systemPrompt string, userMessage string) (string, error) {
	requestBody := chatRequest{
		Model: getModel(),
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage},
		},
		Temperature: 0.7,
	}
	body, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求 DeepSeek 失败：%w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result chatResponse
	err = json.Unmarshal(data, &result)
	if err != nil {
		return "", fmt.Errorf("接口返回的不是 JSON（HTTP %d）：%s", resp.StatusCode, string(data))
	}
	if resp.StatusCode != http.StatusOK {
		msg := string(data)
		if result.Error != nil {
			msg = result.Error.Message
		}
		return "", fmt.Errorf("接口返回错误（HTTP %d）：%s", resp.StatusCode, msg)
	}
	if len(result.Choices) == 0 {
		return "", errors.New("接口没有返回回答")
	}
	return result.Choices[0].Message.Content, nil
}
