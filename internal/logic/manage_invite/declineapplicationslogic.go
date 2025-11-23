package manage_invite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeclineApplicationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeclineApplicationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeclineApplicationsLogic {
	return &DeclineApplicationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeclineApplicationsLogic) DeclineApplications(req *types.DeclineApplicationsReq) (resp *types.DeclineApplicationsResp, err error) {
	now := time.Now().Unix()

	// 批量处理申请
	for _, id := range req.Ids {
		// 更新申请状态
		updates := map[string]interface{}{
			"status":       "declined",
			"approve_time": now,
		}

		// 如果有拒绝原因，添加到更新中
		if req.Reason != "" {
			updates["decline_reason"] = sql.NullString{String: req.Reason, Valid: true}
		}

		err = model.UpdateInviteApplication(l.svcCtx.DB, l.ctx, id, updates)
		if err != nil {
			l.Logger.Errorf("Failed to decline application %d: %v", id, err)
			return nil, fmt.Errorf("failed to decline application %d", id)
		}

		l.Logger.Infof("Application %d declined", id)
	}

	return &types.DeclineApplicationsResp{}, nil
}
