package conversations

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FollowupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFollowupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FollowupLogic {
	return &FollowupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FollowupLogic) Followup(req *types.FollowupReq) (resp *types.FollowupResp, err error) {
	userId := middleware.GetUserID(l.ctx)

	// 1. 获取用户追问的信息
	pushInfo, err := model.GetFollowupPushInfo(l.svcCtx.DB, l.ctx, userId)
	if err != nil {
		logx.Error("获取推送信息失败:", err)
		return nil, err
	}

	if pushInfo != nil {
		// 2. 检查推送时间间隔限制
		canPush := l.checkPushIntervalWithInfo(pushInfo)
		if !canPush {
			logx.Info("推送间隔不足10分钟，返回null")
			return nil, config.NewCodeError(http.StatusBadRequest, "too_many_requests") // 返回null表示不推送
		}
		// 3. 检查每日推送数量限制
		canPushDaily, err := l.checkDailyPushLimitsWithInfo(pushInfo)
		if err != nil {
			logx.Error("检查每日推送限制失败:", err)
			return nil, err
		}
		if !canPushDaily {
			logx.Info("已达到每日推送上限，返回null")
			return nil, config.NewCodeError(http.StatusBadRequest, "too_many_requests") // 返回null表示不推送
		}
	}

	// 4. 选择合适的角色
	pushableWorkAndPersona, err := l.selectAppropriateCharacter(userId, pushInfo)
	if err != nil {
		logx.Error("选择合适的角色失败:", err)
		return nil, err
	}

	selectedWork, err := model.GetWork(l.svcCtx.DB, l.ctx, pushableWorkAndPersona.WorkId)
	if err != nil {
		logx.Error("获取作品失败:", err)
		return nil, err
	}

	// 检查用户最近一次发消息的时间，如果距离太近，则不追问
	lastUserMessage, err := model.GetLastUserMessage(l.svcCtx.DB, l.ctx, userId, selectedWork.Id, pushableWorkAndPersona.PersonaId)
	if err != nil {
		logx.Error("获取用户最近一次发消息的时间失败:", err)
		return nil, err
	}
	if lastUserMessage != nil {
		currentTime := config.NowShanghai()
		timeDiff := currentTime.Sub(lastUserMessage.CreatedAt)
		fmt.Println("lastUserMessage:", lastUserMessage, "timeDiff seconds:", timeDiff.Seconds())
		if timeDiff < time.Duration(l.svcCtx.Config.FollowupConf.RecentMessageInterval)*time.Second {
			logx.Info("用户最近一次发消息的时间距离太近，不追问", logx.Field("interval", timeDiff))
			return nil, nil
		}
	}

	// 5. 调用大模型接口获取推送内容
	followupContent, err := l.generateFollowup(userId, selectedWork, pushableWorkAndPersona.PersonaId)
	if err != nil {
		logx.Error("调用大模型生成追问内容失败:", err)
		return nil, err
	}
	if followupContent == "" || selectedWork == nil {
		logx.Info("大模型未返回有效的追问内容，返回null")
		return nil, config.NewCodeError(http.StatusInternalServerError, "service_error")
	}

	// 再次检查用户最近一次发消息的时间，如果距离太近，则不追问
	lastUserMessage, err = model.GetLastUserMessage(l.svcCtx.DB, l.ctx, userId, selectedWork.Id, pushableWorkAndPersona.PersonaId)
	if err != nil {
		logx.Error("获取用户最近一次发消息的时间失败:", err)
		return nil, err
	}
	if lastUserMessage != nil {
		currentTime := config.NowShanghai()
		timeDiff := currentTime.Sub(lastUserMessage.CreatedAt)
		fmt.Println("lastUserMessage:", lastUserMessage, "timeDiff seconds:", timeDiff.Seconds())
		if timeDiff < time.Duration(l.svcCtx.Config.FollowupConf.RecentMessageInterval)*time.Second {
			logx.Info("用户最近一次发消息的时间距离太近，不追问", logx.Field("interval", timeDiff))
			return nil, nil
		}
	}

	// 5. 创建助手消息
	extra := map[string]interface{}{"is_followup": true}
	message, err := model.CreateMessage(l.svcCtx.DB, l.ctx, selectedWork.Id, model.MessageRoleAssistant, followupContent, userId, model.MessageTypeText, extra, pushableWorkAndPersona.PersonaId)
	if err != nil {
		logx.Error("创建助手消息失败:", err)
		return nil, err
	}

	conversation, err := model.GetConversationByWorkId(l.svcCtx.DB, l.ctx, userId, selectedWork.Id)
	if err != nil {
		logx.Error("获取会话失败:", err)
		return nil, err
	}
	if conversation == nil {
		logx.Info("会话不存在，返回null")
		return nil, config.NewCodeError(http.StatusBadRequest, "not_found_conversation")
	}

	// 6. 更新会话最后一条消息
	err = model.UpdateConversationLastMessageAndIncrUnread(l.svcCtx.DB, l.ctx, conversation.Id, message.Id)
	if err != nil {
		l.Error("Failed to update conversation last message", logx.Field("error", err.Error()))
	}
	conversation.Unread++

	// 7. 更新推送信息
	err = l.updatePushInfo(userId, pushableWorkAndPersona.WorkId)
	if err != nil {
		l.Error("更新推送信息失败:", err)
	}

	// 8. 获取用户未读消息总数
	totalUnread, err := model.GetTotalUnreadCount(l.svcCtx.DB, l.ctx, userId)
	if err != nil {
		l.Error("获取未读消息总数失败:", err)
		totalUnread = 0 // 设置默认值
	}

	// 9. 构建响应
	resp = &types.FollowupResp{
		AssistantMessage: types.MessageInfo{
			Id:        message.Id,
			Role:      message.Role,
			Content:   message.Content,
			CreatedAt: message.CreatedAt.Unix(),
			Type:      message.Type,
		},
		Conversation: l.buildConversationInfo(selectedWork, conversation, message),
		TotalUnread:  totalUnread,
	}

	return resp, nil
}

// generateFollowupContent 生成追问内容
func (l *FollowupLogic) generateFollowupContent(work *model.Work, userId string, personaID int64) (string, error) {
	// 获取最近的聊天记录
	messages, err := l.getRecentMessages(work.Id, userId, personaID)
	if err != nil {
		logx.Error("获取最近聊天记录失败:", err)
		// 如果获取失败，使用空消息数组
		messages = []map[string]interface{}{}
	}

	// 获取角色设定 (system_prompt)
	systemPrompt := ""
	if work.TextPrompt.Valid {
		systemPrompt = work.TextPrompt.String
	} else if work.Extra != nil {
		extraJson, err := json.Marshal(work.Extra)
		if err != nil {
			logx.Errorf("marshal extra failed, err: %v", err)
			return "", err
		}

		// 从extra中获取prompt
		type WorkExtra struct {
			TaskOutput struct {
				Stages []map[string]interface{} `json:"stages"`
			} `json:"task_output"`
		}
		var workExtraStruct WorkExtra
		err = json.Unmarshal([]byte(extraJson), &workExtraStruct)
		if err == nil && len(workExtraStruct.TaskOutput.Stages) > 0 {
			if promptData, ok := workExtraStruct.TaskOutput.Stages[0]["prompt"].(string); ok {
				systemPrompt = promptData
			}
		}
	}

	// 获取用户角色设定和好感度信息
	userAgents := map[string]interface{}{}
	reputation := []interface{}{}
	question := ""

	if work.Extra != nil {
		var extraData = work.Extra
		ua := extraData["user_agents"]
		if ua != nil {
			if ua, ok := ua.([]map[string]interface{}); ok {
				userAgents = ua[0]
			}
		}
		if rep, ok := extraData["reputation"]; ok {
			reputation = rep.([]interface{})
		}
		if q, ok := extraData["question"]; ok {
			question = q.(string)
		}
	}

	slices.Reverse(messages)

	// 构建请求体
	reqBody := map[string]interface{}{
		"messages":      messages,
		"system_prompt": systemPrompt,
		"user_agents":   userAgents,
		"reputation":    reputation,
		"question":      question,
	}

	reqBodyJson, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	fmt.Println("reqBodyJson:", string(reqBodyJson))

	// 发送请求到追问接口
	followupResp, err := l.callFollowupAPI(reqBody)
	if err != nil {
		fmt.Println("callFollowupAPI failed, err:", err)
		return "", err
	}

	return followupResp.Content, nil
}

// buildConversationInfo 构建会话信息
func (l *FollowupLogic) buildConversationInfo(work *model.Work, conversation *model.Conversation, message *model.WorksMessage) types.ConversationInfo {
	// 构建作品基础信息
	workBasicInfo := types.WorkBasicInfo{
		Id:          work.Id,
		Name:        work.Name,
		Avatar:      work.Avatar,
		Additional:  work.Additional,
		Favorites:   work.Favorites,
		Visitors:    work.Visitors,
		CreatedAt:   work.CreatedAt.Unix(),
		UpdatedAt:   work.UpdatedAt.Unix(),
		Description: work.Description,
		Type:        work.Type,
	}

	// 构建最后一条消息信息
	lastMessageInfo := types.MessageInfo{
		Id:        message.Id,
		Content:   message.Content,
		CreatedAt: message.CreatedAt.Unix(),
		Role:      message.Role,
		Type:      message.Type,
	}

	return types.ConversationInfo{
		Id:          conversation.Id,
		Type:        conversation.Type,
		PersonaId:   conversation.PersonaId,
		Work:        workBasicInfo,
		LastMessage: lastMessageInfo,
		Unread:      conversation.Unread,
	}
}

// getRecentMessages 获取最近的聊天记录
func (l *FollowupLogic) getRecentMessages(workId int64, userId string, personaID int64) ([]map[string]interface{}, error) {
	// 使用配置中的聊天轮次
	chatRounds := l.svcCtx.Config.FollowupConf.ChatRoundsToSend
	if chatRounds <= 0 {
		chatRounds = 10 // 默认10轮
	}

	// 获取最近的消息记录
	messages, err := model.GetUserAssistantLastMessages(l.svcCtx.DB, l.ctx, userId, workId, chatRounds, personaID)
	if err != nil {
		return nil, err
	}

	// 转换为API需要的格式
	var result []map[string]interface{}
	for _, msg := range messages {
		result = append(result, map[string]interface{}{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}

	return result, nil
}

// callFollowupAPI 调用追问API
func (l *FollowupLogic) callFollowupAPI(reqBody map[string]interface{}) (*FollowupAPIResponse, error) {
	// 序列化请求体
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(l.ctx, "POST", l.svcCtx.Config.FollowupConf.Url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// 创建HTTP客户端（设置超时）
	client := &http.Client{
		Timeout: time.Duration(l.svcCtx.Config.FollowupConf.Timeout) * time.Second,
	}

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// 解析响应
	var followupResp FollowupAPIResponse
	if err := json.Unmarshal(body, &followupResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &followupResp, nil
}

// FollowupAPIResponse 追问API响应结构体
type FollowupAPIResponse struct {
	Content string `json:"content"`
}

// checkPushIntervalWithInfo 使用已获取的推送信息检查时间间隔限制
func (l *FollowupLogic) checkPushIntervalWithInfo(pushInfo *model.FollowupPushInfo) bool {
	// 如果没有推送记录，可以推送
	if pushInfo == nil || pushInfo.LastPushTime.IsZero() {
		return true
	}

	// 检查距离上次推送是否>=10分钟
	minInterval := time.Duration(l.svcCtx.Config.FollowupConf.MinIntervalMinutes) * time.Minute
	// 确保时区一致：都使用UTC时间进行比较
	now := time.Now().UTC()
	lastPush := pushInfo.LastPushTime.UTC()
	actualInterval := now.Sub(lastPush)
	return actualInterval >= minInterval
}

// checkDailyPushLimitsWithInfo 使用已获取的推送信息检查每日推送数量限制
func (l *FollowupLogic) checkDailyPushLimitsWithInfo(pushInfo *model.FollowupPushInfo) (bool, error) {
	// 如果没有推送记录，可以推送
	if pushInfo == nil {
		return true, nil
	}

	// 如果不是今天的记录，可以推送
	if !pushInfo.IsToday() {
		return true, nil
	}

	// 解析今日推送信息
	pushItems, err := pushInfo.ParsePushInfo()
	if err != nil {
		return false, err
	}

	// 计算今日总推送次数
	totalPushCount := 0
	for _, item := range pushItems {
		totalPushCount += item.Count
	}

	// 检查是否超过每日用户推送上限
	if totalPushCount >= l.svcCtx.Config.FollowupConf.MaxDailyUserPush {
		return false, nil
	}

	return true, nil
}

// updatePushInfo 更新推送信息
func (l *FollowupLogic) updatePushInfo(userId string, characterId int64) error {
	// 获取现有推送信息，如果不存在则创建
	pushInfo, err := model.GetFollowupPushInfo(l.svcCtx.DB, l.ctx, userId)
	if err != nil {
		return err
	}

	var pushItems []model.PushInfoItem

	if pushInfo == nil {
		// 如果没有记录，创建新记录
		_, err = model.CreateFollowupPushInfo(l.svcCtx.DB, l.ctx, userId, characterId)
		return err
	} else {
		// 解析当前推送信息
		pushItems, err = pushInfo.ParsePushInfo()
		if err != nil {
			return err
		}

		// 如果不是今天的记录，清空历史记录
		if !pushInfo.IsToday() {
			pushItems = []model.PushInfoItem{}
		}
	}

	// 更新角色推送次数
	found := false
	for i := range pushItems {
		if pushItems[i].WorkId == characterId {
			pushItems[i].Count++
			found = true
			break
		}
	}

	// 如果没找到该角色，添加新记录
	if !found {
		pushItems = append(pushItems, model.PushInfoItem{
			WorkId: characterId,
			Count:  1,
		})
	}

	// 更新推送信息
	return model.UpdateFollowupPushInfo(l.svcCtx.DB, l.ctx, userId, time.Now().UTC(), pushItems)
}

type WorkAndConversation struct {
	Work         *model.Work
	Conversation *model.Conversation
}

// 选择合适的角色
func (l *FollowupLogic) selectAppropriateCharacter(userId string, pushInfo *model.FollowupPushInfo) (*model.WorkAndPersona, error) {
	maxDailyCharacterPush := l.svcCtx.Config.FollowupConf.MaxDailyCharacterPush

	exceptedWorkIds := []int64{} // 需要排除的works，即已经达到每日限额
	if pushInfo != nil {
		pushItems, err := pushInfo.ParsePushInfo()
		if err != nil {
			return nil, err
		}
		for _, item := range pushItems {
			if item.Count >= maxDailyCharacterPush {
				exceptedWorkIds = append(exceptedWorkIds, item.WorkId)
			}
		}
	}

	// 根据优先级选择角色（从可用角色中选择）
	pushableWorkAndPersonas, err := model.SelectCharacterByPriorityRank(l.svcCtx.DB, l.ctx, l.svcCtx.Config.FollowupConf.Priority, userId, exceptedWorkIds)
	if err != nil {
		return nil, err
	}
	if len(pushableWorkAndPersonas) == 0 {
		return nil, config.NewCodeError(http.StatusBadRequest, "not_found_appropriate_character")
	}

	return &pushableWorkAndPersonas[0], err
}

// generateFollowup 使用可用角色列表生成追问内容
func (l *FollowupLogic) generateFollowup(userId string, selectedWork *model.Work, personaID int64) (content string, err error) {
	content, err = l.generateFollowupContent(selectedWork, userId, personaID)
	if err != nil {
		return "", err
	}

	return content, nil
}
