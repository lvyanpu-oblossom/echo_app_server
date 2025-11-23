package personas

import (
	"context"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetCurrentPersonaLogic struct {
	logx.Logger
	ctx       context.Context
	svcCtx    *svc.ServiceContext
	personaId int64
}

func NewSetCurrentPersonaLogic(ctx context.Context, svcCtx *svc.ServiceContext, personaId int64) *SetCurrentPersonaLogic {
	return &SetCurrentPersonaLogic{
		Logger:    logx.WithContext(ctx),
		ctx:       ctx,
		svcCtx:    svcCtx,
		personaId: personaId,
	}
}

func (l *SetCurrentPersonaLogic) SetCurrentPersona(req *types.SetCurrentPersonaReq) (resp *types.SetCurrentPersonaResp, err error) {
	// 获取当前用户ID
	userIdStr := middleware.GetUserID(l.ctx)

	// 设置当前人设
	err = model.SetCurrentPersona(l.svcCtx.DB, l.ctx, userIdStr, l.personaId)
	if err != nil {
		logx.Error("设置当前人设失败:", err)
		return nil, err
	}

	return &types.SetCurrentPersonaResp{}, nil
}
