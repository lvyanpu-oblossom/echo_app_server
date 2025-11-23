package user

import (
	"context"
	"fmt"
	"net/http"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsumeUserAssetsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConsumeUserAssetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsumeUserAssetsLogic {
	return &ConsumeUserAssetsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConsumeUserAssetsLogic) ConsumeUserAssets(req *types.ConsumeUserAssetsReq) (resp *types.ConsumeUserAssetsResp, err error) {
	userId := middleware.GetUserID(l.ctx)

	if req.ConsumeAmount <= 0 {
		return &types.ConsumeUserAssetsResp{
			Success:         false,
			RemainingAmount: 0,
		}, config.NewCodeError(http.StatusBadRequest, "consume_amount_must_be_greater_than_0")
	}

	// 获取消费前的资产信息
	asset, err := model.GetUserAssetByType(l.svcCtx.DB, l.ctx, userId, req.AssetType)
	if err != nil {
		l.Logger.Errorf("Failed to get user asset: %v", err)
		return nil, err
	}
	if asset == nil {
		return &types.ConsumeUserAssetsResp{
			Success:         false,
			RemainingAmount: 0,
		}, config.NewCodeError(http.StatusNotFound, "asset_not_found")
	}

	// 检查余额是否足够
	availableAmount := asset.TotalAmount - asset.UsedAmount

	consumeAmount := req.ConsumeAmount
	if availableAmount < consumeAmount {
		consumeAmount = availableAmount
	}

	// 生成关联ID（可以用于追踪消费记录）
	relatedId := fmt.Sprintf("consume_%d_%s", asset.Id, userId)

	// 执行消费操作
	err = model.ConsumeUserAsset(l.svcCtx.DB, l.ctx, userId, req.AssetType, consumeAmount, relatedId, req.Detail)
	if err != nil {
		l.Logger.Errorf("Failed to consume user asset: %v", err)
		return &types.ConsumeUserAssetsResp{
			Success:         false,
			RemainingAmount: availableAmount,
		}, err
	}

	// 计算消费后的剩余数量
	remainingAmount := availableAmount - consumeAmount

	l.Logger.Infof("User %s consumed %d of asset type %s, remaining: %d", userId, req.ConsumeAmount, req.AssetType, remainingAmount)

	return &types.ConsumeUserAssetsResp{
		Success:         true,
		RemainingAmount: remainingAmount,
	}, nil
}
