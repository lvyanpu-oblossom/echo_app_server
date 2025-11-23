package manage_invite

import (
	"context"
	"fmt"
	"net/http"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type NewUserRewardLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewNewUserRewardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *NewUserRewardLogic {
	return &NewUserRewardLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *NewUserRewardLogic) NewUserReward(req *types.NewUserRewardReq) (resp *types.NewUserRewardResp, err error) {
	if !l.svcCtx.Config.NewUserReward.Enabled {
		return nil, config.NewCodeError(http.StatusBadRequest, "new user reward is not enabled")
	}

	// 发放奖励
	err = model.CreateOrUpdateUserAsset(
		l.svcCtx.DB,
		l.ctx,
		req.UserId,
		l.svcCtx.Config.NewUserReward.RewardConfig[0].Type,
		l.svcCtx.Config.NewUserReward.RewardConfig[0].Value,
		"new_user_reward",
		req.UserId,
		fmt.Sprintf("新人奖励 - %s", req.UserId),
	)
	if err != nil {
		l.Logger.Errorf("Failed to create user asset: %v", err)
		return nil, fmt.Errorf("failed to grant reward")
	}

	return &types.NewUserRewardResp{
		Success: true,
	}, nil
}
