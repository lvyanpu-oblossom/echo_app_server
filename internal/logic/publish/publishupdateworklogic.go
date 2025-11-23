package publish

import (
	"context"

	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishUpdateWorkLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishUpdateWorkLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishUpdateWorkLogic {
	return &PublishUpdateWorkLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishUpdateWorkLogic) PublishUpdateWork(req *types.PublishUpdateWorkReq, workId int64) (resp *types.PublishUpdateWorkResp, err error) {
	// 1. 更新当前work
	err = model.UpdateWorkStatus(l.svcCtx.DB, l.ctx, workId, int(req.RecommendStatus), int(req.IsDeleted))
	if err != nil {
		logx.Errorf("Failed to update work status: %v", err)
		return nil, err
	}

	// 2. 更新子work
	err = model.UpdateChildWorksStatus(l.svcCtx.DB, l.ctx, workId, int(req.IsDeleted))
	if err != nil {
		logx.Errorf("Failed to update child works status: %v", err)
		return nil, err
	}

	return &types.PublishUpdateWorkResp{}, nil
}
