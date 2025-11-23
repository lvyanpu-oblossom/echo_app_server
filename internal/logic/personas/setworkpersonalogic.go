package personas

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetWorkPersonaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetWorkPersonaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetWorkPersonaLogic {
	return &SetWorkPersonaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SetWorkPersonaLogic) SetWorkPersona(req *types.SetWorkPersonaReq) (resp *types.SetWorkPersonaResp, err error) {
	type reputationStruct struct {
		ReputationLevel     int    `json:"reputation_level"`      // 会话关联的用户好感度等级
		ReputationValue     int    `json:"reputation_value"`      // 会话关联的用户好感度等级值
		CurrentBondRelation string `json:"current_bond_relation"` // 当前会话关联的关系
	}

	var getReputation reputationStruct

	userId := middleware.GetUserID(l.ctx)

	// 转换参数
	workId, err := strconv.ParseInt(req.WorkId, 10, 64)
	if err != nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "invalid_work_id")
	}

	personaId, err := strconv.ParseInt(req.PersonaId, 10, 64)
	if err != nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "invalid_persona_id")
	}

	// 获取作品信息
	work, err := model.GetWork(l.svcCtx.DB, l.ctx, workId)
	if err != nil {
		return nil, err
	}
	if work == nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "work_not_found")
	}

	// 获取用户当前人设轮次
	personaRound, err := model.GetUserWorkPersonaRound(l.svcCtx.DB, l.ctx, userId, workId, personaId)
	if err != nil {
		fmt.Printf("GetUserWorkPersonaRound err: %v\n", err)
		return nil, err
	}

	var lastMessage *model.WorksMessage

	if personaRound == nil {
		currentPersonal, err := model.GetPersonaByID(l.svcCtx.DB, l.ctx, personaId, req.WorkId, "work")
		if err != nil {
			return nil, err
		}

		// 获取开场白内容
		greetingContent := l.getGreetingContent(work, currentPersonal)

		// 创建开场白消息
		greetingMessage, err := model.CreateMessage(
			l.svcCtx.DB,
			l.ctx,
			workId,
			model.MessageRoleAssistant,
			greetingContent,
			userId,
			model.MessageTypeText,
			nil,
			personaId,
		)
		if err != nil {
			return nil, err
		}

		lastMessage = greetingMessage

		reputationLevel := 1

		var currentReputation map[string]interface{}

		// 通用设置
		if currentPersonal != nil && currentPersonal.Extra != nil && currentPersonal.Extra["is_general"] != nil && !currentPersonal.Extra["is_general"].(bool) && currentPersonal.Extra["reputation"] != nil {
			currentReputationTemp, ok := currentPersonal.Extra["reputation"].(map[string]interface{})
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
			tempLike := currentReputation["init_likability"].(float64)
			reputationLevel = int(tempLike)
		}

		err = model.InsertAgentPersonaRounds(l.svcCtx.DB, l.ctx, userId, workId, personaId, reputationLevel)
		if err != nil {
			return nil, err
		}

		getReputation.ReputationLevel = reputationLevel
		getReputation.ReputationValue = 0
		getReputation.CurrentBondRelation = ""
	} else {
		lastMessage, err = model.GetLastMessage(l.svcCtx.DB, l.ctx, userId, workId, personaId)
		if err != nil {
			return nil, err
		}

		getReputation.ReputationLevel = personaRound.ReputationLevel
		getReputation.ReputationValue = personaRound.ReputationValue
		getReputation.CurrentBondRelation = personaRound.CurrentBondRelation
	}

	// 获取或创建会话
	conversation, err := model.GetConversationByWorkId(l.svcCtx.DB, l.ctx, userId, workId)
	if err != nil {
		return nil, err
	}

	if conversation == nil {
		// 创建新会话
		conversation, err = l.createConversationWithPersonaWithUnread(userId, work, personaId, lastMessage.Id, 0)
		if err != nil {
			return nil, err
		}
	} else {
		// 如果会话存在，更新persona_id lastmessage_id 并设置is_deleted为0
		err = l.updateConversationPersona(conversation.Id, personaId, lastMessage.Id)
		if err != nil {
			return nil, err
		}
		conversation.PersonaId = personaId
	}

	// 构建响应
	workBasicInfo, err := work.ExtractBasicInfo()
	if err != nil {
		return nil, err
	}

	var lastMessageInfo types.MessageInfo
	if lastMessage != nil {
		lastMessageInfo = types.MessageInfo{
			Id:        lastMessage.Id,
			Content:   lastMessage.Content,
			CreatedAt: lastMessage.CreatedAt.Unix(),
			Role:      lastMessage.Role,
			Type:      lastMessage.Type,
		}
	}

	conversationInfo := types.ConversationInfo{
		Id:          conversation.Id,
		Type:        conversation.Type,
		PersonaId:   conversation.PersonaId,
		Work:        *workBasicInfo,
		LastMessage: lastMessageInfo,
		Unread:      conversation.Unread,
	}

	fmt.Println("uptime pre")

	// 更新peronal_round更新时间
	err = model.SetUserPersonaRoundTime(l.svcCtx.DB, l.ctx, userId, workId, personaId)
	if err != nil {
		fmt.Println("SetUserPersonaRoundTime err: %v\n", err)
		return nil, err
	}

	fmt.Println("getReputation.ReputationLevel", getReputation.ReputationLevel)

	return &types.SetWorkPersonaResp{
		Conversation:        conversationInfo,
		ReputationLevel:     getReputation.ReputationLevel,
		ReputationValue:     getReputation.ReputationValue,
		CurrentBondRelation: getReputation.CurrentBondRelation,
	}, nil
}

// createConversationWithPersona 创建带有persona_id的会话
func (l *SetWorkPersonaLogic) createConversationWithPersona(userId string, workId int64, personaId int64, convType string, lastMessageId int64) (*model.Conversation, error) {
	conversation := &model.Conversation{
		UserId:        userId,
		WorkId:        workId,
		PersonaId:     personaId,
		Type:          convType,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		LastMessageId: lastMessageId,
		Unread:        1,
	}

	_, err := l.svcCtx.DB.NewInsert().Model(conversation).Exec(l.ctx)
	if err != nil {
		return nil, err
	}

	return conversation, nil
}

func (l *SetWorkPersonaLogic) createConversationWithPersonaWithUnread(userId string, work *model.Work, personaId int64, lastMessageId int64, unread int) (*model.Conversation, error) {
	conversation := &model.Conversation{
		UserId:        userId,
		WorkId:        work.Id,
		PersonaId:     personaId,
		Type:          work.Type,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		LastMessageId: lastMessageId,
		Unread:        unread,
	}

	_, err := l.svcCtx.DB.NewInsert().Model(conversation).Exec(l.ctx)
	if err != nil {
		return nil, err
	}

	err = model.IncrWorkVisitors(l.svcCtx.DB, l.ctx, work.Id, work)
	if err != nil {
		logx.Error("增加作品访问量失败:", err)
		return nil, err
	}

	return conversation, nil
}

// updateConversationPersona 更新会话的persona_id lastmessage_id 并设置is_deleted为0
func (l *SetWorkPersonaLogic) updateConversationPersona(conversationId int64, personaId int64, lastMessageId int64) error {
	_, err := l.svcCtx.DB.NewUpdate().Model((*model.Conversation)(nil)).
		Set("persona_id = ?", personaId).
		Set("is_deleted = ?", 0).
		Set("last_message_id = ?", lastMessageId).
		Set("updated_at = ?", time.Now()).
		Where("id = ?", conversationId).
		Exec(l.ctx)
	return err
}

// getGreetingContent 获取开场白内容，如果没有找到则返回默认值"你好！"
func (l *SetWorkPersonaLogic) getGreetingContent(work *model.Work, currentPersonal *model.Persona) string {
	personaList, err := model.GetPersonasByOwner(l.svcCtx.DB, l.ctx, strconv.FormatInt(work.Id, 10), "work")
	if err != nil {
		logx.Error("获取 persona 列表失败:", err)
		return "你好！"
	}

	if currentPersonal != nil && currentPersonal.Extra != nil && currentPersonal.Extra["greeting_content"] != nil {
		return currentPersonal.Extra["greeting_content"].(string)
	}

	// 取默认的用户面具
	if work.Extra != nil && work.Extra["user_agents"] != nil && len(work.Extra["user_agents"].([]interface{})) > 0 && work.Extra["first_dialog_mask"] != nil && work.Extra["first_dialog_mask"].(float64) >= 0 && personaList != nil && len(personaList) > 0 {
		userAgentMapList := work.Extra["user_agents"].([]interface{})
		idx := work.Extra["first_dialog_mask"].(float64)

		fmt.Println("idx:", idx)
		if int(idx) < len(userAgentMapList) && int(idx) >= 0 {
			name := userAgentMapList[int(idx)].(map[string]interface{})["name"].(string)
			fmt.Println("name:", name)
			for _, p := range personaList {
				if p.Name == name {
					if p.Extra != nil {
						if p.Extra["greeting_content"] != nil {
							return p.Extra["greeting_content"].(string)
						}
					}
					break
				}
			}
		}
	} else {
		// 无面具取通用
		if work.Detail["greeting_content"] != nil {
			return work.Detail["greeting_content"].(string)
		}

		if work.Additional["greeting_content"] != nil {
			return work.Additional["greeting_content"].(string)
		}
	}

	// 容错处理：如果没有找到开场白，返回默认值
	return "你好！"
}

func (l *SetWorkPersonaLogic) SetWorkPersonaBySendMsg(req *types.SetWorkPersonaReq, creConversation bool) (conv *model.Conversation, err error) {
	type reputationStruct struct {
		ReputationLevel     int    `json:"reputation_level"`      // 会话关联的用户好感度等级
		ReputationValue     int    `json:"reputation_value"`      // 会话关联的用户好感度等级值
		CurrentBondRelation string `json:"current_bond_relation"` // 当前会话关联的关系
	}

	var getReputation reputationStruct

	userId := middleware.GetUserID(l.ctx)

	// 转换参数
	workId, err := strconv.ParseInt(req.WorkId, 10, 64)
	if err != nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "invalid_work_id")
	}

	personaId, err := strconv.ParseInt(req.PersonaId, 10, 64)
	if err != nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "invalid_persona_id")
	}

	// 获取作品信息
	work, err := model.GetWork(l.svcCtx.DB, l.ctx, workId)
	if err != nil {
		return nil, err
	}
	if work == nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "work_not_found")
	}

	// 获取用户当前人设轮次
	personaRound, err := model.GetUserWorkPersonaRound(l.svcCtx.DB, l.ctx, userId, workId, personaId)
	if err != nil {
		fmt.Printf("GetUserWorkPersonaRound err: %v\n", err)
		return nil, err
	}

	var lastMessage *model.WorksMessage

	if personaRound == nil {
		currentPersonal, err := model.GetPersonaByID(l.svcCtx.DB, l.ctx, personaId, req.WorkId, "work")
		if err != nil {
			return nil, err
		}

		fmt.Println("currentPersonal:", currentPersonal)

		// 获取开场白内容
		greetingContent := l.getGreetingContent(work, currentPersonal)

		// 创建开场白消息
		greetingMessage, err := model.CreateMessage(
			l.svcCtx.DB,
			l.ctx,
			workId,
			model.MessageRoleAssistant,
			greetingContent,
			userId,
			model.MessageTypeText,
			nil,
			personaId,
		)
		if err != nil {
			return nil, err
		}

		lastMessage = greetingMessage

		reputationLevel := 1

		var currentReputation map[string]interface{}

		// 通用设置
		if currentPersonal != nil && currentPersonal.Extra != nil && currentPersonal.Extra["is_general"] != nil && !currentPersonal.Extra["is_general"].(bool) && currentPersonal.Extra["reputation"] != nil {
			currentReputationTemp, ok := currentPersonal.Extra["reputation"].(map[string]interface{})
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
			tempLike := currentReputation["init_likability"].(float64)
			reputationLevel = int(tempLike)
		}

		err = model.InsertAgentPersonaRounds(l.svcCtx.DB, l.ctx, userId, workId, personaId, reputationLevel)
		if err != nil {
			return nil, err
		}

		getReputation.ReputationLevel = reputationLevel
		getReputation.ReputationValue = 0
		getReputation.CurrentBondRelation = ""
	} else {
		lastMessage, err = model.GetLastMessage(l.svcCtx.DB, l.ctx, userId, workId, personaId)
		if err != nil {
			return nil, err
		}

		getReputation.ReputationLevel = personaRound.ReputationLevel
		getReputation.ReputationValue = personaRound.ReputationValue
		getReputation.CurrentBondRelation = personaRound.CurrentBondRelation
	}

	// 更新peronal_round更新时间
	err = model.SetUserPersonaRoundTime(l.svcCtx.DB, l.ctx, userId, workId, personaId)
	if err != nil {
		fmt.Println("SetUserPersonaRoundTime err: %v\n", err)
		return nil, err
	}

	// 获取或创建会话
	conversation, err := model.GetConversationByWorkId(l.svcCtx.DB, l.ctx, userId, workId)
	if err != nil {
		return nil, err
	}


	// 不再区分是否call类型 统一都可以创建会话
	// if !creConversation {
	// 	return conversation, nil
	// }

	if conversation == nil {
		// 创建新会话
		conversation, err = l.createConversationWithPersonaWithUnread(userId, work, personaId, lastMessage.Id, 0)
		if err != nil {
			return nil, err
		}
	} else {
		// 如果会话存在，更新persona_id lastmessage_id 并设置is_deleted为0
		err = l.updateConversationPersona(conversation.Id, personaId, lastMessage.Id)
		if err != nil {
			return nil, err
		}
		conversation.PersonaId = personaId
	}

	fmt.Println("getReputation.ReputationLevel", getReputation.ReputationLevel)

	return conversation, nil
}
