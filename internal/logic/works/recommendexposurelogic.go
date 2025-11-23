package works

import (
	"context"
	"net/http"

	"echo_app_golang/internal/config"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RecommendExposureLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRecommendExposureLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecommendExposureLogic {
	return &RecommendExposureLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RecommendExposureLogic) RecommendExposure(req *types.RecommendExposureReq) (resp *types.RecommendExposureResp, err error) {
	// todo: add your logic here and delete this line
	work, err := model.GetWork(l.svcCtx.DB, l.ctx, req.WorkId)
	if err != nil {
		logx.Error("获取作品信息失败:", err)
		return nil, err
	}
	if work == nil {
		return nil, config.NewCodeError(http.StatusBadRequest, "work_not_found")
	}

	err = model.IncrWorkExposure(l.svcCtx.DB, l.ctx, req.WorkId, work)
	if err != nil {
		logx.Error("增加推荐作品曝光量失败:", err)
		return nil, err
	}

	return
}
