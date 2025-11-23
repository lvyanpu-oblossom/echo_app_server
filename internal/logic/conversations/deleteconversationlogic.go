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

type DeleteConversationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteConversationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteConversationLogic {
	return &DeleteConversationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteConversationLogic) DeleteConversation(req *types.DeleteConversationReq) (resp *types.DeleteConversationResp, err error) {
	// 获取用户ID
	userId := middleware.GetUserID(l.ctx)
	if userId == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "unauthorized")
	}

	// 解析会话ID
	conversationId, err := strconv.ParseInt(req.ConversationID, 10, 64)
	if err != nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "invalid_conversation_id")
	}

	// 删除会话（包括相关的消息）
	err = model.DeleteConversation(l.svcCtx.DB, l.ctx, conversationId, userId)
	if err != nil {
		logx.Error("删除会话失败:", err)
		return nil, err
	}

	resp = &types.DeleteConversationResp{}

	return resp, nil
}
