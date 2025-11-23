package invite

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UseInviteCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUseInviteCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UseInviteCodeLogic {
	return &UseInviteCodeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UseInviteCodeLogic) UseInviteCode(req *types.UseInviteCodeReq) (resp *types.UseInviteCodeResp, err error) {
	// 验证邀请码
	application, err := model.GetInviteApplicationByCode(l.svcCtx.DB, l.ctx, req.InviteCode)
	if err != nil {
		l.Logger.Errorf("Failed to get invite application: %v", err)
		return nil, fmt.Errorf("invalid invite code")
	}
	if application == nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "invalid_invite_code")
	}

	// 检查邀请码状态
	if application.Status != "approved" {
		return nil, config.NewCodeError(http.StatusBadRequest, "invite_code_not_approved")
	}

	if application.Used {
		return nil, config.NewCodeError(http.StatusBadRequest, "invite_code_already_used")
	}

	// 获取用户ID
	userId := middleware.GetUserID(l.ctx)

	var rewardConfig *config.RewardConfig
	rewardConfigId := application.RewardConfigId.Int64
	for _, it := range l.svcCtx.Config.Invite.RewardConfig {
		if it.ID == int(rewardConfigId) {
			rewardConfig = &it
			break
		}
	}
	if rewardConfig == nil {
		l.Logger.Errorf("Failed to get reward config: %v", err)
		return nil, config.NewCodeError(http.StatusInternalServerError, "failed_to_get_reward_config")
	}

	// 发放奖励
	err = model.CreateOrUpdateUserAsset(
		l.svcCtx.DB, l.ctx,
		userId,
		rewardConfig.Type,
		rewardConfig.Value,
		"invite",
		req.InviteCode,
		fmt.Sprintf("邀请码奖励 - %s", req.InviteCode),
	)
	if err != nil {
		l.Logger.Errorf("Failed to create user asset: %v", err)
		return nil, fmt.Errorf("failed to grant reward")
	}

	// 标记邀请码为已使用
	updates := map[string]interface{}{
		"used":      true,
		"used_time": time.Now().Unix(),
		"used_by":   userId,
	}
	err = model.UpdateInviteApplication(l.svcCtx.DB, l.ctx, application.Id, updates)
	if err != nil {
		l.Logger.Errorf("Failed to update invite application: %v", err)
		return nil, fmt.Errorf("failed to update invite code status")
	}

	return &types.UseInviteCodeResp{
		Reward: types.RewardInfo{
			Type:        rewardConfig.Type,
			Value:       rewardConfig.Value,
			Description: fmt.Sprintf("%s %d", rewardConfig.Name, rewardConfig.Value),
		},
	}, nil
}
