package works

import (
	"context"

	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateWorkLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateWorkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateWorkLogic {
	return &UpdateWorkLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateWorkLogic) UpdateWork(req *types.UpdateWorkReq) (resp *types.CommonResp, err error) {
	// todo: add your logic here and delete this line

	return
}
