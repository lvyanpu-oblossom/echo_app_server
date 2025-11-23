package invite

import (
	"context"
	"fmt"
	"time"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMyApplicationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMyApplicationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMyApplicationsLogic {
	return &GetMyApplicationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMyApplicationsLogic) GetMyApplications() (resp *types.GetMyApplicationsResp, err error) {
	userId := middleware.GetUserID(l.ctx)

	// 获取用户的申请记录
	applications, err := model.GetInviteApplicationsByUserId(l.svcCtx.DB, l.ctx, userId)
	if err != nil {
		l.Logger.Errorf("Failed to get user applications: %v", err)
		return nil, fmt.Errorf("failed to get applications")
	}

	// 转换为响应格式
	var invites []types.MyApplicationInfo
	for _, app := range applications {
		invite := types.MyApplicationInfo{
			Id:         app.Id,
			Email:      app.Email,
			Purpose:    app.Purpose.String,
			Status:     app.Status,
			CreateTime: config.FormatTime(time.Unix(app.CreateTime, 0)),
		}

		// 处理审批时间
		if app.ApproveTime.Valid {
			invite.ApproveTime = config.FormatTime(time.Unix(app.ApproveTime.Int64, 0))
		}

		invites = append(invites, invite)
	}

	return &types.GetMyApplicationsResp{
		Invites: invites,
	}, nil
}
