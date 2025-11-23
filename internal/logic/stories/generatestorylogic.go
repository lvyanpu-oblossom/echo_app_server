package stories

import (
	"context"

	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GenerateStoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGenerateStoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GenerateStoryLogic {
	return &GenerateStoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GenerateStoryLogic) GenerateStory(req *types.GenerateStoryReq) (resp *types.GenerateStoryResp, err error) {
	// todo: add your logic here and delete this line

	return
}
