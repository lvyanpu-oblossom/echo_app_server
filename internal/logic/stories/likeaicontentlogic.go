package stories

import (
	"context"

	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LikeAiContentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLikeAiContentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LikeAiContentLogic {
	return &LikeAiContentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LikeAiContentLogic) LikeAiContent(req *types.LikeAiContentReq) (resp *types.LikeAiContentResp, err error) {
	// todo: add your logic here and delete this line

	return
}
