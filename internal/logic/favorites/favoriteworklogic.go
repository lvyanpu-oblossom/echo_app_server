package favorites

import (
	"context"
	"database/sql"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FavoriteWorkLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	workId int64
}

func NewFavoriteWorkLogic(ctx context.Context, svcCtx *svc.ServiceContext, workId int64) *FavoriteWorkLogic {
	return &FavoriteWorkLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		workId: workId,
	}
}

func (l *FavoriteWorkLogic) FavoriteWork(req *types.FavoriteWorkReq) (resp *types.FavoriteWorkResp, err error) {
	// 获取当前用户ID
	userIdStr := middleware.GetUserID(l.ctx)
	if userIdStr == "" {
		return &types.FavoriteWorkResp{
			Code:    401,
			Message: "用户未登录",
		}, nil
	}

	// 检查作品是否存在
	_, err = model.GetWork(l.svcCtx.DB, l.ctx, l.workId)
	if err != nil {
		if err == sql.ErrNoRows {
			return &types.FavoriteWorkResp{
				Code:    404,
				Message: "作品不存在",
			}, nil
		}
		logx.Error("获取作品信息失败:", err)
		return &types.FavoriteWorkResp{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	// 检查是否已经收藏
	isFavorited, err := model.CheckFavorite(l.svcCtx.DB, l.ctx, userIdStr, l.workId)
	if err != nil {
		logx.Error("检查收藏状态失败:", err)
		return &types.FavoriteWorkResp{
			Code:    500,
			Message: "服务器内部错误",
		}, nil
	}

	if isFavorited {
		return &types.FavoriteWorkResp{
			Code:    400,
			Message: "已经收藏过了",
		}, nil
	}

	// 添加收藏
	err = model.AddFavorite(l.svcCtx.DB, l.ctx, userIdStr, l.workId)
	if err != nil {
		logx.Error("添加收藏失败:", err)
		return &types.FavoriteWorkResp{
			Code:    500,
			Message: "收藏失败",
		}, nil
	}

	return &types.FavoriteWorkResp{
		Code:    200,
		Message: "收藏成功",
	}, nil
}
