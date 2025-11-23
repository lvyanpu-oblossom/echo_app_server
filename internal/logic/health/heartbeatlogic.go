package health

import (
	"context"
	"time"

	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type HeartbeatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHeartbeatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HeartbeatLogic {
	return &HeartbeatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HeartbeatLogic) Heartbeat(req *types.HeartbeatReq) (resp *types.HeartbeatResp, err error) {
	return &types.HeartbeatResp{
		Status:    "running",
		Message:   "Service is running",
		Timestamp: time.Now().Unix(),
	}, nil
}
