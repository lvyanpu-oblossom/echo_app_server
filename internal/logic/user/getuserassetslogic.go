package user

import (
	"context"
	"fmt"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserAssetsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserAssetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserAssetsLogic {
	return &GetUserAssetsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserAssetsLogic) GetUserAssets() (resp *types.GetUserAssetsResp, err error) {
	// 获取用户ID
	userId := middleware.GetUserID(l.ctx)

	// 获取用户资产
	assets, err := model.GetUserAssets(l.svcCtx.DB, l.ctx, userId)
	if err != nil {
		l.Logger.Errorf("Failed to get user assets: %v", err)
		return nil, fmt.Errorf("failed to get user assets")
	}

	// 转换为响应格式
	var userAssets []types.UserAsset
	for _, asset := range assets {
		userAsset := types.UserAsset{
			AssetType:       asset.AssetType,
			TotalAmount:     asset.TotalAmount,
			UsedAmount:      asset.UsedAmount,
			AvailableAmount: asset.TotalAmount - asset.UsedAmount,
		}
		userAssets = append(userAssets, userAsset)
	}

	return &types.GetUserAssetsResp{
		Assets: userAssets,
	}, nil
}
