package conversations

import (
	"context"
	"net/http"
	"time"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetConversationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetConversationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConversationsLogic {
	return &GetConversationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetConversationsLogic) GetConversations(req *types.GetConversationsReq) (resp *types.GetConversationsResp, err error) {
	// 获取用户ID
	userId := middleware.GetUserID(l.ctx)
	if userId == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "unauthorized")
	}

	// 设置默认值
	if req.Count <= 0 {
		req.Count = 20
	}

	// 获取会话列表
	conversations, remainCount, err := model.GetConversations(l.svcCtx.DB, l.ctx, userId, req.Count, req.From)
	if err != nil {
		logx.Error("获取会话列表失败:", err)
		return nil, err
	}

	// 构建响应
	conversationInfos := make([]types.ConversationInfo, 0, len(conversations))
	for _, conv := range conversations {
		// 获取作品信息
		work, err := model.GetWork(l.svcCtx.DB, l.ctx, conv.WorkId)
		if err != nil {
			logx.Error("获取作品信息失败:", err)
			continue
		}
		if work == nil {
			logx.Error("作品不存在")
			continue
		}

		// 获取最后一条消息
		lastMessage, err := model.GetMessageById(l.svcCtx.DB, l.ctx, conv.LastMessageId)
		if err != nil {
			logx.Error("获取最后一条消息失败:", err)
			continue
		}
		if lastMessage == nil {
			logx.Error("最后一条消息不存在")
			//continue
		}

		err, conversationInfo := FormatterConversationInfoResp(work, lastMessage, conv)
		if err != nil {
			return nil, err
		}

		conversationInfos = append(conversationInfos, conversationInfo)
	}

	resp = &types.GetConversationsResp{
		Conversations: conversationInfos,
	}

	// 请求从头开始，返回总未读消息数
	if config.IsFromStart(req.From) {
		totalUnread, err := model.GetTotalUnreadCount(l.svcCtx.DB, l.ctx, userId)
		if err != nil {
			logx.Error("获取未读消息总数失败:", err)
			totalUnread = 0 // 设置默认值
		}
		resp.TotalUnread = totalUnread
	}

	// 设置下一页标识
	if remainCount > req.Count {
		lastConv := conversations[len(conversations)-1]
		next := lastConv.UpdatedAt.Format(time.RFC3339)
		resp.Next = &next
	}

	return resp, nil
}
