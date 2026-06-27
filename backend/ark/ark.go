// Package ark 封装火山方舟（豆包）大模型的 Chat 调用，OpenAI 兼容接口。
package ark

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

// Client 豆包客户端。
type Client struct {
	apiKey  string
	model   string
	baseURL string
	http    *http.Client
}

// New 构造客户端。
func New(apiKey, model, baseURL string) *Client {
	return &Client{
		apiKey:  apiKey,
		model:   model,
		baseURL: baseURL,
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

type chatReq struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResp struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Chat 发送一条用户消息，返回助手回复文本。
func (c *Client) Chat(prompt string) (string, error) {
	body, _ := json.Marshal(chatReq{
		Model:    c.model,
		Messages: []message{{Role: "user", Content: prompt}},
	})
	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	var r chatResp
	if err := json.Unmarshal(raw, &r); err != nil {
		return "", errors.New("解析豆包响应失败: " + string(raw))
	}
	if r.Error != nil {
		return "", errors.New("豆包返回错误: " + r.Error.Message)
	}
	if len(r.Choices) == 0 {
		return "", errors.New("豆包无返回内容: " + string(raw))
	}
	return r.Choices[0].Message.Content, nil
}
