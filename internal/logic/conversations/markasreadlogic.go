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

type MarkAsReadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMarkAsReadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MarkAsReadLogic {
	return &MarkAsReadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MarkAsReadLogic) MarkAsRead(req *types.MarkAsReadReq) (resp *types.MarkAsReadResp, err error) {
	// 获取用户ID
	userId := middleware.GetUserID(l.ctx)
	if userId == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "unauthorized")
	}
	workId, err := strconv.ParseInt(req.WorkId, 10, 64)
	if err != nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "invalid_work_id")
	}
	// 清空未读消息
	err = model.UpdateConversationUnread(l.svcCtx.DB, l.ctx, userId, workId, 0)
	if err != nil {
		logx.Error("清空未读消息失败:", err)
	}
	totalUnread, err := model.GetTotalUnreadCount(l.svcCtx.DB, l.ctx, userId)
	if err != nil {
		logx.Error("获取未读消息总数失败:", err)
		totalUnread = 0 // 设置默认值
	}
	resp = &types.MarkAsReadResp{
		TotalUnread: totalUnread,
	}

	return resp, nil
}
