package personas

import (
	"context"

	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWorkPersonasLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	workId string
}

func NewGetWorkPersonasLogic(ctx context.Context, svcCtx *svc.ServiceContext, workId string) *GetWorkPersonasLogic {
	return &GetWorkPersonasLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		workId: workId,
	}
}

func (l *GetWorkPersonasLogic) GetWorkPersonas(req *types.GetWorkPersonasReq) (resp *types.GetWorkPersonasResp, err error) {
	// 获取作品的人设列表
	personas, err := model.GetWorkPersonas(l.svcCtx.DB, l.ctx, l.workId)
	if err != nil {
		logx.Error("获取作品人设列表失败:", err)
		return nil, err
	}

	return &types.GetWorkPersonasResp{
		List: personas,
	}, nil
}
