package conversations

import (
	"context"
	"encoding/json"
	"net/http"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LikeMessageLogic struct {
	logx.Logger
	ctx       context.Context
	svcCtx    *svc.ServiceContext
	messageId int64
}

func NewLikeMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext, messageId int64) *LikeMessageLogic {
	return &LikeMessageLogic{
		Logger:    logx.WithContext(ctx),
		ctx:       ctx,
		svcCtx:    svcCtx,
		messageId: messageId,
	}
}

func (l *LikeMessageLogic) LikeMessage(req *types.LikeMessageReq) (resp *types.LikeMessageResp, err error) {
	// 获取用户ID
	userId := middleware.GetUserID(l.ctx)
	if userId == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "unauthorized")
	}

	// 验证点赞状态
	if req.LikeStatus != 0 && req.LikeStatus != 1 && req.LikeStatus != -1 {
		return nil, config.NewCodeError(http.StatusBadRequest, "invalid_like_status")
	}

	// 将评论信息转换为JSON字符串
	commentsJson := ""
	if req.Comments != nil {
		commentsBytes, err := json.Marshal(req.Comments)
		if err != nil {
			logx.Error("序列化评论信息失败:", err)
			return nil, err
		}
		commentsJson = string(commentsBytes)
	}

	// 更新消息点赞状态
	err = model.UpdateMessageLike(l.svcCtx.DB, l.ctx, l.messageId, req.LikeStatus, commentsJson)
	if err != nil {
		logx.Error("更新消息点赞状态失败:", err)
		return nil, err
	}

	resp = &types.LikeMessageResp{
		Code:    200,
		Message: "success",
	}

	return resp, nil
}
