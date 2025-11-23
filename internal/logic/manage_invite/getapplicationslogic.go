package manage_invite

import (
	"context"
	"fmt"
	"time"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetApplicationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetApplicationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetApplicationsLogic {
	return &GetApplicationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetApplicationsLogic) GetApplications(req *types.GetApplicationsReq) (resp *types.GetApplicationsResp, err error) {
	// 设置默认值
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	// 获取申请列表
	applications, total, err := model.GetInviteApplications(
		l.svcCtx.DB, l.ctx,
		req.Status, req.Email, req.StartTime, req.EndTime,
		page, pageSize,
	)
	if err != nil {
		l.Logger.Errorf("Failed to get applications: %v", err)
		return nil, fmt.Errorf("failed to get applications")
	}

	// 转换为响应格式
	var list []types.ApplicationInfo
	for _, app := range applications {
		appInfo := types.ApplicationInfo{
			Id:         app.Id,
			UserId:     app.UserId,
			Email:      app.Email,
			Purpose:    app.Purpose.String,
			Status:     app.Status,
			CreateTime: config.FormatTime(time.Unix(app.CreateTime, 0)),
			Used:       app.Used,
		}

		// 处理审批时间
		if app.ApproveTime.Valid {
			appInfo.ApproveTime = config.FormatTime(time.Unix(app.ApproveTime.Int64, 0))
		}

		// 处理使用时间
		if app.UsedTime.Valid {
			appInfo.UsedTime = config.FormatTime(time.Unix(app.UsedTime.Int64, 0))
		}

		// 处理使用者
		if app.UsedBy.Valid {
			appInfo.UsedBy = app.UsedBy.String
		}

		list = append(list, appInfo)
	}

	return &types.GetApplicationsResp{
		List:  list,
		Total: total,
	}, nil
}
