package manage_invite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ApproveApplicationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewApproveApplicationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveApplicationsLogic {
	return &ApproveApplicationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ApproveApplicationsLogic) ApproveApplications(req *types.ApproveApplicationsReq) (resp *types.ApproveApplicationsResp, err error) {
	now := time.Now().Unix()

	// 批量处理申请
	for _, id := range req.Ids {
		application, err := model.GetInviteApplicationByID(l.svcCtx.DB, l.ctx, id)
		if err != nil {
			l.Logger.Errorf("Failed to get application %d: %v", id, err)
			return nil, fmt.Errorf("failed to get application %d", id)
		}
		if application == nil {
			l.Logger.Errorf("Application %d not found", id)
			continue
		}

		// if application.Status != "pending" {
		// 	l.Logger.Errorf("Application %d is not pending", id)
		// 	continue
		// }

		fmt.Println("generate invite code")

		// 生成唯一邀请码
		inviteCode := model.GenerateInviteCode(l.svcCtx.Config.Invite.InviteCodeLength)

		fmt.Println("invite code:", inviteCode)

		fmt.Println("send email before")

		err = l.SendEmail(application, inviteCode)
		if err != nil {
			l.Logger.Errorf("Failed to send email to %s: %v", application.Email, err)
			return nil, err
		}

		// 更新申请状态
		updates := map[string]interface{}{
			"status":       "approved",
			"approve_time": now,
			"invite_code":  sql.NullString{String: inviteCode, Valid: true},
		}

		err = model.UpdateInviteApplication(l.svcCtx.DB, l.ctx, id, updates)
		if err != nil {
			l.Logger.Errorf("Failed to approve application %d: %v", id, err)
			return nil, fmt.Errorf("failed to approve application %d", id)
		}

		fmt.Println("send email after")

		l.Logger.Infof("Application %d approved with invite code: %s", id, inviteCode)
	}

	return &types.ApproveApplicationsResp{}, nil
}

func (l *ApproveApplicationsLogic) SendEmail(application *model.InviteApplication, inviteCode string) error {
	var rewardConfig *config.RewardConfig
	rewardConfigId := application.RewardConfigId.Int64
	for _, it := range l.svcCtx.Config.Invite.RewardConfig {
		if it.ID == int(rewardConfigId) {
			rewardConfig = &it
			break
		}
	}

	var template config.EmailTemplate = l.svcCtx.Config.Invite.GetEmailConfig().Templates[0]
	if rewardConfig != nil {
		for _, t := range l.svcCtx.Config.Invite.GetEmailConfig().Templates {
			if rewardConfig.Type == t.Type {
				template = t
				break
			}
		}
	}

	title := fmt.Sprintf(template.Title, inviteCode)
	body := fmt.Sprintf(template.Body, inviteCode)

	err := l.svcCtx.EmailSender.SendEmail(application.Email, title, body)
	if err != nil {
		l.Logger.Errorf("Failed to send email to %s: %v", application.Email, err)
		return err
	}
	return nil
}
