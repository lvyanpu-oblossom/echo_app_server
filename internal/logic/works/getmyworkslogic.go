package works

import (
	"context"

	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMyWorksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMyWorksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMyWorksLogic {
	return &GetMyWorksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMyWorksLogic) GetMyWorks(req *types.GetMyWorksReq) (resp *types.GetMyWorksResp, err error) {
	// todo: add your logic here and delete this line

	return
}
