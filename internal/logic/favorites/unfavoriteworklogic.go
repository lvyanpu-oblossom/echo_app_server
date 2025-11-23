package favorites

import (
	"context"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UnfavoriteWorkLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	workId int64
}

func NewUnfavoriteWorkLogic(ctx context.Context, svcCtx *svc.ServiceContext, workId int64) *UnfavoriteWorkLogic {
	return &UnfavoriteWorkLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		workId: workId,
	}
}

func (l *UnfavoriteWorkLogic) UnfavoriteWork(req *types.UnfavoriteWorkReq) (resp *types.UnfavoriteWorkResp, err error) {
	// 获取当前用户ID
	userIdStr := middleware.GetUserID(l.ctx)
	if userIdStr == "" {
		return &types.UnfavoriteWorkResp{
			Code:    401,
			Message: "用户未登录",
		}, nil
	}

	// 检查是否已经收藏
	isFavorited, err := model.CheckFavorite(l.svcCtx.DB, l.ctx, userIdStr, l.workId)
	if err != nil {
		logx.Error("检查收藏状态失败:", err)
		return &types.UnfavoriteWorkResp{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	if !isFavorited {
		return &types.UnfavoriteWorkResp{
			Code:    400,
			Message: "尚未收藏",
		}, nil
	}

	// 移除收藏
	err = model.RemoveFavorite(l.svcCtx.DB, l.ctx, userIdStr, l.workId)
	if err != nil {
		logx.Error("取消收藏失败:", err)
		return &types.UnfavoriteWorkResp{
			Code:    500,
			Message: "取消收藏失败",
		}, nil
	}

	return &types.UnfavoriteWorkResp{
		Code:    200,
		Message: "取消收藏成功",
	}, nil
}
