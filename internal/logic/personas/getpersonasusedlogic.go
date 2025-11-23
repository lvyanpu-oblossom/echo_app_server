package personas

import (
	"context"
	"strconv"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPersonasUsedLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPersonasUsedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPersonasUsedLogic {
	return &GetPersonasUsedLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPersonasUsedLogic) GetPersonasUsed(req *types.GetPersonasUsedReq) (resp *types.GetPersonasUsedResp, err error) {
	userIdStr := middleware.GetUserID(l.ctx)

	workId, err := strconv.ParseInt(req.WorkId, 10, 64)
	if err != nil {
		logx.Error("获取人设使用次数失败:", err)
		return nil, err
	}

	personas, err := model.GetUserWorkPersonas(l.svcCtx.DB, l.ctx, userIdStr, workId)
	if err != nil {
		logx.Error("获取人设使用次数失败:", err)
		return nil, err
	}
	ids := make([]int, 0, len(personas))
	for _, persona := range personas {
		ids = append(ids, int(persona.PersonaId))
	}

	return &types.GetPersonasUsedResp{
		List: ids,
	}, nil
}
