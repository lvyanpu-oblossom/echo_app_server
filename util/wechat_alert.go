package util

import (
	"fmt"
	"runtime"
	"strings"
	"time"
)

// WeChatAlertHelper 企业微信群告警助手
type WeChatAlertHelper struct {
	serviceName string
	env         string
}

// NewWeChatAlertHelper 创建新的告警助手
func NewWeChatAlertHelper(serviceName, env string) *WeChatAlertHelper {
	return &WeChatAlertHelper{
		serviceName: serviceName,
		env:         env,
	}
}

// ReportError 报告错误到企业微信群
func (h *WeChatAlertHelper) ReportError(errorType, title, message string, err error) {
	// 获取调用栈信息
	stackTrace := h.getStackTrace()

	// 构建完整的错误内容
	content := h.buildErrorContent(errorType, title, message, err, stackTrace)

	// 这里可以调用全局的WeChat bot服务
	// 由于避免循环依赖，这里只提供内容构建功能
	fmt.Printf("WeChat Alert Content:\n%s\n", content)
}

// ReportSystemAlert 报告系统告警
func (h *WeChatAlertHelper) ReportSystemAlert(level, component, message string) {
	content := h.buildSystemAlertContent(level, component, message)
	fmt.Printf("WeChat System Alert:\n%s\n", content)
}

// ReportDatabaseError 报告数据库错误
func (h *WeChatAlertHelper) ReportDatabaseError(operation, table string, err error) {
	title := fmt.Sprintf("数据库操作失败: %s", operation)
	message := fmt.Sprintf("操作: %s\n表: %s", operation, table)
	h.ReportError("database_error", title, message, err)
}

// ReportAPIError 报告API错误
func (h *WeChatAlertHelper) ReportAPIError(endpoint, method string, statusCode int, err error) {
	title := fmt.Sprintf("API调用失败: %s %s", method, endpoint)
	message := fmt.Sprintf("端点: %s\n方法: %s\n状态码: %d", endpoint, method, statusCode)
	h.ReportError("api_error", title, message, err)
}

// ReportAuthError 报告认证错误
func (h *WeChatAlertHelper) ReportAuthError(userID, action string, err error) {
	title := fmt.Sprintf("认证失败: %s", action)
	message := fmt.Sprintf("用户ID: %s\n操作: %s", userID, action)
	h.ReportError("auth_error", title, message, err)
}

// buildErrorContent 构建错误内容
func (h *WeChatAlertHelper) buildErrorContent(errorType, title, message string, err error, stackTrace string) string {
	var content strings.Builder

	content.WriteString(fmt.Sprintf("🚨 **%s**\n\n", title))
	content.WriteString(fmt.Sprintf("**服务:** %s\n", h.serviceName))
	content.WriteString(fmt.Sprintf("**环境:** %s\n", h.env))
	content.WriteString(fmt.Sprintf("**错误类型:** %s\n", errorType))
	content.WriteString(fmt.Sprintf("**时间:** %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	if message != "" {
		content.WriteString(fmt.Sprintf("**错误描述:**\n%s\n\n", message))
	}

	if err != nil {
		content.WriteString(fmt.Sprintf("**错误详情:**\n```\n%s\n```\n\n", err.Error()))
	}

	if stackTrace != "" {
		content.WriteString(fmt.Sprintf("**调用栈:**\n```\n%s\n```", stackTrace))
	}

	return content.String()
}

// buildSystemAlertContent 构建系统告警内容
func (h *WeChatAlertHelper) buildSystemAlertContent(level, component, message string) string {
	var content strings.Builder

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

	content.WriteString(fmt.Sprintf("%s **系统告警**\n\n", levelEmoji))
	content.WriteString(fmt.Sprintf("**服务:** %s\n", h.serviceName))
	content.WriteString(fmt.Sprintf("**环境:** %s\n", h.env))
	content.WriteString(fmt.Sprintf("**级别:** %s\n", level))
	content.WriteString(fmt.Sprintf("**组件:** %s\n", component))
	content.WriteString(fmt.Sprintf("**时间:** %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	content.WriteString(fmt.Sprintf("**告警内容:**\n%s", message))

	return content.String()
}

// getStackTrace 获取调用栈信息
func (h *WeChatAlertHelper) getStackTrace() string {
	var stack strings.Builder

	// 获取调用栈，跳过前3层（当前函数、ReportError、调用者）
	for i := 3; i < 10; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}

		fn := runtime.FuncForPC(pc)
		if fn == nil {
			continue
		}

		// 只显示项目相关的调用栈
		if strings.Contains(file, "echo_app_server") {
			stack.WriteString(fmt.Sprintf("%s:%d %s\n", file, line, fn.Name()))
		}
	}

	return stack.String()
}

// GlobalWeChatAlert 全局WeChat告警实例
var GlobalWeChatAlert *WeChatAlertHelper

// InitGlobalWeChatAlert 初始化全局WeChat告警
func InitGlobalWeChatAlert(serviceName, env string) {
	GlobalWeChatAlert = NewWeChatAlertHelper(serviceName, env)
}

// SendError 发送错误告警（全局函数）
func SendError(errorType, title, message string, err error) {
	if GlobalWeChatAlert != nil {
		GlobalWeChatAlert.ReportError(errorType, title, message, err)
	}
}

// SendSystemAlert 发送系统告警（全局函数）
func SendSystemAlert(level, component, message string) {
	if GlobalWeChatAlert != nil {
		GlobalWeChatAlert.ReportSystemAlert(level, component, message)
	}
}

// SendDatabaseError 发送数据库错误告警（全局函数）
func SendDatabaseError(operation, table string, err error) {
	if GlobalWeChatAlert != nil {
		GlobalWeChatAlert.ReportDatabaseError(operation, table, err)
	}
}

// SendAPIError 发送API错误告警（全局函数）
func SendAPIError(endpoint, method string, statusCode int, err error) {
	if GlobalWeChatAlert != nil {
		GlobalWeChatAlert.ReportAPIError(endpoint, method, statusCode, err)
	}
}

// SendAuthError 发送认证错误告警（全局函数）
func SendAuthError(userID, action string, err error) {
	if GlobalWeChatAlert != nil {
		GlobalWeChatAlert.ReportAuthError(userID, action, err)
	}
}
