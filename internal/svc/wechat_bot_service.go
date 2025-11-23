package svc

import (
	"echo_app_golang/internal/config"
	"echo_app_golang/util"
	"fmt"
	"strings"
	"time"
)

// WeChatBotService 企业微信群机器人服务
type WeChatBotService struct {
	config     *config.WeChatBotConfig
	webhookMap map[string]*util.WeChatBot
}

// NewWeChatBotService 创建新的企业微信群机器人服务
func NewWeChatBotService(config *config.WeChatBotConfig) *WeChatBotService {
	if !config.Enabled {
		return nil
	}

	service := &WeChatBotService{
		config:     config,
		webhookMap: make(map[string]*util.WeChatBot),
	}

	// 初始化所有webhook客户端
	timeout := time.Duration(config.Timeout) * time.Second
	for groupName, webhookURL := range config.Webhooks {
		service.webhookMap[groupName] = util.NewWeChatBot(webhookURL, timeout)
	}

	// 设置默认webhook
	if config.DefaultHook != "" {
		service.webhookMap["default"] = util.NewWeChatBot(config.DefaultHook, timeout)
	}

	return service
}

// SendError 发送错误消息到指定群组
func (w *WeChatBotService) SendError(groupName, errorType, title, content string) error {
	if w == nil || !w.config.Enabled {
		return nil
	}

	bot, exists := w.webhookMap[groupName]
	if !exists {
		// 如果指定群组不存在，使用默认群组
		bot = w.webhookMap["default"]
		if bot == nil {
			return fmt.Errorf("no webhook found for group: %s", groupName)
		}
	}

	// 获取需要@的用户列表
	mentionedUsers := w.getMentionedUsers(errorType)

	return bot.SendErrorMessage(errorType, title, content, mentionedUsers)
}

// SendSystemAlert 发送系统告警到指定群组
func (w *WeChatBotService) SendSystemAlert(groupName, level, service, message string) error {
	if w == nil || !w.config.Enabled {
		return nil
	}

	bot, exists := w.webhookMap[groupName]
	if !exists {
		// 如果指定群组不存在，使用默认群组
		bot = w.webhookMap["default"]
		if bot == nil {
			return fmt.Errorf("no webhook found for group: %s", groupName)
		}
	}

	// 根据告警级别确定需要@的用户
	var mentionedUsers []string
	switch strings.ToLower(level) {
	case "critical", "严重":
		mentionedUsers = w.getMentionedUsers("system_error")
	case "warning", "警告":
		mentionedUsers = w.getMentionedUsers("system_error")
	default:
		mentionedUsers = []string{}
	}

	return bot.SendSystemAlert(level, service, message, mentionedUsers)
}

// SendToAllGroups 发送消息到所有配置的群组
func (w *WeChatBotService) SendToAllGroups(errorType, title, content string) map[string]error {
	if w == nil || !w.config.Enabled {
		return nil
	}

	results := make(map[string]error)
	mentionedUsers := w.getMentionedUsers(errorType)

	for groupName, bot := range w.webhookMap {
		err := bot.SendErrorMessage(errorType, title, content, mentionedUsers)
		results[groupName] = err
	}

	return results
}

// SendDatabaseError 发送数据库错误消息
func (w *WeChatBotService) SendDatabaseError(title, content string) error {
	return w.SendError("error", "database_error", title, content)
}

// SendAPIError 发送API错误消息
func (w *WeChatBotService) SendAPIError(title, content string) error {
	return w.SendError("error", "api_error", title, content)
}

// SendAuthError 发送认证错误消息
func (w *WeChatBotService) SendAuthError(title, content string) error {
	return w.SendError("error", "auth_error", title, content)
}

// SendSystemError 发送系统错误消息
func (w *WeChatBotService) SendSystemError(title, content string) error {
	return w.SendError("error", "system_error", title, content)
}

// SendMonitorAlert 发送监控告警
func (w *WeChatBotService) SendMonitorAlert(level, service, message string) error {
	return w.SendSystemAlert("monitor", level, service, message)
}

// getMentionedUsers 根据错误类型获取需要@的用户列表
func (w *WeChatBotService) getMentionedUsers(errorType string) []string {
	if w.config.MentionMap == nil {
		return []string{}
	}

	mentionStr, exists := w.config.MentionMap[errorType]
	if !exists {
		return []string{}
	}

	// 解析@用户列表，支持逗号分隔
	users := strings.Split(mentionStr, ",")
	for i, user := range users {
		users[i] = strings.TrimSpace(user)
	}

	return users
}

// IsEnabled 检查服务是否启用
func (w *WeChatBotService) IsEnabled() bool {
	return w != nil && w.config.Enabled
}

// GetAvailableGroups 获取可用的群组列表
func (w *WeChatBotService) GetAvailableGroups() []string {
	if w == nil || !w.config.Enabled {
		return []string{}
	}

	groups := make([]string, 0, len(w.webhookMap))
	for groupName := range w.webhookMap {
		groups = append(groups, groupName)
	}

	return groups
}
