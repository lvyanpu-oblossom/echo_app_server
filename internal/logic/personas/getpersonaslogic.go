package personas

import (
	"context"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPersonasLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPersonasLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPersonasLogic {
	return &GetPersonasLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPersonasLogic) GetPersonas(req *types.GetPersonasReq) (resp *types.GetPersonasResp, err error) {
	// 获取当前用户ID
	userIdStr := middleware.GetUserID(l.ctx)

	// 获取用户人设列表并标记当前使用的人设
	personas, currentPersonaId, err := model.GetPersonasWithCurrent(l.svcCtx.DB, l.ctx, userIdStr)
	if err != nil {
		logx.Error("获取人设列表失败:", err)
		return nil, err
	}

	return &types.GetPersonasResp{
		List:      personas,
		CurrentId: currentPersonaId,
	}, nil
}
