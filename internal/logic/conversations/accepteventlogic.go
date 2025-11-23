package conversations

import (
	"context"
	"net/http"
	"strconv"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AcceptEventLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAcceptEventLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AcceptEventLogic {
	return &AcceptEventLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AcceptEventLogic) AcceptEvent(req *types.AcceptEventReq) (resp *types.AcceptEventResp, err error) {
	messageId, err := strconv.ParseInt(req.MessageId, 10, 64)
	if err != nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "message_id_invalid")
	}

	userId := middleware.GetUserID(l.ctx)
	if userId == "" {
		return nil, config.NewCodeError(http.StatusBadRequest, "user_not_found")
	}

	message, err := model.AcceptMessage(l.svcCtx.DB, l.ctx, messageId, userId)
	if err != nil {
		return nil, err
	}

	assistantMessage, err := model.CreateMessage(
		l.svcCtx.DB,
		l.ctx,
		message.WorkId,
		model.MessageRoleAssistant,
		message.Extra["character_reply"].(string),
		middleware.GetUserID(l.ctx),
		model.MessageTypeText,
		nil,
		message.PersonaId,
	)
	if err != nil {
		return nil, err
	}

	conversation, err := model.GetConversationByWorkId(l.svcCtx.DB, l.ctx, userId, message.WorkId)
	if err != nil {
		return nil, err
	}

	work, err := model.GetWork(l.svcCtx.DB, l.ctx, message.WorkId)
	if err != nil {
		logx.Error("获取作品信息失败:", err)
		return nil, err
	}
	if work == nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "work_not_found")
	}

	// 构建响应
	workBasicInfo, err := work.ExtractBasicInfo()
	if err != nil {
		return nil, err
	}

	lastMessage, err := model.GetLastMessage(l.svcCtx.DB, l.ctx, userId, message.WorkId, conversation.PersonaId)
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

	return &types.AcceptEventResp{
		AssistantMessage: types.MessageInfo{
			Id:        assistantMessage.Id,
			Role:      assistantMessage.Role,
			Content:   assistantMessage.Content,
			CreatedAt: assistantMessage.CreatedAt.Unix(),
		},
		Conversation: types.ConversationInfo{
			Id:          conversation.Id,
			Type:        conversation.Type,
			PersonaId:   conversation.PersonaId,
			Work:        *workBasicInfo,
			LastMessage: lastMessageInfo,
			Unread:      conversation.Unread,
		},
	}, nil
}
