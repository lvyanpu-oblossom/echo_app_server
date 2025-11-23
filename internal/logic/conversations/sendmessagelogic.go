package conversations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/logic/personas"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"
	airequest "echo_app_golang/lib/ai_request"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendMessageLogic struct {
	logx.Logger
	ctx          context.Context
	svcCtx       *svc.ServiceContext
	workId       int64
	work         *model.Work
	w            http.ResponseWriter
	personaID    int64
	persona      *model.Persona
	personaRound *model.UserPersonaRounds
	userID       string
	userInfo     *model.User
	lastMessages []map[string]interface{}
	conversation *model.Conversation
	roundCount   int
}

func NewSendMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext, w http.ResponseWriter, workId int64) *SendMessageLogic {
	return &SendMessageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		workId: workId,
		w:      w,
	}
}

func (l *SendMessageLogic) HandleChatLimit() string {
	standardConfig := config.GetStandardConfig()
	chatLimitRulesMap := standardConfig["chat_limit_rules"].(map[string]interface{})
	defaultRules := chatLimitRulesMap["default"].([]interface{})

	warnMsg := ""

	for _, rule := range defaultRules {
		ruleMap := rule.(map[string]interface{})
		if ruleMap["type"].(string) == "minute" {
			startTime := time.Now().Add(-time.Minute)
			// 数据入库容错
			endTime := time.Now().Add(time.Minute)
			count, err := model.GetMessageCountByTime(l.svcCtx.DB, l.ctx, l.userID, startTime, endTime)
			if err != nil {
				fmt.Println("获取消息数量失败:", err)
				break
			}
			fmt.Println("分钟内消息数量:", count)
			limitCount := ruleMap["limit"].(float64)

			fmt.Println("limitCount:", count > int(limitCount))
			if count >= int(limitCount) {
				warnMsg = ruleMap["msg"].(string)
				break
			}
		} else if ruleMap["type"].(string) == "day" {
			startTime := time.Now().Add(-time.Hour * 24)
			endTime := time.Now().Add(time.Minute)
			count, err := model.GetMessageCountByTime(l.svcCtx.DB, l.ctx, l.userID, startTime, endTime)
			if err != nil {
				fmt.Println("获取消息数量失败:", err)
				break
			}
			limitCount := ruleMap["limit"].(float64)
			if count >= int(limitCount) {
				warnMsg = ruleMap["msg"].(string)
				break
			}
		}
	}

	return warnMsg
}

func (l *SendMessageLogic) SendMessage(req *types.SendMessageReq) (resp *types.SendMessageResp, err error) {
	// 获取用户ID
	userId := middleware.GetUserID(l.ctx)
	l.userID = userId
	if userId == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "unauthorized")
	}

	// 检查用户是否第一次聊天
	exists, err := model.GetUserMessageExists(l.svcCtx.DB, l.ctx, userId)
	if err != nil {
		return nil, err
	}

	fmt.Println("exists:", exists)

	// 上传用户行为
	if !exists {
		err = l.svcCtx.AppBaseService.BehaviorUpload(l.ctx, map[string]interface{}{
			"cv_type": "CHAT",
		}, middleware.GetToken(l.ctx))
		if err != nil {
			fmt.Println("上传用户行为失败:", err)
		}
	}

	warnMsg := l.HandleChatLimit()

	// 验证请求参数
	if len(req.Contents) == 0 && req.Role != model.MessageRoleSystem {
		return nil, config.NewCodeError(http.StatusBadRequest, "empty_contents")
	}

	startTime := time.Now()
	fmt.Println("get work", startTime)

	// 获取作品信息
	// 未来使用不含extra的sql查询 加快速度
	// work, err := model.GetWorkExludeExtra(l.svcCtx.DB, l.ctx, l.workId)
	work, err := model.GetWork(l.svcCtx.DB, l.ctx, l.workId)
	if err != nil {
		logx.Error("获取作品信息失败:", err)
		return nil, err
	}
	if work == nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "work_not_found")
	}
	l.work = work

	fmt.Println("time cost", time.Since(startTime).Milliseconds(), "ms")

	var conversation *model.Conversation

	// 获取会话
	conversation, err = model.GetConversationByWorkId(l.svcCtx.DB, l.ctx, userId, l.workId)
	if err != nil {
		return nil, err
	}

	l.conversation = conversation

	if conversation == nil {
		personaId := int64(0)

		personaList, err := model.GetPersonasByOwner(l.svcCtx.DB, l.ctx, strconv.FormatInt(work.Id, 10), "work")
		if err != nil {
			logx.Error("获取 persona 列表失败:", err)
			return nil, err
		}

		fmt.Println("workExtra", work.Extra["user_agents"], work.Extra["first_dialog_mask"], personaList)

		if work.Extra != nil && work.Extra["user_agents"] != nil && len(work.Extra["user_agents"].([]interface{})) > 0 && work.Extra["first_dialog_mask"] != nil && work.Extra["first_dialog_mask"].(float64) >= 0 && personaList != nil && len(personaList) > 0 {
			userAgentMapList := work.Extra["user_agents"].([]interface{})
			idx := work.Extra["first_dialog_mask"].(float64)

			fmt.Println("idx:", idx)
			if int(idx) < len(userAgentMapList) && int(idx) >= 0 {
				name := userAgentMapList[int(idx)].(map[string]interface{})["name"].(string)
				fmt.Println("name:", name)
				for _, p := range personaList {
					l.persona = p
					if p.Name == name {
						personaId = p.Id
						break
					}
				}
			}
		}

		l.personaID = personaId

		fmt.Println("personaId:", personaId)

		tempL := personas.NewSetWorkPersonaLogic(l.ctx, l.svcCtx)

		// 已废弃该逻辑 除了call类型的消息，其他消息都需要记录conversation
		if req.Type != model.MessageTypeCall {
			conversation, err = tempL.SetWorkPersonaBySendMsg(&types.SetWorkPersonaReq{
				WorkId:    strconv.FormatInt(work.Id, 10),
				PersonaId: strconv.FormatInt(personaId, 10),
			}, true)
		} else {
			conversation, err = tempL.SetWorkPersonaBySendMsg(&types.SetWorkPersonaReq{
				WorkId:    strconv.FormatInt(work.Id, 10),
				PersonaId: strconv.FormatInt(personaId, 10),
			}, false)
		}

		l.conversation = conversation

		if err != nil {
			logx.Error("设置人设失败:", err)
			return nil, err
		}

		// 增加work visitors
		err = model.IncrWorkVisitors(l.svcCtx.DB, l.ctx, l.workId, work)
		if err != nil {
			logx.Error("增加作品访问量失败:", err)
			return nil, err
		}
	}

	personaID := int64(0)

	if conversation != nil && conversation.PersonaId > 0 {
		personaID = conversation.PersonaId
		l.personaID = personaID
		l.persona, err = model.GetPersona(l.svcCtx.DB, l.ctx, personaID)
		if err != nil {
			logx.Error("获取人设失败:", err)
			return nil, err
		}
	}

	// 创建用户消息
	var messageIds []int64
	for _, content := range req.Contents {
		// 创建用户消息时 同步记录当前好感度和羁绊关系
		msgExtra := req.Extra

		userPersonaRound, err := model.GetUserWorkPersonaRound(l.svcCtx.DB, l.ctx, userId, work.Id, personaID)
		if err != nil {
			l.Error("Failed to get user work persona round", logx.Field("error", err.Error()))
		}

		if userPersonaRound != nil {
			if msgExtra == nil {
				msgExtra = map[string]interface{}{}
			}
			msgExtra["reputation_level"] = userPersonaRound.ReputationLevel
			msgExtra["reputation_value"] = userPersonaRound.ReputationValue
			msgExtra["current_bond_relation"] = userPersonaRound.CurrentBondRelation

			l.roundCount = userPersonaRound.Rounds
		}

		message, err := model.CreateMessage(l.svcCtx.DB, l.ctx, l.workId, model.MessageRoleUser, content, userId, req.Type, msgExtra, personaID)
		if err != nil {
			logx.Error("创建用户消息失败:", err)
			return nil, err
		}
		messageIds = append(messageIds, message.Id)
	}

	// 如果是系统消息，创建消息后，然后直接返回
	if req.Role == model.MessageRoleSystem {
		return l.processSystemMessage(work, conversation, req, l.persona)
	}

	// 创建RAG关系记录
	err = model.CreateRagMessageRelation(l.svcCtx.DB, l.ctx, messageIds)
	if err != nil {
		logx.Error("创建RAG关系记录失败:", err)
		// 不返回错误，因为消息已经创建成功
	}

	var moreMessages []*types.MessageInfo
	// 记录聊天轮次, 只有text类型需要记录
	if req.Type == model.MessageTypeText {
		currentMemeoryMsg := l.incrRounds(userId, work.Detail3)
		if currentMemeoryMsg != nil {
			moreMessages = append(moreMessages, currentMemeoryMsg)
		}
	}

	var serviceCallInfo model.ServiceCallInfo

	fmt.Println("warnMsg:", warnMsg)

	// 如果有警告信息，直接返回
	if warnMsg != "" {
		if req.Stream {
			serviceCallInfo, err = l.handleStreamingResponseByMsg(warnMsg, work, req.Type, conversation, req.Contents, moreMessages)
		} else {
			resp, serviceCallInfo, err = l.handleDefaultByMsg(warnMsg, work, req.Type, conversation, req.Contents)
		}

		if err != nil {
			fmt.Println("HandleChatLimit error:", err)
			return nil, err
		}

		return resp, nil
	}

	if req.Stream {
		serviceCallInfo, err = l.handleStreamingResponse(work, req.Type, conversation, req.Contents, moreMessages)
	} else {
		// 接口调用超时，则发送错误信息到企业微信群
		timeout := l.svcCtx.Config.WeChatBot.LLMTimeoutSeconds
		ch := make(chan bool)
		if timeout > 0 {
			go func() {
				select {
				case <-ch:
				case <-time.After(time.Duration(timeout) * time.Second):
					// 超时后发送错误信息到企业微信群
					content := map[string]interface{}{
						"error":      "call LLM non stream timeout " + strconv.Itoa(timeout) + "s",
						"messageIds": messageIds,
						"workId":     l.workId,
						"userId":     userId,
					}
					contentJson, err := json.Marshal(content)
					if err != nil {
						logx.Error("Failed to marshal content", logx.Field("error", err.Error()))
					}
					err = l.svcCtx.WeChatBot.SendError("alert", "alert", "call LLM non stream timeout", string(contentJson))
					if err != nil {
						logx.Error("Failed to send error to WeChatBot", logx.Field("error", err.Error()))
					}
				}
			}()
		}

		resp, serviceCallInfo, err = l.handleDefault(work, req.Type, conversation, req.Contents)
		ch <- true
	}

	// 发送错误信息到企业微信群
	if err != nil {
		content := map[string]interface{}{
			"error":      err.Error(),
			"messageIds": messageIds,
			"workId":     l.workId,
			"userId":     userId,
			"requestId":  serviceCallInfo.LLMCallInfo.RequestId,
		}
		contentJson, err := json.Marshal(content)
		if err != nil {
			logx.Error("Failed to marshal content", logx.Field("error", err.Error()))
		}
		l.svcCtx.WeChatBot.SendError("error", "error", "call LLM error", string(contentJson))

		return nil, err
	}

	fmt.Println("serviceCallInfo => \n", serviceCallInfo)

	serviceCallInfo.UserMsgId = messageIds[0]

	// 记录RAG和LLM的调用情况
	err = model.CreateMessageLog(l.svcCtx.DB, serviceCallInfo)
	if err != nil {
		logx.Error("记录RAG和LLM的调用情况失败:", err)
	}

	return resp, nil
}

var cachedUserWorkHasRound = make(map[string]bool)

// 收到用户发送的text类型消息时，如果round==0，先插入一条role为assistant的消息，内容为additional.greeting_content
func (l *SendMessageLogic) addGreetingMessage(userId string, work *model.Work, req *types.SendMessageReq) {
	if req.Type != model.MessageTypeText {
		return
	}

	// 查询缓存
	_, ok := cachedUserWorkHasRound[fmt.Sprintf("%s_%d", userId, work.Id)]
	if ok {
		return
	}

	if (work.Detail["greeting_content"] == nil || len(fmt.Sprintf("%v", work.Detail["greeting_content"])) == 0) && (work.Additional["greeting_content"] == nil || len(fmt.Sprintf("%v", work.Additional["greeting_content"])) == 0) {
		cachedUserWorkHasRound[fmt.Sprintf("%s_%d", userId, work.Id)] = true
		return
	}

	// 获取轮次信息
	personaRoundsInfo, err := model.GetUserWorkPersonaRound(l.svcCtx.DB, l.ctx, userId, l.workId, l.personaID)
	if err != nil {
		logx.Error("Failed to get user persona rounds", logx.Field("error", err.Error()))
		return
	}

	if personaRoundsInfo == nil || personaRoundsInfo.Rounds == 0 {
		// create greeting message
		_, err = model.CreateMessage(l.svcCtx.DB, l.ctx, l.workId, model.MessageRoleAssistant, fmt.Sprintf("%v", work.Additional["greeting_content"]), userId, req.Type, nil, l.personaID)
		if err != nil {
			logx.Error("创建欢迎消息失败:", err)
		}

		cachedUserWorkHasRound[fmt.Sprintf("%s_%d", userId, work.Id)] = true
		return
	}

	cachedUserWorkHasRound[fmt.Sprintf("%s_%d", userId, work.Id)] = true
}

func (l *SendMessageLogic) incrRounds(userId string, detail3 map[string]interface{}) (unlockMessage *types.MessageInfo) {
	// 增加人设使用次数
	if l.personaID >= 0 {
		err := model.IncrUserPersonaRounds(l.svcCtx.DB, l.ctx, userId, l.workId, l.personaID)
		if err != nil {
			logx.Error("增加人设使用次数失败:", err)
			return nil
		}
	}

	if detail3 != nil {
		type MemoryFragment struct {
			Name    string `json:"name"`    // 名称
			Content string `json:"content"` // 内容
			Round   int    `json:"round"`   // 轮次
		}
		type Extra struct {
			MemoryFragments []MemoryFragment `json:"memory_fragments"`
		}
		var extra Extra
		extraData, err := json.Marshal(detail3)
		if err != nil {
			logx.Error("Failed to marshal detail3 extra", logx.Field("error", err.Error()))
			return nil
		}
		err = json.Unmarshal(extraData, &extra)
		if err != nil {
			logx.Error("Failed to unmarshal detail3", logx.Field("error", err.Error()))
			return nil
		}

		// 获取当前轮次
		currentRound := 0
		lastUnlockRound := 0
		roundsInfo, err := model.GetConversationsRounds(l.svcCtx.DB, l.ctx, userId, l.workId)
		if err != nil {
			logx.Error("Failed to get conversations rounds", logx.Field("error", err.Error()))
			return nil
		}

		// ConversationsRounds 获取解锁轮次
		if roundsInfo != nil {
			lastUnlockRound = roundsInfo.UnlockRounds
		}

		// 获取当前所有人设最大轮次
		maxRounds, err := model.GetUserPersonaMaxRounds(l.svcCtx.DB, l.ctx, userId, l.workId)
		if err != nil {
			logx.Error("Failed to get user persona max rounds", logx.Field("error", err.Error()))
			return nil
		}

		personaRoundsInfo, err := model.GetUserWorkPersonaRound(l.svcCtx.DB, l.ctx, userId, l.workId, l.personaID)
		if err != nil {
			logx.Error("Failed to get user persona rounds", logx.Field("error", err.Error()))
			return nil
		}

		// 如果当前人设 是最大轮次
		if personaRoundsInfo != nil && personaRoundsInfo.Rounds == maxRounds {
			currentRound = personaRoundsInfo.Rounds

			currentUnlockRound := 0
			content := ""
			name := ""

			unlockNumber := 0

			for idx, memoryFragment := range extra.MemoryFragments {
				if currentRound >= memoryFragment.Round {
					currentUnlockRound = memoryFragment.Round
					content = memoryFragment.Content
					name = memoryFragment.Name
					unlockNumber = idx + 1
				}
			}

			if currentUnlockRound > lastUnlockRound {
				err = model.IncrConversationsRoundsAndUnlockRounds(l.svcCtx.DB, l.ctx, userId, l.workId, currentUnlockRound)
				if err != nil {
					logx.Error("记录聊天轮次失败:", err)
				}

				extra := map[string]interface{}{"round": currentRound, "name": name, "content": content, "number": unlockNumber}

				message, err := model.CreateMessage(l.svcCtx.DB, l.ctx, l.workId, model.MessageRoleSystem, "", userId, model.MessageTypeUnlockMemoryFragment, extra, l.personaID)
				if err != nil {
					logx.Error("记录聊天轮次失败:", err)
				}

				unlockMessage = &types.MessageInfo{
					Id:        message.Id,
					CreatedAt: message.CreatedAt.Unix(),
					Type:      model.MessageTypeUnlockMemoryFragment,
					Role:      model.MessageRoleSystem,
					Extra:     extra,
				}
			}
		}
	}

	return
}

func (l *SendMessageLogic) processSystemMessage(work *model.Work, conversation *model.Conversation, req *types.SendMessageReq, persona *model.Persona) (resp *types.SendMessageResp, err error) {
	userId := middleware.GetUserID(l.ctx)

	message, err := model.CreateMessage(l.svcCtx.DB, l.ctx, l.workId, model.MessageRoleSystem, "", userId, req.Type, req.Extra, l.personaID)
	if err != nil {
		logx.Error("创建用户消息失败:", err)
		return nil, err
	}

	// 记录消费的时长
	durationStr := fmt.Sprintf("%v", req.Extra["duration"])
	duration, err := strconv.Atoi(durationStr)
	if err == nil {
		_, err = l.consumeUserAssets(req.Type, duration, message.Id)
		if err != nil {
			logx.Error("Failed to consume user assets", logx.Field("error", err.Error()), logx.Field("duration", duration))
		}
	} else {
		logx.Error("Failed to convert duration to int", logx.Field("error", err.Error()), logx.Field("duration", req.Extra["duration"]))
	}

	err, conversationInfo := FormatterConversationInfoResp(work, message, conversation)
	if err != nil {
		return nil, err
	}

	// // 系统消息回调接口 暂时注释掉，联调的话放开
	// _, err = l.nodeGenerate(l.ctx, work, req.Extra, message.Id)
	// if err != nil {
	// 	return nil, err
	// }

	return &types.SendMessageResp{
		Conversation: conversationInfo,
	}, nil
}

func (l *SendMessageLogic) handleDefault(work *model.Work, messageType string, conversation *model.Conversation, contents []string) (resp *types.SendMessageResp, serviceCallInfo model.ServiceCallInfo, err error) {
	memorySystemRoleContent, _, aiRequestBody, ragSearchTime, timeCost, err := l.prepareAiRequestBody(work, false, contents, messageType)
	if err != nil {
		return nil, serviceCallInfo, err
	}

	llmStartTime := time.Now()
	aiResponse, err := l.sendRequestAndParseResponse(aiRequestBody)
	if err != nil {
		return nil, serviceCallInfo, err
	}
	llmTime := time.Since(llmStartTime).Milliseconds()

	respContent := ""
	if len(aiResponse.Choices) > 0 {
		respContent = aiResponse.Choices[0].Message.Content
	}

	if respContent == "" {
		return nil, serviceCallInfo, config.NewCodeError(http.StatusBadGateway, "proxy_error")
	}

	var message *model.WorksMessage
	message, err = l.saveAiResponse(work, respContent, messageType)
	if err != nil {
		return nil, serviceCallInfo, err
	}

	// 构建助手消息响应
	assistantMessageResp := types.MessageInfo{
		Id:        message.Id, // TODO call message id？
		Content:   respContent,
		CreatedAt: time.Now().Unix(),
		Role:      model.MessageRoleAssistant,
	}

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
	}

	// 构建最后一条消息信息
	lastMessageInfo := types.MessageInfo{
		Id:        message.Id,
		Content:   message.Content,
		CreatedAt: message.CreatedAt.Unix(),
		Role:      model.MessageRoleAssistant,
	}

	// 构建会话信息
	var conversationInfo types.ConversationInfo
	if conversation != nil {
		conversationInfo = types.ConversationInfo{
			Id:          conversation.Id,
			Type:        conversation.Type,
			Work:        workBasicInfo,
			LastMessage: lastMessageInfo,
		}
	}

	err = model.UpdateConversationLastMessage(l.svcCtx.DB, l.ctx, conversation.Id, message.Id)
	if err != nil {
		l.Error("Failed to update conversation last message", logx.Field("error", err.Error()))
	}

	resp = &types.SendMessageResp{
		AssistantMessage: assistantMessageResp,
		Conversation:     conversationInfo,
	}

	reqBodyJson, err := json.Marshal(aiRequestBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return nil, model.ServiceCallInfo{}, err
	}

	serviceCallInfo = model.ServiceCallInfo{
		AssistantMsgId: message.Id,
		LLMRequest:     string(reqBodyJson),
		RagSearchTime:  ragSearchTime,
		RagCost:        timeCost,
		LLMCallInfo: model.LLMCallInfo{
			LlmTime:      llmTime,
			InputTokens:  aiResponse.Usage.PromptTokens,
			OutputTokens: aiResponse.Usage.CompletionTokens,
			RequestId:    aiResponse.Id,
			RequestModel: aiResponse.Model,
		},
	}

	// 存储长记忆prompt
	serviceCallInfo.RagPrompt = memorySystemRoleContent

	return resp, serviceCallInfo, nil
}

func (l *SendMessageLogic) handleDefaultByMsg(warnMsg string, work *model.Work, messageType string, conversation *model.Conversation, contents []string) (resp *types.SendMessageResp, serviceCallInfo model.ServiceCallInfo, err error) {
	var message *model.WorksMessage
	message, err = l.saveAiResponse(work, warnMsg, messageType)
	if err != nil {
		return nil, serviceCallInfo, err
	}

	// 构建助手消息响应
	assistantMessageResp := types.MessageInfo{
		Id:        message.Id, // TODO call message id？
		Content:   warnMsg,
		CreatedAt: time.Now().Unix(),
		Role:      model.MessageRoleAssistant,
	}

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
	}

	// 构建最后一条消息信息
	lastMessageInfo := types.MessageInfo{
		Id:        message.Id,
		Content:   message.Content,
		CreatedAt: message.CreatedAt.Unix(),
		Role:      model.MessageRoleAssistant,
	}

	// 构建会话信息
	var conversationInfo types.ConversationInfo
	if conversation != nil {
		conversationInfo = types.ConversationInfo{
			Id:          conversation.Id,
			Type:        conversation.Type,
			Work:        workBasicInfo,
			LastMessage: lastMessageInfo,
		}
	}

	err = model.UpdateConversationLastMessage(l.svcCtx.DB, l.ctx, conversation.Id, message.Id)
	if err != nil {
		l.Error("Failed to update conversation last message", logx.Field("error", err.Error()))
	}

	resp = &types.SendMessageResp{
		AssistantMessage: assistantMessageResp,
		Conversation:     conversationInfo,
	}

	serviceCallInfo = model.ServiceCallInfo{
		AssistantMsgId: message.Id,
		LLMRequest:     "{}",
		RagSearchTime:  0,
		RagCost:        0,
		LLMCallInfo:    model.LLMCallInfo{},
	}

	return resp, serviceCallInfo, nil
}

func (l *SendMessageLogic) handleStreamingResponse(work *model.Work, messageType string, conversation *model.Conversation, contents []string, moreMesages []*types.MessageInfo) (model.ServiceCallInfo, error) {
	// 1. 准备ai模型请求的内容
	memorySystemRoleContent, systemRoleContent, reqBody, ragSearchTime, timeCost, err := l.prepareAiRequestBody(work, true, contents, messageType)
	if err != nil {
		logx.Error("Failed to prepare ai request body", logx.Field("error", err.Error()))
		return model.ServiceCallInfo{}, fmt.Errorf("failed to prepare ai request body: %w", err)
	}

	fmt.Println("reqBody => \n", reqBody)

	var eventResp *EventCardInfo

	// 异步请求大模型的event_card_generate接口
	wgEventCardGenerate := sync.WaitGroup{}
	wgEventCardGenerate.Add(1)
	go func() {
		defer wgEventCardGenerate.Done()

		if !l.needTriggerCardEvent(moreMesages, messageType) {
			return
		}

		reqData := l.prepareEventCardRequest(memorySystemRoleContent, systemRoleContent)

		resp, err := l.GenerateEventCard(l.svcCtx.Config.EventCard.ModelUrl, l.svcCtx.Config.EventCard.APIKey, reqData)
		if err != nil {
			logx.Error("Failed to GenerateEventCard", logx.Field("error", err.Error()))

			err := l.svcCtx.WeChatBot.SendError("zhizhi", "alert", "request event card failed", err.Error())
			if err != nil {
				logx.Error("Failed to send error message", logx.Field("error", err.Error()))
			}
		} else {
			eventResp = resp
		}
	}()

	// 2. 发送ai模型请求，并直接写入流式响应到writer中
	fullContent, llmCallInfo, err := l.sendStreamRequestAndSendResponse(reqBody)
	if err != nil {
		l.Error("Failed to send stream request", logx.Field("error", err.Error()))
		if codeErr, ok := err.(*config.CodeError); ok {
			return model.ServiceCallInfo{}, codeErr
		}
		return model.ServiceCallInfo{}, fmt.Errorf("failed to send stream request: %w", err)
	}

	if fullContent == "" {
		return model.ServiceCallInfo{}, config.NewCodeError(http.StatusBadGateway, "proxy_error")
	}

	// 3. 保存模型产生的完整内容
	var message *model.WorksMessage
	message, err = l.saveAiResponse(work, fullContent, messageType)
	if err != nil {
		return model.ServiceCallInfo{}, err
	}

	// 4. 等待事件卡生成完成
	wgEventCardGenerate.Wait()

	// 5.等AI消息返回后再写入事件卡消息
	if eventResp != nil {
		message, err := model.CreateMessage(l.svcCtx.DB, context.Background(), l.workId, model.MessageRoleSystem, "", l.userID,
			model.MessageTypeMultiAgentEvent, map[string]interface{}{
				"event_card_title":   eventResp.EventCardTitle,
				"event_card_type":    eventResp.EventCardType,
				"event_card_content": eventResp.EventCardContent,
				"character_reply":    eventResp.EventCardReply,
			}, l.personaID)
		if err != nil {
			logx.Error("Failed to create multi agent event message", logx.Field("error", err.Error()))
		}

		moreMesages = append(moreMesages, &types.MessageInfo{
			Id:        message.Id,
			Role:      model.MessageRoleSystem,
			Type:      model.MessageTypeMultiAgentEvent,
			Content:   message.Content,
			Extra:     message.Extra,
			CreatedAt: message.CreatedAt.Unix(),
		})
	}

	// 5. 返回最后一个ai模型响应
	err = l.sendLastAiResponse(message, conversation, work, moreMesages)
	if err != nil {
		return model.ServiceCallInfo{}, err
	}

	fmt.Println("timeCost time cost => \n", timeCost)

	// fmt.Println("conversation => \n", conversation)
	// fmt.Println("message => \n", message)

	if conversation != nil {
		// 更新会话最后一条消息
		err = model.UpdateConversationLastMessage(l.svcCtx.DB, l.ctx, conversation.Id, message.Id)
		if err != nil {
			l.Error("Failed to update conversation last message", logx.Field("error", err.Error()))
		}
	}

	reqBodyJson, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return model.ServiceCallInfo{}, err
	}

	serviceCallInfo := model.ServiceCallInfo{
		AssistantMsgId: message.Id,
		LLMRequest:     string(reqBodyJson),
		RagSearchTime:  ragSearchTime,
		LLMCallInfo:    llmCallInfo,
		RagCost:        timeCost,
	}

	// 存储长记忆prompt
	serviceCallInfo.RagPrompt = memorySystemRoleContent

	return serviceCallInfo, nil
}

func (l *SendMessageLogic) handleStreamingResponseByMsg(warnMsg string, work *model.Work, messageType string, conversation *model.Conversation, contents []string, moreMesages []*types.MessageInfo) (model.ServiceCallInfo, error) {
	var err error

	// 3. 保存模型产生的完整内容
	var message *model.WorksMessage
	message, err = l.saveAiResponse(work, warnMsg, messageType)
	if err != nil {
		return model.ServiceCallInfo{}, err
	}

	flusher, ok := l.w.(http.Flusher)
	if !ok {
		l.Error("Streaming not supported")
		return model.ServiceCallInfo{}, fmt.Errorf("Streaming not supported")
	}

	jsonResp := fmt.Sprintf("{\"content\":\"%s\"}", warnMsg)
	fmt.Fprintf(l.w, "{\"data\": %s}\n\n", jsonResp)

	// Prepare HTTP response for streaming
	l.w.Header().Set("Content-Type", "text/event-stream")
	l.w.Header().Set("Cache-Control", "no-cache")
	l.w.Header().Set("Connection", "keep-alive")
	l.w.WriteHeader(http.StatusOK)
	flusher.Flush()

	// 5. 返回最后一个ai模型响应
	err = l.sendLastAiResponse(message, conversation, work, moreMesages)
	if err != nil {
		return model.ServiceCallInfo{}, err
	}

	if conversation != nil {
		// 更新会话最后一条消息
		err = model.UpdateConversationLastMessage(l.svcCtx.DB, l.ctx, conversation.Id, message.Id)
		if err != nil {
			l.Error("Failed to update conversation last message", logx.Field("error", err.Error()))
		}
	}

	serviceCallInfo := model.ServiceCallInfo{
		AssistantMsgId: message.Id,
		LLMRequest:     "{}",
		RagSearchTime:  0,
		LLMCallInfo:    model.LLMCallInfo{},
		RagCost:        0,
	}

	return serviceCallInfo, nil
}

func (l *SendMessageLogic) prepareAiRequestBody(work *model.Work, stream bool, contents []string, messageType string) (string, string, map[string]interface{}, int64, int64, error) {
	modelInfo := config.GetDefaultLLMApiConfig()
	if modelInfo == nil {
		return "", "", nil, 0, 0, config.ErrorParameterInvalid
	}
	llmApi, ok := l.svcCtx.Config.LLMApi[modelInfo.Region]
	if !ok {
		return "", "", nil, 0, 0, config.ErrorParameterInvalid
	}

	userID := middleware.GetUserID(l.ctx)

	workName := work.Name

	/* 稳定后去掉
		type Task struct {
			Stages []map[string]interface{} `json:"stages"`
		}

		prompt := ""

		// 是否是全部替换prompt
		isAllReplacePrompt := false

		// 先从work的prompt中获取
		if messageType == model.MessageTypeText && work.TextPrompt.Valid {
			prompt = work.TextPrompt.String
			isAllReplacePrompt = true
		} else if messageType == model.MessageTypeCall && work.CallPrompt.Valid {
			prompt = work.CallPrompt.String
			isAllReplacePrompt = true
		}

		fmt.Println("work_prompt => \n", prompt)

		// 未获取到再从extra中获取
		if prompt == "" && work.Extra.Valid && work.Extra.String != "" {
			workExtra := work.Extra.String

			type WorkExtra struct {
				TaskOutput Task `json:"task_output"`
			}

			var workExtraStruct WorkExtra
			err := json.Unmarshal([]byte(workExtra), &workExtraStruct)
			if err != nil {
				logx.Error("Failed to unmarshal work extra", logx.Field("error", err.Error()))
				return "", nil, 0, 0, fmt.Errorf("failed to unmarshal work extra: %w", err)
			}

			if len(workExtraStruct.TaskOutput.Stages) == 0 {
				return "", nil, 0, 0, config.NewCodeError(http.StatusBadRequest, "work_extra_invalid")
			}

			if workExtraStruct.TaskOutput.Stages[0]["prompt"] != nil {
				// 获得角色所属prompt
				if promptData, ok := workExtraStruct.TaskOutput.Stages[0]["prompt"].(string); ok {
					prompt = promptData
				}
			}
			fmt.Println("work_extra_prompt => \n", prompt)
		}

		preSystemRoleContent := fmt.Sprintf("你是「%s」，记住你的核心设定：%s \n\n", workName, prompt)

		workID := strconv.FormatInt(work.Id, 10)

		memorySystemRoleContent, ragSearchTime, time_cost, err := l.CreateSystemRoleContent(userID, workID, contents)
		if err != nil {
			logx.Error("Failed to create system role content", logx.Field("error", err.Error()))
		}

	systemRoleStandardStr := l.svcCtx.Config.LLMApi[memoryModelType].GetSystemRoleStandard()

	systemRoleContent := ""

	// 如果是全量替换prompt
	if isAllReplacePrompt {
		// 设置 {{ user_info }}
		if memorySystemRoleContent != "" {
			memorySystemRoleContent = "\n# 用户信息\n\n" + memorySystemRoleContent
		}
		systemRoleContent = strings.Replace(preSystemRoleContent, "{{user_info}}", memorySystemRoleContent, -1)

		// 设置 {{AI_NAME}} 角色名称
		systemRoleContent = strings.Replace(systemRoleContent, "{{AI_NAME}}", workName, -1)

		// 设置 {{request.user_agents}} 用户人设
		if l.persona != nil {
			systemRoleContent = strings.Replace(systemRoleContent, "{{request.user_agents}}", l.persona.Desc, -1)
		} else {
			systemRoleContent = strings.Replace(systemRoleContent, "用户人设：{{request.user_agents}}", "", -1)
			systemRoleContent = strings.Replace(systemRoleContent, "你需要基于用户的人设进行对话，但需要称呼用户为{{username}}。", "", -1)
		}

		// 设置 {{username}} 用户名
		userInfo, err := model.GetUserByID(l.ctx, l.svcCtx.AppBaseDB, l.svcCtx.Config.AppID, userID)
		if err != nil {
			logx.Error("获取用户信息失败:", err)
		}
		if userInfo != nil {
			systemRoleContent = strings.Replace(systemRoleContent, "{{username}}", userInfo.Name, -1)
		}

		fmt.Println("isAllReplacePrompt => \n", systemRoleContent)
	} else {
		if memorySystemRoleContent != "" {
			systemRoleContent = preSystemRoleContent + "\n\n" + memorySystemRoleContent + "\n\n" + systemRoleStandardStr
		} else {
			systemRoleContent = preSystemRoleContent + "\n\n" + systemRoleStandardStr
		}
	}
	*/

	systemRoleContent := ""

	if messageType != model.MessageTypeText {
		systemRoleContent = l.svcCtx.Config.LLMApi[memoryModelType].GetSystemRoleStandardCall()
	} else {
		systemRoleContent = l.svcCtx.Config.LLMApi[memoryModelType].GetSystemRoleStandard()
	}

	// 设置 {{ user_info }}
	workID := strconv.FormatInt(work.Id, 10)
	memorySystemRoleContent, ragSearchTime, time_cost, err := l.CreateSystemRoleContent(userID, workID, contents)
	if err != nil {
		logx.Error("Failed to create system role content", logx.Field("error", err.Error()))
	}
	if memorySystemRoleContent != "" {
		memorySystemRoleContent = "\n# 用户信息\n\n" + memorySystemRoleContent
		systemRoleContent = strings.Replace(systemRoleContent, "{{user_info}}", memorySystemRoleContent, -1)
	} else {
		systemRoleContent = strings.Replace(systemRoleContent, "## 用户和角色经历", "", -1)
		systemRoleContent = strings.Replace(systemRoleContent, "{{user_info}}", "", -1)
	}
	

	// 设置 {{AI_NAME}} 角色名称
	systemRoleContent = strings.Replace(systemRoleContent, "{{AI_NAME}}", workName, -1)

	// 设置 {{request.user_agents}} 用户人设
	if l.persona != nil {
		systemRoleContent = strings.Replace(systemRoleContent, "{{request.user_agents}}", l.persona.Desc, -1)
	} else {
		systemRoleContent = strings.Replace(systemRoleContent, "用户初始人设：{{request.user_agents}}", "", -1)
	}

	if l.persona != nil && l.persona.Name != "" {
		systemRoleContent = strings.Replace(systemRoleContent, "{{username}}", l.persona.Name, -1)
	} else {
		// 设置 {{username}} 用户名
		// userInfo := l.getUserInfo()
		// if userInfo != nil {
		// 	systemRoleContent = strings.Replace(systemRoleContent, "{{username}}", userInfo.Name, -1)
		// } else {
		// 	systemRoleContent = strings.Replace(systemRoleContent, "用户姓名：{{username}}", "", -1)
		// }
		systemRoleContent = strings.Replace(systemRoleContent, "{{username}}", "神秘人", -1)
	}

	fmt.Println(999)

	if l.persona != nil {
		personaRound, err := model.GetUserWorkPersonaRound(l.svcCtx.DB, l.ctx, userID, l.workId, l.persona.Id)
		if err != nil {
			logx.Error("Failed to get agent persona rounds", logx.Field("error", err.Error()))
		}
		if personaRound != nil {
			l.personaRound = personaRound
		}
	}

	var currentReputation map[string]interface{}

	// 通用设置
	if l.persona != nil && l.persona.Extra != nil && l.persona.Extra["is_general"] != nil && !l.persona.Extra["is_general"].(bool) && l.persona.Extra["reputation"] != nil {
		currentReputationTemp, ok := l.persona.Extra["reputation"].(map[string]interface{})
		if ok {
			currentReputation = currentReputationTemp
		}
	} else {
		if work.Extra != nil && work.Extra["reputation"] != nil {
			tempReputations := work.Extra["reputation"].([]interface{})
			if len(tempReputations) > 0 {
				currentReputation = tempReputations[0].(map[string]interface{})
			}
		}
	}

	if len(currentReputation) > 0 {
		personalPropmt := l.svcCtx.Config.ModelConf.GetPersonaPrompt()
		// 设置 {{request.reputation}} 当前情感状态
		if l.persona != nil && l.personaRound != nil && l.personaRound.ReputationLevel > 0 {
			levelPrompt := ""

			levelIndex := 0
			realLevel := l.personaRound.ReputationLevel
			if realLevel == 4 || realLevel == 5 {
				levelIndex = 3
			} else {
				levelIndex = realLevel - 1
			}

			var levelList []interface{}

			if currentReputation["default_setting"] != nil && currentReputation["default_setting"].(bool) {
				levelList = personalPropmt["likability_level"].([]interface{})
			} else {
				levelList = currentReputation["likability_setting"].([]interface{})
			}

			if levelList != nil && len(levelList) > 0 {
				levelPrompt = levelList[levelIndex].(string)
			}

			systemRoleContent = strings.Replace(systemRoleContent, "{{request.reputation}}", levelPrompt, -1)
		} else {
			systemRoleContent = strings.Replace(systemRoleContent, "当前情感状态：", "", -1)
			systemRoleContent = strings.Replace(systemRoleContent, "{{request.reputation}}", "", -1)
		}

		// 设置  {{relationship_status}} 当前关系
		{
			relationPrompt := ""
			if l.persona != nil && l.personaRound != nil && l.personaRound.ReputationLevel > 0 {
				// 没有羁绊关系设定 使用通用初始羁绊设定
				if l.personaRound.CurrentBondRelation == "" {
					strangePrompt := ""
					if currentReputation["unattached"] != nil && currentReputation["unattached"].(string) != "" {
						initList := personalPropmt["init_likability"].([]interface{})
						for _, init := range initList {
							initMap := init.(map[string]interface{})
							// 获取陌生关系的prompt
							if initMap["label"].(string) == "陌生" {
								strangePrompt = initMap["value"].(string)
							}
							if currentReputation["unattached"].(string) == initMap["label"].(string) {
								relationPrompt = initMap["value"].(string)
								break
							}
						}
					}

					// 只要没有找到对应关系，使用陌生关系的prompt
					if relationPrompt == "" {
						relationPrompt = strangePrompt
					}
				} else {
					// 有羁绊关系 从羁绊关系中获取
					currentBondRelationStr := l.personaRound.CurrentBondRelation
					// 使用羁绊关系设定
					bondRelationList := currentReputation["bond_relation"].([]interface{})

					var bondList []interface{}

					if len(bondRelationList) > 0 {
						for _, bond := range bondRelationList {
							// 每个羁绊关系
							bondRelationMap, ok := bond.(map[string]interface{})
							// 羁绊关系对应上时
							if ok && bondRelationMap["relation"].(string) == currentBondRelationStr {
								notMaxPrompt := ""
								maxPrompt := ""

								// 遍历羁绊关系提示词
								bondList = personalPropmt["bond_relation"].([]interface{})

								for _, bond1 := range bondList {
									bondMap := bond1.(map[string]interface{})
									// 找到当前羁绊关系提示词
									if bondMap["label"].(string) == currentBondRelationStr {
										// 标准
										notMaxPrompt = bondMap["value"].(string)
										// 双满
										maxPrompt = bondMap["max_level"].(string)
									}
								}

								// 先使用标准提示词
								relationPrompt = notMaxPrompt

								// 使用默认
								if bondRelationMap["default_setting"] != nil && bondRelationMap["default_setting"].(bool) {
									if l.personaRound.ReputationLevel == 5 {
										relationPrompt = maxPrompt
									}
								} else {
									// 使用自定义
									if l.personaRound.ReputationLevel == 5 {
										if bondRelationMap["max_level"] != nil {
											relationPrompt = bondRelationMap["max_level"].(string)
										}
									}
								}
							}
						}
					}
				}
			} else {
				strangePrompt := ""
				if currentReputation["unattached"] != nil && currentReputation["unattached"].(string) != "" {
					initList := personalPropmt["init_likability"].([]interface{})
					for _, init := range initList {
						initMap := init.(map[string]interface{})
						// 获取陌生关系的prompt
						if initMap["label"].(string) == "陌生" {
							strangePrompt = initMap["value"].(string)
						}
						if currentReputation["unattached"].(string) == initMap["label"].(string) {
							relationPrompt = initMap["value"].(string)
							break
						}
					}
				}

				// 只要没有找到对应关系，使用陌生关系的prompt
				if relationPrompt == "" {
					relationPrompt = strangePrompt
				}
			}

			if relationPrompt != "" {
				systemRoleContent = strings.Replace(systemRoleContent, "{{relationship_status}}", relationPrompt, -1)
			} else {
				systemRoleContent = strings.Replace(systemRoleContent, "当前关系：", "", -1)
				systemRoleContent = strings.Replace(systemRoleContent, "角色是用户的{{relationship_status}}", "", -1)
			}
		}
	}

	// 设置  {{self_refer}} 自称 称呼用户为{{nick_name}}
	{
		selfRefer := ""
		nickName := ""

		// 使用人设
		if l.personaID > 0 && l.persona != nil && l.personaRound != nil && l.personaRound.ReputationLevel > 0 {
			if l.persona.Extra != nil && l.persona.Extra["reputation"] != nil {
				tempReputation, ok := l.persona.Extra["reputation"].(map[string]interface{})
				if ok {
					if tempReputation["self_proclaimed"] != nil && tempReputation["self_proclaimed"].(string) != "" {
						selfRefer = tempReputation["self_proclaimed"].(string)
					}
					if tempReputation["other_proclaimed"] != nil && tempReputation["other_proclaimed"].(string) != "" {
						nickName = tempReputation["other_proclaimed"].(string)
					}
				}
			}
		} else if l.personaID == 0 {
			// 无人设使用通用
			if work.Extra != nil && work.Extra["reputation"] != nil {
				tempReputations := work.Extra["reputation"].([]interface{})
				if len(tempReputations) > 0 {
					tempReputation := tempReputations[0].(map[string]interface{})
					if tempReputation["self_proclaimed"] != nil && tempReputation["self_proclaimed"].(string) != "" {
						selfRefer = tempReputation["self_proclaimed"].(string)
					}
					if tempReputation["other_proclaimed"] != nil && tempReputation["other_proclaimed"].(string) != "" {
						nickName = tempReputation["other_proclaimed"].(string)
					}
				}
			}
		}

		if selfRefer != "" {
			systemRoleContent = strings.Replace(systemRoleContent, "{{self_refer}}", selfRefer, -1)
		} else {
			systemRoleContent = strings.Replace(systemRoleContent, "自称：{{self_refer}}", "", -1)
		}
		if nickName != "" {
			systemRoleContent = strings.Replace(systemRoleContent, "{{nick_name}}", nickName, -1)
		} else {
			systemRoleContent = strings.Replace(systemRoleContent, "称呼用户为{{nick_name}}", "", -1)
		}
	}

	// {{user_prompt}}
	var userPrompt string = "无"
	if work.TextPrompt.Valid {
		userPrompt = work.TextPrompt.String
	} else if work.CallPrompt.Valid {
		userPrompt = work.CallPrompt.String
	}

	// user_prompt 从extra字段取自由提示词
	if work.Extra != nil {
		extraData, err := json.Marshal(work.Extra)
		if err != nil {
			logx.Error("Failed to marshal extra json", logx.Field("error", err.Error()))
		}

		extraJson := map[string]interface{}{}
		err = json.Unmarshal(extraData, &extraJson)
		if err != nil {
			logx.Error("Failed to unmarshal extra json", logx.Field("error", err.Error()))
		} else {
			// if extraJson["prompt_type"] == "prompt" {
			// 	promptModeMap := extraJson["prompt_mode"].(map[string]interface{})
			// 	userPrompt = promptModeMap["prompt"].(string)
			// }
			if extraJson["prompt_mode"] != nil {
				promptModeMap := extraJson["prompt_mode"].(map[string]interface{})
				userPrompt = promptModeMap["prompt"].(string)
			}

			// 拼接 对话示例
			if l.roundCount < 10 && extraJson["advanced_settings"] != nil {
				advancedSettingsMap := extraJson["advanced_settings"].(map[string]interface{})
				if advancedSettingsMap["dialog_example"] != nil {
					dialogExample := advancedSettingsMap["dialog_example"].(string)

					if l.persona != nil && l.persona.Name != "" {
						dialogExample = strings.Replace(dialogExample, "q:", l.persona.Name+":", -1)
					} else {
						// 兜底没有可用名称时 使用默认名称
						dialogExample = strings.Replace(dialogExample, "q:", "问:", -1)
					}

					if work.Name != "" {
						dialogExample = strings.Replace(dialogExample, "a:", work.Name+":", -1)
					} else {
						// 兜底没有可用名称时 使用默认名称
						dialogExample = strings.Replace(dialogExample, "a:", "答:", -1)
					}

					userPrompt += "\n对话示例：\n" + dialogExample
				}
			}

			importantRules := ""

			if extraJson["write_mode"] != nil {
				writeModeMap := extraJson["write_mode"].(map[string]interface{})
				if writeModeMap["goal"] != nil {
					importantRules = writeModeMap["goal"].(string)
				}
			}

			if importantRules != "" {
				systemRoleContent = strings.Replace(systemRoleContent, "{{important_rules}}", "- "+importantRules, -1)
			} else {
				systemRoleContent = strings.Replace(systemRoleContent, "## 重要规则", "", -1)
				systemRoleContent = strings.Replace(systemRoleContent, "{{important_rules}}", "", -1)
			}
		}
	}

	systemRoleContent = strings.Replace(systemRoleContent, "{{user_prompt}}", userPrompt, -1)

	fmt.Println("systemRoleContent => \n", systemRoleContent)

	modelName := modelInfo.Model

	// Create the request body
	reqBody := map[string]interface{}{
		"stream":   stream,
		"model":    modelName,
		"thinking": map[string]interface{}{"type": "disabled"},
	}

	// 构建messages列表
	messages := []map[string]interface{}{
		{
			"role":    "system",
			"content": systemRoleContent,
		},
	}

	reqBody["messages"] = append(messages, l.getLastMessages(llmApi.LastMessageCount)...)

	return memorySystemRoleContent, systemRoleContent, reqBody, ragSearchTime, time_cost, nil
}

func (l *SendMessageLogic) saveAiResponse(work *model.Work, fullContent string, messageType string) (*model.WorksMessage, error) {
	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, errors.New("user id is empty")
	}
	message, err := model.CreateMessage(l.svcCtx.DB, l.ctx, work.Id, model.MessageRoleAssistant, fullContent, userID, messageType, nil, l.personaID)
	if err != nil {
		l.Error("Failed to save ai response", logx.Field("error", err.Error()))
		return nil, err
	}
	return message, nil
}

// 返回最后一个ai模型响应
func (l *SendMessageLogic) sendLastAiResponse(message *model.WorksMessage, conversation *model.Conversation, work *model.Work, moreMessages []*types.MessageInfo) error {
	// 构建助手消息响应
	assistantMessageResp := types.MessageInfo{
		Id:        message.Id,
		Content:   message.Content,
		CreatedAt: time.Now().Unix(),
		Role:      model.MessageRoleAssistant,
		Type:      message.Type,
	}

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
	}

	// 构建最后一条消息信息
	lastMessageInfo := types.MessageInfo{
		Id:        message.Id,
		Content:   message.Content,
		CreatedAt: message.CreatedAt.Unix(),
		Role:      model.MessageRoleAssistant,
		Type:      message.Type,
	}

	// 构建会话信息
	var conversationInfo types.ConversationInfo
	if conversation != nil {
		conversationInfo = types.ConversationInfo{
			Id:          conversation.Id,
			Type:        conversation.Type,
			Work:        workBasicInfo,
			LastMessage: lastMessageInfo,
		}
	}

	respData := &types.SendMessageResp{
		AssistantMessage: assistantMessageResp,
		Conversation:     conversationInfo,
	}

	// 添加消息
	for _, message := range moreMessages {
		respData.MoreMessages = append(respData.MoreMessages, *message)
	}

	jsonResp, err := json.Marshal(respData)
	if err != nil {
		l.Error("Failed to marshal response", logx.Field("error", err.Error()))
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	flusher, ok := l.w.(http.Flusher)
	if !ok {
		return fmt.Errorf("response writer does not support flushing")
	}

	fmt.Fprintf(l.w, "{\"data\": %s}\n\n", jsonResp)
	flusher.Flush()
	return nil
}

func (l *SendMessageLogic) consumeUserAssets(t string, amount int, messageId int64) (remainingAmount int, err error) {
	userId := middleware.GetUserID(l.ctx)

	if amount <= 0 {
		return 0, config.NewCodeError(http.StatusBadRequest, "consume_amount_must_be_greater_than_0")
	}

	// 获取消费前的资产信息
	asset, err := model.GetUserAssetByType(l.svcCtx.DB, l.ctx, userId, t)
	if err != nil {
		l.Logger.Errorf("Failed to get user asset: %v", err)
		return 0, err
	}
	if asset == nil {
		return 0, config.NewCodeError(http.StatusNotFound, "asset_not_found")
	}

	// 检查余额是否足够
	availableAmount := asset.TotalAmount - asset.UsedAmount

	consumeAmount := amount
	if availableAmount < consumeAmount {
		consumeAmount = availableAmount
	}

	// 生成关联ID（可以用于追踪消费记录）
	// relatedId := fmt.Sprintf("consume_%d_%s", asset.Id, userId)
	relatedId := fmt.Sprintf("%d", messageId)

	// 执行消费操作
	err = model.ConsumeUserAsset(l.svcCtx.DB, l.ctx, userId, t, consumeAmount, relatedId, nil)
	if err != nil {
		l.Logger.Errorf("Failed to consume user asset: %v", err)
		return 0, err
	}

	// 计算消费后的剩余数量
	remainingAmount = availableAmount - consumeAmount
	return remainingAmount, nil
}

func (l *SendMessageLogic) getUserInfo() *model.User {
	if l.userInfo != nil {
		return l.userInfo
	}

	userInfo, err := model.GetUserByID(l.ctx, l.svcCtx.AppBaseDB, l.svcCtx.Config.AppID, l.userID)
	if err != nil {
		logx.Error("获取用户信息失败:", err)
	}
	l.userInfo = userInfo
	return l.userInfo
}

func (l *SendMessageLogic) getLastMessages(lastMessageCount int) []map[string]interface{} {
	if l.lastMessages != nil {
		return l.lastMessages
	}
	var messages []map[string]interface{}
	// 获取历史消息
	historyMessages, err := model.GetLastMessages(l.svcCtx.DB, l.ctx, l.userID, l.workId, lastMessageCount, l.personaID)
	if err != nil {
		l.Error("Failed to get history messages", logx.Field("error", err.Error()))
	} else {
		tempMsgs := []map[string]interface{}{}
		for _, msg := range historyMessages {
			fmt.Println("msg => \n", msg.Content)
			tempMsgs = append(tempMsgs, map[string]interface{}{
				"role":    msg.Role,
				"content": msg.Content,
			})
		}

		if len(tempMsgs) > 0 {
			slices.Reverse(tempMsgs)                 // 这里反转临时切片
			messages = append(messages, tempMsgs...) // 将反转后的消息追加到 messages
		}
	}
	l.lastMessages = messages
	return messages
}

// 触发限制
func (l *SendMessageLogic) needTriggerCardEvent(moreMessages []*types.MessageInfo, messageType string) bool {
	// 当前聊天类型不为文本时或者○出现记忆碎片解锁时本轮不触发
	if messageType != model.MessageTypeText || len(moreMessages) > 0 {
		return false
	}

	// ●触发间隔：10轮。只要用户接受了一个【事件】，则10轮内不会触发第二次
	lastEvent, err := model.GetLastEvent(l.svcCtx.DB, l.ctx, l.userID, l.workId, l.personaID)
	if err != nil {
		l.Error("Failed to get distance last event rounds", logx.Field("error", err.Error()))
		return false
	}
	if lastEvent != nil {
		count, err := model.GetMessageCountAfter(l.svcCtx.DB, l.userID, l.workId, l.personaID, lastEvent.Id)
		if err != nil {
			l.Error("Failed to GetMessageCountAfter", logx.Field("error", err.Error()))
		} else {
			if count < l.svcCtx.Config.EventCard.IntervalRounds {
				return false
			}
		}
	}

	// ## 触发时机

	// ●额外触发：
	// ○前5轮至少触发一次(rounds =5 且没有触发过)
	personaRoundsInfo, err := model.GetUserWorkPersonaRound(l.svcCtx.DB, context.Background(), l.userID, l.workId, l.personaID)
	if err != nil {
		logx.Error("Failed to get user persona rounds", logx.Field("error", err.Error()))
		return false
	}

	if personaRoundsInfo != nil {
		lastEvents, err := model.GetLastEvents(l.svcCtx.DB, l.userID, l.workId, l.personaID, 1)
		if err != nil {
			l.Error("Failed to get last events", logx.Field("error", err.Error()))
			return false
		}
		if personaRoundsInfo.Rounds == l.svcCtx.Config.EventCard.MinRoundsToTrigger && len(lastEvents) == 0 {
			return true
		}
	}

	// TODO ○好感度升级后第一次用户输入，必定触发

	// ○用户输入字数连续3轮<5触发
	lastUserMessages, err := model.GetLastUserMessages(l.svcCtx.DB, l.ctx, l.userID, l.workId, l.personaID, l.svcCtx.Config.EventCard.MinWordsRounds)
	if err != nil {
		l.Error("Failed to get last user messages", logx.Field("error", err.Error()))
		return false
	}
	if len(*lastUserMessages) > 0 {
		trigger := true
		for _, message := range *lastUserMessages {
			if len(message.Content) >= l.svcCtx.Config.EventCard.MinWordsCount {
				trigger = false
				break
			}
		}
		if trigger {
			return true
		}
	}

	// ○出现追问后，用户回复3轮内必定触发一次
	followupMessages, err := model.GetLastFollowupMessages(l.svcCtx.DB, context.Background(), l.userID, l.workId, l.personaID, 1)
	if err != nil {
		l.Error("Failed to get last followup messages", logx.Field("error", err.Error()))
		return false
	}
	if len(followupMessages) > 0 {
		count, err := model.GetMessageCountAfter(l.svcCtx.DB, l.userID, l.workId, l.personaID, followupMessages[0].Id)
		if err != nil {
			l.Error("Failed to get last followup messages", logx.Field("error", err.Error()))
			return false
		}
		if count <= l.svcCtx.Config.EventCard.TrggerRoundsAfterFollowup {
			return true
		}
	}

	// ●基础触发：
	// ○每一次用户回复后，5%概率触发一次事件
	rand.Seed(time.Now().UnixNano())
	if rand.Intn(100) < l.svcCtx.Config.EventCard.Ratio {
		return true
	}

	return false
}

type momentResp struct {
	Dialogue string `json:"dialogue"`
	Thought  string `json:"thought"`
}

type generateNodeResp struct {
	Title       string       `json:"title"`
	Time        string       `json:"time"`
	Location    string       `json:"location"`
	NoteContent string       `json:"note_content"`
	Moment      []momentResp `json:"moment"`
}

func (l *SendMessageLogic) nodeGenerate(ctx context.Context, work *model.Work, extra map[string]interface{}, messageID int64) (*generateNodeResp, error) {
	workExtra := work.Extra
	workAdditional := work.Additional

	agentGender := "其他"

	if workAdditional["gender"] != nil {
		tempgender := int(workAdditional["gender"].(float64))
		if tempgender == 1 {
			agentGender = "男"
		} else if tempgender == 2 {
			agentGender = "女"
		}
	}

	race_identity_agent := ""
	language_style_agent := ""
	personality_agent := ""
	background_agent := ""

	if workExtra != nil && workExtra["write_mode"] != nil {
		writeModeMap := workExtra["write_mode"].(map[string]interface{})
		if writeModeMap["type"] != nil {
			race_identity_agent = writeModeMap["type"].(string)
		}
		if writeModeMap["language_style"] != nil {
			language_style_agent = writeModeMap["language_style"].(string)
		}
		if writeModeMap["personality"] != nil {
			personality_agent = writeModeMap["personality"].(string)
		}
		if writeModeMap["background"] != nil {
			background_agent = writeModeMap["background"].(string)
		}
	}

	req := map[string]interface{}{
		"character_info": map[string]interface{}{
			"name_agent":           work.Name,
			"birthday_agent":       workExtra["birthday"],
			"gender_agent":         agentGender,
			"age_agent":            workAdditional["age"],
			"tags_agent":           workAdditional["tags"],
			"introduction_agent":   work.Description,
			"language_style_agent": language_style_agent,
			"personality_agent":    personality_agent,
			"background_agent":     background_agent,
			"race_identity_agent":  race_identity_agent,
		},
	}

	if l.persona != nil {
		personaSex := "其他"
		if l.persona.Sex == "male" {
			personaSex = "男"
		} else if l.persona.Sex == "female" {
			personaSex = "女"
		}

		req["user_info"] = map[string]interface{}{
			"name":         l.persona.Name,
			"gender":       personaSex,
			"introduction": l.persona.Desc,
		}

		personaRound, err := model.GetUserWorkPersonaRound(l.svcCtx.DB, l.ctx, l.userID, l.workId, l.persona.Id)
		if err != nil {
			logx.Error("Failed to get agent persona rounds", logx.Field("error", err.Error()))
		}
		if personaRound != nil {
			l.personaRound = personaRound
		}
	}

	var currentReputation map[string]interface{}

	// 通用设置
	if l.persona != nil && l.persona.Extra != nil && l.persona.Extra["is_general"] != nil && !l.persona.Extra["is_general"].(bool) && l.persona.Extra["reputation"] != nil {
		currentReputationTemp, ok := l.persona.Extra["reputation"].(map[string]interface{})
		if ok {
			currentReputation = currentReputationTemp
		}
	} else {
		if work.Extra != nil && work.Extra["reputation"] != nil {
			tempReputations := work.Extra["reputation"].([]interface{})
			if len(tempReputations) > 0 {
				currentReputation = tempReputations[0].(map[string]interface{})
			}
		}
	}

	if currentReputation != nil && len(currentReputation) > 0 {
		relationInfo := map[string]interface{}{}

		personalPropmt := l.svcCtx.Config.ModelConf.GetPersonaPrompt()
		// 设置 {{request.reputation}} 当前情感状态
		if l.persona != nil && l.personaRound != nil && l.personaRound.ReputationLevel > 0 {
			levelPrompt := ""

			levelIndex := 0
			realLevel := l.personaRound.ReputationLevel
			if realLevel == 4 || realLevel == 5 {
				levelIndex = 3
			} else {
				levelIndex = realLevel - 1
			}

			var levelList []interface{}

			if currentReputation["default_setting"] != nil && currentReputation["default_setting"].(bool) {
				levelList = personalPropmt["likability_level"].([]interface{})
			} else {
				levelList = currentReputation["likability_setting"].([]interface{})
			}

			if levelList != nil && len(levelList) > 0 {
				levelPrompt = levelList[levelIndex].(string)
			}

			relationInfo["likability"] = levelPrompt
		} else {
			relationInfo["likability"] = ""
		}

		// 设置  {{relationship_status}} 当前关系
		if l.persona != nil && l.personaRound != nil && l.personaRound.ReputationLevel > 0 {
			relationPrompt := ""
			// 没有羁绊关系设定 使用通用初始羁绊设定
			if l.personaRound.CurrentBondRelation == "" {
				strangePrompt := ""
				if currentReputation["unattached"] != nil && currentReputation["unattached"].(string) != "" {
					initList := personalPropmt["init_likability"].([]interface{})
					for _, init := range initList {
						initMap := init.(map[string]interface{})
						// 获取陌生关系的prompt
						if initMap["label"].(string) == "陌生" {
							strangePrompt = initMap["value"].(string)
						}
						if currentReputation["unattached"].(string) == initMap["label"].(string) {
							relationPrompt = initMap["value"].(string)
							break
						}
					}
				}

				// 只要没有找到对应关系，使用陌生关系的prompt
				if relationPrompt == "" {
					relationPrompt = strangePrompt
				}
			} else {
				// 有羁绊关系 从羁绊关系中获取
				currentBondRelationStr := l.personaRound.CurrentBondRelation
				// 使用羁绊关系设定
				bondRelationList := currentReputation["bond_relation"].([]interface{})

				var bondList []interface{}

				if len(bondRelationList) > 0 {
					for _, bond := range bondRelationList {
						// 每个羁绊关系
						bondRelationMap, ok := bond.(map[string]interface{})
						// 羁绊关系对应上时
						if ok && bondRelationMap["relation"].(string) == currentBondRelationStr {
							notMaxPrompt := ""
							maxPrompt := ""

							// 遍历羁绊关系提示词
							bondList = personalPropmt["bond_relation"].([]interface{})

							for _, bond1 := range bondList {
								bondMap := bond1.(map[string]interface{})
								// 找到当前羁绊关系提示词
								if bondMap["label"].(string) == currentBondRelationStr {
									// 标准
									notMaxPrompt = bondMap["value"].(string)
									// 双满
									maxPrompt = bondMap["max_level"].(string)
								}
							}

							// 先使用标准提示词
							relationPrompt = notMaxPrompt

							// 使用默认
							if bondRelationMap["default_setting"] != nil && bondRelationMap["default_setting"].(bool) {
								if l.personaRound.ReputationLevel == 5 {
									relationPrompt = maxPrompt
								}
							} else {
								// 使用自定义
								if l.personaRound.ReputationLevel == 5 {
									if bondRelationMap["max_level"] != nil {
										relationPrompt = bondRelationMap["max_level"].(string)
									}
								}
							}
						}
					}
				}
			}

			relationInfo["relashionship"] = relationPrompt
		} else {
			relationPrompt := ""
			strangePrompt := ""
			if currentReputation["unattached"] != nil && currentReputation["unattached"].(string) != "" {
				initList := personalPropmt["init_likability"].([]interface{})
				for _, init := range initList {
					initMap := init.(map[string]interface{})
					// 获取陌生关系的prompt
					if initMap["label"].(string) == "陌生" {
						strangePrompt = initMap["value"].(string)
					}
					if currentReputation["unattached"].(string) == initMap["label"].(string) {
						relationPrompt = initMap["value"].(string)
						break
					}
				}
			}

			// 只要没有找到对应关系，使用陌生关系的prompt
			if relationPrompt == "" {
				relationPrompt = strangePrompt
			}

			relationInfo["relashionship"] = relationPrompt
		}

		req["relation_info"] = relationInfo
	}

	if extra != nil && extra["start_timestamp"] != nil && extra["end_timestamp"] != nil {
		startTimestampStr := extra["start_timestamp"].(json.Number).String()
		startTimestamp, err := strconv.ParseInt(startTimestampStr, 10, 64)
		if err != nil {
			logx.Error("Failed to parse start_timestamp", logx.Field("error", err.Error()))
			return nil, err
		}
		startTime := time.Unix(startTimestamp/1000, 0).Add(8 * time.Hour)

		// 转换 end_timestamp
		endTimestampStr := extra["end_timestamp"].(json.Number).String()
		endTimestamp, err := strconv.ParseInt(endTimestampStr, 10, 64)
		if err != nil {
			logx.Error("Failed to parse end_timestamp", logx.Field("error", err.Error()))
			return nil, err
		}
		endTime := time.Unix(endTimestamp/1000, 0).Add(8 * time.Hour)

		messages, err := model.GetMessagesByTimeStamp(l.svcCtx.DB, ctx, l.userID, l.workId, l.personaID, startTime, endTime)
		if err != nil {
			return nil, err
		}

		req["other_info"] = map[string]interface{}{
			"call_time_start":      startTime.Unix(),
			"call_time_end":        endTime.Unix(),
			"call_content_records": messages,
		}

	}

	// 系统消息回调接口
	var reqcallback_url = config.GlobalConfig.EchoAppService.URL + "/api/conversations/message/callback/" + fmt.Sprintf("%d", messageID)
	fmt.Println("【ProcessSystemMessageCallback】 reqcallback_url:", reqcallback_url)
	req["callback_url"] = reqcallback_url

	resp := &generateNodeResp{}
	err := airequest.SendRequest(http.MethodPost, "/zhizhi/note_generate", req, resp, ctx, l.svcCtx)
	if err != nil {
		fmt.Println("【ProcessSystemMessageCallback】SendRequest err:", err)
		return nil, err
	}

	return resp, nil
}
