package works

import (
	"context"

	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteWorkLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteWorkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteWorkLogic {
	return &DeleteWorkLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteWorkLogic) DeleteWork() (resp *types.CommonResp, err error) {
	// todo: add your logic here and delete this line

	return
}
