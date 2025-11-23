package personas

import (
	"context"
	"fmt"

	"echo_app_golang/internal/middleware"
	"echo_app_golang/internal/model"
	"echo_app_golang/internal/svc"
	"echo_app_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCurrentPersonaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCurrentPersonaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCurrentPersonaLogic {
	return &GetCurrentPersonaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCurrentPersonaLogic) GetCurrentPersona(req *types.GetCurrentPersonaReq) (resp *types.GetCurrentPersonaResp, err error) {
	// 获取当前用户ID
	userIdStr := middleware.GetUserID(l.ctx)

	// 验证用户ID
	if userIdStr == "" {
		logx.Error("用户ID不能为空")
		return nil, fmt.Errorf("user id is empty")
	}

	currentPersonasId, err := model.GetCurrentPersonaId(l.svcCtx.DB, l.ctx, userIdStr)
	if err != nil {
		logx.Error("获取人设列表失败:", err)
		return nil, err
	}

	if currentPersonasId == 0 {
		logx.Error("当前用户没有人设")
		return nil, nil
	}

	currentPersona, err := model.GetPersona(l.svcCtx.DB, l.ctx, currentPersonasId)
	if err != nil {
		logx.Error("获取人设列表失败:", err)
		return nil, err
	}

	return &types.GetCurrentPersonaResp{
		Id:        currentPersona.Id,
		Name:      currentPersona.Name,
		Desc:      currentPersona.Desc,
		Img:       currentPersona.Img,
		Sex:       currentPersona.Sex,
		CreatedAt: currentPersona.CreatedAt.Unix(),
		UpdatedAt: currentPersona.UpdatedAt.Unix(),
	}, nil
}
