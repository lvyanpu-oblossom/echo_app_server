package conversations

import (
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/types"
)

func FormatterConversationInfoResp(work *model.Work, message *model.WorksMessage, conversation *model.Conversation) (error, types.ConversationInfo) {
	lastMessageInfo := types.MessageInfo{}
	if message != nil {
		lastMessageInfo = types.MessageInfo{
			Id:        message.Id,
			Content:   message.Content,
			CreatedAt: message.CreatedAt.Unix(),
			Role:      message.Role,
			Type:      message.Type,
			Extra:     message.Extra,
		}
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
		Type:        work.Type,
	}

	return nil, types.ConversationInfo{
		Id:          conversation.Id,
		Type:        conversation.Type,
		PersonaId:   conversation.PersonaId,
		Work:        workBasicInfo,
		LastMessage: lastMessageInfo,
		UpdatedAt:   conversation.UpdatedAt.Unix(),
		Unread:      conversation.Unread,
	}
}
