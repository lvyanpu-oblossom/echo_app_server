package invite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"regexp"

	"github.com/zeromicro/go-zero/core/logx"
)

type InviteApplicationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInviteApplicationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InviteApplicationLogic {
	return &InviteApplicationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InviteApplicationLogic) InviteApplication(req *types.InviteApplicationReq) (resp *types.InviteApplicationResp, err error) {
	// 验证邮箱格式
	if !isValidEmail(req.Email) {
		return nil, fmt.Errorf("invalid email format")
	}

	// update 0903 暂时不检查
	// 检查是否已有待审核的申请
	// exists, err := model.CheckEmailExists(l.svcCtx.DB, l.ctx, req.Email)
	// if err != nil {
	// 	l.Logger.Errorf("Failed to check email exists: %v", err)
	// 	return nil, fmt.Errorf("failed to check application status")
	// }
	// if exists {
	// 	return nil, config.NewCodeError(http.StatusBadRequest, "email already has pending application")
	// }

	userId := middleware.GetUserID(l.ctx)

	var rewardConfig = l.svcCtx.Config.Invite.RewardConfig[0]
	for _, it := range l.svcCtx.Config.Invite.RewardConfig {
		if it.Type == req.Type {
			rewardConfig = it
			break
		}
	}

	// 创建申请记录
	application := &model.InviteApplication{
		UserId:         userId,
		Email:          req.Email,
		Status:         "pending",
		CreateTime:     time.Now().Unix(),
		RewardConfigId: sql.NullInt64{Int64: int64(rewardConfig.ID), Valid: true},
	}

	if req.Purpose != "" {
		application.Purpose = sql.NullString{String: req.Purpose, Valid: true}
	}

	err = model.CreateInviteApplication(l.svcCtx.DB, l.ctx, application)
	if err != nil {
		l.Logger.Errorf("Failed to create invite application: %v", err)
		return nil, fmt.Errorf("failed to create application")
	}

	return &types.InviteApplicationResp{}, nil
}

// isValidEmail 验证邮箱格式
func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}
