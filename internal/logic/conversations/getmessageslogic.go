package conversations

import (
	"context"
	"net/http"
	"strconv"

	"echo_app_golang/internal/config"
	common "echo_app_golang/internal/logic/works/common"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMessagesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	workId int64
}

func NewGetMessagesLogic(ctx context.Context, svcCtx *svc.ServiceContext, workId int64) *GetMessagesLogic {
	return &GetMessagesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		workId: workId,
	}
}

func (l *GetMessagesLogic) GetMessages(req *types.GetMessagesReq) (resp *types.GetMessagesResp, err error) {
	// 获取用户ID
	userId := middleware.GetUserID(l.ctx)
	if userId == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "unauthorized")
	}

	// 设置默认值
	if req.Count <= 0 {
		req.Count = 20
	}

	// 无需获取会话列表
	conversation, err := model.GetConversationByWorkId(l.svcCtx.DB, l.ctx, userId, l.workId)
	if err != nil {
		logx.Error("获取会话失败:", err)
		return nil, err
	}

	personaID := int64(0)

	if conversation != nil && conversation.PersonaId > 0 {
		personaID = conversation.PersonaId
	}

	// 获取消息列表，除了call类型的消息
	messages, err := model.GetMessagesExceptCall(l.svcCtx.DB, l.ctx, userId, l.workId, req.Count, req.From, personaID)
	if err != nil {
		logx.Error("获取消息列表失败:", err)
		return nil, err
	}

	// 构建响应
	messageInfos := make([]types.MessageInfo, 0, len(messages))
	for _, msg := range messages {
		messageInfo := types.MessageInfo{
			Id:        msg.Id,
			Role:      msg.Role,
			Content:   msg.Content,
			CreatedAt: msg.CreatedAt.Unix(),
			Type:      msg.Type,
			Extra:     msg.Extra,
			Like:      msg.Like,
		}
		messageInfos = append(messageInfos, messageInfo)
	}

	resp = &types.GetMessagesResp{
		Messages: messageInfos,
	}

	lastPersonaRound, err := model.GetLastWorkPersonaRound(l.svcCtx.DB, l.ctx, userId, l.workId, personaID)
	if err != nil {
		logx.Error("获取上一个角色失败:", err)
		return nil, err
	}

	if lastPersonaRound != nil {
		lastPersona := &types.ConversationPersona{}
		lastPersona.Id = lastPersonaRound.PersonaId
		persona, err := model.GetPersonaOnlyByID(l.svcCtx.DB, l.ctx, lastPersona.Id)
		if err != nil {
			logx.Error("获取上一个角色失败:", err)
			return nil, err
		}
		if persona != nil {
			lastPersona.Name = persona.Name
			lastPersona.Desc = persona.Desc
			lastPersona.Img = persona.Img
			lastPersona.Sex = persona.Sex
			lastPersona.CreatedAt = persona.CreatedAt.Unix()
			lastPersona.UpdatedAt = persona.UpdatedAt.Unix()
			resp.LastPersona = lastPersona
		}
	}

	// 聊天总轮次，包括删除掉的消息，只统计assistant的数量，只需from为空从头开始查时返回
	if config.IsFromStart(req.From) {
		work, err := model.GetWork(l.svcCtx.DB, l.ctx, l.workId)
		if err != nil {
			logx.Error("获取作品失败:", err)
			return nil, err
		}

		if work != nil {
			resp.Work = types.WorkBasicInfoDetail{
				Id:          work.Id,
				Name:        work.Name,
				Status:      work.Status,
				Avatar:      work.Avatar,
				Description: work.Description,
				Type:        work.Type,
				Favorites:   work.Favorites,
				Visitors:    work.Visitors,
				CreatedAt:   work.CreatedAt.Unix(),
				UpdatedAt:   work.UpdatedAt.Unix(),
				Additional:  work.Additional,
				Detail:      work.Detail,
			}
		}

		handleResp, err := common.HandleWorkInfo(l.ctx, l.svcCtx, work, userId, false, 0)

		if err != nil {
			return nil, err
		}

		if handleResp != nil {
			resp.Unread = handleResp.Unread
			resp.Persona = handleResp.Persona
			resp.BuiltinPersonas = handleResp.BuiltinPersonas
			resp.ReputationLevel = handleResp.ReputationLevel
			resp.ReputationValue = handleResp.ReputationValue
			resp.AllBondRelations = handleResp.AllBondRelations
			resp.CurrentBondRelation = handleResp.CurrentBondRelation
			resp.Rounds = handleResp.Rounds
			resp.GreetingAudios = handleResp.GreetingAudios
			resp.GreetingContent = handleResp.GreetingContent
			resp.GreetingReplies = handleResp.GreetingReplies
		}

	} else {
		resp.Unread = 0
	}

	// 设置下一页标识
	if len(messages) == req.Count {
		lastMessage := messages[len(messages)-1]
		// next := lastMessage.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		next := strconv.FormatInt(lastMessage.Id, 10)
		resp.Next = &next
	}

	return resp, nil
}
