package util

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// WeChatBotMessage 企业微信群机器人消息结构
type WeChatBotMessage struct {
	MsgType  string           `json:"msgtype"`
	Text     *TextMessage     `json:"text,omitempty"`
	Markdown *MarkdownMessage `json:"markdown,omitempty"`
}

// TextMessage 文本消息
type TextMessage struct {
	Content             string   `json:"content"`
	MentionedList       []string `json:"mentioned_list,omitempty"`
	MentionedMobileList []string `json:"mentioned_mobile_list,omitempty"`
}

// MarkdownMessage Markdown消息
type MarkdownMessage struct {
	Content string `json:"content"`
}

// WeChatBot 企业微信群机器人客户端
type WeChatBot struct {
	webhookURL string
	timeout    time.Duration
	client     *http.Client
}

// NewWeChatBot 创建新的企业微信群机器人实例
func NewWeChatBot(webhookURL string, timeout time.Duration) *WeChatBot {
	return &WeChatBot{
		webhookURL: webhookURL,
		timeout:    timeout,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// SendTextMessage 发送文本消息
func (w *WeChatBot) SendTextMessage(content string, mentionedUsers []string) error {
	message := WeChatBotMessage{
		MsgType: "text",
		Text: &TextMessage{
			Content:       content,
			MentionedList: mentionedUsers,
		},
	}
	return w.sendMessage(message)
}

// SendMarkdownMessage 发送Markdown消息
func (w *WeChatBot) SendMarkdownMessage(content string) error {
	message := WeChatBotMessage{
		MsgType: "markdown",
		Markdown: &MarkdownMessage{
			Content: content,
		},
	}
	return w.sendMessage(message)
}

// SendErrorMessage 发送错误消息（自动@相关人员）
func (w *WeChatBot) SendErrorMessage(errorType, title, content string, mentionedUsers []string) error {
	// 构建错误消息内容
	errorContent := fmt.Sprintf("🚨 **%s**\n\n**错误类型:** %s\n**时间:** %s\n\n**详细信息:**\n%s",
		title,
		errorType,
		time.Now().Format("2006-01-02 15:04:05"),
		content)

	// 如果有需要@的用户，添加到内容中
	if len(mentionedUsers) > 0 {
		mentions := make([]string, 0, len(mentionedUsers))
		for _, user := range mentionedUsers {
			if strings.HasPrefix(user, "@") {
				mentions = append(mentions, user)
			} else {
				mentions = append(mentions, "@"+user)
			}
		}
		errorContent += "\n\n**相关人员:** " + strings.Join(mentions, " ")
	}

	return w.SendMarkdownMessage(errorContent)
}

// SendSystemAlert 发送系统告警消息
func (w *WeChatBot) SendSystemAlert(level, service, message string, mentionedUsers []string) error {
	// 根据告警级别选择emoji
	var levelEmoji string
	switch strings.ToLower(level) {
	case "critical", "严重":
		levelEmoji = "🔴"
	case "warning", "警告":
		levelEmoji = "🟡"
	case "info", "信息":
		levelEmoji = "🔵"
	default:
		levelEmoji = "⚪"
	}

	alertContent := fmt.Sprintf("%s **系统告警**\n\n**级别:** %s\n**服务:** %s\n**时间:** %s\n\n**告警内容:**\n%s",
		levelEmoji,
		level,
		service,
		time.Now().Format("2006-01-02 15:04:05"),
		message)

	// 如果有需要@的用户，添加到内容中
	if len(mentionedUsers) > 0 {
		mentions := make([]string, 0, len(mentionedUsers))
		for _, user := range mentionedUsers {
			if strings.HasPrefix(user, "@") {
				mentions = append(mentions, user)
			} else {
				mentions = append(mentions, "@"+user)
			}
		}
		alertContent += "\n\n**相关人员:** " + strings.Join(mentions, " ")
	}

	return w.SendMarkdownMessage(alertContent)
}

// sendMessage 发送消息到webhook
func (w *WeChatBot) sendMessage(message WeChatBotMessage) error {
	jsonData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %v", err)
	}

	req, err := http.NewRequest("POST", w.webhookURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("webhook request failed with status: %d", resp.StatusCode)
	}

	return nil
}

// SendToMultipleGroups 发送消息到多个群组
func SendToMultipleGroups(webhooks map[string]string, message WeChatBotMessage, timeout time.Duration) map[string]error {
	results := make(map[string]error)

	for groupName, webhookURL := range webhooks {
		bot := NewWeChatBot(webhookURL, timeout)
		err := bot.sendMessage(message)
		results[groupName] = err
	}

	return results
}
